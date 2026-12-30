//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p44"
	"unsafe"
)

func Fn185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, n, S, T, d, e, p, q, r, s, U, f, V int32
	var g, t, u, v, w, W, o, h, x, X, i, Y, y, z, A, B int32
	var Z, j, k, C, D, E, F, aa, ab, G, ac, l, H, I, ad, ae int32
	var af, ag, ah, ai, aj, ak, al int32
	var J, am, an, ao, ap, aq, K, ar, as, at, au, av, L, aw, ax, ay int64
	var az, aA, N, aB, aC, aD, aE, aF, O, aG, aH, aI, aJ, aK, c int64
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[0]))))
	if R == 3 {
		goto k
	}
	Fn212(m)
	a = m.M
k:
	n = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	d = m.Env.PyUnicode_FromStringAndSize(m, n+43072, int32(11))
	a = m.M
	if d == 0 {
		goto l
	}
	e = m.Env.PyUnicode_FromStringAndSize(m, T, S)
	a = m.M
	if e == 0 {
		goto m
	}
	Fn166(m, b, l1, d, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	J = 1
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	if am != J {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	c = J
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 64
	return
o:
	al = m.G1
	Fn167(m, al+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ak = m.G1
	Fn167(m, ak+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aj = m.G1
	Fn167(m, aj+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ai = m.G1
	Fn167(m, ai+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = m.G1
	Fn167(m, ah+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = m.G1
	Fn167(m, ag+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	af = m.G1
	Fn167(m, af+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ae = m.G1
	Fn167(m, ae+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G1
	Fn167(m, ad+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	U = m.G1
	f = m.Env.PyUnicode_FromStringAndSize(m, U+54292, int32(13))
	a = m.M
	if f == 0 {
		goto u
	}
	V = m.G1
	g = m.Env.PyUnicode_FromStringAndSize(m, V+54305, int32(7))
	a = m.M
	if g == 0 {
		goto t
	}
	Fn166(m, b, l1, f, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	K = 1
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	if ar == K {
		as = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
		c = K
		goto a
	}
	W = m.G2
	o = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(W+7)<<32 | base.I64_extend_i32_u(o+39091)
	Fn214(m, b+48, o+363, b+40)
	a = m.M
	h = m.Env.PyUnicode_FromStringAndSize(m, o+54312, int32(10))
	a = m.M
	if h == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = m.Env.PyUnicode_FromStringAndSize(m, x, X)
	a = m.M
	if i == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y == 0 {
		goto v
	}
	m.Env.Free(m, x)
	a = m.M
v:
	Fn166(m, b, l1, h, i)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	L = 1
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	if aw == L {
		ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
		c = L
		goto a
	}
	Z = m.G1
	j = m.Env.PyUnicode_FromStringAndSize(m, Z+54322, int32(16))
	a = m.M
	if j == 0 {
		goto q
	}
	k = m.Env.PyLong_FromLong(m, int32(49))
	a = m.M
	if k == 0 {
		goto p
	}
	Fn166(m, b, l1, j, k)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	N = 1
	aB = *(*int64)(unsafe.Add(a, uint32(b)))
	if aB == N {
		aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
		c = N
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	if ab == 2 {
		goto w
	}
	Fn215(m, b+63)
	a = m.M
w:
	G = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	l = m.Env.PyUnicode_FromStringAndSize(m, G+53670, int32(17))
	a = m.M
	if l == 0 {
		goto o
	}
	Fn166(m, b, l1, l, ac)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	O = 1
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	if aG == O {
		aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
		c = O
		goto a
	}
	c = 0
	goto a
}
func Fn591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, O, k, l, s, h, P, t, Q, u, aK, aL, R, v, w int32
	var n, S, x, y, z, o, A, aM, T, aN, aO, B, aP, aQ, C, U int32
	var D, V, W, X, Y, Z, aR, aa, aS, E, aT, aU, p, ab, q, ac int32
	var r, ad, ae, F, aV, i, af, ag, ah, G, ai, aj, aW, aX, H, aY int32
	var ak, al, I, aZ, j, am, an, ao, J, ap, aq, a0, a1, a2, ar, as int32
	var K, at, a3, a4, au, a5, av, a6, c, a7, L, aw, ax, N, ay, az int32
	var aA, a8, g, a9, aB, aC, aD, ba, aE, bb, d, bc, aF, bd, e, be int32
	var aG, bf, f, bg int32
	var aH, aI int64
	_ = a9
	aJ = m.G0
	b = aJ - 192
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	s = b + 148
	h = b + 20
	if uint32(k) < 17 {
		S = h
		x = 16
		y = s
		z = l
		goto b
	}
	P = k + -1
	if P < 0 {
		goto i
	}
	Fn1177(m, b+8, b+16, int32(1)<<(uint(32-base.I32_clz(P))%32))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == -1 {
		goto j
	}
	if t != 0 {
		goto k
	}
i:
	Q = m.G1
	Fn217(m, Q+202154, 35, Q+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = m.G1
	bf = m.G0
	f = bf - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG + 50908
	bg = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aG + 495620
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aF = m.G1
	bd = m.G0
	e = bd - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF + 50868
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF + 495604
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aE = m.G1
	bb = m.G0
	d = bb - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE + 50908
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aE + 495620
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2748(m, ba, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, l0+8, b+24, int32(124))
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = a8
	a9 = base.B2i32(16 < uint32(g))
	if 16 < uint32(g) {
		goto n
	}
	aB = g
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aB
	if 16 < uint32(g) {
		goto p
	}
	aC = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aC
	if 16 < uint32(g) {
		goto r
	}
	aD = aA
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	m.G0 = b + 192
	return
t:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	Z = base.I32_wrap_i64(aI)
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if base.I32_wrap_i64(aH) != aR {
		goto c
	}
	aa = Z
u:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aS == -1 {
		goto v
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	aT = m.Env.PyDict_Next(m, aa, b+168|4, b+184, b+188)
	a = m.M
	if aT == E {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU + -1
	p = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
y:
	r = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(r) < 17 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad != r {
		H = ad
		goto e
	}
	ae = 16
	F = b + ae
	aV = m.G0
	i = aV - ae
	m.G0 = i
	af = *(*int32)(unsafe.Add(a, uint32(F)+132))
	if uint32(af) < 17 {
		ah = af
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ag < 0 {
		goto B
	}
	ah = ag
A:
	Fn1177(m, i+8, F, int32(1)<<(uint(32-base.I32_clz(ah))%32))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G == -1 {
		goto C
	}
	if G != 0 {
		goto D
	}
	ai = m.G1
	Fn296(m, ai+202154, 17, ai+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = S + z<<3
	A = z
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	T = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aN = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aM != aN {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aO == -1 {
		goto l
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	aP = m.Env.PyDict_Next(m, T, b+156, b+188, b+168)
	a = m.M
	if aP == B {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ + -1
	C = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	D = *(*int32)(unsafe.Add(a, uint32(b)+168))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = D
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	W = A + 1
	if x != W {
		o = o + 8
		A = W
		goto E
	}
	X = y
	Y = x
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if 17 <= uint32(u) {
		goto H
	}
	R = h
	v = 16
	w = s
	n = u
I:
	if uint32(v) <= uint32(n) {
		X = w
		Y = n
		goto d
	}
	S = R
	x = v
	y = w
	z = n
	goto b
H:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = aL
	v = u
	w = h
	n = aK
	goto I
w:
	L = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
v:
	av = m.G1
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av + 50868
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av + 495604
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	au = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if a4 != a5 {
		goto c
	}
	aa = au
	goto u
z:
	if r != 16 {
		ar = r
		as = h
		K = s
		goto g
	}
	al = 16
	I = b + al
	aZ = m.G0
	j = aZ - al
	m.G0 = j
	am = *(*int32)(unsafe.Add(a, uint32(I)+132))
	if uint32(am) < 17 {
		ao = am
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if an < 0 {
		goto K
	}
	ao = an
J:
	Fn1177(m, j+8, I, int32(1)<<(uint(32-base.I32_clz(ao))%32))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if J == -1 {
		goto L
	}
	if J != 0 {
		goto M
	}
	ap = m.G1
	Fn296(m, ap+202154, 17, ap+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = aY + H<<3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ak))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 1
	goto f
N:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = aX
	goto e
D:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn194(m, G, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aj = m.G1
	Fn191(m, aj+202154, 17, aj+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = i + 16
	goto N
g:
	at = as + ar<<3
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(at))) = p
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
	goto f
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = a1
	as = a2
	K = h
	goto g
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn194(m, J, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aq = m.G1
	Fn191(m, aq+202154, 17, aq+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = j + 16
	goto O
n:
	aB = aA
	goto o
p:
	aC = g
	goto q
r:
	aD = 0
	goto s
}
func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, ad, b, ae, u, E, af, ag, ah, ai, aj, v, ak, al, am, w int32
	var an, ao, ap, aq, F, t, G, x, y, d, ar, as, at, au, H, av int32
	var I, aw, ax, ay, az, aA, J, c, z, aB, aC, aD, K, L, N, O int32
	var P, l, aE, Q, A, R, aF, aG, aH, i, aI, aJ, n, o, p, aK int32
	var aL, S, T, e, f, g, aM, aN, aO, q, j, h, U, aP, k, aQ int32
	var V, aR, aS, aT, W, X, aU, aV, B, aW, Y, C, Z int32
	var aa, ab, aX, aY, r, aZ, a0, a1, a2, ac, a3, D, a4, a5, a6, a7 int64
	var a8, a9, ba, bb int64
	s = 0
	aa = 0
	ad = m.G0
	b = ad - 224
	m.G0 = b
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5])))
	if u <= -1 {
		goto e
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5]))) = u + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))))
	if af == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ag = m.G1
	Fn232(m, b+184, ag+496004, l1, l2, b+8, 4)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if aX != 1 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	q = aj
	j = ai
	h = ah
b:
	if q != 1 {
		goto h
	}
	if j != 0 {
		goto i
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
j:
	W = 0
k:
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))) = aU + -1
	m.G0 = b + 224
	return W
e:
	aV = m.G0
	B = aV - 16
	m.G0 = B
	if u != -1 {
		goto l
	}
	aW = m.G2
	Y = 8
	C = m.G1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(aW+Y)<<32 | base.I64_extend_i32_u(C+525876)
	Fn217(m, C+3861, B+Y, C+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		goto m
	}
	ak = m.G15
	if v != ak {
		goto n
	}
	w = -1
	r = aa
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	t = w
	ac = r
	G = base.I32_wrap_i64(int64(uint64(r) >> 32))
	x = base.I32_wrap_i64(r)
p:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == y {
		c = y
		goto c
	}
	ar = m.G15
	if d == ar {
		c = 0
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if at&16 != 0 {
		goto q
	}
	au = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < H {
		goto r
	}
	av = m.G6
	*(*int32)(unsafe.Add(a, uint32(av))) = H + 1
r:
	I = b + 184
	aw = m.G6
	Fn274(m, I, d, aw)
	a = m.M
	ax = m.G1
	Fn265(m, b+112, ax+52564, 10, I)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	e = aA
	f = az
	g = ay
a:
	if 4294967293 < uint32(t+-1) {
		q = e
		j = f
		h = g
		goto b
	}
	m.Env.Free(m, x)
	a = m.M
	q = e
	j = f
	h = g
	goto b
m:
	F = -1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	t = F
	ac = aa
	G = s
	x = s
	goto p
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	an = m.G1
	Fn265(m, b+72, an+480026, 7, b+24)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q = aq
	j = ap
	h = ao
	goto b
n:
	Fn434(m, b+184, v)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if al != 0 {
		goto s
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	am = *(*int32)(unsafe.Add(a, uint32(b)+188))
	w = am
	r = aY
	goto o
t:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn422(m, b+24)
	a = m.M
	q = aO
	j = aN
	h = aM
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != 0 {
		goto u
	}
	L = -1
	N = s
	O = s
v:
	P = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l == P {
		A = P
		goto d
	}
	aE = m.G15
	if l == aE {
		A = 0
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
w:
	A = l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == -1 {
		goto x
	}
	R = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	aF = m.G9
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	Fn222(m, b+184, aG, l0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aH != 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aI
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+60)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = a7
	W = i
	goto k
q:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
z:
	c = d
	goto c
A:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	aJ = m.G1
	Fn265(m, b+152, aJ+51503, 10, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+176))
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c == 0 {
		e = p
		f = o
		g = n
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5])))
	if 0 < aL {
		goto B
	}
	Fn224(m, c)
	a = m.M
	e = p
	f = o
	g = n
	goto a
u:
	aB = m.G15
	if z != aB {
		goto C
	}
	D = ac
	K = -1
D:
	L = K
	N = base.I32_wrap_i64(int64(uint64(D) >> 32))
	O = base.I32_wrap_i64(D)
	goto v
C:
	Fn434(m, b+184, z)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aC != 0 {
		goto A
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	D = a3
	K = aD
	goto D
x:
	R = 2
	goto y
B:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = p
		f = o
		g = n
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = p
		f = o
		g = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = p
	f = o
	g = n
	goto a
i:
	aS = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, j, aS, aT)
	a = m.M
	goto j
h:
	U = m.G1
	aP = m.G0
	k = aP - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 205295
	aQ = m.G2
	V = 8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aQ+V)<<32 | base.I64_extend_i32_u(k)
	aR = m.G1
	Fn217(m, aR+3861, k+V, U+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = m.G1
	Fn217(m, Z+205496, 125, Z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, t, T, U, V, w, W, X, f, i, Y, Z, aa, ab, ac int32
	var j, x, ad, y, c, ae, af, g, k, ag, ah, ai, aj, ak, l, z int32
	var al, A, d, am, B, an, ao, ap, u, aq, ar, as, C, at, h, n int32
	var au, av, aw, ax, ay, o, D, az, E, e, aA, aB, p, aC, aD, F int32
	var G, H, I, J, K, v, L, N, q, aE, O, P, r, aF, aG, s int32
	var Q, R int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be int64
	S = m.G0
	b = S - 272
	m.G0 = b
	t = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aH
	T = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 271
	if T != 2 {
		goto g
	}
	w = t + 503692
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	f = m.Env.PyObject_GetAttr(m, W, X)
	a = m.M
	if f != 0 {
		goto i
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto j
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	if aa == 2 {
		goto k
	}
	Fn187(m, b+271)
	a = m.M
k:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	if Z == ac {
		goto l
	}
	j = b + 136
	x = 0
	ad = m.G0
	y = 48
	c = ad - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ae)
	Fn3039(m, c+36, c+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aL
	m.G0 = c + y
m:
	aG = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = b + 136
	bb = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	Fn440(m, b+8)
	a = m.M
a:
	m.G0 = b + 272
	return
g:
	U = m.G1
	V = Fn272(m, U+503688, b+8)
	a = m.M
	w = V
	goto h
e:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
b:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	goto e
n:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+136)
	a = m.M
	goto m
i:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = m.Env.PyObject_CallOneArg(m, f, af)
	a = m.M
	if g != 0 {
		goto p
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto q
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11])))
	if ai == 2 {
		goto r
	}
	Fn187(m, b+271)
	a = m.M
r:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	if ah == ak {
		goto o
	}
	l = b + 176
	z = 0
	al = m.G0
	A = 48
	d = al - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(z)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(am)
	Fn3039(m, d+36, d+47)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aP
	m.G0 = d + A
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = b + 176
	a7 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn440(m, b+8)
	a = m.M
	aF = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aF)
	goto b
q:
	Fn189(m, b+176)
	a = m.M
	goto s
p:
	Fn605(m, b+48, g)
	a = m.M
	B = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if an != B {
		goto t
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ao)
c:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		goto e
	}
	goto a
d:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
u:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		q = v
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		q = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = v
	goto d
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if ap != 0 {
		q = B
		goto d
	}
	u = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if aq != 2 {
		goto v
	}
	C = u + 503708
w:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	h = m.Env.PyObject_CallOneArg(m, f, at)
	a = m.M
	if h != 0 {
		goto x
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto y
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[11])))
	if aw == 2 {
		goto z
	}
	Fn187(m, b+271)
	a = m.M
z:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[12])))
	if av == ay {
		goto n
	}
	o = b + 232
	D = 0
	az = m.G0
	E = 48
	e = az - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(D)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aA)
	Fn3039(m, e+36, e+47)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aY
	m.G0 = e + E
A:
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	p = b + 232
	aZ = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	goto c
v:
	ar = m.G1
	as = Fn272(m, ar+503704, b+212)
	a = m.M
	C = as
	goto w
x:
	Fn605(m, b+88, h)
	a = m.M
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aC != 1 {
		goto u
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aD)
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
y:
	Fn189(m, b+232)
	a = m.M
	goto A
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, R, p, q, s, z, S, t, T, U, V, W, u, v int64
	var aJ, b, X, Y, e, c, f, Z, r, aK, aa, A, aL, ab, aM, w int32
	var i, d, aN, x, ac, aO, l, B, ad, ae, aP, af, ag, C, D, aQ int32
	var aR, aS, aT, aU, y, aV, E, aW, aX, aY, F, ah, aZ, n, G, ai int32
	var aj, a0, ak, al, H, I, a1, a2, a3, a4, a5, J, a6, a7, am, a8 int32
	var an, ao, K, ap, a9, aq, ar, as, ba, j, bb, at, bc, au, L, av int32
	var bd, g, aw, ax, be, ay, bf, az, aA, aB, bg, k, bh, aC, bi, aD int32
	var aE, N, aF, bj, h, aG, aH, bk, O, aI, P, o, bl, bm int32
	Q = 0
	aJ = m.G0
	b = aJ - 48
	m.G0 = b
	X = m.G2
	R = 32
	Y = b + 20
	e = l2
	c = l3
	p = Q
	q = Q
j:
	f = e
	Z = -1
k:
	if f == e+c {
		goto l
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if r <= -1 {
		goto m
	}
	w = f + 1
	i = r & 255
c:
	d = Z + 1
	if uint32(i) < 128 {
		f = w
		Z = d
		goto k
	}
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if uint32(i) < 65535 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	am = 65535
	if i == am {
		an = am
		ao = b + 16 | 2
		goto q
	}
	a8 = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(a8)
	an = int32(uint32(i)>>10) + 16320 | -10240
	ao = Y
q:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(an)
	K = b + 16
	s = p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(X+72)<<(uint(R)%64) | base.I64_extend_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s<<8 | 255
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	ap = m.G1
	a9 = Fn306(m, b+32, ap+494072, ap+42314, b+24)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a9 == 0 {
		goto s
	}
	ar = 255
	if aq&ar != ar {
		goto t
	}
	as = m.G1
	ba = m.G0
	j = ba - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as + 474384
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as + 595312
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bm = m.G1
	Fn2785(m, e, c, o, c, bm+494352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(d) < uint32(c) {
		goto v
	}
	if d == c {
		goto f
	}
w:
	a7 = m.G1
	Fn2785(m, e, c, 0, d, a7+494304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) <= uint32(aN-x) {
		goto x
	}
	ac = 1
	aO = m.G0
	l = aO - 16
	m.G0 = l
	B = c + x
	if uint32(c) <= uint32(B) {
		goto y
	}
	ad = 0
	Fn257(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aa = aK & 63
	A = r & 31
	if !(4294967263 < uint32(r)) {
		w = f + 2
		i = A<<6 | aa
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ab = aa<<6 | aL&63
	if !(4294967280 <= uint32(r)) {
		w = f + 3
		i = ab | A<<12
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	w = f + 4
	i = ab<<6 | aM&63 | A<<18&1835008
	goto c
d:
	aW = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E + c
	m.G0 = b + 48
	return
g:
	if c == 0 {
		E = y
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, aV+y, e, c)
	E = y
	goto d
x:
	if c == 0 {
		E = x
		goto d
	}
	y = x
	goto g
z:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = aU
	goto g
y:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = 8
	ag = ae << 1
	if uint32(B) < uint32(ag) {
		goto A
	}
	C = B
B:
	if uint32(C) < uint32(af) {
		goto C
	}
	D = C
D:
	Fn259(m, l+4, ae, aP, D, ac, ac)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aQ != 1 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	C = ag
	goto B
C:
	D = af
	goto D
E:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aT
	m.G0 = l + 16
	goto z
f:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(aY-F) {
		J = F
		goto h
	}
	ah = 1
	aZ = m.G0
	n = aZ - 16
	m.G0 = n
	G = d + F
	if uint32(d) <= uint32(G) {
		goto F
	}
	ai = 0
	Fn257(m, ai, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if aX < -64 {
		goto w
	}
	goto f
h:
	if d == 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, a6+J, e, d)
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + d
	goto o
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = a5
	goto h
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = 8
	al = aj << 1
	if uint32(G) < uint32(al) {
		goto I
	}
	H = G
J:
	if uint32(H) < uint32(ak) {
		goto K
	}
	I = H
L:
	Fn259(m, n+4, aj, a0, I, ah, ah)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a1 != 1 {
		goto M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	H = al
	goto J
K:
	I = ak
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a4
	m.G0 = n + 16
	goto H
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 128 <= uint32(O) {
		goto N
	}
	P = 1
i:
	o = P + d
	if o == 0 {
		goto b
	}
	if uint32(o) < uint32(c) {
		goto O
	}
	if c == o {
		goto b
	}
P:
	goto u
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(X+71)<<(uint(R)%64) | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q<<8 | 255
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	ay = m.G1
	bf = Fn306(m, b+32, ay+494072, ay+42314, b+24)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bf == 0 {
		goto Q
	}
	aA = 255
	if az&aA != aA {
		goto R
	}
	aB = m.G1
	bg = m.G0
	k = bg - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aB + 474384
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aB + 595312
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	L = m.G1
	av = 32
	bd = m.G0
	g = bd - av
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 475994
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L + 494320
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + av
	aw = m.G2
	T = 32
	ax = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(aw+28)<<(uint(T)%64) | base.I64_extend_i32_u(g+ax)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(aw+ax)<<(uint(T)%64) | base.I64_extend_i32_u(g)
	be = m.G1
	Fn217(m, be+3518, g+16, L+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = K + 2
	if au != ao {
		K = au
		s = t
		goto r
	}
	u = t
	v = q
	goto a
t:
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	S = 255
	if z&S != S {
		goto S
	}
	t = int64(uint64(z) >> 8)
	goto e
s:
	if aq&255 != 3 {
		t = s
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.T0[bc].(func(*base.Module, int32))(m, at)
	a = m.M
	t = s
	goto e
R:
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	V = int64(uint64(U) >> 8)
	aD = base.I32_wrap_i64(U)
	aE = 255
	if aD&aE == aE {
		u = p
		v = V
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V<<8 | base.I64_extend_i32_u(aD)&255
	N = m.G1
	aF = 32
	bj = m.G0
	h = bj - aF
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 475994
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N + 494320
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + aF
	aG = m.G2
	W = 32
	aH = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aG+28)<<(uint(W)%64) | base.I64_extend_i32_u(h+aH)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aG+aH)<<(uint(W)%64) | base.I64_extend_i32_u(h)
	bk = m.G1
	Fn217(m, bk+3518, h+16, N+494368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if az&255 != 3 {
		u = p
		v = q
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.T0[bi].(func(*base.Module, int32))(m, aC)
	a = m.M
	u = p
	v = q
	goto a
N:
	if !(2048 <= uint32(O)) {
		P = 2
		goto i
	}
	if uint32(O) < 65536 {
		goto T
	}
	aI = 4
U:
	P = aI
	goto i
T:
	aI = 3
	goto U
b:
	e = e + o
	c = c - o
	p = u
	q = v
	goto j
O:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e+o))))
	if bl < -64 {
		goto P
	}
	goto b
	goto b
}
func Fn853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, y, ab, ac, ad, L, ae, af, ag, q, ah, ai, aj, ak, al int32
	var r, N, am, O, c, an, ao, f, z, P, ap, aq, ar, Q, R, A int32
	var as, at, au, S, s, av, aw, ax, ay, az, T, aA, aB, aC, aD, aE int32
	var d, e, t, B, C, D, E, F, G, U, V, u, aF, aG, W, aH int32
	var aI, aJ, aK, v, aL, w, x, g, X, Y, aM, H, aN, I, h, i int32
	var j, k, l, n, o, aO, aP, J, Z int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, K, a1, p int64
	aa = m.G0
	b = aa - 128
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aQ
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 127
	if ab != 2 {
		goto h
	}
	L = y + 499320
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = m.Env.PyDict_Contains(m, ae, af)
	a = m.M
	switch ag {
	case 0:
		goto a
	case 1:
		goto j
	default:
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto k
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	if aj == 2 {
		goto l
	}
	Fn187(m, b+127)
	a = m.M
l:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	if ai == al {
		goto m
	}
	r = b + 40
	N = 0
	am = m.G0
	O = 48
	c = am - O
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(N)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(an)
	Fn3039(m, c+36, c+47)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aU
	m.G0 = c + O
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 0 {
		goto p
	}
	m.T0[P].(func(*base.Module, int32))(m, z)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ap == 0 {
		goto a
	}
	m.Env.Free(m, z)
	a = m.M
a:
	A = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aZ
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 127
	if as != 2 {
		goto q
	}
	S = A + 511508
r:
	s = b + 109
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn963(m, b+32, av, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax == 0 {
		goto s
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+69)))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(az)
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = T
	i = aC
	j = int32(uint32(T) >> 8)
	k = aA
	l = aB
	n = aD
	p = a0
	o = aE
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j<<8 | h&255
	Z = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
u:
	m.G0 = b + 128
	return
j:
	Fn852(m, l0, l1)
	a = m.M
	goto u
v:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(J)
	Z = 0
	goto t
d:
	J = 0
	goto c
h:
	ac = m.G1
	ad = Fn272(m, ac+499316, b+32)
	a = m.M
	L = ad
	goto i
k:
	Fn189(m, b)
	a = m.M
	goto n
o:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	if !(0 < ar) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
q:
	at = m.G1
	au = Fn272(m, at+511504, b)
	a = m.M
	S = au
	goto r
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+32)
	a = m.M
	if e != 0 {
		goto w
	}
	Fn239(m, b+80)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	B = int32(uint32(t) >> 8)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	K = *(*int64)(unsafe.Add(a, uint32(b)+88))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		h = t
		i = E
		j = B
		k = C
		l = D
		n = F
		p = K
		o = G
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		h = t
		i = E
		j = B
		k = C
		l = D
		n = F
		p = K
		o = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = t
	i = E
	j = B
	k = C
	l = D
	n = F
	p = K
	o = G
	goto b
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch u + -5 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	aJ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aJ+8)<<32 | base.I64_extend_i32_u(b+116)
	aK = m.G1
	Fn214(m, b+32, aK+34010, b)
	a = m.M
	v = m.Env.Malloc(m, int32(12))
	a = m.M
	if v == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aL
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(v))) = a1
	w = e
	x = v
	g = 1
f:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aM = m.G1
	if g == 0 {
		J = w
		goto c
	}
	H = 0
	h = H
	i = x
	j = H
	k = H
	l = aM + 493616
	n = 1
	p = 0
	o = g
	goto b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if aH^1634692198|(aI^116) != 0 {
		goto e
	}
	w = 1
	x = u
	g = 0
	goto f
y:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if aF^946828137|(aG^825243192) != 0 {
		goto e
	}
	W = 0
	w = W
	x = u
	g = W
	goto f
g:
	aN = m.G1
	if g == 0 {
		J = w
		goto c
	}
	I = 0
	h = I
	i = x
	j = I
	k = I
	l = aN + 493616
	n = 1
	p = 0
	o = g
	goto b
}
func Fn950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, r, p, d, R, s, S, T, U, t, V, W, u, X, Y int32
	var Z, aa, v, e, w, x, y, k, z, ab, ac, ad, ae, af, ag, A int32
	var l, g, B, C, ah, h, D, c, E, F, ai, aj, f, G, H, I int32
	var n, J, ak, al, am, an, ao, ap, K, o, i, L, N, aq, ar, as int32
	var at, au, av, j, O, q, aw, ax, ay, az, aA, P int32
	var aB, aC, aD, aE int64
	Q = m.G0
	b = Q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(r+8)))
	d = *(*int32)(unsafe.Add(a, uint32(r+4)))
	R = m.G1
	s = 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+476492, s)
	a = m.M
	if p != 0 {
		if t != 0 {
			h = s
		} else {
			V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if V&128 == 0 {
				A = 28
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + A
				l = m.G2
				g = m.G1
				B = 13
				C = l + 119
				ah = Fn938(m, l1, g+64125, B, g+56029, B, d, C, g+62883, 10, d+12, l+83, g+56042, 5, d+16, C, g+56047, 18, d+32, l+120, g+56065, 24, b+A, l+121)
				a = m.M
				h = ah
			} else {
				W = m.G1
				u = 1
				X = *(*int32)(unsafe.Add(a, uint32(l1)))
				Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
				aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+209068, u)
				a = m.M
				if aa != 0 {
					h = u
				} else {
					aB = *(*int64)(unsafe.Add(a, uint32(l1)))
					v = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(v)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = aB
					e = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521948
					aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = aC
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					w = 12
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + w
					x = 28
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + x
					y = 13
					k = m.G2
					z = k + 119
					ab = Fn938(m, b+x, e+64125, y, e+56029, y, d, z, e+62883, 10, d+w, k+83, e+56042, 5, d+16, z, e+56047, 18, d+32, k+120, e+56065, 24, b+44, k+121)
					a = m.M
					if ab != 0 {
						h = v
					} else {
						ac = m.G1
						ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
						ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
						af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
						ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+75299, 2)
						a = m.M
						h = ag
					}
				}
			}
		}
		if p == 1 {
			q = h
		} else {
			D = 36
			c = d + D
			E = p*D + -36
			F = h
			for {
				if F&1 == 0 {
					ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if ai&128 == 0 {
						al = m.G1
						am = *(*int32)(unsafe.Add(a, uint32(l1)))
						an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
						ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+208740, 2)
						a = m.M
						if ap != 0 {
							j = 1
						} else {
							K = 28
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + K
							o = m.G2
							i = m.G1
							L = 13
							N = o + 119
							aq = Fn938(m, l1, i+64125, L, i+56029, L, c, N, i+62883, 10, c+12, o+83, i+56042, 5, c+16, N, i+56047, 18, c+32, o+120, i+56065, 24, b+K, o+121)
							a = m.M
							j = aq
						}
					} else {
						aD = *(*int64)(unsafe.Add(a, uint32(l1)))
						aj = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aj)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = aD
						f = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 521948
						aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = aE
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						G = 12
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + G
						H = 28
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + H
						I = 13
						n = m.G2
						J = n + 119
						ak = Fn938(m, b+H, f+64125, I, f+56029, I, c, J, f+62883, 10, c+G, n+83, f+56042, 5, c+16, J, f+56047, 18, c+32, n+120, f+56065, 24, b+44, n+121)
						a = m.M
						if ak == 0 {
							ar = m.G1
							as = *(*int32)(unsafe.Add(a, uint32(b)+28))
							at = *(*int32)(unsafe.Add(a, uint32(b)+32))
							au = *(*int32)(unsafe.Add(a, uint32(at)+12))
							av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+75299, 2)
							a = m.M
							j = av
						} else {
							j = 1
						}
					}
				} else {
					j = 1
				}
				O = E + -36
				if O != 0 {
					c = c + 36
					E = O
					F = j
					continue
				}
				break
				break
			}
			q = j
		}
	} else {
		q = t
	}
	if q != 0 {
		P = 1
	} else {
		aw = m.G1
		ax = *(*int32)(unsafe.Add(a, uint32(l1)))
		ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
		aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+476493, 1)
		a = m.M
		P = aA
	}
	m.G0 = b + 48
	return P
}
func Fn1117(m *base.Module, l0 int32) int32 {
	a := m.M
	var aL, h, l, q, c, f, L, r, N, O, i, d, aM, n, v, w int32
	var P, Q, R, S, T, x, y, U, V, W, z, X, A, B, Y, Z int32
	var aN, s, aa, C, ab, ac, ad, ae, af, b, ag, D, E, ah, F, ai int32
	var aj, ak, al, am, e, G, aO, an, j, H, o, I, ao, J, ap, aq int32
	var aP, p, ar, aQ, as, k, at, au, t, av, aR, g, aS int32
	var aT, K, aU, aw, ax, u, aV, aW, ay, aX, az, aA, aY, aZ, a0, aB int64
	var aC, aD, aE, aF, aG, aH, a1, a2, a3, aI, a4, aJ, aK, a5, a6, a7 int64
	var a8, a9, ba, bb int64
	aL = m.G0
	h = aL - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = l + 1
	if q == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = c + 1
	L = int32(uint32(f) >> 3)
	if uint32(c) < 8 {
		goto g
	}
	r = L * 7
h:
	if uint32(q) <= uint32(int32(uint32(r)>>1)) {
		goto i
	}
	N = r + 1
	if uint32(N) < uint32(q) {
		goto j
	}
	O = N
k:
	Fn1116(m, h, 16, O)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		t = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto l
	}
	aT = *(*int64)(unsafe.Add(a, uint32(n)))
	v = 0
	w = n
	K = (aT ^ -1) & -9187201950435737472
	P = l
m:
	if K != 0 {
		y = v
		U = w
		u = K
		goto n
	}
	Q = v
	R = w
o:
	S = 8
	T = Q + S
	x = R + S
	aU = *(*int64)(unsafe.Add(a, uint32(x)))
	aw = -9187201950435737472
	ax = aU & aw
	if ax == aw {
		Q = T
		R = x
		goto o
	}
	y = T
	U = x
	u = ax ^ -9187201950435737472
n:
	V = int32(uint32(base.I32_wrap_i64(base.I64_ctz(u)))>>3) + y
	aV = *(*int64)(unsafe.Add(a, uint32(n-V<<4+-16)))
	W = base.I32_wrap_i64(aV)
	z = i & W
	aW = *(*int64)(unsafe.Add(a, uint32(d+z)))
	ay = aW & -9187201950435737472
	if ay != 0 {
		Y = z
		aA = ay
		goto p
	}
	X = z
	A = 8
q:
	B = (X + A) & i
	aX = *(*int64)(unsafe.Add(a, uint32(d+B)))
	az = aX & -9187201950435737472
	if az == 0 {
		X = B
		A = A + 8
		goto q
	}
	Y = B
	aA = az
p:
	Z = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aA)))>>3) + Y) & i
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d+Z))))
	if aN < 0 {
		s = Z
		goto r
	}
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	s = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aY&-9187201950435737472))) >> 3)
r:
	aa = int32(uint32(W) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d+(s+-8)&i+8))) = uint8(aa)
	C = -1
	ab = 4
	ac = d + (s^C)<<(uint(ab)%32)
	ad = n + (V^C)<<(uint(ab)%32)
	aZ = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = a0
	ae = P + C
	if ae != 0 {
		v = y
		w = U
		K = (u + -1) & u
		P = ae
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM - l
	af = -1
	if c == 0 {
		t = af
		goto a
	}
	m.Env.Free(m, n-f<<4)
	a = m.M
	t = af
a:
	m.G0 = h + 16
	return t
f:
	av = m.G1
	aR = m.G0
	g = aR - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av + 86859
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = av + 523016
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if f == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = 0
	D = L + base.B2i32(f&7 != ag)
	if D == 1 {
		al = ag
		goto s
	}
	E = 0
	ah = D & 1073741822
t:
	F = b + E
	aB = *(*int64)(unsafe.Add(a, uint32(F)))
	aC = -1
	aD = 7
	aE = 72340172838076673
	aF = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(F))) = int64(uint64(aB^aC)>>(uint(aD)%64))&aE + (aB | aF)
	ai = F + 8
	aG = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = int64(uint64(aG^aC)>>(uint(aD)%64))&aE + (aG | aF)
	aj = E + 16
	ak = ah + -2
	if ak != 0 {
		E = aj
		ah = ak
		goto t
	}
	if D&1 == 0 {
		goto u
	}
	al = aj
s:
	am = b + al
	aH = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = int64(uint64(aH^-1)>>7)&72340172838076673 + (aH | 9187201950435737471)
u:
	if uint32(f) < 8 {
		goto v
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+f))) = a1
d:
	e = 0
w:
	G = b + e
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO != 128 {
		goto b
	}
	an = 4
	j = b + (e^-1)<<(uint(an)%32)
x:
	a2 = *(*int64)(unsafe.Add(a, uint32(b-e<<(uint(an)%32)+-16)))
	H = base.I32_wrap_i64(a2)
	o = c & H
	a3 = *(*int64)(unsafe.Add(a, uint32(b+o)))
	aI = a3 & -9187201950435737472
	if aI != 0 {
		ap = o
		aK = aI
		goto y
	}
	I = 8
	ao = o
z:
	J = (ao + I) & c
	a4 = *(*int64)(unsafe.Add(a, uint32(b+J)))
	aJ = a4 & -9187201950435737472
	if aJ == 0 {
		I = I + 8
		ao = J
		goto z
	}
	ap = J
	aK = aJ
y:
	aq = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aK)))>>3) + ap) & c
	aP = int32(*(*int8)(unsafe.Add(a, uint32(b+aq))))
	if aP < 0 {
		p = aq
		goto A
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	p = int32(uint32(base.I32_wrap_i64(base.I64_ctz(a5&-9187201950435737472))) >> 3)
A:
	if uint32((p-o^(e-o))&c) < 8 {
		goto e
	}
	ar = b + p
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	as = int32(uint32(H) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(b+(p+-8)&c+8))) = uint8(as)
	k = b + (p^-1)<<4
	if aQ == 255 {
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(j)))
	a7 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = a7
	*(*int64)(unsafe.Add(a, uint32(k))) = a6
	a8 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a8
	goto x
g:
	r = c
	goto h
j:
	O = q
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r - l
	t = -1
	goto a
v:
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, b+8, b, f)
	goto d
b:
	if e != c {
		e = e + 1
		goto w
	}
	goto c
B:
	au = 255
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(b+(e+-8)&c+8))) = uint8(au)
	ba = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	goto b
e:
	at = int32(uint32(H) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(b+(e+-8)&c+8))) = uint8(at)
	goto b
	goto e
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aQ, bw, b, d, c, aR, aH, aS, bx, by, aT, n, bz, bA, aU, ai int32
	var aV, aW, ar, aX, aY, aZ, bB, bC, aj, o, a0, ak, a1, a2, aI, aJ int32
	var bD, bE, bF, as, a3, a4, bG, a5, at, a6, a7, bH, a8, bI, au, bJ int32
	var bK, a9, ba, aK, bL, av, bM, v, aL, bb, bN, bc, aM, bO, bP, bQ int32
	var bR, bS, al, bT, bd, be, bf, bU, x, bV, bW, aw, bX, bg, bh int32
	var bi, bY, bj, bZ, b0, aN, bk, bl, b1, b2, b3, b4, ax, ay, am, an int64
	var y, z, A, B, C, D, E, ao, ap, p, b5, b6, b7, f, F, G int64
	var H, I, J, K, L, b8, b9, g, q, ca, bm, cb, h, N, O, P int64
	var Q, R, S, T, bn, cc, i, r, bo, bp, cd, j, U, V, W, X int64
	var Y, Z, aa, ce, k, s, bq, w, aq, az, aA, aB, aC, aD, aE, aF int64
	var t, l, ab, ac, ad, ae, af, ag, ah, e, u, br, bs, aO, bt, bu int64
	var aG, bv, aP, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	_ = bC
	aQ = 0
	bw = m.G0
	b = bw - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = Fn573(m, l0, d, c)
	a = m.M
	if aR == aQ {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(aH) < uint32(aS) {
		goto g
	}
	bx = m.G1
	by = m.G0
	aT = 32
	n = by - aT
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	bz = m.G2
	bi = base.I64_extend_i32_u(bz+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bi | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bi | base.I64_extend_i32_u(n+12)
	bA = m.G1
	Fn217(m, bA+1375, n+16, bx+496172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
g:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = bU + aH*36
	Fn503(m, x)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = bV
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(x))) = cn
	bW = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5])))
	if 0 < bX {
		goto h
	}
	Fn224(m, aw)
	a = m.M
	goto a
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	aN = (bj + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto i
	}
	if 1 < uint32(c) {
		goto j
	}
	bk = 0
	if c != 1 {
		ax = bk
		ay = bk
		goto c
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ax = bl
	ay = bl
c:
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	an = am ^ ax
	y = 56
	z = 65280
	A = 40
	B = 16711680
	C = 24
	D = 4278190080
	E = 8
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ap = ao ^ ay
	p = (an<<(uint(y)%64) | an&z<<(uint(A)%64) | (an&B<<(uint(C)%64) | an&D<<(uint(E)%64)) | (int64(uint64(am)>>(uint(E)%64))&D | int64(uint64(am)>>(uint(C)%64))&B | (int64(uint64(am)>>(uint(A)%64))&z | int64(uint64(am)>>(uint(y)%64))))) * (ap ^ -1)
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = base.I64_rotl(p<<(uint(y)%64)|p&z<<(uint(A)%64)|(p&B<<(uint(C)%64)|p&D<<(uint(E)%64))|(int64(uint64(p)>>(uint(E)%64))&D|int64(uint64(p)>>(uint(C)%64))&B|(int64(uint64(p)>>(uint(A)%64))&z|int64(uint64(p)>>(uint(y)%64))))^(b5+aN)^(ap<<(uint(y)%64)|ap&z<<(uint(A)%64)|(ap&B<<(uint(C)%64)|ap&D<<(uint(E)%64))|(int64(uint64(ao)>>(uint(E)%64))&D|int64(uint64(ao)>>(uint(C)%64))&B|(int64(uint64(ao)>>(uint(A)%64))&z|int64(uint64(ao)>>(uint(y)%64)))))*an, int64(23))
d:
	aq = w ^ 255
	az = 56
	aA = 65280
	aB = 40
	aC = 16711680
	aD = 24
	aE = 4278190080
	aF = 8
	t = (aq<<(uint(az)%64) | aq&aA<<(uint(aB)%64) | (aq&aC<<(uint(aD)%64) | aq&aE<<(uint(aF)%64)) | (int64(uint64(w)>>(uint(aF)%64))&aE | int64(uint64(w)>>(uint(aD)%64))&aC | (int64(uint64(w)>>(uint(aB)%64))&aA | int64(uint64(w)>>(uint(az)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t<<(uint(az)%64) | t&aA<<(uint(aB)%64) | (t&aC<<(uint(aD)%64) | t&aE<<(uint(aF)%64)) | (int64(uint64(t)>>(uint(aF)%64))&aE | int64(uint64(t)>>(uint(aD)%64))&aC | (int64(uint64(t)>>(uint(aB)%64))&aA | int64(uint64(t)>>(uint(az)%64)))) ^ aq*3278503208170049880
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = 56
	ac = 65280
	ad = 40
	ae = 16711680
	af = 24
	ag = 4278190080
	ah = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = (e<<(uint(ab)%64) | e&ac<<(uint(ad)%64) | (e&ae<<(uint(af)%64) | e&ag<<(uint(ah)%64)) | (int64(uint64(e)>>(uint(ah)%64))&ag | int64(uint64(e)>>(uint(af)%64))&ae | (int64(uint64(e)>>(uint(ad)%64))&ac | int64(uint64(e)>>(uint(ab)%64))))) * (l ^ -1)
	br = base.I64_rotl((l<<(uint(ab)%64)|l&ac<<(uint(ad)%64)|(l&ae<<(uint(af)%64)|l&ag<<(uint(ah)%64))|(int64(uint64(l)>>(uint(ah)%64))&ag|int64(uint64(l)>>(uint(af)%64))&ae|(int64(uint64(l)>>(uint(ad)%64))&ac|int64(uint64(l)>>(uint(ab)%64)))))*e^(u<<(uint(ab)%64)|u&ac<<(uint(ad)%64)|(u&ae<<(uint(af)%64)|u&ag<<(uint(ah)%64))|(int64(uint64(u)>>(uint(ah)%64))&ag|int64(uint64(u)>>(uint(af)%64))&ae|(int64(uint64(u)>>(uint(ad)%64))&ac|int64(uint64(u)>>(uint(ab)%64))))), e)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bB != 0 {
		goto k
	}
	bC = Fn1139(m, l0, l0+16)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = int64(uint64(br) >> 25)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = 0
	ak = aj & base.I32_wrap_i64(br)
	a1 = a0
	a2 = a0
	aI = aQ
l:
	aO = *(*int64)(unsafe.Add(a, uint32(o+ak)))
	bt = aO ^ bs&127*72340172838076673
	bu = (bt ^ -1) & (bt + -72340172838076673) & -9187201950435737472
	if bu == 0 {
		goto m
	}
	aG = bu
n:
	aJ = o - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aG)))>>3)+ak)&aj<<4
	bD = *(*int32)(unsafe.Add(a, uint32(aJ+-8)))
	if c != bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+-12)))
	bF = m.Env.Memcmp(m, d, bE, c)
	a = m.M
	if bF == 0 {
		goto p
	}
o:
	bv = (aG + -1) & aG
	if bv != 0 {
		aG = bv
		goto n
	}
m:
	aP = aO & -9187201950435737472
	if a1 == 1 {
		as = aI
		goto q
	}
	if aP == 0 {
		goto r
	}
	as = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aP)))>>3) + ak) & aj
q:
	if aP&(aO<<1) != 0 {
		goto s
	}
	bd = 1
	be = as
t:
	bf = a2 + 8
	ak = (bf + ak) & aj
	a1 = bd
	a2 = bf
	aI = be
	goto l
i:
	if 16 < uint32(c) {
		goto u
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)))
	f = b6 ^ b7
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	g = b8 ^ b9
	q = (f<<(uint(F)%64) | f&G<<(uint(H)%64) | (f&I<<(uint(J)%64) | f&K<<(uint(L)%64)) | (int64(uint64(f)>>(uint(L)%64))&K | int64(uint64(f)>>(uint(J)%64))&I | (int64(uint64(f)>>(uint(H)%64))&G | int64(uint64(f)>>(uint(F)%64))))) * (g ^ -1)
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = base.I64_rotl(q<<(uint(F)%64)|q&G<<(uint(H)%64)|(q&I<<(uint(J)%64)|q&K<<(uint(L)%64))|(int64(uint64(q)>>(uint(L)%64))&K|int64(uint64(q)>>(uint(J)%64))&I|(int64(uint64(q)>>(uint(H)%64))&G|int64(uint64(q)>>(uint(F)%64))))^(ca+aN)^(g<<(uint(F)%64)|g&G<<(uint(H)%64)|(g&I<<(uint(J)%64)|g&K<<(uint(L)%64))|(int64(uint64(g)>>(uint(L)%64))&K|int64(uint64(g)>>(uint(J)%64))&I|(int64(uint64(g)>>(uint(H)%64))&G|int64(uint64(g)>>(uint(F)%64)))))*f, int64(23))
	goto d
j:
	aV = d + c
	if !(3 < uint32(c)) {
		b1 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+-1))))
		b2 = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		ax = b2
		ay = b1
		goto c
	}
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(aV+-4))))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ax = b4
	ay = b3
	goto c
u:
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	aW = d + c + -16
	cb = *(*int64)(unsafe.Add(a, uint32(aW)))
	h = bm ^ cb
	N = 56
	O = 65280
	P = 40
	Q = 16711680
	R = 24
	S = 4278190080
	T = 8
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	i = bn ^ cc
	r = (h<<(uint(N)%64) | h&O<<(uint(P)%64) | (h&Q<<(uint(R)%64) | h&S<<(uint(T)%64)) | (int64(uint64(h)>>(uint(T)%64))&S | int64(uint64(h)>>(uint(R)%64))&Q | (int64(uint64(h)>>(uint(P)%64))&O | int64(uint64(h)>>(uint(N)%64))))) * (i ^ -1)
	bo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = d
	aX = c
	bp = base.I64_rotl(r<<(uint(N)%64)|r&O<<(uint(P)%64)|(r&Q<<(uint(R)%64)|r&S<<(uint(T)%64))|(int64(uint64(r)>>(uint(T)%64))&S|int64(uint64(r)>>(uint(R)%64))&Q|(int64(uint64(r)>>(uint(P)%64))&O|int64(uint64(r)>>(uint(N)%64))))^(bo+aN)^(i<<(uint(N)%64)|i&O<<(uint(P)%64)|(i&Q<<(uint(R)%64)|i&S<<(uint(T)%64))|(int64(uint64(i)>>(uint(T)%64))&S|int64(uint64(i)>>(uint(R)%64))&Q|(int64(uint64(i)>>(uint(P)%64))&O|int64(uint64(i)>>(uint(N)%64)))))*h, int64(23))
v:
	cd = *(*int64)(unsafe.Add(a, uint32(ar)))
	j = bm ^ cd
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	ce = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	k = bn ^ ce
	s = (j<<(uint(U)%64) | j&V<<(uint(W)%64) | (j&X<<(uint(Y)%64) | j&Z<<(uint(aa)%64)) | (int64(uint64(j)>>(uint(aa)%64))&Z | int64(uint64(j)>>(uint(Y)%64))&X | (int64(uint64(j)>>(uint(W)%64))&V | int64(uint64(j)>>(uint(U)%64))))) * (k ^ -1)
	bq = base.I64_rotl(s<<(uint(U)%64)|s&V<<(uint(W)%64)|(s&X<<(uint(Y)%64)|s&Z<<(uint(aa)%64))|(int64(uint64(s)>>(uint(aa)%64))&Z|int64(uint64(s)>>(uint(Y)%64))&X|(int64(uint64(s)>>(uint(W)%64))&V|int64(uint64(s)>>(uint(U)%64))))^(bp+bo)^(k<<(uint(U)%64)|k&V<<(uint(W)%64)|(k&X<<(uint(Y)%64)|k&Z<<(uint(aa)%64))|(int64(uint64(k)>>(uint(aa)%64))&Z|int64(uint64(k)>>(uint(Y)%64))&X|(int64(uint64(k)>>(uint(W)%64))&V|int64(uint64(k)>>(uint(U)%64)))))*j, int64(23))
	aY = 16
	aZ = aX + -16
	if uint32(aY) < uint32(aZ) {
		ar = ar + aY
		aX = aZ
		bp = bq
		goto v
	}
	w = bq
	goto d
r:
	bd = 0
	be = aI
	goto t
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aK != bL {
		goto e
	}
	av = l0 + 48
	bM = m.G0
	v = bM - 16
	m.G0 = v
	aL = 4
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	bN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bc = bb << 1
	if uint32(aL) < uint32(bc) {
		goto w
	}
	aM = aL
x:
	Fn259(m, v+aL, bb, bN, aM, 4, 36)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bO != 1 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(aJ+-4))) = aU
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[5])))
	if 0 < bK {
		goto z
	}
	Fn224(m, ai)
	a = m.M
	goto b
s:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(o+as))))
	if a3 < 0 {
		a5 = a3
		at = as
		goto A
	}
	cf = *(*int64)(unsafe.Add(a, uint32(o)))
	a4 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cf&-9187201950435737472))) >> 3)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o+a4))))
	a5 = bG
	at = a4
A:
	a6 = base.I32_wrap_i64(bs) & 127
	*(*uint8)(unsafe.Add(a, uint32(o+at))) = uint8(a6)
	a7 = -8
	*(*uint8)(unsafe.Add(a, uint32(o+(at+a7)&aj+8))) = uint8(a6)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH - a5&a8
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bI + a8
	au = o - at<<4
	*(*int32)(unsafe.Add(a, uint32(au+-16))) = ai
	*(*int32)(unsafe.Add(a, uint32(au+-12))) = d
	*(*int32)(unsafe.Add(a, uint32(au+a7))) = c
	*(*int32)(unsafe.Add(a, uint32(au+-4))) = aU
	goto b
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aK + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = bS + aK*36
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(al))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = cj
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = bT
	goto a
w:
	aM = bc
	goto x
y:
	bR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = aM
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bR
	m.G0 = v + 16
	goto e
h:
	bg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
}
func Fn1264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, i, j, k, l, d, n, o, p, q, r, e, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, b int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch g {
	default:
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		k = *(*int32)(unsafe.Add(a, uint32(j)+12))
		l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, h+203297, 47)
		a = m.M
		b = l
	case 1:
		d = 4
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + d
		n = m.G2
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(n+147)<<32 | base.I64_extend_i32_u(c+d)
		o = m.G1
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		r = Fn306(m, p, q, o+553, c+8)
		a = m.M
		b = r
	case 2:
		e = 4
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + e
		s = m.G2
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(s+147)<<32 | base.I64_extend_i32_u(c+e)
		t = m.G1
		u = *(*int32)(unsafe.Add(a, uint32(l1)))
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		w = Fn306(m, u, v, t+2699, c+8)
		a = m.M
		b = w
	case 3:
		x = m.G1
		y = *(*int32)(unsafe.Add(a, uint32(l1)))
		z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		A = *(*int32)(unsafe.Add(a, uint32(z)+12))
		B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+462594, 24)
		a = m.M
		b = B
	case 4:
		C = m.G1
		D = *(*int32)(unsafe.Add(a, uint32(l1)))
		E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		F = *(*int32)(unsafe.Add(a, uint32(E)+12))
		G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+462618, 27)
		a = m.M
		b = G
	case 5:
		H = m.G1
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		K = *(*int32)(unsafe.Add(a, uint32(J)+12))
		L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+462645, 26)
		a = m.M
		b = L
	case 6:
		N = m.G1
		O = *(*int32)(unsafe.Add(a, uint32(l1)))
		P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
		R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+462671, 25)
		a = m.M
		b = R
	case 7:
		S = m.G1
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+462696, 12)
		a = m.M
		b = W
	case 8:
		X = m.G1
		Y = *(*int32)(unsafe.Add(a, uint32(l1)))
		Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+462708, 19)
		a = m.M
		b = ab
	case 9:
		ac = m.G1
		ad = *(*int32)(unsafe.Add(a, uint32(l1)))
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+462727, 19)
		a = m.M
		b = ag
	case 10:
		ah = m.G1
		ai = *(*int32)(unsafe.Add(a, uint32(l1)))
		aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+462746, 14)
		a = m.M
		b = al
	case 11:
		am = m.G1
		an = *(*int32)(unsafe.Add(a, uint32(l1)))
		ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
		aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+462760, 14)
		a = m.M
		b = aq
	case 12:
		ar = m.G1
		as = *(*int32)(unsafe.Add(a, uint32(l1)))
		at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		au = *(*int32)(unsafe.Add(a, uint32(at)+12))
		av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+462786, 14)
		a = m.M
		b = av
	case 13:
		aw = m.G1
		ax = *(*int32)(unsafe.Add(a, uint32(l1)))
		ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
		aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+462800, 14)
		a = m.M
		b = aA
	case 14:
		aB = m.G1
		aC = *(*int32)(unsafe.Add(a, uint32(l1)))
		aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
		aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+462814, 19)
		a = m.M
		b = aF
	case 15:
		aG = m.G1
		aH = *(*int32)(unsafe.Add(a, uint32(l1)))
		aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
		aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+462833, 26)
		a = m.M
		b = aK
	case 16:
		aL = m.G1
		aM = *(*int32)(unsafe.Add(a, uint32(l1)))
		aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
		aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, aL+462859, 62)
		a = m.M
		b = aP
	case 17:
		aQ = m.G1
		aR = *(*int32)(unsafe.Add(a, uint32(l1)))
		aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, aQ+462921, 20)
		a = m.M
		b = aU
	case 18:
		aV = m.G1
		aW = *(*int32)(unsafe.Add(a, uint32(l1)))
		aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
		aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, aW, aV+463037, 36)
		a = m.M
		b = aZ
	case 19:
		a0 = m.G1
		a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
		a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
		a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a1, a0+463073, 14)
		a = m.M
		b = a4
	case 20:
		a5 = m.G1
		a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
		a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
		a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, a6, a5+463087, 19)
		a = m.M
		b = a9
	case 21:
		ba = m.G1
		bb = *(*int32)(unsafe.Add(a, uint32(l1)))
		bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
		be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, bb, ba+463106, 28)
		a = m.M
		b = be
	case 22:
		bf = m.G1
		bg = *(*int32)(unsafe.Add(a, uint32(l1)))
		bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
		bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, bg, bf+463134, 24)
		a = m.M
		b = bj
	}
	m.G0 = c + 16
	return b
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, aa, q, x, ab, ac, ad, ae, af, f, ag, ah, ai, r, y int32
	var z, j, A, B, aj, ak, al, C, am, e, an, ao, ap, D, aq, E int32
	var ar, k, as, at, au, av, F, aw, G, ax, ay, l, h, s, n, az int32
	var aA, aB, aC, aD, o, H, aE, I, c, aF, aG, t, aH, J, u, K int32
	var v, aI, d, L, N, aJ, aK, O, P, Q, R, aL, aM, aN, aO, S int32
	var aP, T, aQ, aR, aS, aT, w, p, i, U, aU, g, aV, V, aW, aX int32
	var aY, W, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, Y int64
	Z = m.G0
	b = Z - 176
	m.G0 = b
	aa = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if q <= -1 {
		goto g
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5]))) = q + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))))
	if ab == 0 {
		goto h
	}
	Fn186(m)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ac = m.G1
	Fn249(m, b+96, ac+497832, l1, l2, l3, b+12, 1)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if a0 != 1 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = af
	p = ae
	i = ad
d:
	if w != 1 {
		goto j
	}
	if p != 0 {
		goto k
	}
	m.Env.PyErr_SetRaisedException(m, i)
	a = m.M
l:
	W = 0
m:
	X = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))) = aZ + -1
	m.G0 = b + 176
	return W
a:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = aT
	p = aS
	i = aR
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[5])))
	if 0 < aM {
		goto n
	}
	aN = m.G15
	Fn224(m, aN)
	a = m.M
c:
	if s != 0 {
		W = s
		goto m
	}
	goto a
o:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Fn189(m, b+64)
	a = m.M
	goto b
r:
	aK = m.G1
	Fn167(m, aK+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	v = m.G1
	aI = m.G0
	d = aI - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 206064
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + 525636
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 136
	L = m.G2
	Y = 32
	N = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(L+28)<<(uint(Y)%64) | base.I64_extend_i32_u(d+N)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(L+N)<<(uint(Y)%64) | base.I64_extend_i32_u(d)
	aJ = m.G1
	Fn217(m, aJ+3518, d+16, v+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G0
	t = aG - 16
	m.G0 = t
	if q != -1 {
		goto t
	}
	aH = m.G2
	J = 8
	u = m.G1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(aH+J)<<32 | base.I64_extend_i32_u(u+525876)
	Fn217(m, u+3861, t+J, u+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto u
	}
	ag = Fn338(m, f)
	a = m.M
	if ag != 0 {
		goto v
	}
	Fn450(m, b+96)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 1 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
w:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
x:
	j = m.Env.Malloc(m, int32(8))
	a = m.M
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(A)
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B + 526564
	Fn265(m, b+24, B+323379, 2, b+96)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = al
	p = ak
	i = aj
	goto d
v:
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < D {
		goto y
	}
	aq = m.G15
	*(*int32)(unsafe.Add(a, uint32(aq))) = D + 1
y:
	E = 0
	Fn1346(m, b+96, E, ap, E)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar != 1 {
		goto z
	}
	k = b + 64
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(k))) = a4
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	if 0 < at {
		goto A
	}
	au = m.G15
	Fn224(m, au)
	a = m.M
	goto a
u:
	C = m.G1
	am = m.G0
	e = am - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C + 202413
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C + 523828
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ay = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = m.Env.PyUnicode_FromStringAndSize(m, ay+53545, int32(7))
	a = m.M
	if h == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	s = m.Env.PyObject_VectorcallMethod(m, h, b+96, int32(-2147483646), int32(0))
	a = m.M
	if s != 0 {
		goto b
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto q
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11])))
	if aB == 2 {
		goto B
	}
	Fn187(m, b+175)
	a = m.M
B:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[12])))
	if aA == aD {
		goto o
	}
	o = b + 64
	H = 0
	aE = m.G0
	I = 48
	c = aE - I
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(H)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aF)
	Fn3039(m, c+36, c+47)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a8
	m.G0 = c + I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	goto b
A:
	av = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto a
	}
	aw = m.G15
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = G
	if G != 0 {
		goto a
	}
	ax = m.G15
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto a
t:
	K = m.G1
	Fn217(m, K+205496, 125, K+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aO = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < S {
		goto c
	}
	aP = m.G15
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = T
	if T != 0 {
		goto c
	}
	aQ = m.G15
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto c
k:
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn190(m, p, aX, aY)
	a = m.M
	goto l
j:
	U = m.G1
	aU = m.G0
	g = aU - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 205295
	aV = m.G2
	V = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(aV+V)<<32 | base.I64_extend_i32_u(g)
	aW = m.G1
	Fn217(m, aW+3861, g+V, U+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, f, j, C, k, D, n, E, l, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, g, o int32
	var p, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, d, aj, ak, al, am int32
	var an, q, c, ao, h, r, ap, s, t, u, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, v, aD, w, aE, aF, aG, aH, aI, x int32
	var aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, y, z, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, e int32
	var a8, a9, ba int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, B+63627, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = 1
	if D != 0 {
		d = n
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if E&128 != 0 {
		goto e
	}
	l = 1
	F = m.G1
	G = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, F+75293, 3)
	a = m.M
	if G != 0 {
		d = l
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+53741, 6)
	a = m.M
	if L != 0 {
		d = l
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+209496, 2)
	a = m.M
	if R != 0 {
		d = l
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if S != 0 {
		goto f
	}
	T = m.G1
	U = Fn439(m, l1, T+86084, 5)
	a = m.M
	d = U
a:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	ak = m.G2
	al = m.G1
	am = Fn302(m, b+8, al+62850, 11, f, ak+245)
	a = m.M
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if an != 0 {
		e = n
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ao&128 != 0 {
		goto g
	}
	h = 1
	r = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	s = q & h
	if s != 0 {
		goto h
	}
	t = r + 75293
i:
	if s != 0 {
		goto j
	}
	u = 3
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, t, u)
	a = m.M
	if as != 0 {
		e = h
		goto b
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+56012, 17)
	a = m.M
	if ax != 0 {
		e = h
		goto b
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, ay+209496, 2)
	a = m.M
	if aC != 0 {
		e = h
		goto b
	}
	v = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	aE = *(*int32)(unsafe.Add(a, uint32(v+597604+w<<2)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v+490236+w))))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aD, aE, aF)
	a = m.M
	if aI == 0 {
		goto c
	}
	e = h
b:
	m.G0 = b + 48
	return e
e:
	X = m.G1
	Y = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, X+75296, 3)
	a = m.M
	if Y != 0 {
		d = 1
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 521948
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	p = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	Z = Fn840(m, p, o+53741, 6)
	a = m.M
	if Z != 0 {
		d = g
		goto a
	}
	aa = m.G1
	ab = Fn840(m, b+16, aa+209496, 2)
	a = m.M
	if ab != 0 {
		d = g
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if ac != 1 {
		goto l
	}
	ad = m.G1
	ae = Fn439(m, b+32, ad+86089, 4)
	a = m.M
	if ae == 0 {
		goto d
	}
	d = g
	goto a
f:
	V = m.G1
	W = Fn439(m, l1, V+86089, 4)
	a = m.M
	d = W
	goto a
d:
	ah = m.G1
	ai = Fn840(m, b+16, ah+75299, 2)
	a = m.M
	d = ai
	goto a
l:
	af = m.G1
	ag = Fn439(m, b+32, af+86084, 5)
	a = m.M
	if ag != 0 {
		d = g
		goto a
	}
	goto d
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aX&128 != 0 {
		goto m
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, aZ, aY+75474, 2)
	a = m.M
	e = a2
	goto b
g:
	x = 1
	if q&x != 0 {
		goto n
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, aJ+75296, 3)
	a = m.M
	if aN != 0 {
		e = x
		goto b
	}
n:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	ba = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	aP = Fn840(m, b+32, aO+56012, 17)
	a = m.M
	if aP != 0 {
		e = i
		goto b
	}
	aQ = m.G1
	aR = Fn840(m, b+32, aQ+209496, 2)
	a = m.M
	if aR != 0 {
		e = i
		goto b
	}
	y = m.G1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	aS = *(*int32)(unsafe.Add(a, uint32(y+597616+z<<2)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y+490240+z))))
	aU = Fn840(m, b+32, aS, aT)
	a = m.M
	if aU != 0 {
		e = i
		goto b
	}
	aV = m.G1
	aW = Fn840(m, b+32, aV+75299, 2)
	a = m.M
	if aW != 0 {
		e = 1
		goto b
	}
	goto c
h:
	t = r + 208740
	goto i
j:
	u = 2
	goto k
m:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, a3+208778, 1)
	a = m.M
	e = a7
	goto b
}
func Fn1533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, p, F, d, v, G, H, I, w, J, K, x, L, N, O int32
	var P, y, e, k, q, Q, R, S, T, U, V, l, g, r, W, h int32
	var z, c, A, B, X, Y, f, n, s, Z, aa, ab, ac, ad, ae, o int32
	var i, t, af, ag, ah, ai, aj, ak, j, C, u, al, am, an, ao, ap int32
	var D int32
	var aq, ar, as, at int64
	E = m.G0
	b = E - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+476492, v)
	a = m.M
	if p != 0 {
		if w != 0 {
			h = v
		} else {
			J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if J&128 == 0 {
				l = m.G2
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
				r = 9
				W = Fn938(m, l1, g+64768, r, g+205589, 10, d+76, l+95, g+480022, 4, d+56, l+119, g+64777, r, d+72, l+238, g+62267, r, d+68, l+168, g+62245, 22, b+28, l+264)
				a = m.M
				h = W
			} else {
				K = m.G1
				x = 1
				L = *(*int32)(unsafe.Add(a, uint32(l1)))
				N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				O = *(*int32)(unsafe.Add(a, uint32(N)+12))
				P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+209068, x)
				a = m.M
				if P != 0 {
					h = x
				} else {
					aq = *(*int64)(unsafe.Add(a, uint32(l1)))
					y = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(y)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = aq
					e = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521948
					ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = ar
					k = m.G2
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
					q = 9
					Q = Fn938(m, b+28, e+64768, q, e+205589, 10, d+76, k+95, e+480022, 4, d+56, k+119, e+64777, q, d+72, k+238, e+62267, q, d+68, k+168, e+62245, 22, b+44, k+264)
					a = m.M
					if Q != 0 {
						h = y
					} else {
						R = m.G1
						S = *(*int32)(unsafe.Add(a, uint32(b)+28))
						T = *(*int32)(unsafe.Add(a, uint32(b)+32))
						U = *(*int32)(unsafe.Add(a, uint32(T)+12))
						V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75299, 2)
						a = m.M
						h = V
					}
				}
			}
		}
		if p == 1 {
			u = h
		} else {
			z = 80
			c = d + z
			A = p*z + -80
			B = h
			for {
				if B&1 == 0 {
					X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if X&128 == 0 {
						aa = m.G1
						ab = *(*int32)(unsafe.Add(a, uint32(l1)))
						ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
						ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+208740, 2)
						a = m.M
						if ae != 0 {
							j = 1
						} else {
							o = m.G2
							i = m.G1
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
							t = 9
							af = Fn938(m, l1, i+64768, t, i+205589, 10, c+76, o+95, i+480022, 4, c+56, o+119, i+64777, t, c+72, o+238, i+62267, t, c+68, o+168, i+62245, 22, b+28, o+264)
							a = m.M
							j = af
						}
					} else {
						as = *(*int64)(unsafe.Add(a, uint32(l1)))
						Y = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(Y)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = as
						f = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 521948
						at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = at
						n = m.G2
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
						s = 9
						Z = Fn938(m, b+28, f+64768, s, f+205589, 10, c+76, n+95, f+480022, 4, c+56, n+119, f+64777, s, c+72, n+238, f+62267, s, c+68, n+168, f+62245, 22, b+44, n+264)
						a = m.M
						if Z == 0 {
							ag = m.G1
							ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
							ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
							aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
							ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+75299, 2)
							a = m.M
							j = ak
						} else {
							j = 1
						}
					}
				} else {
					j = 1
				}
				C = A + -80
				if C != 0 {
					c = c + 80
					A = C
					B = j
					continue
				}
				break
				break
			}
			u = j
		}
	} else {
		u = w
	}
	if u != 0 {
		D = 1
	} else {
		al = m.G1
		am = *(*int32)(unsafe.Add(a, uint32(l1)))
		an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
		ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+476493, 1)
		a = m.M
		D = ap
	}
	m.G0 = b + 48
	return D
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, c, g, F, G, H, n, e, o, I, h, J, K, L int32
	var f, i, N, O, P, p, Q, R, S, T, q, j, U, V, W, X int32
	var Y, r, Z, aa, ab, ac, s, k, ad, ae, af, ag, ah, t, ai, aj int32
	var u, v, d, w, l, x, y int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, z, A, B, C int64
	D = m.G0
	b = D - 224
	m.G0 = b
	Fn1729(m, b+176, l1, l2, l3)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if E != 1 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ao
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if F != 2 {
		goto e
	}
	n = g + 502540
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn973(m, b+176, e, o)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if I != 1 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + -1
	if y != 1 {
		goto a
	}
	Fn1374(m, b+12)
	a = m.M
	goto a
e:
	G = m.G1
	H = Fn272(m, G+502536, b+176)
	a = m.M
	n = H
	goto f
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if l2 == 0 {
		f = h
		goto c
	}
	if h&255 != 2 {
		f = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+136, J, o)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if K != 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	f = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = at
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if N != 2 {
		goto i
	}
	p = i + 505820
j:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn1125(m, b+176, e, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if R != 1 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aw
	S = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + -1
	if q == 1 {
		goto b
	}
	goto a
i:
	O = m.G1
	P = Fn272(m, O+505816, b+136)
	a = m.M
	p = P
	goto j
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto m
	}
	if f&255 == 2 {
		goto n
	}
	w = f
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(w)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 21
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if v&255 == 2 {
		goto p
	}
	x = v
q:
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(x)
	goto a
b:
	Fn1374(m, b+56)
	a = m.M
	goto a
k:
	j = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)+184))
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ax = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ax
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if W != 2 {
		goto r
	}
	r = j + 505852
s:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn1125(m, b+176, e, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aa != 1 {
		goto t
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aA
	ab = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + -1
	if s == 1 {
		goto b
	}
	goto a
r:
	X = m.G1
	Y = Fn272(m, X+505848, b+136)
	a = m.M
	r = Y
	goto s
t:
	k = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aB = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = aB
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if af != 2 {
		goto u
	}
	t = k + 505836
v:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn973(m, b+96, e, ai)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if aj != 1 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + -1
	if u != 1 {
		goto a
	}
	goto b
u:
	ag = m.G1
	ah = Fn272(m, ag+505832, b+176)
	a = m.M
	t = ah
	goto v
m:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = 0
	goto o
p:
	x = l
	goto q
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, c, g, F, G, H, n, e, o, I, h, J, K, L int32
	var f, i, N, O, P, p, Q, R, S, T, q, j, U, V, W, X int32
	var Y, r, Z, aa, ab, ac, s, k, ad, ae, af, ag, ah, t, ai, aj int32
	var u, v, d, w, l, x, y int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, z, A, B, C int64
	D = m.G0
	b = D - 224
	m.G0 = b
	Fn1729(m, b+176, l1, l2, l3)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if E != 1 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ao
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if F != 2 {
		goto e
	}
	n = g + 502540
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn973(m, b+176, e, o)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if I != 1 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + -1
	if y != 1 {
		goto a
	}
	Fn1374(m, b+12)
	a = m.M
	goto a
e:
	G = m.G1
	H = Fn272(m, G+502536, b+176)
	a = m.M
	n = H
	goto f
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if l2 == 0 {
		f = h
		goto c
	}
	if h&255 != 2 {
		f = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+136, J, o)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if K != 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	f = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = at
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if N != 2 {
		goto i
	}
	p = i + 505916
j:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn1125(m, b+176, e, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if R != 1 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aw
	S = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + -1
	if q == 1 {
		goto b
	}
	goto a
i:
	O = m.G1
	P = Fn272(m, O+505912, b+136)
	a = m.M
	p = P
	goto j
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto m
	}
	if f&255 == 2 {
		goto n
	}
	w = f
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(w)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 22
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if v&255 == 2 {
		goto p
	}
	x = v
q:
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(x)
	goto a
b:
	Fn1374(m, b+56)
	a = m.M
	goto a
k:
	j = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)+184))
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ax = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ax
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 223
	if W != 2 {
		goto r
	}
	r = j + 505948
s:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn1125(m, b+176, e, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aa != 1 {
		goto t
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aA
	ab = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + -1
	if s == 1 {
		goto b
	}
	goto a
r:
	X = m.G1
	Y = Fn272(m, X+505944, b+136)
	a = m.M
	r = Y
	goto s
t:
	k = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aB = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = aB
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 223
	if af != 2 {
		goto u
	}
	t = k + 505932
v:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn973(m, b+96, e, ai)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if aj != 1 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + -1
	if u != 1 {
		goto a
	}
	goto b
u:
	ag = m.G1
	ah = Fn272(m, ag+505928, b+176)
	a = m.M
	t = ah
	goto v
m:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = 0
	goto o
p:
	x = l
	goto q
}
func Fn1692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, an, b, v, o, w, H, I, d, ao, ap, p, j, J, x, K int32
	var L, aq, c, N, y, ar, as, z, at, k, au, av, aw, l, O, ax int32
	var ay, A, P, Q, n, R, S, az, aA, aB, aC, aD, T, U, aE, B int32
	var aF, aG, q, f, r, C, s, aH, aI, aJ, V, W, X, aK, Y, Z int32
	var aa, ab, ac, ad, D, aL, e, ae, af, aM, g, ag, ah, t, aN, i int32
	var E, ai, aO, aP, aQ, aj, ak, aR int32
	var aS, aT, aU, aV, aW, F, aX, aY, aZ, a0, a1, a2, al, am, h, u int64
	var a3, a4, a5 int64
	G = 0
	an = m.G0
	b = an - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(o) < uint32(H) {
		goto j
	}
	I = H
k:
	if uint32(I) <= uint32(v) {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = b + 48
	j = b + 88
	J = v
	x = v << 2
	K = G
	L = G
l:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aq+x)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
m:
	y = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	z = as & 67108864
	if z != 0 {
		goto n
	}
	at = m.G16
	k = *(*int32)(unsafe.Add(a, uint32(at)))
	if k < 1073741824 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = -1
c:
	f = c
	r = q
	C = K
	s = L
p:
	aH = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn1428(m, b+80, b+24, aH, ao)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aI == 0 {
		goto q
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	al = *(*int64)(unsafe.Add(a, uint32(b)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if 4294967293 < uint32(r+-1) {
		goto r
	}
	m.Env.Free(m, s)
	a = m.M
r:
	if z != 0 {
		g = V
		h = al
		goto b
	}
	t = V
	u = al
d:
	a3 = *(*int64)(unsafe.Add(a, uint32(d)))
	if a3 == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aN == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	E = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if E == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == 0 {
		goto t
	}
	m.T0[ai].(func(*base.Module, int32))(m, E)
	a = m.M
t:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aO == 0 {
		goto a
	}
	m.Env.Free(m, E)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = a5
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aR
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -2
u:
	m.G0 = b + 128
	return
j:
	I = o
	goto k
b:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		t = g
		u = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		t = g
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	u = h
	goto d
v:
	D = m.G1
	aL = m.G0
	e = aL - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 461977
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D + 495508
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 127
	ae = m.G2
	am = 32
	af = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(ae+28)<<(uint(am)%64) | base.I64_extend_i32_u(e+af)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ae+af)<<(uint(am)%64) | base.I64_extend_i32_u(e)
	aM = m.G1
	Fn217(m, aM+3518, e+16, D+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(C)<<32 | base.I64_extend_i32_u(s)
	goto u
o:
	aE = m.G16
	*(*int32)(unsafe.Add(a, uint32(aE))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	B = -1
	if k == 1073741823 {
		q = B
		goto c
	}
	aF = m.G16
	*(*int32)(unsafe.Add(a, uint32(aF))) = k
	if k != 0 {
		q = B
		goto c
	}
	aG = m.G16
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	q = B
	goto c
n:
	Fn1154(m, b+80, c, 0)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au == 1 {
		aS = *(*int64)(unsafe.Add(a, uint32(b)+100))
		*(*int64)(unsafe.Add(a, uint32(b))) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(b)+108))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
		av = *(*int32)(unsafe.Add(a, uint32(b)+116))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
		aU = *(*int64)(unsafe.Add(a, uint32(b)+92))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
		g = aw
		h = aU
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = 1
	Fn1154(m, b+80, c, O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax != O {
		goto x
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	F = *(*int64)(unsafe.Add(a, uint32(b)+92))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		g = A
		h = F
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		g = A
		h = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = A
	h = F
	goto b
x:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	R = m.Env.PyObject_Str(m, n)
	a = m.M
	if R != 0 {
		goto y
	}
	Fn239(m, j)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p))) = a0
	S = 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	az = m.G1
	aA = Fn425(m, n, b+40, b+28, az+518148)
	a = m.M
	if aA != 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	f = l
	r = aD
	C = aB
	s = aC
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = 0
	goto z
q:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if 1 < uint32(r+3) {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(o) < uint32(ac) {
		goto A
	}
	ad = ac
B:
	if uint32(y) < uint32(ad) {
		J = y
		x = x + 4
		K = C
		L = s
		goto l
	}
	goto f
A:
	ad = o
	goto B
s:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	if !(0 < aQ) {
		Fn224(m, i)
		a = m.M
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, o, Q, R, S, r, T, U, V, s, p, W, X, Y, t int32
	var Z, f, h, aa, ab, ac, ad, ae, i, u, af, v, c, ag, g, j int32
	var ah, ai, aj, ak, al, k, w, am, x, d, an, l, y, z, A, ao int32
	var ap, aq, B, C, n, ar, D, E, as, F, G, q, at, e, H, I int32
	var au, av, J, aw, K, ax, ay, L, az, N, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var O int64
	P = m.G0
	b = P - 224
	m.G0 = b
	o = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 223
	if Q != 2 {
		goto d
	}
	r = o + 503276
e:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn1091(m, b+176, T, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if V != 1 {
		goto f
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
a:
	m.G0 = b + 224
	return
d:
	R = m.G1
	S = Fn272(m, R+503272, b+56)
	a = m.M
	r = S
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if s != -1 {
		aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if X < 0 {
		goto g
	}
	Y = m.G35
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < t {
		goto h
	}
	Z = m.G35
	*(*int32)(unsafe.Add(a, uint32(Z))) = t + 1
h:
	f = m.Env.PyObject_Repr(m, p)
	a = m.M
	if f != 0 {
		goto i
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto j
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	if ac == 2 {
		goto k
	}
	Fn187(m, b+223)
	a = m.M
k:
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	if ab == ae {
		goto l
	}
	i = b + 104
	u = 0
	af = m.G0
	v = 48
	c = af - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(u)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ag)
	Fn3039(m, c+36, c+47)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aK
	m.G0 = c + v
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 104
	aY = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
b:
	av = m.G35
	J = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < J {
		goto a
	}
	aw = m.G35
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = K
	if K != 0 {
		goto a
	}
	ax = m.G35
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto a
c:
	ay = m.G35
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < L {
		goto a
	}
	az = m.G35
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = N
	if N != 0 {
		goto a
	}
	aA = m.G35
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
n:
	q = m.G1
	at = m.G0
	e = at - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 461977
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q + 495508
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 223
	H = m.G2
	O = 32
	I = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(H+28)<<(uint(O)%64) | base.I64_extend_i32_u(e+I)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(H+I)<<(uint(O)%64) | base.I64_extend_i32_u(e)
	au = m.G1
	Fn217(m, au+3518, e+16, q+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn434(m, b, f)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar != 1 {
		goto p
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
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
j:
	Fn189(m, b+104)
	a = m.M
	goto m
g:
	g = m.Env.PyType_GetQualName(m, p)
	a = m.M
	if g != 0 {
		goto q
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto r
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	if aj == 2 {
		goto s
	}
	Fn187(m, b+223)
	a = m.M
s:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	if ai == al {
		goto o
	}
	k = b + 144
	w = 0
	am = m.G0
	x = 48
	d = am - x
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(w)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(an)
	Fn3039(m, d+36, d+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aO
	m.G0 = d + x
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 144
	aP = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	goto a
q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	z = m.Env.PyObject_Str(m, g)
	a = m.M
	if z != 0 {
		goto u
	}
	Fn239(m, b+184)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	A = 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ao = m.G1
	ap = Fn425(m, g, b+56, b+44, ao+518148)
	a = m.M
	if ap != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	aX = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
r:
	Fn189(m, b+144)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	A = y
	goto v
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
}
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, b, by, bz, x, aF, aO, aG, c, d, aP, aQ, ap, aR, aS, aT int32
	var aH, aq, aU, aV, aW, ar, y, bA, bB, bC, aX, bD, bE, aY, bF, bG int32
	var aZ, bH, f, as, at, aI, a0, aJ, a1, a2, a3, a4, bI, au, a5, a6 int32
	var bJ, a7, z, a8, bK, g, v, a9, ba, aK, bb, bL, bc, bM, bd, bN int32
	var bO, bP, bQ, aL, be, bf, bg, bR, bS, bT, bU int32
	var bV, bh, bW, bX, aM, bi, bj, bY, bZ, b0, b1, av, aw, ak, al, A int64
	var B, C, D, E, F, G, am, an, p, b2, b3, b4, h, H, I, J int64
	var K, L, N, O, b5, b6, i, q, b7, bk, b8, j, P, Q, R, S int64
	var T, U, V, bl, b9, k, r, bm, bn, ca, l, W, X, Y, Z, aa int64
	var ab, ac, cb, n, s, bo, w, ao, ax, ay, az, aA, aB, aC, aD, t int64
	var o, ad, ae, af, ag, ah, ai, aj, e, u, bp, bq, aN, br, bs, aE int64
	var bt, cc, bu, cd, bv, bw, ce, cf, cg int64
	_ = bG
	bx = m.G0
	b = bx - 32
	m.G0 = b
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[5])))
	if bz <= 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		aG = aF
		goto e
	}
	aO = aF + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	aG = aO
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	aM = (bh + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto f
	}
	if 1 < uint32(c) {
		goto g
	}
	bi = 0
	if c != 1 {
		av = bi
		aw = bi
		goto b
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = bj
	aw = bj
b:
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	al = ak ^ av
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	an = am ^ aw
	p = (al<<(uint(A)%64) | al&B<<(uint(C)%64) | (al&D<<(uint(E)%64) | al&F<<(uint(G)%64)) | (int64(uint64(ak)>>(uint(G)%64))&F | int64(uint64(ak)>>(uint(E)%64))&D | (int64(uint64(ak)>>(uint(C)%64))&B | int64(uint64(ak)>>(uint(A)%64))))) * (an ^ -1)
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = base.I64_rotl(p<<(uint(A)%64)|p&B<<(uint(C)%64)|(p&D<<(uint(E)%64)|p&F<<(uint(G)%64))|(int64(uint64(p)>>(uint(G)%64))&F|int64(uint64(p)>>(uint(E)%64))&D|(int64(uint64(p)>>(uint(C)%64))&B|int64(uint64(p)>>(uint(A)%64))))^(b2+aM)^(an<<(uint(A)%64)|an&B<<(uint(C)%64)|(an&D<<(uint(E)%64)|an&F<<(uint(G)%64))|(int64(uint64(am)>>(uint(G)%64))&F|int64(uint64(am)>>(uint(E)%64))&D|(int64(uint64(am)>>(uint(C)%64))&B|int64(uint64(am)>>(uint(A)%64)))))*al, int64(23))
c:
	ao = w ^ 255
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	t = (ao<<(uint(ax)%64) | ao&ay<<(uint(az)%64) | (ao&aA<<(uint(aB)%64) | ao&aC<<(uint(aD)%64)) | (int64(uint64(w)>>(uint(aD)%64))&aC | int64(uint64(w)>>(uint(aB)%64))&aA | (int64(uint64(w)>>(uint(az)%64))&ay | int64(uint64(w)>>(uint(ax)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t<<(uint(ax)%64) | t&ay<<(uint(az)%64) | (t&aA<<(uint(aB)%64) | t&aC<<(uint(aD)%64)) | (int64(uint64(t)>>(uint(aD)%64))&aC | int64(uint64(t)>>(uint(aB)%64))&aA | (int64(uint64(t)>>(uint(az)%64))&ay | int64(uint64(t)>>(uint(ax)%64)))) ^ ao*3278503208170049880
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ad = 56
	ae = 65280
	af = 40
	ag = 16711680
	ah = 24
	ai = 4278190080
	aj = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = (e<<(uint(ad)%64) | e&ae<<(uint(af)%64) | (e&ag<<(uint(ah)%64) | e&ai<<(uint(aj)%64)) | (int64(uint64(e)>>(uint(aj)%64))&ai | int64(uint64(e)>>(uint(ah)%64))&ag | (int64(uint64(e)>>(uint(af)%64))&ae | int64(uint64(e)>>(uint(ad)%64))))) * (o ^ -1)
	bp = base.I64_rotl((o<<(uint(ad)%64)|o&ae<<(uint(af)%64)|(o&ag<<(uint(ah)%64)|o&ai<<(uint(aj)%64))|(int64(uint64(o)>>(uint(aj)%64))&ai|int64(uint64(o)>>(uint(ah)%64))&ag|(int64(uint64(o)>>(uint(af)%64))&ae|int64(uint64(o)>>(uint(ad)%64)))))*e^(u<<(uint(ad)%64)|u&ae<<(uint(af)%64)|(u&ag<<(uint(ah)%64)|u&ai<<(uint(aj)%64))|(int64(uint64(u)>>(uint(aj)%64))&ai|int64(uint64(u)>>(uint(ah)%64))&ag|(int64(uint64(u)>>(uint(af)%64))&ae|int64(uint64(u)>>(uint(ad)%64))))), e)
	bq = int64(uint64(bp) >> 25)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = base.I32_wrap_i64(bp)
	aV = aq & aU
	aW = 0
	ar = aV
h:
	aN = *(*int64)(unsafe.Add(a, uint32(aH+ar)))
	br = aN ^ bq&127*72340172838076673
	bs = (br ^ -1) & (br + -72340172838076673) & -9187201950435737472
	if bs == 0 {
		goto i
	}
	aE = bs
j:
	y = aH - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aE)))>>3)+ar)&aq<<5
	bA = *(*int32)(unsafe.Add(a, uint32(y+-24)))
	if bA != c {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y+-28)))
	bC = m.Env.Memcmp(m, bB, d, c)
	a = m.M
	if bC == 0 {
		goto l
	}
k:
	bt = (aE + -1) & aE
	if bt != 0 {
		aE = bt
		goto j
	}
i:
	if aN&(aN<<1)&-9187201950435737472 != 0 {
		goto m
	}
	aX = aW + 8
	aW = aX
	ar = (ar + aX) & aq
	goto h
d:
	bT = m.G1
	bU = m.G1
	Fn217(m, bU+206209, 145, bT+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 16 < uint32(c) {
		goto n
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)))
	b4 = *(*int64)(unsafe.Add(a, uint32(d)))
	h = b3 ^ b4
	H = 56
	I = 65280
	J = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	i = b5 ^ b6
	q = (h<<(uint(H)%64) | h&I<<(uint(J)%64) | (h&K<<(uint(L)%64) | h&N<<(uint(O)%64)) | (int64(uint64(h)>>(uint(O)%64))&N | int64(uint64(h)>>(uint(L)%64))&K | (int64(uint64(h)>>(uint(J)%64))&I | int64(uint64(h)>>(uint(H)%64))))) * (i ^ -1)
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = base.I64_rotl(q<<(uint(H)%64)|q&I<<(uint(J)%64)|(q&K<<(uint(L)%64)|q&N<<(uint(O)%64))|(int64(uint64(q)>>(uint(O)%64))&N|int64(uint64(q)>>(uint(L)%64))&K|(int64(uint64(q)>>(uint(J)%64))&I|int64(uint64(q)>>(uint(H)%64))))^(b7+aM)^(i<<(uint(H)%64)|i&I<<(uint(J)%64)|(i&K<<(uint(L)%64)|i&N<<(uint(O)%64))|(int64(uint64(i)>>(uint(O)%64))&N|int64(uint64(i)>>(uint(L)%64))&K|(int64(uint64(i)>>(uint(J)%64))&I|int64(uint64(i)>>(uint(H)%64)))))*h, int64(23))
	goto c
g:
	aP = d + c
	if !(3 < uint32(c)) {
		bY = int64(*(*uint8)(unsafe.Add(a, uint32(aP+-1))))
		bZ = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		av = bZ
		aw = bY
		goto b
	}
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(aP+-4))))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	av = b1
	aw = b0
	goto b
n:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	aQ = d + c + -16
	b8 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	j = bk ^ b8
	P = 56
	Q = 65280
	R = 40
	S = 16711680
	T = 24
	U = 4278190080
	V = 8
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	k = bl ^ b9
	r = (j<<(uint(P)%64) | j&Q<<(uint(R)%64) | (j&S<<(uint(T)%64) | j&U<<(uint(V)%64)) | (int64(uint64(j)>>(uint(V)%64))&U | int64(uint64(j)>>(uint(T)%64))&S | (int64(uint64(j)>>(uint(R)%64))&Q | int64(uint64(j)>>(uint(P)%64))))) * (k ^ -1)
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ap = d
	aR = c
	bn = base.I64_rotl(r<<(uint(P)%64)|r&Q<<(uint(R)%64)|(r&S<<(uint(T)%64)|r&U<<(uint(V)%64))|(int64(uint64(r)>>(uint(V)%64))&U|int64(uint64(r)>>(uint(T)%64))&S|(int64(uint64(r)>>(uint(R)%64))&Q|int64(uint64(r)>>(uint(P)%64))))^(bm+aM)^(k<<(uint(P)%64)|k&Q<<(uint(R)%64)|(k&S<<(uint(T)%64)|k&U<<(uint(V)%64))|(int64(uint64(k)>>(uint(V)%64))&U|int64(uint64(k)>>(uint(T)%64))&S|(int64(uint64(k)>>(uint(R)%64))&Q|int64(uint64(k)>>(uint(P)%64)))))*j, int64(23))
o:
	ca = *(*int64)(unsafe.Add(a, uint32(ap)))
	l = bk ^ ca
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	cb = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	n = bl ^ cb
	s = (l<<(uint(W)%64) | l&X<<(uint(Y)%64) | (l&Z<<(uint(aa)%64) | l&ab<<(uint(ac)%64)) | (int64(uint64(l)>>(uint(ac)%64))&ab | int64(uint64(l)>>(uint(aa)%64))&Z | (int64(uint64(l)>>(uint(Y)%64))&X | int64(uint64(l)>>(uint(W)%64))))) * (n ^ -1)
	bo = base.I64_rotl(s<<(uint(W)%64)|s&X<<(uint(Y)%64)|(s&Z<<(uint(aa)%64)|s&ab<<(uint(ac)%64))|(int64(uint64(s)>>(uint(ac)%64))&ab|int64(uint64(s)>>(uint(aa)%64))&Z|(int64(uint64(s)>>(uint(Y)%64))&X|int64(uint64(s)>>(uint(W)%64))))^(bn+bm)^(n<<(uint(W)%64)|n&X<<(uint(Y)%64)|(n&Z<<(uint(aa)%64)|n&ab<<(uint(ac)%64))|(int64(uint64(n)>>(uint(ac)%64))&ab|int64(uint64(n)>>(uint(aa)%64))&Z|(int64(uint64(n)>>(uint(Y)%64))&X|int64(uint64(n)>>(uint(W)%64)))))*l, int64(23))
	aS = 16
	aT = aR + -16
	if uint32(aS) < uint32(aT) {
		ap = ap + aS
		aR = aT
		bn = bo
		goto o
	}
	w = bo
	goto c
a:
	v = g + -16
	a9 = g + -20
	ba = g + -4
	aK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(aK) < 2 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if bb != aK {
		bc = bb
		goto q
	}
	Fn1843(m, a9)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = bL
q:
	bM = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	bd = bM + bc*12
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bN
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = cf
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bO + 1
r:
	m.G0 = b + 32
	return
m:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bF != 0 {
		f = aH
		as = aq
		at = aV
		goto s
	}
	bG = Fn1842(m, l0, l0+16)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bH
	as = aZ
	at = aZ & aU
s:
	cc = *(*int64)(unsafe.Add(a, uint32(f+at)))
	bu = cc & -9187201950435737472
	if bu != 0 {
		bw = bu
		a1 = at
		goto t
	}
	aI = 8
	a0 = at
u:
	aJ = (a0 + aI) & as
	cd = *(*int64)(unsafe.Add(a, uint32(f+aJ)))
	bv = cd & -9187201950435737472
	if bv == 0 {
		aI = aI + 8
		a0 = aJ
		goto u
	}
	bw = bv
	a1 = aJ
t:
	a2 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3) + a1) & as
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f+a2))))
	if a3 < 0 {
		au = a2
		a5 = a3
		goto v
	}
	ce = *(*int64)(unsafe.Add(a, uint32(f)))
	a4 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ce&-9187201950435737472))) >> 3)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+a4))))
	au = a4
	a5 = bI
v:
	a6 = base.I32_wrap_i64(bq) & 127
	*(*uint8)(unsafe.Add(a, uint32(f+au))) = uint8(a6)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ - a5&a7
	*(*uint8)(unsafe.Add(a, uint32(f+(au+-8)&as+8))) = uint8(a6)
	z = f - au<<5
	*(*int32)(unsafe.Add(a, uint32(z+-24))) = c
	*(*int32)(unsafe.Add(a, uint32(z+-28))) = d
	*(*int32)(unsafe.Add(a, uint32(z+-32))) = x
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(z+-4))) = a8
	*(*int32)(unsafe.Add(a, uint32(z+-20))) = a8
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK + a7
	g = z
	goto a
l:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	if !(0 < bE) {
		Fn224(m, x)
		a = m.M
		g = y
		goto a
	}
	if 1073741823 < aG {
		g = y
		goto a
	}
	aY = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		g = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = y
	goto a
p:
	if aK == 1 {
		goto w
	}
	aL = ba
	be = v
	bf = 0
x:
	bg = be + bf*12
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bR
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = cg
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bS + 1
	goto r
w:
	Fn1843(m, a9)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aL = v
	be = bP
	bf = bQ
	goto x
}
func Fn1880(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var j, b, f, g, c, k, d, e, h, l, n, o, i, p, q int32
	var r, s int64
	j = m.G0
	b = j - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < f {
		goto c
	}
	g = 44
d:
	switch g {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 45:
		goto W
	case 46:
		goto X
	case 47:
		goto Y
	case 48:
		goto Z
	case 49:
		goto aa
	case 50:
		goto ab
	case 51:
		goto ac
	case 52:
		goto ad
	case 53:
		goto ae
	case 54:
		goto af
	case 55:
		goto ag
	case 56:
		goto ah
	case 57:
		goto ai
	case 58:
		goto aj
	case 59:
		goto ak
	case 60:
		goto al
	case 61:
		goto am
	case 62:
		goto an
	case 63:
		goto ao
	case 64:
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
a:
	m.G0 = b + 32
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 31
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if c == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k
aq:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto ar
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == d {
		goto as
	}
	h = e
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if e != d {
		d = e
		goto aq
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if l != 3 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1880(m, l0, n+8, r, s, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + -1
	if i != 1 {
		goto au
	}
	Fn1378(m, c)
	a = m.M
au:
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ad:
	Fn1882(m, l0, l1+4, l2, l3, l4)
	a = m.M
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
c:
	g = f + -3
	goto d
b:
	q = m.G1
	Fn247(m, q+494640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	p = m.G1
	Fn552(m, p+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	h = d + 1
	goto at
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, c, d, e, h, i, j, f, k, l, n, o int32
	var p, q int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g
b:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if h != 3 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	Fn1880(m, l0, i+8, p, q, j)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto f
	}
	Fn1378(m, b)
	a = m.M
f:
	return
a:
	n = m.G1
	o = m.G1
	Fn296(m, o+76355, 43, n+494640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = m.G1
	l = m.G1
	Fn217(m, l+69374, 41, k+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c + 1
	goto e
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, l, n, o, Q, R, p, j, S, q, h, T, U, V int32
	var W, X, Y, r, Z, c, s, t, i, d, u, v, e, w, x, f int32
	var y, z, A, B, C int32
	var aa, ab, ac, ad, D, E, F, G, H int64
	var ae, I, af, g, k, ag, J, K, L, N float64
	O = m.G0
	b = O - 48
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if l == 2 {
		goto f
	}
	n = l
g:
	Fn2009(m, b, l2, n&3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == -1 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
b:
	m.G0 = b + 48
	return
f:
	n = P
	goto g
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch S {
	default:
	case 1:
		goto i
	case 2:
		q = p
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if j&1 == 0 {
		g = I
		goto j
	}
	af = *(*float64)(unsafe.Add(a, uint32(h)+8))
	g = af
j:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if T&1 == 0 {
		goto l
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == 0 {
		goto m
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ag = m.Env.Round(m, base.F64_div(g, k))
	a = m.M
	if base.F64_gt(base.F64_abs(base.F64_sub(g, base.F64_mul(k, ag))), float64(1e-09)) != 0 {
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if V == 0 {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(g, J) == 0 {
		goto p
	}
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if W == 0 {
		goto q
	}
	K = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(g, K) == 0 {
		goto r
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if X == 0 {
		goto s
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(g, L) == 0 {
		goto t
	}
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if Y == 0 {
		goto u
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(g, N) == 0 {
		goto v
	}
u:
	if j&1 != 0 {
		A = h
		goto e
	}
	r = m.Env.PyFloat_FromDouble(m, I)
	a = m.M
	if r != 0 {
		A = r
		goto e
	}
	Z = m.G1
	Fn167(m, Z+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(q)
	goto d
i:
	if p&255 != 0 {
		goto d
	}
	q = 0
	goto c
a:
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto b
v:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	Fn1267(m, l0, b, l2)
	a = m.M
	goto a
t:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	Fn1267(m, l0, b, l2)
	a = m.M
	goto a
r:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
A:
	z = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
p:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
B:
	x = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = u + 1
C:
	v = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	t = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	ad = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	i = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn1923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, d, o, P, Q, i, f, g, j, R, S, T, U, V int32
	var k, p, W, q, c, X, r, s, l, Y, t, u, v, w, Z, aa int32
	var ab, h, ac, ad, ae, n, x, y, z, af, ag, ah, A, e, B, ai int32
	var aj, ak, al, C, D, E, F, G, H int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var I, J, K, L, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	N = m.G0
	b = N - 144
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1891(m, b+96, O+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == -1 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 144
	return
h:
	Fn2046(m, b+96, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = m.Env.PyObject_Call(m, Q, i, f)
	a = m.M
	if g != 0 {
		goto f
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto j
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if T == 2 {
		goto k
	}
	Fn187(m, b+143)
	a = m.M
k:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	if S == V {
		goto l
	}
	k = b + 64
	p = 0
	W = m.G0
	q = 48
	c = W - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = at
	m.G0 = c + q
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto g
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 64
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aB
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto a
	}
n:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B == 0 {
		goto o
	}
	Fn1891(m, l0, B+8, b+12, l3)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == -1 {
		goto p
	}
	aj = m.G1
	Fn2048(m, b+96, l0, aj+42983, 6)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
p:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if 0 < al {
		goto q
	}
	Fn224(m, e)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	goto n
r:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2047(m, b+96)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa&32 != 0 {
		goto s
	}
	ab = m.G14
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h {
		goto e
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = h + 1
	if h == 1073741823 {
		goto e
	}
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	if h != 0 {
		goto e
	}
	ae = m.G14
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
e:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 79
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 42362
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 493664
	goto b
j:
	Fn189(m, b+64)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		e = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		e = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = g
	goto c
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn757(m, b+96, af, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 1 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+100)) = L
		aC = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = K
		aD = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aD
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = J
		aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aE
		*(*int64)(unsafe.Add(a, uint32(b)+124)) = I
		aF = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aF
		ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	e = A
	goto c
q:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, h, p, N, q, l, O, P, Q, R, S, n, r, T, s int32
	var c, U, t, u, V, e, v, W, X, w, x, Y, Z, y, aa, f int32
	var z, ab, A, B, C, D, ac, d, i, j, k, E, ad, g, o, F int32
	var ae, af, ag, G, H, I, J, K int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	L = m.G0
	b = L - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	Fn1891(m, b+72, l4, b+4, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == -1 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
h:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	if K != 0 {
		goto a
	}
i:
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
a:
	m.G0 = b + 128
	return
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = m.Env.PySet_Add(m, N, h)
	a = m.M
	if -1 < q {
		goto j
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto k
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	if Q == 2 {
		goto l
	}
	Fn187(m, b+127)
	a = m.M
l:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	if P == S {
		goto m
	}
	n = b + 80
	r = 0
	T = m.G0
	s = 48
	c = T - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(U)
	Fn3039(m, c+36, c+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = ao
	m.G0 = c + s
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
j:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	if -1 < q {
		goto o
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	V = m.G7
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if W == 3 {
		goto q
	}
	X = Fn615(m, b+40)
	a = m.M
	y = X
r:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	f = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
s:
	ab = m.Env.PyErr_GivenExceptionMatches(m, f, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if ab != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aI
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	goto h
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = m.G1
	Fn217(m, I+211340, 81, I+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+40)
	a = m.M
	goto n
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y != 1 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z != 0 {
		goto f
	}
	y = b + 64
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	if x != 0 {
		goto a
	}
	goto i
t:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < 1073741824 {
		goto v
	}
	j = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	E = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		goto x
	}
	m.T0[F].(func(*base.Module, int32))(m, o)
	a = m.M
x:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	k = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	if i == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto b
w:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	if !(0 < ag) {
		Fn224(m, g)
		a = m.M
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, U, V, W, X, l, Y, e, q, r, h, Z, aa, ab, ac int32
	var ad, i, s, ae, t, c, af, j, k, ag, g, ah, ai, u, v, aj int32
	var w, ak, x, y, z, al, A, B, am, an, ao, C, D, n, E, F int32
	var G, H, I, J, ap, f, o, K, aq, ar, as, L, N, O, p, at int32
	var d, P, Q, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, R, aH, aI, aJ int64
	var aK, aL, aM, aN, S int64
	T = m.G0
	b = T - 128
	m.G0 = b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if U == 3 {
		goto f
	}
	V = Fn615(m, l1)
	a = m.M
	l = V
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
h:
	r = m.Env.PyType_GetQualName(m, e)
	a = m.M
	if r != 0 {
		goto i
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto j
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	if ab == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	if aa == ad {
		goto l
	}
	i = b + 88
	s = 0
	ae = m.G0
	t = 48
	c = ae - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(af)
	Fn3039(m, c+36, c+47)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ay
	m.G0 = c + t
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = b + 88
	az = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	k = m.Env.Malloc(m, int32(13))
	a = m.M
	if k != 0 {
		goto n
	}
	Fn194(m, 1, 13)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = m.G1
	at = m.G0
	d = at - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 127
	P = m.G2
	S = 32
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(P+28)<<(uint(S)%64) | base.I64_extend_i32_u(d+Q)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(P+Q)<<(uint(S)%64) | base.I64_extend_i32_u(d)
	au = m.G1
	Fn217(m, au+3518, d+16, p+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G1
	Fn217(m, O+211340, 81, O+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W != 1 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if X != 0 {
		goto d
	}
	l = l1 + 24
	goto g
b:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K == 0 {
		goto q
	}
	m.T0[K].(func(*base.Module, int32))(m, o)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
a:
	m.G0 = b + 128
	return
n:
	G = 13
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(k)+5)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(k))) = aN
	Fn440(m, b+40)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	g = m.Env.PyObject_Str(m, ag)
	a = m.M
	if g != 0 {
		goto r
	}
	Fn239(m, b+88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	ah = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(ah+45)<<32 | base.I64_extend_i32_u(b+4)
	ai = m.G1
	Fn214(m, l0, ai+31017, b+80)
	a = m.M
	Fn440(m, b+40)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	Fn189(m, b+88)
	a = m.M
	goto m
r:
	Fn426(m, b+8, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto s
	}
	w = m.G2
	R = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(w+8)<<(uint(R)%64) | base.I64_extend_i32_u(b+20)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(w+45)<<(uint(R)%64) | base.I64_extend_i32_u(b+4)
	ak = m.G1
	Fn214(m, l0, ak+3518, b+80)
	a = m.M
t:
	if aj < 1 {
		goto u
	}
	m.Env.Free(m, v)
	a = m.M
u:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = m.Env.PyObject_Str(m, y)
	a = m.M
	if z != 0 {
		goto v
	}
	Fn239(m, b+88)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 1
	B = al
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	am = m.G1
	an = Fn425(m, B, b+40, b+28, am+518148)
	a = m.M
	if an != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	aL = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	A = x
	B = y
	goto w
p:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	if !(0 < as) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aE, b, aF, aG, aH, i, o, p, q, j, v, k, T, w, U, V int32
	var W, x, aI, d, X, aJ, aK, aL, y, Y, z, aM, aN, e, A, Z int32
	var aO, aa, B, ab, aP, aQ, aR, aS, aT, ac, r, l, C, aU, aV, f int32
	var D, ad, aW, ae, E, aX, aY, aZ, a0, a1, c, af, a2, a3, a4, ag int32
	var n, a5, s, a6, g, F, ah, G, ai, a7, aj, H, I, a8, a9, ba int32
	var bb, bc, J, ak, bd, K, L, al, am, an, N, be, h, O, ao, bf int32
	var ap, P, bg, bh, bi, bj, bk, aq, t, ar, u, as, at, au, av, aw int32
	var ax, ay, az, Q, aA, aB, bl, R, S, aC int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, aD int64
	aE = m.G0
	b = aE - 192
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	i = b + 128
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = b + 176
	q = l7
	j = aF
	v = aG
	k = aH
m:
	T = k + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = T
	if v == 0 {
		goto n
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = w
	U = j + 1
	V = *(*int32)(unsafe.Add(a, uint32(l9)))
	if uint32(U) < uint32(V) {
		goto o
	}
	W = V
p:
	x = U - W
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	d = *(*int32)(unsafe.Add(a, uint32(aI+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	X = 8
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn1891(m, b+X, aJ+X, b+4, l4)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aK + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
t:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 192
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aC = q + 4
	if aC != l7+l8<<2 {
		q = aC
		j = R
		v = S
		k = T
		goto m
	}
	goto u
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bl == 0 {
		R = aA
		S = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	Q = 0
	if l12 == Q {
		R = j
		S = Q
		goto b
	}
	aA = j
	aB = Q
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if l12 != 0 {
		aA = x
		aB = w
		goto d
	}
	R = x
	S = w
	goto b
s:
	Fn1261(m, b+8)
	a = m.M
	goto c
v:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	s = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(n) <= uint32(a5-s) {
		goto x
	}
	a6 = m.G0
	g = a6 - 16
	m.G0 = g
	F = n + s
	if uint32(n) <= uint32(F) {
		goto y
	}
	ah = 0
	Fn257(m, ah, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2032(m, b+120, l1, l2, o, l5, a2, l10, l11)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a3 == -1 {
		goto c
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto t
n:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2215(m, b+120, aL+8, 1, k, l4)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == -1 {
		goto z
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto a
o:
	W = 0
	goto p
z:
	if y == 0 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l5)))
	if z != aM {
		goto g
	}
	aN = m.G0
	e = aN - 16
	m.G0 = e
	A = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aa = Z << 1
	if uint32(A) < uint32(aa) {
		goto B
	}
	B = A
C:
	ab = 4
	Fn3040(m, e+A, Z, aO, B, ab, ab)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP != 1 {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aQ, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
E:
	r = m.Env.Malloc(m, int32(48))
	a = m.M
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(k)
	l = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(i))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bu
	C = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l6)))
	if C != aU {
		goto h
	}
	aV = m.G0
	f = aV - 16
	m.G0 = f
	D = 4
	ad = *(*int32)(unsafe.Add(a, uint32(l6)))
	aW = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ae = ad << 1
	if uint32(D) < uint32(ae) {
		goto F
	}
	E = D
G:
	Fn259(m, f+D, ad, aW, E, 8, 72)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX != 1 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = z + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+z<<2))) = y
	goto e
B:
	B = aa
	goto C
D:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = B
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aS
	m.G0 = e + 16
	goto g
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	c = a1 + C*72
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bA
	af = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = C + af
	goto e
F:
	E = ae
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a0
	m.G0 = f + 16
	goto h
i:
	if a4 == 0 {
		goto I
	}
	m.Env.Free(m, ag)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = av
	goto c
j:
	ak = 72
	bd = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aD = base.I64_extend_i32_u(k)
	K = bd + J*ak
	L = ag
	al = J
	am = n * ak
J:
	base.MemoryCopy(m, b+120, L, int32(72))
	an = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if an == -1 {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if N != an {
		goto k
	}
	be = m.G0
	h = be - 16
	m.G0 = h
	O = 4
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = ao << 1
	if uint32(O) < uint32(ap) {
		goto L
	}
	P = O
M:
	Fn259(m, h+O, ao, bf, P, 8, 16)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bg != 1 {
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if n == 0 {
		av = s
		goto i
	}
	J = s
	goto j
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	J = bc
	goto j
y:
	G = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aj = ai << 1
	if uint32(F) < uint32(aj) {
		goto P
	}
	H = F
Q:
	if uint32(H) < uint32(G) {
		goto R
	}
	I = H
S:
	Fn259(m, g+G, ai, a7, I, 8, 72)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a8 != 1 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	H = aj
	goto Q
R:
	I = G
	goto S
T:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = I
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bb
	m.G0 = g + 16
	goto O
U:
	av = at
	goto i
l:
	u = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	as = b + 48
	base.MemoryCopy(m, as, b+120, u)
	base.MemoryCopy(m, K, as, u)
	at = al + 1
	au = am + -72
	if au != 0 {
		K = K + u
		L = L + u
		al = at
		am = au
		goto J
	}
	goto U
K:
	t = m.Env.Malloc(m, int32(48))
	a = m.M
	if t == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	ar = 1
	goto l
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aq = bk + N<<4
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aq))) = 2
	ar = N + 1
	goto l
L:
	P = ap
	goto M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bj
	m.G0 = h + 16
	goto k
}
func Fn2087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, i, H, l, n, o, p, I, J, K, j, q, h, r int32
	var s, L, N, O, f, t, u, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, v, c, d, g, w, x, y, k, aa, e, z, A, ab int32
	var ac, ad, ae, af, B, C, D, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, E int64
	F = m.G0
	b = F - 192
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	G = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(G)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H + 493880
	if l4 != 0 {
		goto e
	}
	l = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b
	Fn2109(m, b+56, b+128, l1, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 2 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch K {
	case 0:
		c = 9
		d = J + 40454
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	default:
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
b:
	m.G0 = b + 192
	return
r:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k = m.G1
	aa = m.G0
	e = aa - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 461977
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k + 495508
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 191
	z = m.G2
	E = 32
	A = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(z+28)<<(uint(E)%64) | base.I64_extend_i32_u(e+A)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(z+A)<<(uint(E)%64) | base.I64_extend_i32_u(e)
	ab = m.G1
	Fn217(m, ab+3518, e+16, k+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w + 1
w:
	x = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2147483550
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if p == y {
		goto b
	}
	m.Env.Free(m, o)
	a = m.M
	goto b
c:
	c = 40
	d = v
	goto a
q:
	Z = m.G1
	v = Z + 40829
	goto c
p:
	Y = m.G1
	c = 36
	d = Y + 40793
	goto a
o:
	X = m.G1
	c = 29
	d = X + 40764
	goto a
n:
	W = m.G1
	c = 55
	d = W + 40709
	goto a
m:
	V = m.G1
	c = 18
	d = V + 40691
	goto a
l:
	U = m.G1
	v = U + 40651
	goto c
k:
	T = m.G1
	c = 23
	d = T + 40628
	goto a
j:
	S = m.G1
	c = 11
	d = S + 40617
	goto a
i:
	R = m.G1
	c = 88
	d = R + 40529
	goto a
h:
	Q = m.G1
	c = 66
	d = Q + 40463
	goto a
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	N = Fn2095(m, L, b+152)
	a = m.M
	if N != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < t {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = t + 1
x:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	u = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = aj
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
d:
	j = m.Env.Malloc(m, int32(14))
	a = m.M
	if j == 0 {
		goto v
	}
	q = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(j)+6)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(j))) = ah
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
y:
	s = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
e:
	l = b + 148
	goto f
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, e, Q, R, S, T, l, q, r, f, s, U, V, t, n int32
	var u, o, v, W, X, p, w, x, Y, Z, g, y, z, aa, h, d int32
	var i, ab, ac, ad, ae, af, j, A, ag, B, c, ah, C, D, k, ai int32
	var aj, ak, al, E, F int32
	var G, H, I, J, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, K, L, N, O, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO int64
	P = m.G0
	b = P - 160
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 2 {
		goto d
	}
	Fn2187(m, b+40, l2)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = J
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = I
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = H
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ap
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
a:
	m.G0 = b + 160
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = b + 120
	aH = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aO
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
	goto a
g:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn189(m, b+120)
	a = m.M
	goto b
i:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = m.Env.PyObject_CallOneArg(m, aa, h)
	a = m.M
	if d != 0 {
		goto b
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto h
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[11])))
	if ad == 2 {
		goto j
	}
	Fn187(m, b+159)
	a = m.M
j:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	if ac == af {
		goto g
	}
	j = b + 120
	A = 0
	ag = m.G0
	B = 48
	c = ag - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ah)
	Fn3039(m, c+36, c+47)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
	m.G0 = c + B
	goto b
d:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T == -2147483641 {
		goto k
	}
	l = m.Env.Malloc(m, int32(72))
	a = m.M
	if l == 0 {
		goto i
	}
	q = b + 8
	Fn2183(m, q, l2)
	a = m.M
	r = b + 40
	Fn2184(m, r, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	f = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	base.MemoryCopy(m, l, r, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(s) < 2 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = V
	n = U
m:
	if n == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = t
	v = n * 24
o:
	W = *(*int32)(unsafe.Add(a, uint32(u+12)))
	X = *(*int32)(unsafe.Add(a, uint32(u+16)))
	Fn2185(m, b+40, o, W, X)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w != -1 {
		goto p
	}
	if p != 0 {
		goto q
	}
	x = v + -24
	if x != 0 {
		o = o + 24
		v = x
		goto o
	}
n:
	Fn2190(m, l0, l1, l2)
	a = m.M
	goto a
l:
	t = e + 4
	n = s
	goto m
q:
	Fn2187(m, b+40, p)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y != 1 {
		goto r
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = O
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = K
	aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aC
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	goto a
p:
	av = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	Fn2191(m, l0, l1, b+4, l2, l3)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	aj = m.G15
	if d == aj {
		goto s
	}
	Fn2191(m, l0, l1, b+4, l2, l3)
	a = m.M
t:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if 0 < al {
		goto u
	}
	Fn224(m, d)
	a = m.M
	goto a
s:
	Fn2190(m, l0, l1, l2)
	a = m.M
	goto t
u:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, l, n, o, K, L, p, f, N, q, d, O, P, Q int32
	var R, S, T, r, U, g, s, t, e, h, u, v, i, w, x, j int32
	var y, z, A, B, C int32
	var V, W, X, Y, Z, aa, ab, ac int64
	var ad, D, ae, c, k, af, E, F, G, H float64
	I = m.G0
	b = I - 96
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if l == 2 {
		goto f
	}
	n = l
g:
	Fn2207(m, b+8, l2, n&3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == -1 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+24))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
b:
	m.G0 = b + 96
	return
f:
	n = J
	goto g
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch N {
	default:
	case 1:
		goto i
	case 2:
		q = p
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if f&1 == 0 {
		c = D
		goto j
	}
	ae = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c = ae
j:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if O&1 == 0 {
		goto l
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		goto m
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	af = m.Env.Round(m, base.F64_div(c, k))
	a = m.M
	if base.F64_gt(base.F64_abs(base.F64_sub(c, base.F64_mul(k, af))), float64(1e-09)) != 0 {
		goto n
	}
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == 0 {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(c, E) == 0 {
		goto p
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if R == 0 {
		goto q
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(c, F) == 0 {
		goto r
	}
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if S == 0 {
		goto s
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(c, G) == 0 {
		goto t
	}
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if T == 0 {
		goto u
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(c, H) == 0 {
		goto v
	}
u:
	if f&1 != 0 {
		A = d
		goto e
	}
	r = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	if r != 0 {
		A = r
		goto e
	}
	U = m.G1
	Fn167(m, U+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(q)
	goto d
i:
	if p&255 != 0 {
		goto d
	}
	q = 0
	goto c
a:
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto b
v:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483629
	Fn2204(m, l0, b+8, l2)
	a = m.M
	goto a
t:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483628
	Fn2204(m, l0, b+8, l2)
	a = m.M
	goto a
r:
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto w
	}
	y = b + 80
	Fn2183(m, y, l2)
	a = m.M
	z = b + 8
	Fn2184(m, z, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483627
	base.MemoryCopy(m, j, z, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
p:
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto x
	}
	w = b + 80
	Fn2183(m, w, l2)
	a = m.M
	x = b + 8
	Fn2184(m, x, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483626
	base.MemoryCopy(m, i, x, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto y
	}
	u = b + 80
	Fn2183(m, u, l2)
	a = m.M
	v = b + 8
	Fn2184(m, v, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483625
	base.MemoryCopy(m, h, v, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto z
	}
	s = b + 80
	Fn2183(m, s, l2)
	a = m.M
	t = b + 8
	Fn2184(m, t, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	e = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	base.MemoryCopy(m, g, t, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn2137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, i, t, u, d, j, f, v, c, w, e, P, Q, k int32
	var R, S, x, l, n, T, U, y, z, o, V, W, g, A, X, Y int32
	var Z, p, q, B, C, D, r, E, aa, h, ab, F, G, H, ac, ad int32
	var s, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, I, J, K, L, aw, ax, ay, az, aA, aB, aC, aD int64
	N = m.G0
	b = N - 208
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O == -2147483642 {
		goto d
	}
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto e
	}
	t = b + 64
	Fn2183(m, t, l2)
	a = m.M
	u = b + 136
	Fn2184(m, u, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	d = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	base.MemoryCopy(m, i, u, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 208
	return
f:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j+16)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v != 0 {
		goto h
	}
	c = b + 24
	w = 12
	e = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P + 42528
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	Q = *(*int32)(unsafe.Add(a, uint32(j+w)))
	Fn2210(m, b, Q, f, b+136)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	if al != 1 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	s = b + 112
	aA = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aD
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	goto a
c:
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	av = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) < uint32(A) {
		goto l
	}
k:
	X = m.G1
	Fn368(m, b+136, b+48, X+494512)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == 0 {
		goto m
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = L
	aw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = K
	ax = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = J
	ay = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = az
	Z = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	goto a
h:
	x = b + 96
	l = 4
	n = x | l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v + 8
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U + 42528
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn2211(m, x, b+136, y, y+f<<(uint(l)%32))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z != -1 {
		goto j
	}
	o = n
	goto c
i:
	if k == -1 {
		o = e
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = at
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto a
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	goto a
l:
	p = m.Env.Malloc(m, int32(4))
	a = m.M
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1953720652
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto f
	}
	B = b + 64
	Fn2183(m, B, l2)
	a = m.M
	C = b + 136
	Fn2184(m, C, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 19327352857
	base.MemoryCopy(m, q, C, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g == 0 {
		goto n
	}
	r = D
	E = g
o:
	aa = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if 0 < ab {
		goto p
	}
	Fn224(m, h)
	a = m.M
b:
	H = E + -1
	if H != 0 {
		r = r + 4
		E = H
		goto o
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ac == 0 {
		goto a
	}
	m.Env.Free(m, D)
	a = m.M
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, d, o, P, Q, i, f, g, j, R, S, T, U, V int32
	var k, p, W, q, c, X, r, s, l, Y, t, u, v, w, Z, aa int32
	var ab, h, ac, ad, ae, n, x, y, z, af, ag, ah, A, e, B, ai int32
	var aj, ak, al, C, D, E, F, G, H int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var I, J, K, L, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	N = m.G0
	b = N - 144
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1873(m, b+96, O+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == -1 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 144
	return
h:
	Fn2046(m, b+96, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = m.Env.PyObject_Call(m, Q, i, f)
	a = m.M
	if g != 0 {
		goto f
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto j
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if T == 2 {
		goto k
	}
	Fn187(m, b+143)
	a = m.M
k:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	if S == V {
		goto l
	}
	k = b + 64
	p = 0
	W = m.G0
	q = 48
	c = W - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = at
	m.G0 = c + q
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto g
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 64
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aB
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto a
	}
n:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B == 0 {
		goto o
	}
	Fn1891(m, l0, B+8, b+12, l3)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == -1 {
		goto p
	}
	aj = m.G1
	Fn2048(m, b+96, l0, aj+42983, 6)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
p:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if 0 < al {
		goto q
	}
	Fn224(m, e)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	goto n
r:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2047(m, b+96)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa&32 != 0 {
		goto s
	}
	ab = m.G14
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h {
		goto e
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = h + 1
	if h == 1073741823 {
		goto e
	}
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	if h != 0 {
		goto e
	}
	ae = m.G14
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
e:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 79
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 42362
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 493664
	goto b
j:
	Fn189(m, b+64)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		e = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		e = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = g
	goto c
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn757(m, b+96, af, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 1 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+100)) = L
		aC = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = K
		aD = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aD
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = J
		aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aE
		*(*int64)(unsafe.Add(a, uint32(b)+124)) = I
		aF = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aF
		ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	e = A
	goto c
q:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, i, n, o, h, u, j, R, aC, p int32
	var v, S, aD, aE, w, aF, x, T, y, aG, aH, d, z, U, aI, V int32
	var A, W, aJ, aK, aL, aM, aN, X, Y, q, k, B, aO, aP, e, C int32
	var Z, aQ, aa, D, aR, aS, aT, aU, aV, c, ab, aW, aX, aY, ac, l int32
	var aZ, r, a0, f, E, ad, F, ae, a1, af, G, H, a2, a3, a4, a5 int32
	var a6, I, ag, a7, J, K, ah, ai, aj, L, a8, g, N, ak, a9, al int32
	var O, ba, bb, bc, bd, be, am, s, an, t, ao, ap, aq, ar, as, at int32
	var bf, P, Q, au int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, av int64
	aw = m.G0
	b = aw - 192
	m.G0 = b
	if l8 == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l9)))
	az = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l9)+20))
	i = b + 136
	n = b + 176
	o = l7
	h = az
	u = aA
	j = aB
n:
	R = j + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+20)) = R
	aC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if aC != -1 {
		w = u
		goto e
	}
	p = u + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = p
	if h == ax {
		w = p
		goto e
	}
	v = h + 16
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = v
	S = 8
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn1873(m, b+S, aD+S, h, l4)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aE + 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
a:
	m.G0 = b + 192
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	au = o + 4
	if au != l7+l8<<2 {
		o = au
		h = P
		u = Q
		j = R
		goto n
	}
	goto d
f:
	bf = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bf == 0 {
		P = as
		Q = at
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	if l11 == 0 {
		P = h
		Q = w
		goto b
	}
	as = h
	at = w
	goto f
c:
	if l11 != 0 {
		as = v
		at = p
		goto f
	}
	P = v
	Q = p
	goto b
q:
	Fn1261(m, b+8)
	a = m.M
	goto c
r:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	r = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(l) <= uint32(aZ-r) {
		goto t
	}
	a0 = m.G0
	f = a0 - 16
	m.G0 = f
	E = l + r
	if uint32(l) <= uint32(E) {
		goto u
	}
	ad = 0
	Fn257(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2214(m, b+120, l1, l2, l3, l5, aW, l10)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aX == -1 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto a
e:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn2215(m, b+120, aF+8, 1, j, l4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T != -1 {
		bg = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
		bj = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
		*(*int32)(unsafe.Add(a, uint32(l0))) = T
		goto a
	}
	if x == 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if y != aG {
		goto h
	}
	aH = m.G0
	d = aH - 16
	m.G0 = d
	z = 4
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	aI = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	V = U << 1
	if uint32(z) < uint32(V) {
		goto w
	}
	A = z
x:
	W = 4
	Fn3040(m, d+z, U, aI, A, W, W)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aJ != 1 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	X = 48
	Y = b + X
	Fn2183(m, Y, l3)
	a = m.M
	Fn2184(m, b+8, Y)
	a = m.M
	q = m.Env.Malloc(m, X)
	a = m.M
	if q == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(j)
	k = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(i))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	B = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if B != aO {
		goto i
	}
	aP = m.G0
	e = aP - 16
	m.G0 = e
	C = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aa = Z << 1
	if uint32(C) < uint32(aa) {
		goto z
	}
	D = C
A:
	Fn259(m, e+C, Z, aQ, D, 8, 72)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR != 1 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = y + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aN+y<<2))) = x
	goto g
w:
	A = V
	goto x
y:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = A
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aM
	m.G0 = d + 16
	goto h
i:
	aV = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	c = aV + B*72
	br = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bx
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = B + ab
	goto g
z:
	D = aa
	goto A
B:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = D
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = aU
	m.G0 = e + 16
	goto i
j:
	if aY == 0 {
		goto C
	}
	m.Env.Free(m, ac)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = ar
	goto c
k:
	ag = 72
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	av = base.I64_extend_i32_u(j)
	J = ac
	K = a7 + I*ag
	ah = I
	ai = l * ag
D:
	base.MemoryCopy(m, b+120, J, int32(72))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aj == -1 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if L != aj {
		goto l
	}
	a8 = m.G0
	g = a8 - 16
	m.G0 = g
	N = 4
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	al = ak << 1
	if uint32(N) < uint32(al) {
		goto F
	}
	O = N
G:
	Fn259(m, g+N, ak, a9, O, 8, 16)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ba != 1 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if l == 0 {
		ar = r
		goto j
	}
	I = r
	goto k
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	I = a6
	goto k
u:
	F = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l6)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	af = ae << 1
	if uint32(E) < uint32(af) {
		goto J
	}
	G = E
K:
	if uint32(G) < uint32(F) {
		goto L
	}
	H = G
M:
	Fn259(m, f+F, ae, a1, H, 8, 72)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2 != 1 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, a3, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	G = af
	goto K
L:
	H = F
	goto M
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = H
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a5
	m.G0 = f + 16
	goto I
O:
	ar = ap
	goto j
m:
	t = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = an
	ao = b + 48
	base.MemoryCopy(m, ao, b+120, t)
	base.MemoryCopy(m, K, ao, t)
	ap = ah + 1
	aq = ai + -72
	if aq != 0 {
		J = J + t
		K = K + t
		ah = ap
		ai = aq
		goto D
	}
	goto O
E:
	s = m.Env.Malloc(m, int32(48))
	a = m.M
	if s == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	an = 1
	goto m
l:
	be = *(*int32)(unsafe.Add(a, uint32(b)+180))
	am = be + L<<4
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(am))) = 2
	an = L + 1
	goto m
F:
	O = al
	goto G
H:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bd
	m.G0 = g + 16
	goto l
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, f, H, l, n, o, p, I, J, K, g, q, h, r int32
	var s, L, N, O, i, t, u, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, v, c, d, j, w, x, y, k, aa, e, z, A, ab int32
	var ac, ad, ae, af, B, C, D, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, E int64
	F = m.G0
	b = F - 272
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	G = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(G)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H + 493904
	if l4 != 0 {
		goto e
	}
	l = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 8
	Fn2109(m, b+64, b+136, l1, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 2 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	switch K {
	case 0:
		c = 9
		d = J + 40454
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	default:
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
b:
	m.G0 = b + 272
	return
r:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k = m.G1
	aa = m.G0
	e = aa - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 461977
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k + 495508
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 271
	z = m.G2
	E = 32
	A = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(z+28)<<(uint(E)%64) | base.I64_extend_i32_u(e+A)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(z+A)<<(uint(E)%64) | base.I64_extend_i32_u(e)
	ab = m.G1
	Fn217(m, ab+3518, e+16, k+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto r
	}
	w = b + 64
	Fn2183(m, w, l3)
	a = m.M
	x = b + 176
	Fn2184(m, x, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = -2147483550
	base.MemoryCopy(m, j, x, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if p == y {
		goto b
	}
	m.Env.Free(m, o)
	a = m.M
	goto b
c:
	c = 40
	d = v
	goto a
q:
	Z = m.G1
	v = Z + 40829
	goto c
p:
	Y = m.G1
	c = 36
	d = Y + 40793
	goto a
o:
	X = m.G1
	c = 29
	d = X + 40764
	goto a
n:
	W = m.G1
	c = 55
	d = W + 40709
	goto a
m:
	V = m.G1
	c = 18
	d = V + 40691
	goto a
l:
	U = m.G1
	v = U + 40651
	goto c
k:
	T = m.G1
	c = 23
	d = T + 40628
	goto a
j:
	S = m.G1
	c = 11
	d = S + 40617
	goto a
i:
	R = m.G1
	c = 88
	d = R + 40529
	goto a
h:
	Q = m.G1
	c = 66
	d = Q + 40463
	goto a
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4294967296
	N = Fn2095(m, L, b+176)
	a = m.M
	if N != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto s
	}
	t = b + 248
	Fn2183(m, t, l3)
	a = m.M
	u = b + 176
	Fn2184(m, u, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = aj
	P = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	base.MemoryCopy(m, i, u, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
d:
	g = m.Env.Malloc(m, int32(14))
	a = m.M
	if g == 0 {
		goto v
	}
	q = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(g)+6)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(g))) = ah
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto u
	}
	r = b + 64
	Fn2183(m, r, l3)
	a = m.M
	s = b + 176
	Fn2184(m, s, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 62277025889
	base.MemoryCopy(m, h, s, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
e:
	l = b + 156
	goto f
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, d, o, P, Q, i, f, g, j, R, S, T, U, V int32
	var k, p, W, q, c, X, r, s, l, Y, t, u, v, w, Z, aa int32
	var ab, h, ac, ad, ae, n, x, y, z, af, ag, ah, A, e, B, ai int32
	var aj, ak, al, C, D, E, F, G, H int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var I, J, K, L, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	N = m.G0
	b = N - 144
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2216(m, b+96, O+8, l2, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == -1 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 144
	return
h:
	Fn2046(m, b+96, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = m.Env.PyObject_Call(m, Q, i, f)
	a = m.M
	if g != 0 {
		goto f
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto j
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if T == 2 {
		goto k
	}
	Fn187(m, b+143)
	a = m.M
k:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	if S == V {
		goto l
	}
	k = b + 64
	p = 0
	W = m.G0
	q = 48
	c = W - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = at
	m.G0 = c + q
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto g
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 64
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aB
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto a
	}
n:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B == 0 {
		goto o
	}
	Fn1891(m, l0, B+8, b+12, l4)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == -1 {
		goto p
	}
	aj = m.G1
	Fn2048(m, b+96, l0, aj+42983, 6)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
p:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if 0 < al {
		goto q
	}
	Fn224(m, e)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	goto n
r:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2047(m, b+96)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa&32 != 0 {
		goto s
	}
	ab = m.G14
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h {
		goto e
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = h + 1
	if h == 1073741823 {
		goto e
	}
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	if h != 0 {
		goto e
	}
	ae = m.G14
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
e:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 79
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 42362
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 493664
	goto b
j:
	Fn189(m, b+64)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		e = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		e = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = g
	goto c
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn757(m, b+96, af, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 1 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+100)) = L
		aC = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = K
		aD = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aD
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = J
		aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aE
		*(*int64)(unsafe.Add(a, uint32(b)+124)) = I
		aF = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aF
		ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	e = A
	goto c
q:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn2390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var ar, b, i, l, n, o, d, as, at, au, av, aw, K, L, t, N int32
	var u, ax, ay, e, v, O, az, P, w, Q, aA, aB, aC, aD, aE, R int32
	var p, j, x, aF, aG, f, y, S, aH, T, z, aI, aJ, aK, aL, aM int32
	var c, U, aN, aO, aP, V, k, aQ, q, aR, g, A, W, B, X, aS int32
	var Y, C, D, aT, aU, aV, aW, aX, E, Z, aY, F, G, aa, ab, ac int32
	var H, aZ, h, I, ad, a0, ae, J, a1, a2, a3, a4, a5, af, r, ag int32
	var s, ah, ai, aj, ak, al, am, an, ao, a6, ap int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, aq int64
	ar = m.G0
	b = ar - 208
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	i = b + 144
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = b + 192
	o = l7
m:
	Fn2391(m, b+8, l9)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn1891(m, b+24, at+8, b+20, l4)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch au + 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
r:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 208
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	ap = o + 4
	if ap != l7+l8<<2 {
		o = ap
		goto m
	}
	goto e
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if a6 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if l12 != 0 {
		goto c
	}
	goto b
q:
	Fn1261(m, b+24)
	a = m.M
	goto d
s:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	q = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(k) <= uint32(aQ-q) {
		goto u
	}
	aR = m.G0
	g = aR - 16
	m.G0 = g
	A = k + q
	if uint32(k) <= uint32(A) {
		goto v
	}
	W = 0
	Fn257(m, W, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2032(m, b+136, l1, l2, l, l5, aN, l10, l11)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == -1 {
		goto d
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto r
n:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	K = -1
	L = aw + K
	Fn2215(m, b+136, av+8, 1, L, l4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N != K {
		a7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
		a8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
		*(*int32)(unsafe.Add(a, uint32(l0))) = N
		goto a
	}
	if t == 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u != ax {
		goto g
	}
	ay = m.G0
	e = ay - 16
	m.G0 = e
	v = 4
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	az = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	P = O << 1
	if uint32(v) < uint32(P) {
		goto x
	}
	w = v
y:
	Q = 4
	Fn3040(m, e+v, O, az, w, Q, Q)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aA != 1 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aB, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
A:
	p = m.Env.Malloc(m, int32(48))
	a = m.M
	if p == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(L)
	j = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(i))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bf
	x = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l6)))
	if x != aF {
		goto h
	}
	aG = m.G0
	f = aG - 16
	m.G0 = f
	y = 4
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	aH = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	T = S << 1
	if uint32(y) < uint32(T) {
		goto B
	}
	z = y
C:
	Fn259(m, f+y, S, aH, z, 8, 72)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aI != 1 {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = u + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aE+u<<2))) = t
	if l12 == 0 {
		goto b
	}
	goto c
x:
	w = P
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aD
	m.G0 = e + 16
	goto g
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	c = aM + x*72
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bl
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = x + U
	if l12 != 0 {
		goto c
	}
	goto b
B:
	z = T
	goto C
D:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = z
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = aL
	m.G0 = f + 16
	goto h
i:
	if aP == 0 {
		goto E
	}
	m.Env.Free(m, V)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = ak
	goto d
j:
	Z = 72
	aY = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aq = base.I64_extend_i32_u(as)
	F = aY + E*Z
	G = V
	aa = E
	ab = k * Z
F:
	base.MemoryCopy(m, b+136, G, int32(72))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ac == -1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if H != ac {
		goto k
	}
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	I = 4
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = ad << 1
	if uint32(I) < uint32(ae) {
		goto H
	}
	J = I
I:
	Fn259(m, h+I, ad, a0, J, 8, 16)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a1 != 1 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if k == 0 {
		ak = q
		goto i
	}
	E = q
	goto j
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	E = aX
	goto j
v:
	B = 4
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	aS = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	Y = X << 1
	if uint32(A) < uint32(Y) {
		goto L
	}
	C = A
M:
	if uint32(C) < uint32(B) {
		goto N
	}
	D = C
O:
	Fn259(m, g+B, X, aS, D, 8, 72)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aT != 1 {
		goto P
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aU, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	C = Y
	goto M
N:
	D = B
	goto O
P:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = D
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = aW
	m.G0 = g + 16
	goto K
Q:
	ak = ai
	goto i
l:
	s = 72
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = b + 64
	base.MemoryCopy(m, ah, b+136, s)
	base.MemoryCopy(m, F, ah, s)
	ai = aa + 1
	aj = ab + -72
	if aj != 0 {
		F = F + s
		G = G + s
		aa = ai
		ab = aj
		goto F
	}
	goto Q
G:
	r = m.Env.Malloc(m, int32(48))
	a = m.M
	if r == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	ag = 1
	goto l
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	af = a5 + H<<4
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
	ag = H + 1
	goto l
H:
	J = ae
	goto I
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a4
	m.G0 = h + 16
	goto k
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, l, N, O, n, j, P, o, h, Q, R, S, T, U, V int32
	var p, W, c, q, r, i, d, s, t, e, u, v, f, w, x, y int32
	var z, A int32
	var X, Y, Z, aa, B, C, D, E, F int64
	var ab, G, ac, g, k, ad, H, I, J, K float64
	L = m.G0
	b = L - 48
	m.G0 = b
	Fn2530(m, b, l2, l3)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == -1 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
b:
	m.G0 = b + 48
	return
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch P {
	default:
	case 1:
		goto g
	case 2:
		o = n
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if j&1 == 0 {
		g = G
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(h)+8))
	g = ac
h:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if Q&1 == 0 {
		goto j
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		goto k
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ad = m.Env.Round(m, base.F64_div(g, k))
	a = m.M
	if base.F64_gt(base.F64_abs(base.F64_sub(g, base.F64_mul(k, ad))), float64(1e-09)) != 0 {
		goto l
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S == 0 {
		goto m
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(g, H) == 0 {
		goto n
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if T == 0 {
		goto o
	}
	I = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(g, I) == 0 {
		goto p
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if U == 0 {
		goto q
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(g, J) == 0 {
		goto r
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if V == 0 {
		goto s
	}
	K = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(g, K) == 0 {
		goto t
	}
s:
	if j&1 != 0 {
		y = h
		goto e
	}
	p = m.Env.PyFloat_FromDouble(m, G)
	a = m.M
	if p != 0 {
		y = p
		goto e
	}
	W = m.G1
	Fn167(m, W+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(o)
	goto d
g:
	if n&255 != 0 {
		goto d
	}
	o = 0
	goto c
a:
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto b
t:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	Fn1267(m, l0, b, l3)
	a = m.M
	goto a
r:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	Fn1267(m, l0, b, l3)
	a = m.M
	goto a
p:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w + 1
y:
	x = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < u {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + 1
z:
	v = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < s {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s + 1
A:
	t = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
j:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	i = m.G1
	B = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, d, o, P, Q, i, f, g, j, R, S, T, U, V int32
	var k, p, W, q, c, X, r, s, l, Y, t, u, v, w, Z, aa int32
	var ab, h, ac, ad, ae, n, x, y, z, af, ag, ah, A, e, B, ai int32
	var aj, ak, al, C, D, E, F, G, H int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var I, J, K, L, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	N = m.G0
	b = N - 144
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1876(m, b+96, O+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == -1 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 144
	return
h:
	Fn2046(m, b+96, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = m.Env.PyObject_Call(m, Q, i, f)
	a = m.M
	if g != 0 {
		goto f
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto j
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if T == 2 {
		goto k
	}
	Fn187(m, b+143)
	a = m.M
k:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	if S == V {
		goto l
	}
	k = b + 64
	p = 0
	W = m.G0
	q = 48
	c = W - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = at
	m.G0 = c + q
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto g
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 64
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aB
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto a
	}
n:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B == 0 {
		goto o
	}
	Fn1891(m, l0, B+8, b+12, l3)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == -1 {
		goto p
	}
	aj = m.G1
	Fn2048(m, b+96, l0, aj+42983, 6)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
p:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if 0 < al {
		goto q
	}
	Fn224(m, e)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	goto n
r:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2047(m, b+96)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa&32 != 0 {
		goto s
	}
	ab = m.G14
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h {
		goto e
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = h + 1
	if h == 1073741823 {
		goto e
	}
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	if h != 0 {
		goto e
	}
	ae = m.G14
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
e:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 79
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 42362
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 493664
	goto b
j:
	Fn189(m, b+64)
	a = m.M
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		e = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		e = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = g
	goto c
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn757(m, b+96, af, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 1 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+100)) = L
		aC = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = K
		aD = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aD
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = J
		aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aE
		*(*int64)(unsafe.Add(a, uint32(b)+124)) = I
		aF = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aF
		ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	e = A
	goto c
q:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bA, c, j, T, U, u, o, f, V, bB, v, W, w, bC, X, bD int32
	var Y, Z, aa, bE, ab, bF, ac, ad, ae, af, ag, bG, ah, ai, aj, ak int32
	var al, am, an, B, ao, C, ap, aq, bH, bI, ar, as, D, at, au, g int32
	var h, i, bJ, bK, E, x, bL, av, aw, ax, ay, az, aA, aB, p, aC int32
	var r, F, bM, aD, bN, G, H, aE, bO, aF, aG, aH, aI, aJ, I, J int32
	var bP, aK, aL, aM, aN, aO, aP, y, s, bQ, aQ, z, aR, bR, bS, aS int32
	var aT, aU, aV, A, aW, bT, bU, K, aX, L, bV, bW, bX, bY, aY, aZ int32
	var b, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, d, e, bZ, b0 int32
	var b1, b2, b3, k, bb, bc, b4, b5, n, bd, be, N, b6, bf int32
	var b7, bg, bh, bi, bj, bk, b8, b9, ca, bl, bm, bn, bo, t, O, cb int64
	var bp, bq, l, P, cc, br, bs, bt, Q, q, bu, bv, cd, bw, R, ce int64
	var cf, bx, by, S, bz int64
	_ = bN
	bA = m.G0
	c = bA - 64
	m.G0 = c
	if l1 != 1 {
		goto p
	}
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < T {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = T + 1
r:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	U = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b7
	u = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = c + 64
	return
f:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bf = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(N) >> (uint(bf) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N << (uint(bf) % 32)
	goto d
c:
	bb = m.G1
	bc = k & 255
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+491316+bc))))
	b5 = *(*int32)(unsafe.Add(a, uint32(bb+601712+bc<<2)))
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bd {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd + 1
t:
	be = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = be
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b5
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
g:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = bM + -48
	if 9 < uint32(aD&255) {
		k = p
		goto c
	}
	bl = base.I64_extend_i32_u(aD) & 255
	bN = base.B2i32(17 < uint32(r))
	if 17 < uint32(r) {
		goto u
	}
	G = r
v:
	if G == 0 {
		bo = bl
		goto w
	}
	H = F
	aE = G
	bm = bl
x:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aF = bO + -48
	if 9 < uint32(aF&255) {
		k = p
		goto c
	}
	bn = bm*10 + base.I64_extend_i32_u(aF)&255
	aG = aE + -1
	if aG != 0 {
		H = H + 1
		aE = aG
		bm = bn
		goto x
	}
	bo = bn
w:
	if 17 < uint32(r) {
		goto y
	}
	aH = 1
z:
	aI = r + -18
	if uint32(r) < uint32(aI) {
		goto A
	}
	aJ = aI
B:
	I = aJ
	J = aH
	t = bo
C:
	if I == 0 {
		goto D
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aK = bP + -48
	if 9 < uint32(aK&255) {
		k = p
		goto c
	}
	O = 0
	m.Env.X__multi3(m, c, t, O, int64(10), O)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cb != O {
		k = p
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	bq = bp + base.I64_extend_i32_u(aK)&255
	if uint64(bp) <= uint64(bq) {
		I = I + -1
		J = J + 1
		t = bq
		goto C
	}
	k = p
	goto c
h:
	aB = ax
	p = ay
	aC = 0
	r = az
	F = aA
	goto g
i:
	ax = f
	ay = aw
	az = o + -1
	aA = f + 1
	goto h
q:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1265(m, c+16, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V != -1 {
		bB = *(*int32)(unsafe.Add(a, uint32(c)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
		b8 = *(*int64)(unsafe.Add(a, uint32(c)+44))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(c)+36))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(c)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ca
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l0))) = V
		goto d
	}
	v = c + 16
	if 10 <= uint32(o) {
		goto E
	}
	W = 1
	g = W
	h = 0
	i = W
b:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(v+g))) = uint8(h)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bJ != 0 {
		goto F
	}
	if 10 < uint32(o) {
		x = 1
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+18))
	N = bK
	goto f
E:
	w = 5
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	X = (bC + -48) & 255
	if !(uint32(X) <= 9) {
		g = 1
		h = w
		i = 1
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	Y = bD + -48
	if !(uint32(Y&255) <= 9) {
		g = 1
		h = w
		i = 1
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if !(uint32((Z+-48)&255) <= 9) {
		g = 1
		h = w
		i = 1
		goto b
	}
	aa = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ab = bE + -48
	if 9 < uint32(ab&255) {
		g = aa
		h = w
		i = aa
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bF != 45 {
		g = 1
		h = 3
		i = 1
		goto b
	}
	ac = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if !(uint32((ad+-48)&255) <= 9) {
		g = 1
		h = ac
		i = 1
		goto b
	}
	ae = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if 9 < uint32((af+-48)&255) {
		g = ae
		h = ac
		i = ae
		goto b
	}
	ag = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if bG != 45 {
		g = ag
		h = 3
		i = ag
		goto b
	}
	ah = 7
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if !(uint32((ai+-48)&255) <= 9) {
		g = 1
		h = ah
		i = 1
		goto b
	}
	aj = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if 9 < uint32((ak+-48)&255) {
		g = aj
		h = ah
		i = aj
		goto b
	}
	al = 1
	am = 20
	an = ad*10 + af + -16
	B = an & 255
	if !(uint32(B) <= 12) {
		g = al
		h = am
		i = 1
		goto b
	}
	ao = 255
	C = Y&ao*100 + X*1000 + (Z*10+32)&254 + ab&ao
	ap = int32(1) << (uint(B) % 32)
	if ap&5546 != 0 {
		D = 31
		goto k
	}
	if ap&2640 != 0 {
		goto G
	}
	if B != 2 {
		g = al
		h = am
		i = 1
		goto b
	}
	aq = C & 65535
	bH = base.I32_rem_u_s(aq, int32(100))
	if bH == 0 {
		goto H
	}
	ar = C & 3
I:
	if ar != 0 {
		goto J
	}
	as = 29
K:
	D = as
k:
	at = ak + ai*10
	if uint32((at+-17)&255) < uint32(D) {
		goto L
	}
	au = 1
	g = au
	h = 21
	i = au
	goto b
H:
	bI = base.I32_rem_u_s(aq, int32(400))
	ar = bI
	goto I
G:
	D = 30
	goto k
J:
	as = 28
	goto K
L:
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(C)
	g = 5
	h = at + -16
	i = 0
	goto b
j:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bL + -43 {
	case 0:
		goto M
	default:
		aw = x
		goto i
	case 2:
		goto N
	}
F:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if 1 < uint32(o) {
		x = E
		goto j
	}
	if o == 0 {
		k = E
		goto c
	}
	aw = E
	goto i
M:
	ax = f + 1
	ay = x
	az = o + -2
	aA = f + 2
	goto h
N:
	av = 1
	aB = f + av
	p = x
	aC = av
	r = o + -2
	F = f + 2
	goto g
u:
	G = 18
	goto v
y:
	aH = F + 18
	goto z
A:
	aJ = 0
	goto B
D:
	if aC != 0 {
		goto O
	}
	if 0 <= t {
		l = t
		goto l
	}
	k = p
	goto c
l:
	aL = l3 & 255
	switch aL {
	default:
		y = aL
		q = l
	case 1:
		goto P
	case 2:
		goto Q
	}
e:
	s = c + 16
	if q < -62167219200 {
		goto R
	}
	if 253402300799 < q {
		goto S
	}
	bu = q + 62167219200
	bv = base.I64_div_u_s(bu, int64(31536000))
	cd = base.I64_div_u_s(bu, int64(86400))
	if q < -62135683200 {
		bx = 0
		goto T
	}
	bw = -1
	R = bv + bw
	ce = base.I64_div_u_s(R, int64(100))
	cf = base.I64_div_u_s(R, int64(400))
	bx = int64(uint64(R)>>2) - ce + cf ^ bw
T:
	bQ = base.I32_rem_u_s(base.I32_wrap_i64(cd), int32(365))
	aQ = base.I32_wrap_i64(bx + base.I64_extend_i32_u(bQ))
	z = base.I32_wrap_i64(bv)
	aR = z & 65535
	bR = base.I32_rem_u_s(aR, int32(100))
	if bR == 0 {
		goto U
	}
	aS = z & 3
V:
	aT = aQ + 1
	if 32767 <= uint32(aQ&65535) {
		goto W
	}
	aY = base.B2i32(aS == 0)
	aZ = z
	b = aT
X:
	if aY != 0 {
		goto Y
	}
	a0 = b & 65535
	if uint32(a0) < 32 {
		goto Z
	}
	if uint32(a0) < 60 {
		goto aa
	}
	a1 = b & 65535
	if uint32(a1) < 91 {
		goto ab
	}
	if uint32(a1) < 121 {
		goto ac
	}
	a2 = b & 65535
	if uint32(a2) < 152 {
		goto ad
	}
	if uint32(a2) < 182 {
		goto ae
	}
	a3 = b & 65535
	if uint32(a3) < 213 {
		goto af
	}
	if uint32(a3) < 244 {
		goto ag
	}
	a4 = b & 65535
	if uint32(a4) < 274 {
		goto ah
	}
	if uint32(a4) < 305 {
		goto ai
	}
	if uint32(b&65535) < 335 {
		goto aj
	}
	d = 786432
	e = b + -78
a:
	by = 86400
	S = base.I64_rem_s(q, by)
	if S < 0 {
		goto ak
	}
	bz = S
al:
	*(*uint32)(unsafe.Add(a, uint32(s)+8)) = uint32(bz)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e<<24 | d | aZ&65535
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bZ)
m:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if b0 != 1 {
		goto am
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	k = b1
	goto c
O:
	if 9223372036854775808 < uint64(t) {
		k = p
		goto c
	}
	l = 0 - t
	goto l
Q:
	if -1 < l {
		br = l
		goto n
	}
	if l != int64(-9223372036854775807-1) {
		goto an
	}
	k = 37
	goto c
P:
	P = base.I64_rem_s(l, int64(1000))
	aM = base.I32_wrap_i64(P) * 1000
	if P < 0 {
		goto ao
	}
	aN = aM
ap:
	cc = base.I64_div_s(l, int64(1000))
	y = aN
	q = P>>63 + cc
	goto e
ao:
	aN = aM + 1000000
	goto ap
n:
	if uint64(br) < 20000000001 {
		y = 0
		q = l
		goto e
	}
	bs = 1000
	bt = base.I64_div_s(l, bs)
	Q = l - bt*bs
	aO = base.I32_wrap_i64(Q) * 1000
	if Q < 0 {
		goto aq
	}
	aP = aO
ar:
	y = aP
	q = Q>>63 + bt
	goto e
an:
	br = 0 - l
	goto n
aq:
	aP = aO + 1000000
	goto ar
S:
	bX = 38
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(bX)
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bY)
	goto m
R:
	bV = 37
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(bV)
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bW)
	goto m
U:
	bS = base.I32_rem_u_s(aR, int32(400))
	aS = bS
	goto V
W:
	aU = z
	aV = aT
as:
	A = aU + -1
	aW = A & 65535
	bT = base.I32_rem_u_s(aW, int32(100))
	if bT == 0 {
		goto at
	}
	K = A & 3
au:
	if K != 0 {
		goto av
	}
	aX = 366
aw:
	L = base.I32_extend16_s(aX + aV)
	if L < 1 {
		aU = A
		aV = L
		goto as
	}
	aY = base.B2i32(K == 0)
	aZ = A
	b = L
	goto X
at:
	bU = base.I32_rem_u_s(aW, int32(400))
	K = bU
	goto au
av:
	aX = 365
	goto aw
ax:
	d = 655360
	e = b + -18
	goto a
ay:
	d = 589824
	e = b + 12
	goto a
az:
	d = 524288
	e = b + 43
	goto a
aA:
	d = 458752
	e = b + 74
	goto a
aB:
	d = 393216
	e = b + 104
	goto a
aC:
	d = 327680
	e = b + -121
	goto a
aD:
	d = 262144
	e = b + -91
	goto a
aE:
	d = 196608
	e = b + -60
	goto a
aF:
	d = 131072
	e = b + -31
	goto a
aG:
	d = 65536
	e = b
	goto a
ai:
	d = 655360
	e = b + -17
	goto a
ah:
	d = 589824
	e = b + 13
	goto a
ag:
	d = 524288
	e = b + 44
	goto a
af:
	d = 458752
	e = b + 75
	goto a
ae:
	d = 393216
	e = b + 105
	goto a
ad:
	d = 327680
	e = b + -120
	goto a
ac:
	d = 262144
	e = b + -90
	goto a
ab:
	d = 196608
	e = b + -59
	goto a
aa:
	d = 131072
	e = b + -31
	goto a
Z:
	d = 65536
	e = b
	goto a
o:
	d = 720896
	e = ba
	goto a
Y:
	a5 = b & 65535
	if uint32(a5) < 32 {
		goto aG
	}
	if uint32(a5) < 61 {
		goto aF
	}
	a6 = b & 65535
	if uint32(a6) < 92 {
		goto aE
	}
	if uint32(a6) < 122 {
		goto aD
	}
	a7 = b & 65535
	if uint32(a7) < 153 {
		goto aC
	}
	if uint32(a7) < 183 {
		goto aB
	}
	a8 = b & 65535
	if uint32(a8) < 214 {
		goto aA
	}
	if uint32(a8) < 245 {
		goto az
	}
	a9 = b & 65535
	if uint32(a9) < 275 {
		goto ay
	}
	if uint32(a9) < 306 {
		goto ax
	}
	if uint32(b&65535) < 336 {
		goto aH
	}
	d = 786432
	e = b + -79
	goto a
aj:
	ba = b + -48
	goto o
aH:
	ba = b + -49
	goto o
ak:
	bz = S + by
	goto al
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b2|y == 0 {
		b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		N = b3
		goto f
	}
	k = 4
	goto c
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, i, H, l, n, o, p, I, J, K, j, q, h, r int32
	var s, L, N, O, f, t, u, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, v, c, d, g, w, x, y, k, aa, e, z, A, ab int32
	var ac, ad, ae, af, B, C, D, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, E int64
	F = m.G0
	b = F - 192
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	G = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(G)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H + 493928
	if l4 != 0 {
		goto e
	}
	l = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b
	Fn2109(m, b+56, b+128, l1, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 2 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch K {
	case 0:
		c = 9
		d = J + 40454
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	default:
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
b:
	m.G0 = b + 192
	return
r:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k = m.G1
	aa = m.G0
	e = aa - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 461977
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k + 495508
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 191
	z = m.G2
	E = 32
	A = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(z+28)<<(uint(E)%64) | base.I64_extend_i32_u(e+A)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(z+A)<<(uint(E)%64) | base.I64_extend_i32_u(e)
	ab = m.G1
	Fn217(m, ab+3518, e+16, k+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w + 1
w:
	x = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2147483550
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if p == y {
		goto b
	}
	m.Env.Free(m, o)
	a = m.M
	goto b
c:
	c = 40
	d = v
	goto a
q:
	Z = m.G1
	v = Z + 40829
	goto c
p:
	Y = m.G1
	c = 36
	d = Y + 40793
	goto a
o:
	X = m.G1
	c = 29
	d = X + 40764
	goto a
n:
	W = m.G1
	c = 55
	d = W + 40709
	goto a
m:
	V = m.G1
	c = 18
	d = V + 40691
	goto a
l:
	U = m.G1
	v = U + 40651
	goto c
k:
	T = m.G1
	c = 23
	d = T + 40628
	goto a
j:
	S = m.G1
	c = 11
	d = S + 40617
	goto a
i:
	R = m.G1
	c = 88
	d = R + 40529
	goto a
h:
	Q = m.G1
	c = 66
	d = Q + 40463
	goto a
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	N = Fn2095(m, L, b+152)
	a = m.M
	if N != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < t {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = t + 1
x:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	u = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = aj
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
d:
	j = m.Env.Malloc(m, int32(14))
	a = m.M
	if j == 0 {
		goto v
	}
	q = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(j)+6)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(j))) = ah
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
y:
	s = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
e:
	l = b + 148
	goto f
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, b, T, n, s, U, V, t, W, X, Y, Z, aa, u, v, w int32
	var x, ab, ac, ad, ae, af, y, z, o, A, e, ag, ah, ai, aj, B int32
	var ak, C, al, am, D, E, F, i, j, k, G, p, an, ao, ap, aq int32
	var ar, l, h, f, H, as, g, at, I, au, av, aw, J, K, ax, ay int32
	var q, az, L, r, N, O, aA, c, aB, P, aC, d, aD int32
	var aE, aF, aG, aH, aI, Q, aJ, aK, aL, aM, R int64
	S = m.G0
	b = S - 208
	m.G0 = b
	T = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if n <= -1 {
		goto e
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = n + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))))
	if U == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	V = m.G1
	Fn232(m, b+168, V+499156, l1, l2, b, 3)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if aE == 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto g
	}
	Fn434(m, b+168, t)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if W == 0 {
		goto h
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	X = m.G1
	Fn265(m, b+24, X+49885, 10, b+136)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = aa
	h = Z
	f = Y
a:
	if l != 1 {
		goto i
	}
	if h != 0 {
		goto j
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
k:
	J = 0
l:
	K = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))) = ax + -1
	m.G0 = b + 208
	return J
m:
	P = m.G1
	aC = m.G0
	d = aC - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P + 202413
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P + 523828
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = m.G1
	aA = m.G0
	c = aA - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O + 202413
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O + 523828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	if n != -1 {
		goto n
	}
	az = m.G2
	L = 8
	r = m.G1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(az+L)<<32 | base.I64_extend_i32_u(r+525876)
	Fn217(m, r+3861, q+L, r+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+192))
	l = ar
	h = aq
	f = ap
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Q
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto m
	}
	w = base.I32_wrap_i64(Q)
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn434(m, b+168, v)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ab == 0 {
		goto o
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	ac = m.G1
	Fn265(m, b+64, ac+49895, 16, b+136)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = af
	j = ae
	k = ad
d:
	if w == 0 {
		l = i
		h = j
		f = k
		goto a
	}
	m.Env.Free(m, x)
	a = m.M
	l = i
	h = j
	f = k
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	Fn1312(m, b+168, b+136, l0)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if an != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+172))
	J = ao
	goto l
p:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
q:
	p = e
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	R = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = R
	z = base.I32_wrap_i64(R)
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == o {
		p = o
		goto b
	}
	ag = m.G15
	if e == ag {
		p = o
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if ai&32 != 0 {
		goto p
	}
	aj = m.G14
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < B {
		goto r
	}
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(ak))) = B + 1
r:
	C = b + 168
	al = m.G14
	Fn274(m, C, e, al)
	a = m.M
	am = m.G1
	Fn265(m, b+104, am+52607, 7, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		i = F
		j = E
		k = D
		goto d
	}
	m.Env.Free(m, A)
	a = m.M
	i = F
	j = E
	k = D
	goto d
j:
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, h, av, aw)
	a = m.M
	goto k
i:
	H = m.G1
	as = m.G0
	g = as - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 205295
	at = m.G2
	I = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(at+I)<<32 | base.I64_extend_i32_u(g)
	au = m.G1
	Fn217(m, au+3861, g+I, H+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = m.G1
	Fn217(m, N+205496, 125, N+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, b, aA, aB, c, g, i, aC, aD, aE, l, aF, aG, aH, y, z int32
	var aI, A, P, Q, R, S, T, q, U, V, n, B, W, X, aJ, r int32
	var Y, Z, aK, j, C, aa, D, ab, aL, ac, E, F, aM, aN, aO, aP int32
	var aQ, G, ad, aR, aS, e, s, f, aT, aU, ae, H, I, af, ag, ah int32
	var k, ai, t, o, aV, aW, aj, ak, u, J, h, K, v, w, al, x int32
	var aX, aY, aZ, a0, a1, am, a2, an, d, a3, ao, ap, L, aq, ar, N int32
	var as, O, at, au, av, aw, a4, p, a5, ax, ay, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv int64
	az = m.G0
	b = az - 144
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA == 1 {
		goto n
	}
	y = 0
	z = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	P = 0
	if A != 0 {
		goto o
	}
	Q = P
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = 1
	if A != 0 {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 143
	T = Fn2596(m, b+36)
	a = m.M
	if T != 0 {
		goto s
	}
	e = P
	s = R
	f = 4
t:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if a9 != 1 {
		goto u
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		goto v
	}
	ae = e
	H = f
w:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	ah = ae + -1
	if ah != 0 {
		ae = ah
		H = H + 4
		goto w
	}
v:
	if s != 0 {
		goto x
	}
	m.Env.Free(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
y:
	m.G0 = b + 144
	return
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = aB + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 0 {
		goto z
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(g) {
		goto A
	}
	if g == c {
		goto b
	}
B:
	aE = m.G1
	Fn258(m, i, g, c, g, aE+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l) < uint32(c) {
		goto a
	}
	if uint32(g) < uint32(l) {
		goto a
	}
	if g == c {
		goto f
	}
	if c == 0 {
		goto C
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(i+c))))
	if aF <= -65 {
		goto a
	}
C:
	if l == g {
		goto f
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(i+l))))
	if aG <= -65 {
		goto a
	}
f:
	y = i + c
	z = l - c
	goto d
b:
	y = i + c
	z = g - c
	goto d
A:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(i+c))))
	if aD < -64 {
		goto B
	}
	goto b
a:
	aH = m.G1
	Fn258(m, i, g, c, l, aH+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = aI
	goto p
q:
	S = A
	goto r
D:
	a6 = m.G1
	Fn167(m, a6+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	goto y
c:
	if s != 0 {
		goto E
	}
	m.Env.Free(m, f)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	ay = 0
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	if e == t {
		goto c
	}
	aw = m.G1
	a4 = m.G0
	p = a4 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 52
	a5 = m.G1
	ax = a5 + 595240
	Fn784(m, 0, p+8, ax, p+12, ax, aw+202171, 205, aw+494512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	q = m.Env.Malloc(m, int32(16))
	a = m.M
	if q == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	U = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	V = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	n = U
	B = V
	W = q
I:
	X = Fn2596(m, b+64)
	a = m.M
	if X == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n != aJ {
		G = W
		goto h
	}
	r = b + 52
	Y = 1
	Z = 4
	aK = m.G0
	j = aK - 16
	m.G0 = j
	C = Y + n
	if uint32(Y) <= uint32(C) {
		goto K
	}
	aa = 0
	Fn257(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = n
	s = base.B2i32(aR == 0)
	f = aS
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(G+B))) = X
	ad = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	n = ad
	B = B + 4
	W = G
	goto I
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	G = aQ
	goto h
K:
	D = 4
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = ab << 1
	if uint32(C) < uint32(ac) {
		goto M
	}
	E = C
N:
	if uint32(E) < uint32(D) {
		goto O
	}
	F = E
P:
	Fn259(m, j+D, ab, aL, F, Z, Z)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aM != 1 {
		goto Q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	E = ac
	goto N
O:
	F = D
	goto P
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aP
	m.G0 = j + 16
	goto L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	k = m.Env.PyList_New(m, e)
	a = m.M
	if k == 0 {
		goto D
	}
	if e == 0 {
		u = f
		goto R
	}
	ai = 0
	t = ai
	o = ai
S:
	if e<<2 == o {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f+o)))
	*(*int32)(unsafe.Add(a, uint32(aV+o))) = aW
	aj = o + 4
	ak = t + 1
	if e != ak {
		t = ak
		o = aj
		goto S
	}
	u = f + aj
R:
	J = f + e<<2
	if u == J {
		goto c
	}
	h = b + 104
	K = f + e<<2 - u + -4
	v = u
T:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	al = m.Env.PyList_Append(m, k, w)
	a = m.M
	if -1 < al {
		goto i
	}
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto U
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[11])))
	if aZ == 2 {
		goto V
	}
	Fn187(m, b+143)
	a = m.M
V:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[12])))
	if aY == a1 {
		goto G
	}
	am = 0
	a2 = m.G0
	an = 48
	d = a2 - an
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(am)
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a3)
	Fn3039(m, d+36, d+47)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = bj
	m.G0 = d + an
	bk = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
i:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	L = v + 4
	if al < 0 {
		goto k
	}
	if L != J {
		K = K + -4
		v = L
		goto T
	}
	goto c
k:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if J == L {
		goto W
	}
	N = v + 4
	as = int32(uint32(K) >> 2)
X:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	av = as + -1
	if av != 0 {
		N = N + 4
		as = av
		goto X
	}
W:
	if s != 0 {
		goto Y
	}
	m.Env.Free(m, f)
	a = m.M
Y:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	ay = 1
	goto g
U:
	Fn189(m, b+64)
	a = m.M
	goto i
	goto k
}
func Fn2610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, b, bd, c, f, V, W, X, be, ax, bf, bg, y, Y, g, bh int32
	var bi, ay, G, H, q, h, bj, bk, az, aA, bl, bm, bn, bo, aB, aC int32
	var bp, bq, z, A, br, bs, bt, bu, Z, aa, bv, aD, bw, bx, B, ab int32
	var i, by, bz, aE, I, J, r, j, bA, bB, aF, aG, bC, bD, bE, bF int32
	var aH, aI, bG, bH, C, D, bI, bJ, bK, bL, k, bM, K, ac, ad, bN int32
	var bO, bP, bQ, bR, aJ, bS, bT, bU, bV, aK, l, aL, aM, bW, s, E int32
	var aN, ae, aO, bX, aP, bY, L, F, bZ, t, aQ, af, b0, b1, d, u int32
	var b2, b3, v, ag, N, aR, b4, n, ah, aS, aT, b5, aU, aV, ai, aj int32
	var b6, b7, b8, b9, ca, cb, cc, cd, O, P, ak, al, am, Q, R, S int32
	var T, ce, o, an, aW, aX, cf, aY, aZ, ao, ap, cg, ch, ci, cj, ck int32
	var aq, cl, a0, ar, a1, cm, as, e, w, a2, x, cn, a3, co, U, a4 int32
	var cp, p, at, a5, a6, cq, a7, a8, au, av, cr, cs, ct, cu, cv, a9 int32
	var aw, ba, bb, cw int32
	var cx, cy int64
	_, _ = bq, bH
	bc = m.G0
	b = bc - 64
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if bd == -1 {
		goto x
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(f) < uint32(V) {
		goto y
	}
	if f != V {
		goto l
	}
k:
	Z = 24
	aa = 20
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if bv != 1 {
		C = Z
		D = aa
		goto b
	}
	aD = b + 16
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bw != 1 {
		goto z
	}
	aE = l1 + 4
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(r) < uint32(j) {
		goto c
	}
	if uint32(I) < uint32(r) {
		goto c
	}
	if j == I {
		goto m
	}
	if j == 0 {
		goto B
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(J+j))))
	if bA <= -65 {
		goto c
	}
B:
	if r == I {
		goto m
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(J+r))))
	if bB <= -65 {
		goto c
	}
m:
	aF = r - j
	aG = J + j
C:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aD))) = aG
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bD != 1 {
		C = Z
		D = aa
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if bF != 47 {
		C = Z
		D = aa
		goto b
	}
	aH = 80
	aI = 76
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bG == 3 {
		C = aH
		D = aI
		goto b
	}
	bH = Fn570(m, l1+72, l1)
	a = m.M
	C = aH
	D = aI
b:
	bI = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	Fn2585(m, b+52, bI, bJ, l1)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK == -1 {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL
	cx = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
E:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	switch f + -2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		aK = ad
	}
J:
	l = aK
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if aL != 0 {
		goto K
	}
	as = 1
	e = ad
L:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = f + 3
	if x == 0 {
		goto n
	}
	if uint32(x) < uint32(w) {
		goto M
	}
	if w != x {
		goto o
	}
n:
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e) <= uint32(co-w) {
		a9 = a2
		goto p
	}
	U = b + 24
	a4 = 1
	cp = m.G0
	p = cp - 16
	m.G0 = p
	at = e + w
	if uint32(e) <= uint32(at) {
		goto N
	}
	a5 = 0
	Fn257(m, a5, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 64
	return
l:
	bu = m.G1
	Fn2785(m, c, V, 0, f, bu+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if -65 < bt {
		goto k
	}
	goto l
x:
	W = 24
	X = 20
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if be != 1 {
		z = W
		A = X
		goto d
	}
	ax = b + 8
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bf != 1 {
		goto O
	}
	ay = l1 + 4
P:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(q) < uint32(h) {
		goto e
	}
	if uint32(G) < uint32(q) {
		goto e
	}
	if h == G {
		goto q
	}
	if h == 0 {
		goto Q
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(H+h))))
	if bj <= -65 {
		goto e
	}
Q:
	if q == G {
		goto q
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(H+q))))
	if bk <= -65 {
		goto e
	}
q:
	az = q - h
	aA = H + h
R:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ax))) = aA
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bm != 1 {
		z = W
		A = X
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo != 47 {
		z = W
		A = X
		goto d
	}
	aB = 80
	aC = 76
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bp == 3 {
		z = aB
		A = aC
		goto d
	}
	bq = Fn570(m, l1+72, l1)
	a = m.M
	z = aB
	A = aC
d:
	br = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	Fn2585(m, l0, br, bs, l1)
	a = m.M
	goto g
e:
	bl = m.G1
	Fn258(m, H, G, h, q, bl+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bg != 0 {
		ay = l1 + 12
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if g == 0 {
		goto h
	}
	if uint32(g) < uint32(y) {
		goto S
	}
	if y == g {
		goto h
	}
T:
	bi = m.G1
	Fn258(m, Y, y, g, y, bi+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = y - g
	aA = Y + g
	goto R
S:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(Y+g))))
	if bh < -64 {
		goto T
	}
	goto h
c:
	bC = m.G1
	Fn258(m, J, I, j, r, bC+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx != 0 {
		aE = l1 + 12
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if i == 0 {
		goto i
	}
	if uint32(i) < uint32(B) {
		goto U
	}
	if B == i {
		goto i
	}
V:
	bz = m.G1
	Fn258(m, ab, B, i, B, bz+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = B - i
	aG = ab + i
	goto C
U:
	by = int32(*(*int8)(unsafe.Add(a, uint32(ab+i))))
	if by < -64 {
		goto V
	}
	goto i
W:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = cm
	e = ar
	goto L
X:
	Fn194(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		goto Y
	}
	ac = 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	goto E
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = m.Env.Malloc(m, k)
	a = m.M
	if K == 0 {
		goto X
	}
	if k == 0 {
		ac = K
		goto r
	}
	base.MemoryCopy(m, K, bM, k)
	ac = K
	goto r
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = base.B2i32(bV == 1701603686)
	goto J
G:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aJ = c + 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if (bR^29559|(bS^115))&65535 != 0 {
		goto aa
	}
	l = 1
	goto a
F:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = base.B2i32(bQ == 29559)
	goto a
I:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	l = base.B2i32(bO^1886680168|(bP^115) == 0)
	goto a
H:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN != 1886680168 {
		goto Z
	}
	l = 1
	goto a
aa:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	l = base.B2i32((bT^29798|(bU^112))&65535 == 0)
	goto a
K:
	aM = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	s = bW
	E = aM
	aN = aL * 72
	ae = 1
ab:
	aO = s + 20
	bX = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = s + 24
	bY = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn2585(m, b+52, bX, bY, s)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s+32)))
	if t == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	af = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(t) < uint32(af) {
		goto ac
	}
	if t != af {
		goto t
	}
s:
	d = t + 3
	u = L + (aM - l)
	if uint32(L) < uint32(u) {
		goto f
	}
	if uint32(u) < uint32(d) {
		goto f
	}
	if d == L {
		goto u
	}
	if d == 0 {
		goto ad
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(F+d))))
	if b2 <= -65 {
		goto f
	}
ad:
	if l == 0 {
		goto u
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(F+u))))
	if b3 <= -65 {
		goto f
	}
u:
	v = u - d
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(v) <= uint32(ag-E) {
		goto ae
	}
	N = b + 40
	aR = 1
	b4 = m.G0
	n = b4 - 16
	m.G0 = n
	ah = v + E
	if uint32(v) <= uint32(ah) {
		goto af
	}
	aS = 0
	Fn257(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b1 = m.G1
	Fn2785(m, aQ, af, 0, t, b1+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(aQ+t))))
	if -65 < b0 {
		goto s
	}
	goto t
j:
	R = al + v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	if Q != R {
		aq = am
		goto v
	}
	S = b + 40
	T = 1
	ce = m.G0
	o = ce - 16
	m.G0 = o
	an = T + Q
	if uint32(T) <= uint32(an) {
		goto ag
	}
	aW = 0
	Fn257(m, aW, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if v == 0 {
		al = O
		am = P
		Q = ak
		goto j
	}
	base.MemoryCopy(m, P+O, F+d, v)
	al = O
	am = P
	Q = ak
	goto j
ae:
	if u == d {
		al = E
		am = ae
		Q = ag
		goto j
	}
	O = E
	P = ae
	ak = ag
	goto w
f:
	cd = m.G1
	Fn2785(m, F, L, d, u, cd+498752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O = cc
	P = cb
	ak = ca
	goto w
af:
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aU = 8
	aV = aT << 1
	if uint32(ah) < uint32(aV) {
		goto ai
	}
	ai = ah
aj:
	if uint32(ai) < uint32(aU) {
		goto ak
	}
	aj = ai
al:
	Fn259(m, n+4, aT, b5, aj, aR, aR)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b6 != 1 {
		goto am
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, b7, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ai = aV
	goto aj
ak:
	aj = aU
	goto al
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b9
	m.G0 = n + 16
	goto ah
v:
	cl = 44
	*(*uint8)(unsafe.Add(a, uint32(aq+R))) = uint8(cl)
	a0 = 1
	ar = R + a0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	if bZ < a0 {
		goto an
	}
	m.Env.Free(m, F)
	a = m.M
an:
	a1 = aN + -72
	if a1 == 0 {
		goto W
	}
	s = s + 72
	E = ar
	aN = a1
	ae = aq
	goto ab
ao:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = ck
	goto v
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	cf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aY = 8
	aZ = aX << 1
	if uint32(an) < uint32(aZ) {
		goto ap
	}
	ao = an
aq:
	if uint32(ao) < uint32(aY) {
		goto ar
	}
	ap = ao
as:
	Fn259(m, o+4, aX, cf, ap, T, T)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cg != 1 {
		goto at
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, ch, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ao = aZ
	goto aq
ar:
	ap = aY
	goto as
at:
	cj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cj
	m.G0 = o + 16
	goto ao
o:
	a3 = m.G1
	Fn217(m, a3+476056, 89, a3+498768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(a2+x))))
	if -65 < cn {
		goto n
	}
	goto o
p:
	aw = a9 + x
	ba = w - x
	if ba == 0 {
		goto au
	}
	base.MemoryCopy(m, aw+e, aw, ba)
au:
	if e == 0 {
		goto av
	}
	base.MemoryCopy(m, aw, as, e)
av:
	bb = w + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cw == 0 {
		goto g
	}
	m.Env.Free(m, as)
	a = m.M
	goto g
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = cv
	goto p
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a7 = 8
	a8 = a6 << 1
	if uint32(at) < uint32(a8) {
		goto ax
	}
	au = at
ay:
	if uint32(au) < uint32(a7) {
		goto az
	}
	av = au
aA:
	Fn259(m, p+4, a6, cq, av, a4, a4)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cr != 1 {
		goto aB
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, cs, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	au = a8
	goto ay
az:
	av = a7
	goto aA
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cu
	m.G0 = p + 16
	goto aw
}
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bh, b, bi, aj, bj, bk, ak, E, bl, al, F, t, bm, bn, bo, bp int32
	var bq, q, P, am, br, an, Q, ao, bs, bt, bu, bv, ap, bw, aq, w int32
	var bx, x, ar, G, R, S, H, as, d, c, e, y, at, I, by, bz int32
	var bA, au, f, bB, bC, z, av, bD, bE, aw, g, bF, bG, bH, bI, ax int32
	var h, bJ, bK, ay, az, aA, aB, bL, i, bM, bN, j, bO, bP, bQ, aC int32
	var T, U, aD, J, V, bR, aE, bS, r, W, aF, X, aG, bT, aH, Y int32
	var Z, bU, bV, bW, bX, bY, A, B, aI, aJ, aa, aK, aL, ab, aM, aN int32
	var ac, bZ, aO, aP, K, C, u, aQ, b0, aR, b1, b2, ad, b3, aS, b4 int32
	var b5, b6, b7, s, ae, aT, b8, aU, af, aV, b9, ca, cb, cc, cd, ag int32
	var ce, L, D, N, v, ah, ai, aW, cf, cg, aX, k, ch, ci, O, aY int32
	var aZ, a0, a1, cj, l, ck, cl, cm, a2, n, cn, co, cp, cq, a3, o int32
	var cr, cs, ct, cu, a4, p, cv, cw, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	bh = m.G0
	b = bh - 48
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(aj) <= uint32(l1) {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+l1*20)))
	if uint32(bk+-3) < 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(ak) <= uint32(l1) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	al = bl + l1<<2
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	t = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(t) <= uint32(F) {
		goto m
	}
	if uint32(E) <= uint32(F) {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+F<<2)))
	if bn == l1 {
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if uint32(E) <= uint32(t) {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(bo+t<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = t + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = t
d:
	m.G0 = b + 48
	return
i:
	a5 = m.G1
	Fn217(m, a5+208571, 69, a5+532656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ct = m.G1
	cu = m.G0
	a4 = 32
	p = cu - a4
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l1
	cv = m.G2
	bg = base.I64_extend_i32_u(cv+a4) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bg | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bg | base.I64_extend_i32_u(p+12)
	cw = m.G1
	Fn217(m, cw+1375, p+16, ct+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cp = m.G1
	cq = m.G0
	a3 = 32
	o = cq - a3
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l1
	cr = m.G2
	bf = base.I64_extend_i32_u(cr+a3) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bf | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bf | base.I64_extend_i32_u(o+12)
	cs = m.G1
	Fn217(m, cs+1375, o+16, cp+531528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cl = m.G1
	cm = m.G0
	a2 = 32
	n = cm - a2
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	cn = m.G2
	be = base.I64_extend_i32_u(cn+a2) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = be | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = be | base.I64_extend_i32_u(n+12)
	co = m.G1
	Fn217(m, co+1375, n+16, cl+531544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	aY = m.G2
	bc = 32
	aZ = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aY+359)<<(uint(bc)%64) | base.I64_extend_i32_u(b+aZ)
	bd = base.I64_extend_i32_u(aY+39) << (uint(bc) % 64)
	a0 = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd | base.I64_extend_i32_u(b+a0)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd | base.I64_extend_i32_u(b+16)
	a1 = m.G1
	cj = m.G0
	l = cj - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a1 + 1936
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a1 + 531480
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + aZ
	Fn2772(m, l+a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp != 0 {
		goto e
	}
	bq = m.G0
	q = bq - 16
	m.G0 = q
	P = 4
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = am << 1
	if uint32(P) < uint32(an) {
		goto p
	}
	Q = P
q:
	ao = 4
	Fn3157(m, q+P, am, br, Q, ao, ao)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bs != 1 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l1
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ar = 1
	G = bw
	R = ap
s:
	S = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S
	H = *(*int32)(unsafe.Add(a, uint32(R+S<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if uint32(x) <= uint32(H) {
		aW = H
		goto f
	}
	if uint32(w) < uint32(G) {
		goto t
	}
	as = w
u:
	d = H
	c = S
	e = G
	y = R
v:
	at = bx + d<<2
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(e) <= uint32(I) {
		goto w
	}
	if uint32(w) <= uint32(I) {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq+I<<2)))
	if by == d {
		O = e
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == as {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aq+e<<2))) = d
	if uint32(d) < uint32(x) {
		goto z
	}
	bz = m.G1
	bA = m.G0
	au = 32
	f = bA - au
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	bB = m.G2
	a6 = base.I64_extend_i32_u(bB+au) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a6 | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a6 | base.I64_extend_i32_u(f+12)
	bC = m.G1
	Fn217(m, bC+1375, f+16, bz+531496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto e
p:
	Q = an
	goto q
r:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bv
	m.G0 = q + 16
	goto A
a:
	if c != 0 {
		ar = c
		G = O
		R = y
		goto s
	}
	goto d
f:
	cf = m.G1
	cg = m.G0
	aX = 32
	k = cg - aX
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aW
	ch = m.G2
	bb = base.I64_extend_i32_u(ch+aX) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bb | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bb | base.I64_extend_i32_u(k+12)
	ci = m.G1
	Fn217(m, ci+1375, k+16, cf+531528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	as = G
	goto u
B:
	aW = v
	goto f
C:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	j = bN + d*20
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bO {
	default:
		O = z
		goto a
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	ay = m.G2
	a9 = 32
	az = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ay+359)<<(uint(a9)%64) | base.I64_extend_i32_u(b+az)
	ba = base.I64_extend_i32_u(ay+39) << (uint(a9) % 64)
	aA = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba | base.I64_extend_i32_u(b+aA)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba | base.I64_extend_i32_u(b+16)
	aB = m.G1
	bL = m.G0
	i = bL - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB + 1936
	bM = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aB + 531480
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + az
	Fn2772(m, i+aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bH = m.G1
	bI = m.G0
	ax = 32
	h = bI - ax
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	bJ = m.G2
	a8 = base.I64_extend_i32_u(bJ+ax) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a8 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a8 | base.I64_extend_i32_u(h+12)
	bK = m.G1
	Fn217(m, bK+1375, h+16, bH+531544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	z = e + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = z
	av = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(d) < uint32(av) {
		goto C
	}
	bD = m.G1
	bE = m.G0
	aw = 32
	g = bE - aw
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	bF = m.G2
	a7 = base.I64_extend_i32_u(bF+aw) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a7 | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a7 | base.I64_extend_i32_u(g+12)
	bG = m.G1
	Fn217(m, bG+1375, g+16, bD+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if uint32(v) < uint32(x) {
		d = v
		c = ah
		e = z
		y = ai
		goto v
	}
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D
	v = L
	ah = D
	ai = N
	goto c
G:
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = ce
	ah = c
	ai = y
	goto c
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c != b6 {
		ag = y
		goto g
	}
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	ae = 4
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aU = aT << 1
	if uint32(ae) < uint32(aU) {
		goto H
	}
	af = ae
I:
	aV = 4
	Fn3157(m, s+ae, aT, b8, af, aV, aV)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if b9 != 1 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, ca, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aC == 0 {
		O = z
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = 2
	J = aC << (uint(aD) % 32)
	V = int32(uint32(J+-4) >> (uint(aD) % 32))
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(V) <= uint32(bR-c) {
		A = c
		goto h
	}
	aE = 4
	bS = m.G0
	r = bS - 16
	m.G0 = r
	W = V + c
	if uint32(V) <= uint32(W) {
		goto K
	}
	aF = 0
	Fn257(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bP&l2 == 0 {
		O = z
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = bQ
	ah = c
	ai = y
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if J == 4 {
		L = U
		D = A
		N = B
		goto b
	}
	aI = T + J
	aJ = J + -8
	aa = (int32(uint32(aJ)>>2) + 1) & 3
	if aa == 0 {
		aP = aI
		K = A
		goto L
	}
	aK = 2
	aL = aI
	ab = B + A<<(uint(aK)%32)
	aM = aa << (uint(aK) % 32)
M:
	aN = -4
	ac = aL + aN
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	aO = aM + aN
	if aO != 0 {
		aL = ac
		ab = ab + 4
		aM = aO
		goto M
	}
	aP = ac
	K = A + aa
L:
	if uint32(aJ) < 12 {
		L = U
		D = K
		N = B
		goto b
	}
	C = aP
	u = B + K<<2
	aQ = K
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	aR = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(C+-8)))
	*(*int32)(unsafe.Add(a, uint32(u+aR))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(C+-12)))
	*(*int32)(unsafe.Add(a, uint32(u+8))) = b2
	ad = C + -16
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = b3
	aS = aQ + aR
	if ad != T+4 {
		C = ad
		u = u + 16
		aQ = aS
		goto N
	}
	L = U
	D = aS
	N = B
	goto b
O:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = bY
	goto h
K:
	X = 4
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = aG << 1
	if uint32(W) < uint32(aH) {
		goto P
	}
	Y = W
Q:
	if uint32(Y) < uint32(X) {
		goto R
	}
	Z = Y
S:
	Fn3157(m, r+X, aG, bT, Z, aE, aE)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bU != 1 {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, bV, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Y = aH
	goto Q
R:
	Z = X
	goto S
T:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bX
	m.G0 = r + 16
	goto O
g:
	*(*int32)(unsafe.Add(a, uint32(ag+c<<2))) = b4
	L = b5
	D = c + 1
	N = ag
	goto b
U:
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = cd
	goto g
H:
	af = aU
	goto I
J:
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cc
	m.G0 = s + 16
	goto U
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, c, ai, aj, A, B, ak, d, j, k, C, al, am, D, an int32
	var E, q, f, ao, l, r, F, G, s, H, I, J, ap, aq, ar, t int32
	var n, as, g, u, K, at, L, v, au, av, aw, ax, ay, N, O, h int32
	var az, P, Q, R, S, aA, e, T, aB, U, V, aC, W, w, X, Y int32
	var i, aD, o, x, Z, aE, aF, p, aG, aH, aa, aI, y, ab, ac, aJ int32
	var ad, ae, z, af, ag, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	ah = m.G0
	b = ah - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aL
	ai = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = ak + B*112
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	switch C + 2 {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+80))
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = *(*int32)(unsafe.Add(a, uint32(d)+40))
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aM = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		r = 1
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.Env.Malloc(m, f)
	a = m.M
	if l == 0 {
		goto m
	}
	if f == 0 {
		r = l
		goto e
	}
	base.MemoryCopy(m, l, ao, f)
	r = l
e:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	if q < 0 {
		goto n
	}
	F = 1
o:
	switch F {
	case 0:
		goto c
	case 1:
		goto p
	default:
	}
	if E == 0 {
		goto c
	}
	G = an
q:
	m.Env.Free(m, G)
	a = m.M
c:
	Fn3206(m, D)
	a = m.M
	m.Env.Free(m, D)
	a = m.M
	if j == 0 {
		goto r
	}
	s = k
	H = j
s:
	Fn3206(m, s)
	a = m.M
	I = H + -1
	if I != 0 {
		s = s + 8
		H = I
		goto s
	}
r:
	if C == 0 {
		goto t
	}
	m.Env.Free(m, k)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto u
	}
	z = ad
	af = ae
v:
	Fn3206(m, z)
	a = m.M
	ag = af + -1
	if ag != 0 {
		z = z + 8
		af = ag
		goto v
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK == 0 {
		goto a
	}
	m.Env.Free(m, ad)
	a = m.M
a:
	m.G0 = b + 144
	return
b:
	Fn3206(m, V)
	a = m.M
	m.Env.Free(m, V)
	a = m.M
	Fn3206(m, b+24)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI + 1
	if X == 0 {
		goto w
	}
	y = Y
	ab = X
x:
	Fn3206(m, y)
	a = m.M
	ac = ab + -1
	if ac != 0 {
		y = y + 8
		ab = ac
		goto x
	}
w:
	if T == 0 {
		goto a
	}
	m.Env.Free(m, Y)
	a = m.M
	goto a
f:
	m.Env.Free(m, aa)
	a = m.M
	goto b
y:
	if W == 0 {
		goto b
	}
	aa = aC
	goto f
z:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2748(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = m.G1
	aF = m.G0
	p = aF - 16
	m.G0 = p
	aG = m.G2
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aG+69)<<32 | base.I64_extend_i32_u(p+15)
	aH = m.G1
	Fn217(m, aH+3861, p, aE+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R == 0 {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = aA + S*112
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	switch T + 2 {
	case 0:
		goto h
	case 1:
		goto B
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+44))
	W = *(*int32)(unsafe.Add(a, uint32(e)+40))
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		x = 1
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.Env.Malloc(m, i)
	a = m.M
	if o == 0 {
		goto z
	}
	if i == 0 {
		x = o
		goto i
	}
	base.MemoryCopy(m, o, aD, i)
	x = o
i:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	if w < 0 {
		goto C
	}
	Z = 1
D:
	switch Z {
	case 0:
		goto b
	case 1:
		goto E
	default:
		goto y
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	aS = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aT
	J = c + 80
	aU = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aU
	ap = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	Fn3772(m, b+8, l2)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t != k {
		N = j
		goto j
	}
	n = b + 84
	as = m.G0
	g = as - 16
	m.G0 = g
	u = 4
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = K << 1
	if uint32(u) < uint32(L) {
		goto F
	}
	v = u
G:
	Fn3691(m, g+u, K, at, v, 4, 8)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au != 1 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3772(m, b, l2)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	P = al
	Q = am
	goto g
p:
	if q == 0 {
		goto c
	}
	G = E
	goto q
n:
	F = q ^ -2147483648
	goto o
j:
	O = N + t<<3
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 1
	h = m.Env.Malloc(m, int32(36))
	a = m.M
	if h == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = az
	aV = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(h))) = aY
	P = h
	Q = 10
	goto g
I:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	N = ay
	goto j
F:
	v = L
	goto G
H:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ax
	m.G0 = g + 16
	goto I
B:
	U = m.G1
	Fn217(m, U+211340, 81, U+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB + 1
	goto a
E:
	if w == 0 {
		goto b
	}
	aa = W
	goto f
C:
	Z = w ^ -2147483648
	goto D
}
func Fn3305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, B, C, D, E, F, p, G, q, H, I, J, e, K, L int32
	var i, N, O, r, P, s, Q, f, j, R, t, g, S, T, U, am int32
	var V, an, ao, k, W, X, u, Y, v, Z, ap, aq, ar, aa, l, ab int32
	var ac, ad, ae, w, af, x, ag, ah, ai, n, as, at, au, h, c, av int32
	var aw, o, ax, d, y, aj, ay, ak, z, az, aA, aB, aC, aD, A, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd int64
	al = m.G0
	b = al - 128
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch B {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4, 5, 7, 8:
		goto b
	case 6:
		goto j
	}
	C = l0 + 256
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if E == 0 {
		goto k
	}
	F = E + -1
	m.Env.X__ashlti3(m, b+16, int64(1), int64(0), F&127)
	a = m.M
	p = C + int32(uint32(F&128)>>3)
	aF = *(*int64)(unsafe.Add(a, uint32(p)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = aF | aG
	G = p + 8
	aH = *(*int64)(unsafe.Add(a, uint32(G)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(G))) = aH | aI
k:
	m.Env.X__ashlti3(m, b, int64(1), int64(0), D&127)
	a = m.M
	q = C + int32(uint32(D&128)>>3)
	aJ = *(*int64)(unsafe.Add(a, uint32(q)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aJ | aK
	H = q + 8
	aL = *(*int64)(unsafe.Add(a, uint32(H)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = aL | aM
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	h = 0
	c = au
a:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = av + h
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if c != aw {
		goto e
	}
	o = l0 + 312
	ax = m.G0
	d = ax - 16
	m.G0 = d
	y = 4
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = aj << 1
	if uint32(y) < uint32(ak) {
		goto l
	}
	z = y
m:
	Fn3157(m, d+y, aj, ay, z, 4, 20)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az != 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch B {
	default:
		h = 0
		c = n
		goto a
	case 1:
		goto o
	case 2:
		goto p
	case 4:
		goto q
	}
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = l0 + 256
	l = ar + 5
	ab = I << 3
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	if ad == 0 {
		goto t
	}
	ae = ad + -1
	m.Env.X__ashlti3(m, b+48, int64(1), int64(0), ae&127)
	a = m.M
	w = aa + int32(uint32(ae&128)>>3)
	a4 = *(*int64)(unsafe.Add(a, uint32(w)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(w))) = a4 | a5
	af = w + 8
	a6 = *(*int64)(unsafe.Add(a, uint32(af)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(af))) = a6 | a7
t:
	m.Env.X__ashlti3(m, b+32, int64(1), int64(0), ac&127)
	a = m.M
	x = aa + int32(uint32(ac&128)>>3)
	a8 = *(*int64)(unsafe.Add(a, uint32(x)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(x))) = a8 | a9
	ag = 8
	ah = x + ag
	ba = *(*int64)(unsafe.Add(a, uint32(ah)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ah))) = ba | bb
	ai = ab + -8
	if ai != 0 {
		l = l + ag
		ab = ai
		goto s
	}
	goto b
j:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(aq)
	goto d
i:
	e = l0 + 256
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = base.I32_ctz(K)
	if uint32(L+-6) < 12 {
		goto u
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	N = int32(1) << (uint(L) % 32)
	if N&3 != 0 {
		goto c
	}
	if N&12 == 0 {
		goto v
	}
	if i&255 == 0 {
		goto w
	}
	O = i + -1
	m.Env.X__ashlti3(m, b+80, int64(1), int64(0), O&127)
	a = m.M
	r = e + int32(uint32(O&128)>>3)
	aN = *(*int64)(unsafe.Add(a, uint32(r)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(r))) = aN | aO
	P = r + 8
	aP = *(*int64)(unsafe.Add(a, uint32(P)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(P))) = aP | aQ
w:
	m.Env.X__ashlti3(m, b+64, int64(1), int64(0), i&127)
	a = m.M
	s = e + int32(uint32(i&128)>>3)
	aR = *(*int64)(unsafe.Add(a, uint32(s)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(s))) = aR | aS
	Q = s + 8
	aT = *(*int64)(unsafe.Add(a, uint32(Q)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(Q))) = aT | aU
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = ap | K
	goto b
h:
	J = m.G1
	Fn217(m, J+211340, 81, J+528888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 0 {
		goto r
	}
	goto d
u:
	f = 0
x:
	j = f & 65535
	R = 255
	if uint32(R) < uint32(j) {
		goto y
	}
	t = R
z:
	g = j
A:
	if t != g {
		goto B
	}
	if uint32(f&65535) < 256 {
		k = 255
		W = t + 1
		goto f
	}
	S = m.G1
	Fn217(m, S+207424, 55, S+529240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aV = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aV | 13824
	goto c
y:
	t = j
	goto z
f:
	if f&65535 == 0 {
		goto C
	}
	X = f + -1
	m.Env.X__ashlti3(m, b+112, int64(1), int64(0), X&127)
	a = m.M
	u = e + int32(uint32(X&128)>>3)
	aW = *(*int64)(unsafe.Add(a, uint32(u)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(u))) = aW | aX
	Y = u + 8
	aY = *(*int64)(unsafe.Add(a, uint32(Y)))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(Y))) = aY | aZ
C:
	m.Env.X__ashlti3(m, b+96, int64(1), int64(0), k&127)
	a = m.M
	v = e + int32(uint32(k&128)>>3)
	a0 = *(*int64)(unsafe.Add(a, uint32(v)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(v))) = a0 | a1
	Z = v + 8
	a2 = *(*int64)(unsafe.Add(a, uint32(Z)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(Z))) = a2 | a3
	if uint32(k&65535) < 255 {
		f = W
		goto x
	}
	goto c
D:
	k = g
	W = U
	goto f
B:
	T = 1
	U = g + T
	am = m.G1
	V = am + 207168
	an = int32(*(*uint8)(unsafe.Add(a, uint32(V+j))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(V+g+T))))
	if an == ao {
		g = U
		goto A
	}
	goto D
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = at << 2
	c = n
	goto a
p:
	h = 1024
	c = n
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = as << 3
	c = n
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = c + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	A = aD + c*20
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(A))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bd
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aE
	m.G0 = b + 128
	return c
l:
	z = ak
	goto m
n:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aC
	m.G0 = d + 16
	goto e
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bu, bv, ae, af, J, ag, n, bw, bx, ah, ai, K, aj, b, ak, c int32
	var L, by, o, bz, al, am, p, an, ao, bA, bB, ap, aq, q, d, bC int32
	var ar, e, bD, as, at, au, av, N, aw, bE, ax, bF, O, ay, bG, r int32
	var bH, bI, az, aA, P, aB, s, bJ, bK, aC, aD, Q, aE, f, aF, g int32
	var R, bL, t, bM, aG, aH, u, aI, aJ, bN, bO, aK, aL, v, h, bP int32
	var aM, i, bQ, aN, aO, S, aP, T, U, aQ, bR, aR, bS, aS, aT, V int32
	var bT, aU, aV, aW, w, aX, bU, j, x, y, bV, bW, aY, aZ, z, a0 int32
	var bX, bY, a1, a2, W, a3, bZ, a4, a5, A, a6, X, b0, b1, a7, a8 int32
	var Y, a9, b2, k, B, C, b3, b4, ba, bb, D, bc, b5, bd, be, E int32
	var bf, Z, b6, b7, bg, bh, aa, bi, b8, l, F, G, b9, ca, bj, bk int32
	var H, bl, cb, bm, bn, I, bo, ab, cc, cd, bp, bq, ac, br, ce, ad int32
	var bs, bt int32
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ae == af {
		goto a
	}
	J = base.B2i32(uint32(ae) < uint32(af))
b:
	if J != 0 {
		goto c
	}
	ag = 6
d:
	n = l0 + ag
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah == ai {
		goto e
	}
	K = base.B2i32(uint32(ah) < uint32(ai))
f:
	aj = 1
	b = l0 + (K^aj)<<(uint(aj)%32)
	if J != 0 {
		goto g
	}
	ak = 4
h:
	c = l0 + ak
	L = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	o = l0 + K<<(uint(L)%32)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(o+L))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al == am {
		goto i
	}
	p = base.B2i32(uint32(al) < uint32(am))
j:
	if p != 0 {
		goto k
	}
	an = c
l:
	ao = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n+ao))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+ao))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ap == aq {
		goto m
	}
	q = base.B2i32(uint32(ap) < uint32(aq))
n:
	if q != 0 {
		goto o
	}
	d = an
p:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if q != 0 {
		goto q
	}
	ar = b
r:
	if p != 0 {
		goto s
	}
	e = ar
t:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p != 0 {
		goto u
	}
	au = o
v:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(av)
	if as == at {
		goto w
	}
	N = base.B2i32(uint32(as) < uint32(at))
x:
	if N != 0 {
		goto y
	}
	aw = e
z:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(bE)
	if N != 0 {
		goto A
	}
	ax = d
B:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bF)
	O = l2 + 6
	if q != 0 {
		goto C
	}
	ay = n
D:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bG)
	r = l0 + 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if az == aA {
		goto E
	}
	P = base.B2i32(uint32(az) < uint32(aA))
F:
	if P != 0 {
		goto G
	}
	aB = 6
H:
	s = r + aB
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aC == aD {
		goto I
	}
	Q = base.B2i32(uint32(aC) < uint32(aD))
J:
	aE = 1
	f = r + (Q^aE)<<(uint(aE)%32)
	if P != 0 {
		goto K
	}
	aF = 4
L:
	g = r + aF
	R = 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g+R))))
	t = r + Q<<(uint(R)%32)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(t+R))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aG == aH {
		goto M
	}
	u = base.B2i32(uint32(aG) < uint32(aH))
N:
	if u != 0 {
		goto O
	}
	aI = g
P:
	aJ = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(s+aJ))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f+aJ))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aK == aL {
		goto Q
	}
	v = base.B2i32(uint32(aK) < uint32(aL))
R:
	if v != 0 {
		goto S
	}
	h = aI
T:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if v != 0 {
		goto U
	}
	aM = f
V:
	if u != 0 {
		goto W
	}
	i = aM
X:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = l2 + 8
	if u != 0 {
		goto Y
	}
	aP = t
Z:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if aN == aO {
		goto aa
	}
	U = base.B2i32(uint32(aN) < uint32(aO))
ab:
	if U != 0 {
		goto ac
	}
	aQ = i
ad:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	*(*uint16)(unsafe.Add(a, uint32(l2+10))) = uint16(bR)
	if U != 0 {
		goto ae
	}
	aR = h
af:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	*(*uint16)(unsafe.Add(a, uint32(l2+12))) = uint16(bS)
	aS = l2 + 14
	if v != 0 {
		goto ag
	}
	aT = s
ah:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(V)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	aU = 255
	aV = T & aU
	aW = av & aU
	if aV == aW {
		goto ai
	}
	w = base.B2i32(uint32(aV) < uint32(aW))
aj:
	if w != 0 {
		goto ak
	}
	aX = l2
al:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bU)
	j = 1
	x = S + w<<(uint(j)%32)
	y = l2 + (w^j)<<(uint(j)%32)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(x+j))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(y+j))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aY == aZ {
		goto am
	}
	z = base.B2i32(uint32(aY) < uint32(aZ))
an:
	if z != 0 {
		goto ao
	}
	a0 = y
ap:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bX)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a2 = V & 255
	if a1 == a2 {
		goto aq
	}
	W = base.B2i32(uint32(a2) < uint32(a1))
ar:
	if W != 0 {
		goto as
	}
	a3 = 14
at:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(l2+a3))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+14)) = uint16(bZ)
	a4 = 1
	a5 = W << (uint(a4) % 32)
	A = O - a5
	a6 = a5 + aS
	X = a6 + -2
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+-1))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+a4))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a7 == a8 {
		goto au
	}
	Y = base.B2i32(uint32(a7) < uint32(a8))
av:
	if Y != 0 {
		goto aw
	}
	a9 = X
ax:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(b2)
	k = 1
	B = x + z<<(uint(k)%32)
	C = y + (z^k)<<(uint(k)%32)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B+k))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(C+k))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ba == bb {
		goto ay
	}
	D = base.B2i32(uint32(ba) < uint32(bb))
az:
	if D != 0 {
		goto aA
	}
	bc = C
aB:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(b5)
	bd = 1
	be = Y << (uint(bd) % 32)
	E = A - be
	bf = be + X
	Z = bf + -2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+-1))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(E+bd))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bg == bh {
		goto aC
	}
	aa = base.B2i32(uint32(bg) < uint32(bh))
aD:
	if aa != 0 {
		goto aE
	}
	bi = Z
aF:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(b8)
	l = 1
	F = B + D<<(uint(l)%32)
	G = C + (D^l)<<(uint(l)%32)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F+l))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(G+l))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bj == bk {
		goto aG
	}
	H = base.B2i32(uint32(bj) < uint32(bk))
aH:
	if H != 0 {
		goto aI
	}
	bl = G
aJ:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(cb)
	bm = 1
	bn = aa << (uint(bm) % 32)
	I = E - bn
	bo = bn + Z
	ab = bo + -2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(bo+-1))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(I+bm))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bp == bq {
		goto aK
	}
	ac = base.B2i32(uint32(bp) < uint32(bq))
aL:
	if ac != 0 {
		goto aM
	}
	br = ab
aN:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(ce)
	ad = 1
	bs = ac << (uint(ad) % 32)
	if G+(H^ad)<<(uint(ad)%32) != I-bs+2 {
		goto aO
	}
	if F+H<<1 == bs+ab {
		goto aP
	}
aO:
	bt = m.G1
	Fn217(m, bt+84110, 153, bt+522416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = base.B2i32(uint32(bu) < uint32(bv))
	goto b
c:
	ag = 4
	goto d
e:
	K = base.B2i32(uint32(bw) < uint32(bx))
	goto f
g:
	ak = 6
	goto h
i:
	p = base.B2i32(uint32(by) < uint32(bz))
	goto j
k:
	an = b
	goto l
m:
	q = base.B2i32(uint32(bA) < uint32(bB))
	goto n
o:
	d = n
	goto p
q:
	ar = c
	goto r
s:
	e = o
	goto t
u:
	au = c
	goto v
w:
	N = base.B2i32(uint32(bC) < uint32(bD))
	goto x
y:
	aw = d
	goto z
A:
	ax = e
	goto B
C:
	ay = b
	goto D
E:
	P = base.B2i32(uint32(bH) < uint32(bI))
	goto F
G:
	aB = 4
	goto H
I:
	Q = base.B2i32(uint32(bJ) < uint32(bK))
	goto J
K:
	aF = 6
	goto L
M:
	u = base.B2i32(uint32(bL) < uint32(bM))
	goto N
O:
	aI = f
	goto P
Q:
	v = base.B2i32(uint32(bN) < uint32(bO))
	goto R
S:
	h = s
	goto T
U:
	aM = g
	goto V
W:
	i = t
	goto X
Y:
	aP = g
	goto Z
aa:
	U = base.B2i32(uint32(bP) < uint32(bQ))
	goto ab
ac:
	aQ = h
	goto ad
ae:
	aR = i
	goto af
ag:
	aT = f
	goto ah
ai:
	w = base.B2i32(uint32(int32(uint32(T)>>8)) < uint32(bT))
	goto aj
ak:
	aX = S
	goto al
am:
	z = base.B2i32(uint32(bV) < uint32(bW))
	goto an
ao:
	a0 = x
	goto ap
aq:
	W = base.B2i32(uint32(int32(uint32(V)>>8)) < uint32(bY))
	goto ar
as:
	a3 = 6
	goto at
au:
	Y = base.B2i32(uint32(b0) < uint32(b1))
	goto av
aw:
	a9 = A
	goto ax
ay:
	D = base.B2i32(uint32(b3) < uint32(b4))
	goto az
aA:
	bc = B
	goto aB
aC:
	aa = base.B2i32(uint32(b6) < uint32(b7))
	goto aD
aE:
	bi = E
	goto aF
aG:
	H = base.B2i32(uint32(b9) < uint32(ca))
	goto aH
aI:
	bl = F
	goto aJ
aK:
	ac = base.B2i32(uint32(cc) < uint32(cd))
	goto aL
aM:
	br = I
	goto aN
aP:
	return
}
func Fn3690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var br, bs, Y, Z, G, aa, j, bt, bu, ab, ac, H, b, ad, c, ae int32
	var bv, k, bw, af, ag, l, ah, ai, bx, by, aj, ak, n, d, bz, al int32
	var e, bA, am, an, ao, I, ap, aq, J, ar, o, bB, bC, as, at, K int32
	var au, p, bD, bE, av, aw, L, f, ax, g, ay, bF, q, bG, az, aA int32
	var r, aB, aC, bH, bI, aD, aE, s, h, bJ, aF, i, bK, aG, aH, N int32
	var aI, O, aJ, aK, aL, aM, bL, aN, aO, t, aP, aQ, u, v, aR, bM int32
	var bN, aS, aT, w, aU, bO, aV, aW, P, aX, aY, x, aZ, Q, bP, bQ int32
	var a0, a1, R, a2, a3, y, z, a4, bR, bS, a5, a6, A, a7, a8, B int32
	var a9, S, bT, bU, ba, bb, T, bc, bd, C, D, be, bV, bW, bf, bg int32
	var E, bh, bi, F, bj, U, bX, bY, bk, bl, V, bm, bn, bo, bp int32
	var bq, bZ, b0, b1, W, b2, b3, X, b4, b5, b6, b7, b8, b9, ca, cb int64
	br = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == Z {
		goto a
	}
	G = base.B2i32(uint32(Y) < uint32(Z))
b:
	if G != 0 {
		goto c
	}
	aa = 24
d:
	j = l0 + aa
	bt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == ac {
		goto e
	}
	H = base.B2i32(uint32(ab) < uint32(ac))
f:
	b = l0 + (H^1)<<3
	if G != 0 {
		goto g
	}
	ad = 16
h:
	c = l0 + ad
	ae = 4
	bv = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	k = l0 + H<<3
	bw = *(*int32)(unsafe.Add(a, uint32(k+ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == ag {
		goto i
	}
	l = base.B2i32(uint32(af) < uint32(ag))
j:
	if l != 0 {
		goto k
	}
	ah = c
l:
	ai = 4
	bx = *(*int32)(unsafe.Add(a, uint32(j+ai)))
	by = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == ak {
		goto m
	}
	n = base.B2i32(uint32(aj) < uint32(ak))
n:
	if n != 0 {
		goto o
	}
	d = ah
p:
	bz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n != 0 {
		goto q
	}
	al = b
r:
	if l != 0 {
		goto s
	}
	e = al
t:
	bA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto u
	}
	ao = k
v:
	bq = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bq
	if am == an {
		goto w
	}
	I = base.B2i32(uint32(am) < uint32(an))
x:
	if I != 0 {
		goto y
	}
	ap = e
z:
	bZ = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bZ
	if I != 0 {
		goto A
	}
	aq = d
B:
	b0 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = b0
	J = l2 + 24
	if n != 0 {
		goto C
	}
	ar = j
D:
	b1 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(J))) = b1
	o = l0 + 32
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if as == at {
		goto E
	}
	K = base.B2i32(uint32(as) < uint32(at))
F:
	if K != 0 {
		goto G
	}
	au = 24
H:
	p = o + au
	bD = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if av == aw {
		goto I
	}
	L = base.B2i32(uint32(av) < uint32(aw))
J:
	f = o + (L^1)<<3
	if K != 0 {
		goto K
	}
	ax = 16
L:
	g = o + ax
	ay = 4
	bF = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	q = o + L<<3
	bG = *(*int32)(unsafe.Add(a, uint32(q+ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == aA {
		goto M
	}
	r = base.B2i32(uint32(az) < uint32(aA))
N:
	if r != 0 {
		goto O
	}
	aB = g
P:
	aC = 4
	bH = *(*int32)(unsafe.Add(a, uint32(p+aC)))
	bI = *(*int32)(unsafe.Add(a, uint32(f+aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == aE {
		goto Q
	}
	s = base.B2i32(uint32(aD) < uint32(aE))
R:
	if s != 0 {
		goto S
	}
	h = aB
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if s != 0 {
		goto U
	}
	aF = f
V:
	if r != 0 {
		goto W
	}
	i = aF
X:
	bK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	N = l2 + 32
	if r != 0 {
		goto Y
	}
	aI = q
Z:
	W = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(N))) = W
	if aG == aH {
		goto aa
	}
	O = base.B2i32(uint32(aG) < uint32(aH))
ab:
	if O != 0 {
		goto ac
	}
	aJ = i
ad:
	b2 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b2
	if O != 0 {
		goto ae
	}
	aK = h
af:
	b3 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b3
	aL = l2 + 56
	if s != 0 {
		goto ag
	}
	aM = p
ah:
	X = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = X
	bL = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aN = base.I32_wrap_i64(W)
	aO = base.I32_wrap_i64(bq)
	if aN == aO {
		goto ai
	}
	t = base.B2i32(uint32(aN) < uint32(aO))
aj:
	if t != 0 {
		goto ak
	}
	aP = l2
al:
	b4 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b4
	aQ = 3
	u = N + t<<(uint(aQ)%32)
	v = l2 + (t^1)<<(uint(aQ)%32)
	aR = 4
	bM = *(*int32)(unsafe.Add(a, uint32(u+aR)))
	bN = *(*int32)(unsafe.Add(a, uint32(v+aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if aS == aT {
		goto am
	}
	w = base.B2i32(uint32(aS) < uint32(aT))
an:
	if w != 0 {
		goto ao
	}
	aU = v
ap:
	b5 = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b5
	bO = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	aW = base.I32_wrap_i64(X)
	if aV == aW {
		goto aq
	}
	P = base.B2i32(uint32(aW) < uint32(aV))
ar:
	if P != 0 {
		goto as
	}
	aX = 56
at:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2+aX)))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = b6
	aY = P << 3
	x = J - aY
	aZ = aY + aL
	Q = aZ + -8
	bP = *(*int32)(unsafe.Add(a, uint32(aZ+-4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a0 == a1 {
		goto au
	}
	R = base.B2i32(uint32(a0) < uint32(a1))
av:
	if R != 0 {
		goto aw
	}
	a2 = Q
ax:
	b7 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = b7
	a3 = 3
	y = u + w<<(uint(a3)%32)
	z = v + (w^1)<<(uint(a3)%32)
	a4 = 4
	bR = *(*int32)(unsafe.Add(a, uint32(y+a4)))
	bS = *(*int32)(unsafe.Add(a, uint32(z+a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a5 == a6 {
		goto ay
	}
	A = base.B2i32(uint32(a5) < uint32(a6))
az:
	if A != 0 {
		goto aA
	}
	a7 = z
aB:
	b8 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = b8
	a8 = R << 3
	B = x - a8
	a9 = a8 + Q
	S = a9 + -8
	bT = *(*int32)(unsafe.Add(a, uint32(a9+-4)))
	bU = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if ba == bb {
		goto aC
	}
	T = base.B2i32(uint32(ba) < uint32(bb))
aD:
	if T != 0 {
		goto aE
	}
	bc = S
aF:
	b9 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = b9
	bd = 3
	C = y + A<<(uint(bd)%32)
	D = z + (A^1)<<(uint(bd)%32)
	be = 4
	bV = *(*int32)(unsafe.Add(a, uint32(C+be)))
	bW = *(*int32)(unsafe.Add(a, uint32(D+be)))
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if bf == bg {
		goto aG
	}
	E = base.B2i32(uint32(bf) < uint32(bg))
aH:
	if E != 0 {
		goto aI
	}
	bh = D
aJ:
	ca = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ca
	bi = T << 3
	F = B - bi
	bj = bi + S
	U = bj + -8
	bX = *(*int32)(unsafe.Add(a, uint32(bj+-4)))
	bY = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(U)))
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if bk == bl {
		goto aK
	}
	V = base.B2i32(uint32(bk) < uint32(bl))
aL:
	if V != 0 {
		goto aM
	}
	bm = U
aN:
	cb = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = cb
	bn = 3
	bo = V << (uint(bn) % 32)
	if D+(E^1)<<(uint(bn)%32) != F-bo+8 {
		goto aO
	}
	if C+E<<3 == bo+U {
		goto aP
	}
aO:
	bp = m.G1
	Fn217(m, bp+84110, 153, bp+522416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = base.B2i32(uint32(br) < uint32(bs))
	goto b
c:
	aa = 16
	goto d
e:
	H = base.B2i32(uint32(bt) < uint32(bu))
	goto f
g:
	ad = 24
	goto h
i:
	l = base.B2i32(uint32(bv) < uint32(bw))
	goto j
k:
	ah = b
	goto l
m:
	n = base.B2i32(uint32(bx) < uint32(by))
	goto n
o:
	d = j
	goto p
q:
	al = c
	goto r
s:
	e = k
	goto t
u:
	ao = c
	goto v
w:
	I = base.B2i32(uint32(bz) < uint32(bA))
	goto x
y:
	ap = d
	goto z
A:
	aq = e
	goto B
C:
	ar = b
	goto D
E:
	K = base.B2i32(uint32(bB) < uint32(bC))
	goto F
G:
	au = 16
	goto H
I:
	L = base.B2i32(uint32(bD) < uint32(bE))
	goto J
K:
	ax = 24
	goto L
M:
	r = base.B2i32(uint32(bF) < uint32(bG))
	goto N
O:
	aB = f
	goto P
Q:
	s = base.B2i32(uint32(bH) < uint32(bI))
	goto R
S:
	h = p
	goto T
U:
	aF = g
	goto V
W:
	i = q
	goto X
Y:
	aI = g
	goto Z
aa:
	O = base.B2i32(uint32(bJ) < uint32(bK))
	goto ab
ac:
	aJ = h
	goto ad
ae:
	aK = i
	goto af
ag:
	aM = f
	goto ah
ai:
	t = base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(W)>>32))) < uint32(bL))
	goto aj
ak:
	aP = N
	goto al
am:
	w = base.B2i32(uint32(bM) < uint32(bN))
	goto an
ao:
	aU = u
	goto ap
aq:
	P = base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(X)>>32))) < uint32(bO))
	goto ar
as:
	aX = 24
	goto at
au:
	R = base.B2i32(uint32(bP) < uint32(bQ))
	goto av
aw:
	a2 = x
	goto ax
ay:
	A = base.B2i32(uint32(bR) < uint32(bS))
	goto az
aA:
	a7 = y
	goto aB
aC:
	T = base.B2i32(uint32(bT) < uint32(bU))
	goto aD
aE:
	bc = B
	goto aF
aG:
	E = base.B2i32(uint32(bV) < uint32(bW))
	goto aH
aI:
	bh = C
	goto aJ
aK:
	V = base.B2i32(uint32(bX) < uint32(bY))
	goto aL
aM:
	bm = F
	goto aN
aP:
	return
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, o, e, b, aa, ab, ac, aJ, aK, aL, bH, aM, aN, aO, aP, ad int32
	var aQ, ae, aR, aS, aT, aU, aV, af, ag, ah, t, aW, aX, aY, aZ, J int32
	var K, a0, L, N, a1, u, v, a2, a3, w, x, h, d, ai, aj, O int32
	var ak, P, Q, a4, R, S, a5, y, z, al, am, a6, a7, a8, A, B int32
	var C, c, a9, ba, bb, an, bI, bc, bd, bJ, bK, bL, ao, bM, i, ap int32
	var be, aq, bf, bN, bg, ar, as, bO, bP, bQ, bR, bS, bT, bh, at, bi int32
	var bj, D, au, av, bk, bl, bU, aw, bV, j, ax, bm, ay, bn, bW, bo int32
	var az, aA, bX, bY, bZ, b0, b1, b2, k, p, bp, T, bq, br, aB, aC int32
	var bs, bt, bu, U, aD, V, W, X, f, aE, q, bv, Y, b3, bw, b4 int32
	var l, aF, bx, aG, by, b5, bz, aH, aI, b6, b7, b8, b9, ca, cb, g int32
	var r, n, bA, bB, bC, Z, cc, cd, E, F, G, H, s, I, bD, bE int32
	var bF, ce int32
	bG = m.G0
	o = bG - 16
	m.G0 = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch b {
	case 0:
		w = l1
		x = l2
		h = b
		d = b
		goto b
	case 1:
		ae = 0
		goto l
	default:
	}
	aa = 0
	ab = b
m:
	ac = 1
	aJ = int32(uint32(ab) >> (uint(ac) % 32))
	aK = aJ + aa
	aL = e + aK<<(uint(ac)%32)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ac))))
	aM = 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aO = l1 & aM
	if aN == aO {
		goto n
	}
	aP = base.B2i32(uint32(aO) < uint32(aN))
o:
	if aP != 0 {
		goto p
	}
	ad = aK
q:
	aQ = ab - aJ
	if 1 < uint32(aQ) {
		aa = ad
		ab = aQ
		goto m
	}
	ae = ad
l:
	aR = 1
	aS = e + ae<<(uint(aR)%32)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	aU = 255
	aV = l2 & aU
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ag = l1 & aU
	if af == ag {
		goto r
	}
	ah = base.B2i32(uint32(ag) < uint32(af)) - base.B2i32(uint32(af) < uint32(ag))
s:
	if ah&255 == 0 {
		goto e
	}
	t = ae + base.B2i32(ah == -1)
	if t != 0 {
		goto t
	}
	aW = 0
	w = l1
	x = l2
	h = aW
	d = aW
b:
	if uint32(b) <= uint32(h) {
		a7 = w
		a8 = x
		A = h
		goto f
	}
	ai = w
	aj = x
	O = e + h<<1
	ak = h
u:
	P = aj & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if uint32(P) < uint32(Q) {
		goto v
	}
	a4 = Q
w:
	R = ai & 255
	S = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(S) < uint32(R) {
		goto x
	}
	a5 = S
y:
	if uint32(a4+1) < uint32(a5) {
		a7 = ai
		a8 = aj
		A = ak
		goto f
	}
	if uint32(R) < uint32(S) {
		goto z
	}
	y = S
A:
	if uint32(Q) < uint32(P) {
		goto B
	}
	z = Q
C:
	if uint32(z) < uint32(y) {
		goto D
	}
	al = z
E:
	if uint32(y) < uint32(z) {
		goto F
	}
	am = z
G:
	a6 = ak + 1
	if b != a6 {
		ai = am
		aj = al
		O = O + 2
		ak = a6
		goto u
	}
	B = am
	C = al
	c = b
H:
	if uint32(d) <= uint32(c) {
		goto I
	}
	a9 = 1
	ba = c
	bb = d
J:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a9
	an = o + 4
	bI = m.G1
	bc = bI + 534444
	bd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if bJ != 1 {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Fn241(m, bd, bK, b, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = o + 16
	return
n:
	aP = base.B2i32(uint32(l2&aM) < uint32(bH))
	goto o
p:
	ad = aa
	goto q
r:
	ah = base.B2i32(uint32(aV) < uint32(aT)) - base.B2i32(uint32(aT) < uint32(aV))
	goto s
t:
	aX = t + -1
	aY = 1
	aZ = e + aX<<(uint(aY)%32)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+aY))))
	K = l2 & 255
	if uint32(J) < uint32(K) {
		goto L
	}
	a0 = K
M:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	N = l1 & 255
	if uint32(N) < uint32(L) {
		goto N
	}
	a1 = N
O:
	if !(uint32(a1) <= uint32(a0+1)) {
		w = l1
		x = l2
		h = t
		d = t
		goto b
	}
	if uint32(L) < uint32(N) {
		goto P
	}
	u = N
Q:
	if uint32(K) < uint32(J) {
		goto R
	}
	v = K
S:
	if uint32(v) < uint32(u) {
		goto T
	}
	a2 = v
U:
	if uint32(u) < uint32(v) {
		goto V
	}
	a3 = v
W:
	w = a3
	x = a2
	h = t
	d = aX
	goto b
L:
	a0 = J
	goto M
N:
	a1 = L
	goto O
P:
	u = L
	goto Q
R:
	v = J
	goto S
T:
	a2 = u
	goto U
V:
	a3 = u
	goto W
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if b != c {
		goto X
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bL != d {
		bh = e
		at = d
		goto g
	}
	ao = 1
	bM = m.G0
	i = bM - 16
	m.G0 = i
	ap = ao + d
	if uint32(ao) <= uint32(ap) {
		goto Y
	}
	be = 0
	Fn257(m, be, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(A) <= uint32(b) {
		B = a7
		C = a8
		c = A
		goto H
	}
	a9 = 0
	ba = A
	bb = A
	goto J
v:
	a4 = P
	goto w
x:
	a5 = R
	goto y
z:
	y = R
	goto A
B:
	z = P
	goto C
D:
	al = y
	goto E
F:
	am = y
	goto G
K:
	Fn241(m, 0, bd, b, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	goto e
X:
	D = b - c
	if uint32(c) <= uint32(d) {
		goto Z
	}
	au = 1
	av = d + au
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	bk = e + d<<(uint(au)%32)
	*(*uint8)(unsafe.Add(a, uint32(bk)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(B)
	if av == c {
		goto aa
	}
	H = e
	s = av
	I = c
c:
	if I == s {
		goto i
	}
	bD = D << 1
	if bD == 0 {
		goto i
	}
	bE = 1
	base.MemoryCopy(m, H+s<<(uint(bE)%32), H+I<<(uint(bE)%32), bD)
i:
	bF = s + D
	goto h
g:
	bi = 1
	bj = bh + at<<(uint(bi)%32)
	*(*uint8)(unsafe.Add(a, uint32(bj)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(B)
	bF = at + bi
	goto h
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = bS
	at = bT
	goto g
Y:
	aq = 4
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = bf << 1
	if uint32(ap) < uint32(bg) {
		goto ac
	}
	ar = ap
ad:
	if uint32(ar) < uint32(aq) {
		goto ae
	}
	as = ar
af:
	Fn3691(m, i+aq, bf, bN, as, ao, 2)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bO != 1 {
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ar = bg
	goto ad
ae:
	as = aq
	goto af
ag:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR
	m.G0 = i + 16
	goto ab
a:
	if W != 0 {
		H = E
		s = F
		I = G
		goto c
	}
	m.Env.Free(m, f)
	a = m.M
	H = E
	s = F
	I = G
	goto c
ah:
	Fn194(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = f + aE
	if bv != f {
		goto ai
	}
	E = V
	F = X
	G = q
	goto a
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bU != b {
		k = e
		p = d
		goto j
	}
	aw = 1
	bV = m.G0
	j = bV - 16
	m.G0 = j
	ax = aw + b
	if uint32(aw) <= uint32(ax) {
		goto aj
	}
	bm = 0
	Fn257(m, bm, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bl = 0
	aD = bl
	V = e
	W = 1
	X = c
	f = au
	aE = bl
	q = c
	goto d
j:
	bp = 1
	T = c + bp
	bq = D << (uint(bp) % 32)
	if bq == 0 {
		goto ak
	}
	br = 1
	base.MemoryCopy(m, k+T<<(uint(br)%32), k+c<<(uint(br)%32), bq)
ak:
	if uint32(c) < uint32(p) {
		goto al
	}
	aB = 1
	aC = p + aB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	bs = k + p<<(uint(aB)%32)
	*(*uint8)(unsafe.Add(a, uint32(bs)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(B)
	if p == c {
		goto am
	}
	H = k
	s = aC
	I = T
	goto c
an:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = b2
	p = b1
	goto j
aj:
	ay = 4
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = bn << 1
	if uint32(ax) < uint32(bo) {
		goto ao
	}
	az = ax
ap:
	if uint32(az) < uint32(ay) {
		goto aq
	}
	aA = az
ar:
	Fn3691(m, j+ay, bn, bW, aA, aw, 2)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bX != 1 {
		goto as
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bY, bZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	az = bo
	goto ap
aq:
	aA = ay
	goto ar
as:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b0
	m.G0 = j + 16
	goto an
al:
	bu = 2
	U = m.Env.Malloc(m, bu)
	a = m.M
	if U == 0 {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(B)
	aD = 1
	V = k
	W = 0
	X = p
	f = U
	aE = bu
	q = T
	goto d
am:
	bt = 0
	aD = bt
	V = k
	W = aB
	X = aC
	f = 1
	aE = bt
	q = T
	goto d
ai:
	Y = int32(uint32(bv-f) >> 1)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = q + D
	if uint32(Y) <= uint32(b3-bw) {
		g = V
		r = X
		goto k
	}
	b4 = m.G0
	l = b4 - 16
	m.G0 = l
	aF = Y + bw
	if uint32(Y) <= uint32(aF) {
		goto at
	}
	bx = 0
	Fn257(m, bx, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = Y + q
	bA = D << 1
	if bA == 0 {
		goto au
	}
	bB = 1
	base.MemoryCopy(m, g+n<<(uint(bB)%32), g+q<<(uint(bB)%32), bA)
au:
	if base.B2i32(uint32(n) <= uint32(r))|W == 0 {
		goto av
	}
	E = g
	F = r
	G = n
	goto a
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = cb
	r = ca
	goto k
at:
	aG = 4
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = by << 1
	if uint32(aF) < uint32(bz) {
		goto ax
	}
	aH = aF
ay:
	if uint32(aH) < uint32(aG) {
		goto az
	}
	aI = aH
aA:
	Fn3691(m, l+aG, by, b5, aI, 1, 2)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b6 != 1 {
		goto aB
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, b7, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aH = bz
	goto ay
az:
	aI = aG
	goto aA
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b9
	m.G0 = l + 16
	goto aw
av:
	bC = 1
	Z = r + bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g+r<<(uint(bC)%32)))) = uint16(cc)
	if base.B2i32(Z == n)|aD != 0 {
		E = g
		F = Z
		G = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + 2
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	*(*uint16)(unsafe.Add(a, uint32(g+Z<<1))) = uint16(cd)
	E = g
	F = n
	G = n
	goto a
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var br, c, bs, bt, bu, at, D, bv, E, i, e, f, bw, l, bx, g int32
	var v, by, bz, w, q, bA, au, F, bB, av, bC, x, bD, bE, bF, bG int32
	var bH, bI, aw, bJ, bK, bL, b, ax, h, G, H, ay, bM, bN, bO, y int32
	var bP, d, bQ, bR, bS, bT, bU, bV, bW, bX, bY, j, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, az, aA, cc, cd, ce, cf, n int32
	var aB, cg, k, I, aC, ch, J, aD, ci, K, aE, aF, cj, L, aG, ck int32
	var N, aH, cl, O, aI, cm, aJ, aK, aL, P, Q, cn, R, co, aM, aN int32
	var cp, aO, S, aP, z, cq, cr, aQ, T, U, aR, cs, r, V, aS, ct int32
	var W, aT, cu, X, aU, cv, Y, aV, cw, aW, aX, aY, Z, aa, cx, ab int32
	var cy, aZ, a0, cz, a1, ac, a2, A, cA, cB, a3, ad, ae, a4, cC, s int32
	var af, a5, cD, ag, a6, cE, ah, a7, cF, ai, a8, cG, a9, ba, bb, aj int32
	var ak, cH, al, cI, bc, bd, cJ, be, am, bf, B, cK, cL, bg, an, ao int32
	var t, o, cM, bh, bi, cN, p, cO, u, cP, cQ, cR, cS, bj, bk, bl int32
	var cT, cU, bm, cV, cW, cX, cY, ap, aq, cZ, c0, ar int32
	var as, bn, C, bo, bp, bq, c1 int64
	br = m.G0
	c = br - 48
	m.G0 = c
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bv = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, bs+462082, at)
	a = m.M
	if bv != 0 {
		ar = at
		goto i
	}
	E = m.G2
	as = 32
	bn = base.I64_extend_i32_u(c + 32)
	i = bu
	e = bt
f:
	f = c + 8
	bw = m.G0
	l = bw - 16
	m.G0 = l
	if e != 0 {
		goto w
	}
	bx = 2
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bx)
c:
	m.G0 = l + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aw == 2 {
		goto x
	}
	if aw&1 == 0 {
		goto y
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(E+151)<<(uint(as)%64) | bn
	bK = m.G1
	bL = Fn306(m, l1, l2, bK+211500, c+16)
	a = m.M
	if bL != 0 {
		goto g
	}
	if e == 0 {
		goto z
	}
	i = i + 1
	e = e + -1
	goto f
i:
	m.G0 = c + 48
	return ar
g:
	ar = 1
	goto i
w:
	g = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -1 < g {
		goto A
	}
	if uint32(g) < 4294967232 {
		goto l
	}
	if 4294967264 <= uint32(g) {
		goto B
	}
	v = 2
m:
	if uint32(e) < uint32(v) {
		goto C
	}
	Fn462(m, l+4, i, v)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if by != 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bz == 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	q = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if q <= -1 {
		goto F
	}
	x = q & 255
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bD)
	goto c
l:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bI)
	goto c
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bH)
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g & 255
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bG)
	goto c
B:
	if !(4294967280 <= uint32(g)) {
		v = 3
		goto m
	}
	if 4294967288 <= uint32(g) {
		goto l
	}
	v = 4
	goto m
D:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bF)
	goto c
E:
	bE = m.G1
	Fn247(m, bE+572036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	au = bA & 63
	F = q & 31
	if !(4294967263 < uint32(q)) {
		x = F<<6 | au
		goto j
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	av = au<<6 | bB&63
	if !(4294967280 <= uint32(q)) {
		x = av | F<<12
		goto j
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	x = av<<6 | bC&63 | F<<18&1835008
	goto j
n:
	switch b {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 13:
		goto K
	case 34:
		goto L
	case 39:
		goto M
	default:
	}
	if b == 92 {
		goto N
	}
H:
	if uint32(b+-32) < 95 {
		goto o
	}
	if b&2097150 != 65438 {
		goto O
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	ap = 128
	aq = 129
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(E+421)<<(uint(as)%64) | base.I64_extend_i32_u(c+16)
	cZ = m.G1
	c0 = Fn306(m, l1, l2, cZ+3861, c+32)
	a = m.M
	if c0 == 0 {
		i = G
		e = H
		goto f
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(E+71)<<(uint(as)%64) | bn
	b3 = m.G1
	b4 = Fn306(m, l1, l2, b3+211500, c+16)
	a = m.M
	if b4 == 0 {
		i = G
		e = H
		goto f
	}
	goto g
q:
	if b == 127 {
		goto h
	}
	if uint32(b+-1) < 8 {
		goto h
	}
	if 12 <= uint32(b+-14) {
		goto n
	}
	goto h
x:
	b1 = m.G1
	b2 = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, b1+462082, 1)
	a = m.M
	ar = b2
	goto i
z:
	bX = m.G1
	bY = m.G0
	j = bY - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	bZ = m.G2
	bq = base.I64_extend_i32_u(bZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bq | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bq | base.I64_extend_i32_u(j+8)
	b0 = m.G1
	Fn217(m, b0+1824, j+16, bX+594700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 128 <= uint32(b) {
		goto P
	}
	h = 1
r:
	if uint32(e) < uint32(h) {
		goto Q
	}
	G = i + h
	H = e - h
	if 13 < uint32(b) {
		goto q
	}
	ay = int32(1) << (uint(b) % 32)
	if ay&9728 != 0 {
		goto n
	}
	if ay&6144 != 0 {
		goto h
	}
	if b != 0 {
		goto q
	}
	bM = m.G1
	bN = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, bM+462083, 2)
	a = m.M
	if bN == 0 {
		i = G
		e = H
		goto f
	}
	goto g
P:
	if !(2048 <= uint32(b)) {
		h = 2
		goto r
	}
	if uint32(b) < 65536 {
		goto R
	}
	ax = 4
S:
	h = ax
	goto r
R:
	ax = 3
	goto S
Q:
	bO = m.G1
	y = bO + 594684
	bP = m.G0
	d = bP - 32
	m.G0 = d
	if uint32(e) < uint32(h) {
		goto T
	}
	if uint32(e) < uint32(e) {
		goto U
	}
	bQ = m.G2
	C = base.I64_extend_i32_u(bQ+32) << 32
	if uint32(h) <= uint32(e) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C | base.I64_extend_i32_u(d+8)
	bR = m.G1
	Fn217(m, bR+1206, d+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C | base.I64_extend_i32_u(d+8)
	bW = m.G1
	Fn217(m, bW+1881, d+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	bU = m.G2
	bp = base.I64_extend_i32_u(bU+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bp | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp | base.I64_extend_i32_u(d+8)
	bV = m.G1
	Fn217(m, bV+1881, d+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	bS = m.G2
	bo = base.I64_extend_i32_u(bS+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bo | base.I64_extend_i32_u(d+8)
	bT = m.G1
	Fn217(m, bT+1824, d+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ap = 0
	aq = 2
	goto p
O:
	if uint32(b) < 32 {
		goto a
	}
	if uint32(b+-127) < 33 {
		goto a
	}
	if uint32(b+-57344) < 6400 {
		goto a
	}
	if uint32(b+-983040) < 65534 {
		goto a
	}
	if b == 32 {
		goto a
	}
	if uint32(b+-1048576) < 65534 {
		goto a
	}
	if uint32(b) < 133 {
		goto k
	}
	az = 0
	aA = int32(uint32(b) >> 8)
	switch aA + -22 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		n = az
		goto d
	case 10:
		goto X
	case 26:
		goto Y
	default:
	}
	if aA != 0 {
		n = az
		goto d
	}
	cc = m.G1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+462338+b&255))))
	n = cd
d:
	if n&1 != 0 {
		goto a
	}
	if uint32(b) < 768 {
		goto Z
	}
	aB = 0
	cg = m.G1
	k = cg + 80668
	if uint32(b) < 69291 {
		goto aa
	}
	I = 16
ab:
	aC = I | 8
	ch = *(*int32)(unsafe.Add(a, uint32(k+aC<<2)))
	if uint32(b) < uint32(ch&2097151) {
		goto ac
	}
	J = aC
ad:
	aD = J | 4
	ci = *(*int32)(unsafe.Add(a, uint32(k+aD<<2)))
	if uint32(b) < uint32(ci&2097151) {
		goto ae
	}
	K = aD
af:
	aE = 2
	aF = K | aE
	cj = *(*int32)(unsafe.Add(a, uint32(k+aF<<(uint(aE)%32))))
	if uint32(b) < uint32(cj&2097151) {
		goto ag
	}
	L = aF
ah:
	aG = L + 1
	ck = *(*int32)(unsafe.Add(a, uint32(k+aG<<2)))
	if uint32(b) < uint32(ck&2097151) {
		goto ai
	}
	N = aG
aj:
	aH = N + 1
	cl = *(*int32)(unsafe.Add(a, uint32(k+aH<<2)))
	if uint32(b) < uint32(cl&2097151) {
		goto ak
	}
	O = aH
al:
	aI = 2
	cm = *(*int32)(unsafe.Add(a, uint32(k+O<<(uint(aI)%32))))
	aJ = 11
	aK = cm << (uint(aJ) % 32)
	aL = b << (uint(aJ) % 32)
	P = base.B2i32(aK == aL) + base.B2i32(uint32(aK) < uint32(aL)) + O
	Q = k + P<<(uint(aI)%32)
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = int32(uint32(cn) >> 21)
	if 31 < uint32(P) {
		aN = 779
		goto am
	}
	co = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aM = int32(uint32(co) >> 21)
	if P == 0 {
		aO = aB
		S = aM
		goto an
	}
	aN = aM
am:
	cp = *(*int32)(unsafe.Add(a, uint32(Q+-4)))
	aO = cp & 2097151
	S = aN
an:
	if S+(R^-1) == 0 {
		U = R
		goto s
	}
	aP = 0
	z = R
ao:
	cq = m.G1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+73416+z))))
	aQ = aP + cr
	if uint32(b-aO) < uint32(aQ) {
		U = z
		goto s
	}
	T = z + 1
	if S+-1 != T {
		aP = aQ
		z = T
		goto ao
	}
	U = T
s:
	if U&1 == 0 {
		goto t
	}
a:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(bi)
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bi)
	cN = m.G1
	p = cN + 477204
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(p+int32(uint32(b)>>20)))))
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(cO)
	u = 15
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(p+int32(uint32(b)>>4)&u))))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(p+int32(uint32(b)>>8)&u))))
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(p+int32(uint32(b)>>12)&u))))
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(p+int32(uint32(b)>>16)&u))))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cS)
	bj = c + 32
	bk = int32(uint32(base.I32_clz(b|1)) >> 2)
	bl = bj + bk
	cT = 123
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(cT)
	cU = 117
	*(*uint8)(unsafe.Add(a, uint32(bl+-1))) = uint8(cU)
	bm = bk + -2
	cV = 92
	*(*uint8)(unsafe.Add(a, uint32(bj+bm))) = uint8(cV)
	cW = 125
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(p+b&u))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(cX)
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c1
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cY)
	ap = bm
	aq = 10
	goto p
M:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	cb = 10076
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cb)
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	ca = 8796
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ca)
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	b9 = 12380
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b9)
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	b8 = 29276
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b8)
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	b7 = 29788
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b7)
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	b6 = 28252
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b6)
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = 0
	b5 = 23644
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b5)
	goto b
k:
	t = 1
	if uint32(b) < 888 {
		o = t
		goto e
	}
	if uint32(b) < 262142 {
		goto ap
	}
	if b == 917505 {
		o = t
		goto e
	}
	if uint32(b+-917536) < 96 {
		o = t
		goto e
	}
	if uint32(b+-917760) < 240 {
		o = t
		goto e
	}
	if uint32(b+-983040) < 65534 {
		o = t
		goto e
	}
	o = base.B2i32(uint32(b+-1048576) < 65534)
e:
	bh = o
aq:
	if bh != 0 {
		goto o
	}
	goto a
X:
	ce = m.G1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+462338+b&255))))
	n = int32(uint32(cf&2) >> 1)
	goto d
Y:
	n = base.B2i32(b == 12288)
	goto d
W:
	n = base.B2i32(b == 5760)
	goto d
t:
	aR = 0
	cs = m.G1
	r = cs + 80976
	if uint32(b) < 65024 {
		goto ar
	}
	V = 6
as:
	aS = V + 3
	ct = *(*int32)(unsafe.Add(a, uint32(r+aS<<2)))
	if uint32(b) < uint32(ct&2097151) {
		goto at
	}
	W = aS
au:
	aT = W + 1
	cu = *(*int32)(unsafe.Add(a, uint32(r+aT<<2)))
	if uint32(b) < uint32(cu&2097151) {
		goto av
	}
	X = aT
aw:
	aU = X + 1
	cv = *(*int32)(unsafe.Add(a, uint32(r+aU<<2)))
	if uint32(b) < uint32(cv&2097151) {
		goto ax
	}
	Y = aU
ay:
	aV = 2
	cw = *(*int32)(unsafe.Add(a, uint32(r+Y<<(uint(aV)%32))))
	aW = 11
	aX = cw << (uint(aW) % 32)
	aY = b << (uint(aW) % 32)
	Z = base.B2i32(aX == aY) + base.B2i32(uint32(aX) < uint32(aY)) + Y
	aa = r + Z<<(uint(aV)%32)
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = int32(uint32(cx) >> 21)
	if 10 < uint32(Z) {
		a0 = 35
		goto az
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aZ = int32(uint32(cy) >> 21)
	if Z == 0 {
		a1 = aR
		ac = aZ
		goto aA
	}
	a0 = aZ
az:
	cz = *(*int32)(unsafe.Add(a, uint32(aa+-4)))
	a1 = cz & 2097151
	ac = a0
aA:
	if ac+(ab^-1) == 0 {
		ae = ab
		goto u
	}
	a2 = 0
	A = ab
aB:
	cA = m.G1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+74490+A))))
	a3 = a2 + cB
	if uint32(b-a1) < uint32(a3) {
		ae = A
		goto u
	}
	ad = A + 1
	if ac+-1 != ad {
		a2 = a3
		A = ad
		goto aB
	}
	ae = ad
u:
	if ae&1 != 0 {
		goto a
	}
	a4 = 0
	cC = m.G1
	s = cC + 81024
	if uint32(b) < 69821 {
		goto aC
	}
	af = 5
aD:
	a5 = af + 3
	cD = *(*int32)(unsafe.Add(a, uint32(s+a5<<2)))
	if uint32(b) < uint32(cD&2097151) {
		goto aE
	}
	ag = a5
aF:
	a6 = ag + 1
	cE = *(*int32)(unsafe.Add(a, uint32(s+a6<<2)))
	if uint32(b) < uint32(cE&2097151) {
		goto aG
	}
	ah = a6
aH:
	a7 = ah + 1
	cF = *(*int32)(unsafe.Add(a, uint32(s+a7<<2)))
	if uint32(b) < uint32(cF&2097151) {
		goto aI
	}
	ai = a7
aJ:
	a8 = 2
	cG = *(*int32)(unsafe.Add(a, uint32(s+ai<<(uint(a8)%32))))
	a9 = 11
	ba = cG << (uint(a9) % 32)
	bb = b << (uint(a9) % 32)
	aj = base.B2i32(ba == bb) + base.B2i32(uint32(ba) < uint32(bb)) + ai
	ak = s + aj<<(uint(a8)%32)
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = int32(uint32(cH) >> 21)
	if 9 < uint32(aj) {
		bd = 43
		goto aK
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bc = int32(uint32(cI) >> 21)
	if aj == 0 {
		be = a4
		am = bc
		goto aL
	}
	bd = bc
aK:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak+-4)))
	be = cJ & 2097151
	am = bd
aL:
	if am+(al^-1) == 0 {
		ao = al
		goto v
	}
	bf = 0
	B = al
aM:
	cK = m.G1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+74525+B))))
	bg = bf + cL
	if uint32(b-be) < uint32(bg) {
		ao = B
		goto v
	}
	an = B + 1
	if am+-1 != an {
		bf = bg
		B = an
		goto aM
	}
	ao = an
v:
	if ao&1 != 0 {
		goto a
	}
	goto k
Z:
	if uint32(b) < 173 {
		goto k
	}
	goto t
aa:
	I = aB
	goto ab
ac:
	J = I
	goto ad
ae:
	K = J
	goto af
ag:
	L = K
	goto ah
ai:
	N = L
	goto aj
ak:
	O = N
	goto al
ar:
	V = aR
	goto as
at:
	W = V
	goto au
av:
	X = W
	goto aw
ax:
	Y = X
	goto ay
aC:
	af = a4
	goto aD
aE:
	ag = af
	goto aF
aG:
	ah = ag
	goto aH
aI:
	ai = ah
	goto aJ
ap:
	cM = Fn2793(m, b)
	a = m.M
	bh = cM ^ 1
	goto aq
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, J, c, u, g, f, n, h, i, K, L, N, O, v, o int32
	var p, w, P, Q, q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var d, x, s, y, ac, r, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, e, z, aq, ar, A, B, as, at, C, au, av, aw, ax int32
	var ay, j, D, t, az, E, aA, aB, aC, aD, aE, aF, aG, aH, k, F int32
	var l, aI, aJ, G int32
	var H, aK, aL int64
	I = m.G0
	b = I - 48
	m.G0 = b
	J = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, J+76401, u)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != u {
		if h != 0 {
			aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			ar = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ar)
			aK = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
			A = aq & 8388608
			if n != 0 {
				j = 1
			} else {
				if A == 0 {
					ay = Fn3740(m, b+16, c, g)
					a = m.M
					j = ay
				} else {
					B = 1
					as = m.G1
					at = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, as+209068, B)
					a = m.M
					if at != 0 {
						j = B
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
						C = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(C)
						au = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 13
						av = Fn3740(m, b+16, b+32, au+521948)
						a = m.M
						if av != 0 {
							j = C
						} else {
							aw = m.G1
							ax = Fn840(m, b+32, aw+75299, 2)
							a = m.M
							j = ax
						}
					}
				}
			}
			if h == 1 {
				l = j
			} else {
				D = j
				t = i + 8
				for {
					az = 0
					*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(az)
					aL = *(*int64)(unsafe.Add(a, uint32(t)))
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
					E = 1
					if D&E != 0 {
						k = E
					} else {
						if A != 0 {
							*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
							*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
							aD = 1
							*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aD)
							aE = m.G1
							*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 13
							aF = Fn3740(m, b+16, b+32, aE+521948)
							a = m.M
							if aF == 0 {
								aG = m.G1
								aH = Fn840(m, b+32, aG+75299, 2)
								a = m.M
								k = aH
							} else {
								k = 1
							}
						} else {
							aA = m.G1
							aB = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, aA+208740, 2)
							a = m.M
							if aB != 0 {
								k = 1
							} else {
								aC = Fn3740(m, b+16, c, g)
								a = m.M
								k = aC
							}
						}
					}
					F = t + 8
					if F != i+h<<3 {
						D = k
						t = F
						continue
					}
					break
					break
				}
				l = k
			}
		} else {
			l = n
		}
	} else {
		if h != 0 {
			H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			N = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(N)
			O = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
			*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(O)
			v = L & 8388608
			o = b + 15
			p = b + 14
			if n != 0 {
				d = 1
			} else {
				if v == 0 {
					Y = Fn3725(m, p, l1)
					a = m.M
					if Y != 0 {
						d = 1
					} else {
						Z = m.G1
						aa = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, Z+461962, 3)
						a = m.M
						if aa != 0 {
							d = 1
						} else {
							ab = Fn3725(m, o, l1)
							a = m.M
							d = ab
						}
					}
				} else {
					w = 1
					P = m.G1
					Q = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, P+209068, w)
					a = m.M
					if Q != 0 {
						d = w
					} else {
						q = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
						R = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 521948
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
						S = Fn3725(m, p, b+32)
						a = m.M
						if S != 0 {
							d = q
						} else {
							T = m.G1
							U = Fn840(m, b+16, T+461962, 3)
							a = m.M
							if U != 0 {
								d = q
							} else {
								V = Fn3725(m, o, b+32)
								a = m.M
								if V != 0 {
									d = q
								} else {
									W = m.G1
									X = Fn840(m, b+16, W+75299, 2)
									a = m.M
									d = X
								}
							}
						}
					}
				}
			}
			if h == 1 {
				l = d
			} else {
				x = d
				s = i + 2
				for {
					y = 0
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(y)
					ac = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
					*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ac)
					if x&1 == y {
						if v == 0 {
							ak = m.G1
							al = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, ak+208740, 2)
							a = m.M
							if al == 0 {
								am = Fn3725(m, p, l1)
								a = m.M
								if am == 0 {
									an = m.G1
									ao = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, an+461962, 3)
									a = m.M
									if ao != 0 {
										e = 1
									} else {
										ap = Fn3725(m, o, l1)
										a = m.M
										e = ap
									}
								} else {
									e = 1
								}
							} else {
								e = 1
							}
						} else {
							r = 1
							*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(r)
							*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
							*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
							*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
							ad = m.G1
							*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 521948
							*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
							*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
							ae = Fn3725(m, p, b+32)
							a = m.M
							if ae != 0 {
								e = r
							} else {
								af = m.G1
								ag = Fn840(m, b+16, af+461962, 3)
								a = m.M
								if ag != 0 {
									e = r
								} else {
									ah = Fn3725(m, o, b+32)
									a = m.M
									if ah != 0 {
										e = r
									} else {
										ai = m.G1
										aj = Fn840(m, b+16, ai+75299, 2)
										a = m.M
										e = aj
									}
								}
							}
						}
					} else {
						e = 1
					}
					z = s + 2
					if z != i+h<<1 {
						x = e
						s = z
						continue
					}
					break
					break
				}
				l = e
			}
		} else {
			l = n
		}
	}
	if l != 0 {
		G = 1
	} else {
		aI = m.G1
		aJ = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, aI+208778, 1)
		a = m.M
		G = aJ
	}
	m.G0 = b + 48
	return G
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, aN, r, aO, F, aP, aQ, s, aR, G, H, I, J, K int32
	var L, t, N, c, O, P, aS, u, Q, R, S, v, T, U, V, aT int32
	var w, W, X, Y, x, Z, aa, ab, aU, y, ac, ad, ae, z, af, ag int32
	var ah, aV, A, ai, aj, ak, B, al, am, an, aW, C, ao, ap, aq, d int32
	var ar, e, aX, D, as, aY, at, f, au, g, av, h, aw, i, ax, j int32
	var k, l, ay, az, aA, n, o, aB, aC, E, aD, aE, aF, aG, p, q int32
	var aH, aI, aZ, a0, a1, aJ, aK, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	aL = m.G0
	b = aL - 80
	m.G0 = b
	switch l2 + -3 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 5:
		goto f
	}
b:
	H = m.G1
	I = 15
	if uint32(l2) < uint32(I) {
		goto g
	}
	J = I
h:
	K = m.Env.Memcmp(m, H+326840, l1, J)
	a = m.M
	if K != 0 {
		goto i
	}
	L = 15 - l2
j:
	if 0 < L {
		goto k
	}
	t = 18
l:
	N = t | 9
	c = H + 590724
	O = 4
	P = c + N<<(uint(O)%32)
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	u = *(*int32)(unsafe.Add(a, uint32(P+O)))
	if uint32(u) < uint32(l2) {
		goto m
	}
	Q = l2
n:
	R = m.Env.Memcmp(m, aS, l1, Q)
	a = m.M
	if R != 0 {
		goto o
	}
	S = u - l2
p:
	if 0 < S {
		goto q
	}
	v = N
r:
	T = v + 5
	U = 4
	V = c + T<<(uint(U)%32)
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	w = *(*int32)(unsafe.Add(a, uint32(V+U)))
	if uint32(w) < uint32(l2) {
		goto s
	}
	W = l2
t:
	X = m.Env.Memcmp(m, aT, l1, W)
	a = m.M
	if X != 0 {
		goto u
	}
	Y = w - l2
v:
	if 0 < Y {
		goto w
	}
	x = T
x:
	Z = x + 2
	aa = 4
	ab = c + Z<<(uint(aa)%32)
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = *(*int32)(unsafe.Add(a, uint32(ab+aa)))
	if uint32(y) < uint32(l2) {
		goto y
	}
	ac = l2
z:
	ad = m.Env.Memcmp(m, aU, l1, ac)
	a = m.M
	if ad != 0 {
		goto A
	}
	ae = y - l2
B:
	if 0 < ae {
		goto C
	}
	z = Z
D:
	af = z + 1
	ag = 4
	ah = c + af<<(uint(ag)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = *(*int32)(unsafe.Add(a, uint32(ah+ag)))
	if uint32(A) < uint32(l2) {
		goto E
	}
	ai = l2
F:
	aj = m.Env.Memcmp(m, aV, l1, ai)
	a = m.M
	if aj != 0 {
		goto G
	}
	ak = A - l2
H:
	if 0 < ak {
		goto I
	}
	B = af
J:
	al = B + 1
	am = 4
	an = c + al<<(uint(am)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	C = *(*int32)(unsafe.Add(a, uint32(an+am)))
	if uint32(C) < uint32(l2) {
		goto K
	}
	ao = l2
L:
	ap = m.Env.Memcmp(m, aW, l1, ao)
	a = m.M
	if ap != 0 {
		goto M
	}
	aq = C - l2
N:
	if 0 < aq {
		goto O
	}
	d = al
P:
	ar = 4
	e = c + d<<(uint(ar)%32)
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e+ar)))
	if uint32(D) < uint32(l2) {
		goto Q
	}
	as = l2
R:
	aY = m.Env.Memcmp(m, aX, l1, as)
	a = m.M
	if aY != 0 {
		goto c
	}
	if D != l2 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = f << 3
	g = m.Env.Malloc(m, au)
	a = m.M
	if g == 0 {
		goto S
	}
	switch d + -13 {
	case 0, 14:
		aD = 0
		goto T
	default:
	}
	av = 0
	h = av
	aw = av
U:
	i = g + h
	ax = 4
	j = at + h
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(j+ax)))
	if uint32(l) < uint32(k) {
		goto V
	}
	ay = l
W:
	*(*int32)(unsafe.Add(a, uint32(i+ax))) = ay
	if uint32(k) < uint32(l) {
		goto X
	}
	az = l
Y:
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = 12
	n = *(*int32)(unsafe.Add(a, uint32(j+8)))
	o = *(*int32)(unsafe.Add(a, uint32(j+aA)))
	if uint32(o) < uint32(n) {
		goto Z
	}
	aB = o
aa:
	*(*int32)(unsafe.Add(a, uint32(i+aA))) = aB
	if uint32(n) < uint32(o) {
		goto ab
	}
	aC = o
ac:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aC
	E = aw + 2
	if f&-2 != E {
		h = h + 16
		aw = E
		goto U
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(d))%64)&31705813294 != 0 {
		goto ad
	}
	aD = E
T:
	aE = aD << 3
	aF = g + aE
	aG = at + aE
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	q = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if uint32(q) < uint32(p) {
		goto ae
	}
	aH = q
af:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aH
	if uint32(p) < uint32(q) {
		goto ag
	}
	aI = q
ah:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aI
ad:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn3211(m, b+64)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
a:
	m.G0 = b + 80
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aJ)
	goto a
aj:
	Fn194(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn194(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	a1 = m.G1
	Fn3752(m, b, a1+326135, 10)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK == -1 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	ba = *(*int64)(unsafe.Add(a, uint32(b)+5))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = ba
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn3710(m, b+16)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto a
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if a7 == 7234309766870430529 {
		goto al
	}
	goto b
d:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (aP^28225|(aQ^121))&65535 != 0 {
		goto b
	}
	s = m.Env.Malloc(m, int32(8))
	a = m.M
	if s == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 4785070309113856
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aR)
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	Fn3211(m, b+48)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto a
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if aM^1229148993|(aN^73) != 0 {
		goto b
	}
	r = m.Env.Malloc(m, int32(8))
	a = m.M
	if r == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 545460846592
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aO)
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn3211(m, b+32)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto a
g:
	J = l2
	goto h
i:
	L = K
	goto j
k:
	t = 0
	goto l
m:
	Q = u
	goto n
o:
	S = R
	goto p
q:
	v = t
	goto r
s:
	W = w
	goto t
u:
	Y = X
	goto v
w:
	x = v
	goto x
y:
	ac = y
	goto z
A:
	ae = ad
	goto B
C:
	z = x
	goto D
E:
	ai = A
	goto F
G:
	ak = aj
	goto H
I:
	B = z
	goto J
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a0)
	goto a
K:
	ao = C
	goto L
M:
	aq = ap
	goto N
O:
	d = B
	goto P
Q:
	as = D
	goto R
S:
	Fn194(m, 4, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ay = k
	goto W
X:
	az = k
	goto Y
Z:
	aB = n
	goto aa
ab:
	aC = n
	goto ac
ae:
	aH = p
	goto af
ag:
	aI = p
	goto ah
}
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, d, Q, aw, ax, R, ay, az, aA, S, aB, aC, T, aD, aE, U int32
	var V, o, W, aF, aG, X, aH, Y, Z, aI, aJ, aa, ab, aK, aL, ac int32
	var x, ad, p, aM, y, ae, af, aN, q, z, f, aO, ag, A, B, aP int32
	var ah, C, D, aQ, ai, E, F, aR, aj, G, H, aS, ak, al, I, aT int32
	var am, g, aU, r, e, aV, an, J, aW, ao, K, aX, ap, L, aY, aq int32
	var N, aZ, ar, O, s, a0, as, t, b, c, u, v, P, at, au, h int32
	var i, j, k, l, av, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var n, bc int32
	w = l2 - l3
	if uint32(w) < 5 {
		goto e
	}
	d = l1 + l3
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((Q+-48)&255) < 10 {
		goto f
	}
	aw = 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aw)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ax)
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bc)
	return
g:
	ba = 24
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ba)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bb)
	return
h:
	a8 = 22
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a8)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a9)
	return
i:
	a6 = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a6)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a7)
	return
e:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a4)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a5)
	return
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if !(uint32((R+-48)&255) < 10) {
		ay = 9
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ay)
		az = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(az)
		return
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aA != 58 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if !(uint32((S+-48)&255) < 10) {
		aB = 10
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aB)
		aC = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
		return
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if !(uint32((T+-48)&255) < 10) {
		aD = 10
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aD)
		aE = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
		return
	}
	U = R + Q*10
	if 39 < uint32(U&255) {
		goto h
	}
	V = T + S*10
	if 75 < uint32(V&255) {
		goto j
	}
	o = l3 + 5
	if uint32(o) < uint32(l2) {
		goto k
	}
	W = 0
	j = o
	k = W
	l = W
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(l)
	av = -16
	a1 = V + av
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(a1)
	a2 = U + av
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a3)
	return
k:
	X = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if aH != 58 {
		j = o
		k = X
		l = X
		goto d
	}
	Y = l3 + 6
	if uint32(l2) <= uint32(Y) {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Y))))
	if uint32((Z+-48)&255) < 10 {
		goto m
	}
l:
	aI = 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aI)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	return
j:
	aF = 23
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aF)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aG)
	return
m:
	aa = l3 + 7
	if uint32(l2) <= uint32(aa) {
		goto n
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	if uint32((ab+-48)&255) < 10 {
		goto o
	}
n:
	aK = 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	return
o:
	ac = ab + Z*10
	if 75 < uint32(ac&255) {
		goto g
	}
	x = ac + -16
	ad = 0
	p = l3 + 8
	if uint32(l2) <= uint32(p) {
		j = p
		k = ad
		l = x
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	if aM&253 != 44 {
		j = p
		k = ad
		l = x
		goto d
	}
	y = l3 + 9
	if l4&1 == 0 {
		goto p
	}
	ae = 26
	af = l2 + -9
	if af == l3 {
		n = ae
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	q = (aN + -48) & 255
	if 9 < uint32(q) {
		n = ae
		goto b
	}
	z = 1
	f = af - l3
	if f == z {
		b = z
		c = q
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	ag = (aO + -48) & 255
	if 9 < uint32(ag) {
		b = z
		c = q
		goto a
	}
	A = q*10 + ag
	B = 2
	if f == B {
		b = B
		c = A
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	ah = (aP + -48) & 255
	if 9 < uint32(ah) {
		b = B
		c = A
		goto a
	}
	C = A*10 + ah
	D = 3
	if f == D {
		b = D
		c = C
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ai = (aQ + -48) & 255
	if 9 < uint32(ai) {
		b = D
		c = C
		goto a
	}
	E = C*10 + ai
	F = 4
	if f == F {
		b = F
		c = E
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aj = (aR + -48) & 255
	if 9 < uint32(aj) {
		b = F
		c = E
		goto a
	}
	G = E*10 + aj
	H = 5
	if f == H {
		b = H
		c = G
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	ak = (aS + -48) & 255
	if 9 < uint32(ak) {
		b = H
		c = G
		goto a
	}
	al = G*10 + ak
	I = 6
	if f == I {
		h = I
		i = al
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 10 <= uint32((aT+-48)&255) {
		h = I
		i = al
		goto c
	}
	n = 25
	goto b
c:
	j = h + l3 + 9
	k = i
	l = x
	goto d
a:
	u = 10
	v = 6 - b
	P = 1
q:
	if v&1 == 0 {
		au = P
		goto r
	}
	at = P * u
	if v == 1 {
		goto s
	}
	au = at
r:
	u = u * u
	v = int32(uint32(v) >> 1)
	P = au
	goto q
p:
	am = 26
	if uint32(l2) <= uint32(y) {
		n = am
		goto b
	}
	g = l1 + y
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = (aU + -48) & 255
	if 9 < uint32(r) {
		n = am
		goto b
	}
	e = w + -9
	if e == 1 {
		b = 1
		c = r
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	an = (aV + -48) & 255
	if !(uint32(an) <= 9) {
		b = 1
		c = r
		goto a
	}
	J = r*10 + an
	if e == 2 {
		b = 2
		c = J
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	ao = (aW + -48) & 255
	if !(uint32(ao) <= 9) {
		b = 2
		c = J
		goto a
	}
	K = J*10 + ao
	if e == 3 {
		b = 3
		c = K
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	ap = (aX + -48) & 255
	if !(uint32(ap) <= 9) {
		b = 3
		c = K
		goto a
	}
	L = K*10 + ap
	if e == 4 {
		b = 4
		c = L
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	aq = (aY + -48) & 255
	if !(uint32(aq) <= 9) {
		b = 4
		c = L
		goto a
	}
	N = L*10 + aq
	if e == 5 {
		b = 5
		c = N
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	ar = (aZ + -48) & 255
	if !(uint32(ar) <= 9) {
		b = 5
		c = N
		goto a
	}
	O = N*10 + ar
	if e == 6 {
		h = 6
		i = O
		goto c
	}
	s = 15
t:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
	if 9 < uint32((a0+-48)&255) {
		goto u
	}
	as = s + 1
	if w != as {
		s = as
		goto t
	}
	t = e
v:
	if 6 <= uint32(t) {
		h = t
		i = O
		goto c
	}
	b = t
	c = O
	goto a
u:
	t = s + -9
	goto v
s:
	h = b
	i = at * c
	goto c
}
