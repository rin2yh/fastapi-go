//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p46"
	"unsafe"
)

func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, e, Q, R, S, j, T, U, V, c, n, d, o, W, k int32
	var p, q, X, Y, r, Z, s, aa, ab, t, f, g, u, v, w, x int32
	var y, z, A, B, l, C, D, E, F, h, i, G, H, I, J, K int32
	var L, N, O, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	P = m.G0
	b = P - 80
	m.G0 = b
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Q = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[0]))))
	if R == 3 {
		goto m
	}
	Fn406(m)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = m.Env.PyDict_Next(m, T, b+16|4, b+76, b+32)
	a = m.M
	if U == j {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	Fn454(m, b+32, b+28, l2)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W != 1 {
		goto q
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
b:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	m.G0 = b + 80
	return
l:
	ac = m.G1
	Fn167(m, ac+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
r:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = s
	if i == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if h == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X != 1 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = Z
	s = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Y
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	t = ab + 8
	Fn456(m, b+32, b+12, b+28, t, b+76, t, l2)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if ai != 1 {
		goto r
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = r
	if f == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto k
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
}
func Fn377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, e, P, Q, R, f, n, c, S, k, o, p, d, T, U int32
	var V, q, W, r, X, Y, s, g, h, t, u, v, w, x, y, z int32
	var A, i, j, B, C, D, E, F, G, H, I, Z, l, J, K, L int32
	var N int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	O = m.G0
	b = O - 112
	m.G0 = b
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	P = m.G1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[0]))))
	if Q == 3 {
		goto m
	}
	Fn406(m)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	f = b + 36
c:
	Fn471(m, b+24, b+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == 2 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n&1 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	ab = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ad
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	m.G0 = b + 112
	return
l:
	Z = m.G1
	Fn167(m, Z+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Fn454(m, b+72, b+64, l2)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T != 1 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto j
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	if p != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
q:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = q
	j = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = r
	if j == 0 {
		goto f
	}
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
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = W
	r = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = V
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	s = Y + 8
	Fn456(m, b+72, b+4, b+64, s, b+68, s, l2)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if ai != 1 {
		goto q
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = r
	h = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = q
	if g == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, u, v, w, B, C, x, D, X, Y, E, F, G, Z, y, aa int32
	var H, z, I, ab, ac, J, ad, q, ae, K, af, L, ag, l, ah int32
	var s, t, N, b, c, d, e, f, g, h, O, n, j, o, i, k int64
	var p, P, A, Q, r, R, S, T, U, V int64
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	t = s ^ base.I64_extend_i32_u(l1)
	N = 3278503208170049880
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	O = -6364136223846793006
	n = (t<<(uint(b)%64) | t&c<<(uint(d)%64) | (t&e<<(uint(f)%64) | t&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))) * O
	j = t*N ^ base.I64_extend_i32_u(l2) ^ (n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64)))))
	o = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * O
	i = o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64)))) ^ j*N
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	p = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	P = base.I64_rotl(p<<(uint(b)%64)|p&c<<(uint(d)%64)|(p&e<<(uint(f)%64)|p&g<<(uint(h)%64))|(int64(uint64(p)>>(uint(h)%64))&g|int64(uint64(p)>>(uint(f)%64))&e|(int64(uint64(p)>>(uint(d)%64))&c|int64(uint64(p)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = u & base.I32_wrap_i64(P)
	B = 0
e:
	A = *(*int64)(unsafe.Add(a, uint32(v+w)))
	Q = A ^ int64(uint64(P)>>25)&127*72340172838076673
	r = (Q ^ -1) & (Q + -72340172838076673) & -9187201950435737472
a:
	if r == 0 {
		goto f
	}
	R = (r + -1) & r
	C = 3
	x = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(r)))>>(uint(C)%32)) + w) & u
	D = v - x<<(uint(C)%32)
	X = *(*int32)(unsafe.Add(a, uint32(D+-8)))
	if l1 != X {
		r = R
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	if l2 != Y {
		r = R
		goto a
	}
	E = v + x
	S = *(*int64)(unsafe.Add(a, uint32(E)))
	T = 1
	U = -9187201950435737472
	F = 3
	G = v + (x+-8)&u
	V = *(*int64)(unsafe.Add(a, uint32(G)))
	if 7 < uint32(int32(uint32(base.I32_wrap_i64(base.I64_ctz(S&(S<<(uint(T)%64))&U)))>>(uint(F)%32))+int32(uint32(base.I32_wrap_i64(base.I64_clz(V&(V<<(uint(T)%64))&U)))>>(uint(F)%32))) {
		y = 128
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z + 1
	y = 255
g:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(G+8))) = uint8(y)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa + -1
	return
b:
	L = m.G1
	ag = m.G0
	l = ag - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 55
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L + 50948
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = L + 495636
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	J = m.G1
	ad = m.G0
	q = ad - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 50975
	ae = m.G2
	K = 8
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(ae+K)<<32 | base.I64_extend_i32_u(q)
	af = m.G1
	Fn217(m, af+3861, q+K, J+495652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + -1
	I = l0 + z<<3
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if ab != l1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ac != l2 {
		goto b
	}
	goto c
f:
	if A&(A<<1)&-9187201950435737472 != 0 {
		goto c
	}
	H = B + 8
	w = (w + H) & u
	B = H
	goto e
}
func Fn568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a6, b, a7, d, g, V, W, X, a8, av, a9, ba, y, Y, h, bb int32
	var bc, aw, H, I, r, i, bd, be, ax, ay, bf, bg, bh, bi, az, aA int32
	var bj, bk, z, A, bl, bm, bn, bo, aB, Z, aa, bp, aC, bq, br, B int32
	var ab, j, bs, bt, aD, J, K, s, k, bu, bv, aE, aF, bw, bx, by int32
	var bz, aG, aH, bA, bB, C, D, c, bC, L, E, ac, bD, bE, bF, bG int32
	var bH, aI, bI, bJ, bK, bL, aJ, l, aK, aL, bM, F, G, aM, ad, n int32
	var t, u, bN, bO, e, v, bP, bQ, w, ae, N, aN, bR, o, af, aO int32
	var aP, bS, aQ, aR, ag, ah, bT, bU, bV, bW, bX, bY, bZ, b0, O, P int32
	var ai, aj, ak, Q, R, S, T, b1, p, al, aS, aT, b2, aU, aV, am int32
	var an, b3, b4, b5, b6, b7, ao, b8, ap, aW, b9, aq, f, x, ca, aX int32
	var U, aY, cb, q, ar, aZ, a0, cc, a1, a2, as, at, cd, ce, cf, cg int32
	var ch, a3, au, a4, a5, ci int32
	var cj int64
	_, _ = bk, bB
	a6 = m.G0
	b = a6 - 48
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if a7 == -1 {
		goto x
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(g) < uint32(V) {
		goto y
	}
	if g != V {
		goto l
	}
k:
	aB = 1
	Z = 24
	aa = 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if bp != aB {
		C = Z
		D = aa
		goto b
	}
	aC = b + 16
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bq != 1 {
		goto z
	}
	aD = l1 + 4
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(s) < uint32(k) {
		goto c
	}
	if uint32(J) < uint32(s) {
		goto c
	}
	if k == J {
		goto m
	}
	if k == 0 {
		goto B
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(K+k))))
	if bu <= -65 {
		goto c
	}
B:
	if s == J {
		goto m
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(K+s))))
	if bv <= -65 {
		goto c
	}
m:
	aE = s - k
	aF = K + k
C:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bx != 1 {
		C = Z
		D = aa
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bz != 47 {
		C = Z
		D = aa
		goto b
	}
	aG = 80
	aH = 76
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bA == 3 {
		C = aG
		D = aH
		goto b
	}
	bB = Fn570(m, l1+72, l1)
	a = m.M
	C = aG
	D = aH
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	if c == 0 {
		E = aB
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	L = m.Env.Malloc(m, c)
	a = m.M
	if L == 0 {
		goto D
	}
	if c == 0 {
		E = L
		goto n
	}
	base.MemoryCopy(m, L, bC, c)
	E = L
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	switch g + -2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
		aJ = ac
	}
I:
	l = aJ
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if aK != 0 {
		goto J
	}
	aq = 1
	f = ac
K:
	x = g + 3
	if x == 0 {
		goto o
	}
	if uint32(x) < uint32(c) {
		goto L
	}
	if c != x {
		goto p
	}
o:
	if f == 0 {
		a3 = E
		goto q
	}
	U = b + 24
	aY = 1
	cb = m.G0
	q = cb - 16
	m.G0 = q
	ar = f + c
	if uint32(f) <= uint32(ar) {
		goto M
	}
	aZ = 0
	Fn257(m, aZ, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 48
	return
l:
	bo = m.G1
	Fn2785(m, d, V, 0, g, bo+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d+g))))
	if -65 < bn {
		goto k
	}
	goto l
x:
	W = 24
	X = 20
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if a8 != 1 {
		z = W
		A = X
		goto d
	}
	av = b + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != 1 {
		goto N
	}
	aw = l1 + 4
O:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(r) < uint32(i) {
		goto e
	}
	if uint32(H) < uint32(r) {
		goto e
	}
	if i == H {
		goto r
	}
	if i == 0 {
		goto P
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(I+i))))
	if bd <= -65 {
		goto e
	}
P:
	if r == H {
		goto r
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(I+r))))
	if be <= -65 {
		goto e
	}
r:
	ax = r - i
	ay = I + i
Q:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(av))) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bg != 1 {
		z = W
		A = X
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi != 47 {
		z = W
		A = X
		goto d
	}
	az = 80
	aA = 76
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bj == 3 {
		z = az
		A = aA
		goto d
	}
	bk = Fn570(m, l1+72, l1)
	a = m.M
	z = az
	A = aA
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bl = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	goto g
e:
	bf = m.G1
	Fn258(m, I, H, i, r, bf+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ba != 0 {
		aw = l1 + 12
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if h == 0 {
		goto h
	}
	if uint32(h) < uint32(y) {
		goto R
	}
	if y == h {
		goto h
	}
S:
	bc = m.G1
	Fn258(m, Y, y, h, y, bc+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = y - h
	ay = Y + h
	goto Q
R:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(Y+h))))
	if bb < -64 {
		goto S
	}
	goto h
c:
	bw = m.G1
	Fn258(m, K, J, k, s, bw+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if br != 0 {
		aD = l1 + 12
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if j == 0 {
		goto i
	}
	if uint32(j) < uint32(B) {
		goto T
	}
	if B == j {
		goto i
	}
U:
	bt = m.G1
	Fn258(m, ab, B, j, B, bt+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = B - j
	aF = ab + j
	goto C
T:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(ab+j))))
	if bs < -64 {
		goto U
	}
	goto i
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = b9
	f = ap
	goto K
D:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = base.B2i32(bL == 1701603686)
	goto I
F:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aI = d + 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if (bH^29559|(bI^115))&65535 != 0 {
		goto X
	}
	l = 1
	goto a
E:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	l = base.B2i32(bG == 29559)
	goto a
H:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	l = base.B2i32(bE^1886680168|(bF^115) == 0)
	goto a
G:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD != 1886680168 {
		goto W
	}
	l = 1
	goto a
X:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	l = base.B2i32((bJ^29798|(bK^112))&65535 == 0)
	goto a
J:
	aL = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	F = bM + 32
	G = aL
	aM = aK * 72
	ad = 1
Y:
	n = *(*int32)(unsafe.Add(a, uint32(F+-8)))
	t = *(*int32)(unsafe.Add(a, uint32(F+-12)))
	u = *(*int32)(unsafe.Add(a, uint32(F)))
	if u == 0 {
		goto s
	}
	if uint32(u) < uint32(n) {
		goto Z
	}
	if u != n {
		goto t
	}
s:
	e = u + 3
	v = n + (aL - l)
	if uint32(n) < uint32(v) {
		goto f
	}
	if uint32(v) < uint32(e) {
		goto f
	}
	if e == n {
		goto u
	}
	if e == 0 {
		goto aa
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(t+e))))
	if bP <= -65 {
		goto f
	}
aa:
	if l == 0 {
		goto u
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(t+v))))
	if bQ <= -65 {
		goto f
	}
u:
	w = v - e
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(w) <= uint32(ae-G) {
		goto ab
	}
	N = b + 36
	aN = 1
	bR = m.G0
	o = bR - 16
	m.G0 = o
	af = w + G
	if uint32(w) <= uint32(af) {
		goto ac
	}
	aO = 0
	Fn257(m, aO, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bO = m.G1
	Fn2785(m, t, n, 0, u, bO+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(t+u))))
	if -65 < bN {
		goto s
	}
	goto t
j:
	R = aj + w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	if Q != R {
		ao = ak
		goto v
	}
	S = b + 36
	T = 1
	b1 = m.G0
	p = b1 - 16
	m.G0 = p
	al = T + Q
	if uint32(T) <= uint32(al) {
		goto ad
	}
	aS = 0
	Fn257(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if w == 0 {
		aj = O
		ak = P
		Q = ai
		goto j
	}
	base.MemoryCopy(m, P+O, t+e, w)
	aj = O
	ak = P
	Q = ai
	goto j
ab:
	if v == e {
		aj = G
		ak = ad
		Q = ae
		goto j
	}
	O = G
	P = ad
	ai = ae
	goto w
f:
	b0 = m.G1
	Fn2785(m, t, n, e, v, b0+498784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = bZ
	P = bY
	ai = bX
	goto w
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aQ = 8
	aR = aP << 1
	if uint32(af) < uint32(aR) {
		goto af
	}
	ag = af
ag:
	if uint32(ag) < uint32(aQ) {
		goto ah
	}
	ah = ag
ai:
	Fn259(m, o+4, aP, bS, ah, aN, aN)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bT != 1 {
		goto aj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bU, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ag = aR
	goto ag
ah:
	ah = aQ
	goto ai
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bW
	m.G0 = o + 16
	goto ae
v:
	b8 = 44
	*(*uint8)(unsafe.Add(a, uint32(ao+R))) = uint8(b8)
	ap = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	aW = aM + -72
	if aW == 0 {
		goto V
	}
	F = F + 72
	G = ap
	aM = aW
	ad = ao
	goto Y
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = b7
	goto v
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aU = 8
	aV = aT << 1
	if uint32(al) < uint32(aV) {
		goto al
	}
	am = al
am:
	if uint32(am) < uint32(aU) {
		goto an
	}
	an = am
ao:
	Fn259(m, p+4, aT, b2, an, T, T)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b3 != 1 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, b4, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	am = aV
	goto am
an:
	an = aU
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b6
	m.G0 = p + 16
	goto ak
p:
	aX = m.G1
	Fn217(m, aX+476056, 89, aX+498800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(E+x))))
	if -65 < ca {
		goto o
	}
	goto p
q:
	au = a3 + x
	a4 = c - x
	if a4 == 0 {
		goto aq
	}
	base.MemoryCopy(m, au+f, au, a4)
aq:
	if f == 0 {
		goto ar
	}
	base.MemoryCopy(m, au, aq, f)
ar:
	a5 = f + c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	cj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ci == 0 {
		goto g
	}
	m.Env.Free(m, aq)
	a = m.M
	goto g
as:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = ch
	goto q
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a1 = 8
	a2 = a0 << 1
	if uint32(ar) < uint32(a2) {
		goto at
	}
	as = ar
au:
	if uint32(as) < uint32(a1) {
		goto av
	}
	at = as
aw:
	Fn259(m, q+4, a0, cc, at, aY, aY)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cd != 1 {
		goto ax
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, ce, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	as = a2
	goto au
av:
	at = a1
	goto aw
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cg
	m.G0 = q + 16
	goto as
}
func Fn608(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, Q, b, h, t, u, R, S, v, T, U, V, i, e, l, W int32
	var X, Y, Z, aa, n, w, ab, x, c, ac, ad, y, z, ae, af, j int32
	var q, o, ag, ah, ai, aj, ak, p, A, al, B, d, am, an, C, D int32
	var E, F, f, ao, g, r, G, ap, H, I, J, aq, k, ar, as, at int32
	var au, K, L, N, O, av, P int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	s = 0
	Q = m.G0
	b = Q - 144
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.Env.PyEval_RestoreThread(m, S)
	a = m.M
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2]))) = R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))))
	if T == s {
		goto i
	}
	Fn186(m)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = m.Env.PyUnicode_FromStringAndSize(m, U, V)
	a = m.M
	if i == 0 {
		goto j
	}
	e = m.Env.PyImport_Import(m, i)
	a = m.M
	if e != 0 {
		goto d
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto k
	}
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if Y == 2 {
		goto l
	}
	Fn187(m, b+143)
	a = m.M
l:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if X == aa {
		goto m
	}
	n = b + 104
	w = 0
	ab = m.G0
	x = 48
	c = ab - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ac)
	Fn3039(m, c+36, c+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = az
	m.G0 = c + x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
d:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if e != 0 {
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ao == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	r = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if r == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		goto p
	}
	m.T0[G].(func(*base.Module, int32))(m, r)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap == 0 {
		goto a
	}
	m.Env.Free(m, r)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	aV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aY
	P = 0
q:
	m.G0 = b + 144
	return P
m:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+32)
	a = m.M
	goto d
j:
	ad = m.G1
	Fn167(m, ad+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(av))) = q
	P = 1
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
o:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	if 0 < au {
		goto s
	}
	Fn224(m, g)
	a = m.M
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	if k == 0 {
		goto b
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	if 0 < as {
		goto r
	}
	Fn224(m, k)
	a = m.M
	goto b
n:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = m.Env.PyUnicode_FromStringAndSize(m, ae, af)
	a = m.M
	if j == 0 {
		goto u
	}
	q = m.Env.PyObject_GetAttr(m, e, j)
	a = m.M
	if q != 0 {
		goto g
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto v
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if ai == 2 {
		goto w
	}
	Fn187(m, b+143)
	a = m.M
w:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	if ah == ak {
		goto x
	}
	p = b + 104
	A = 0
	al = m.G0
	B = 48
	d = al - B
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(A)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(am)
	Fn3039(m, d+36, d+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aL
	m.G0 = d + B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if q != 0 {
		goto t
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
x:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn189(m, b+64)
	a = m.M
	goto g
u:
	an = m.G1
	Fn167(m, an+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
}
func Fn805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b {
	default:
		c = m.G1
		d = Fn439(m, l1, c+203212, 4)
		a = m.M
		return d
	case 1:
		e = m.G1
		f = Fn439(m, l1, e+203457, 3)
		a = m.M
		return f
	case 2:
		g = m.G1
		h = Fn439(m, l1, g+67758, 12)
		a = m.M
		return h
	case 3:
		i = m.G1
		j = Fn439(m, l1, i+205062, 4)
		a = m.M
		return j
	case 4:
		k = m.G1
		l = Fn439(m, l1, k+203292, 5)
		a = m.M
		return l
	case 5:
		n = m.G1
		o = Fn439(m, l1, n+67770, 14)
		a = m.M
		return o
	case 6:
		p = m.G1
		q = Fn439(m, l1, p+203044, 7)
		a = m.M
		return q
	case 7:
		r = m.G1
		s = Fn439(m, l1, r+52843, 8)
		a = m.M
		return s
	case 8:
		t = m.G1
		u = Fn439(m, l1, t+52851, 3)
		a = m.M
		return u
	case 9:
		v = m.G1
		w = Fn439(m, l1, v+67784, 12)
		a = m.M
		return w
	case 10:
		x = m.G1
		y = Fn439(m, l1, x+461677, 5)
		a = m.M
		return y
	case 11:
		z = m.G1
		A = Fn439(m, l1, z+67796, 9)
		a = m.M
		return A
	case 12:
		B = m.G1
		C = Fn439(m, l1, B+52875, 4)
		a = m.M
		return C
	case 13:
		D = m.G1
		E = Fn439(m, l1, D+53001, 5)
		a = m.M
		return E
	case 14:
		F = m.G1
		G = Fn439(m, l1, F+459993, 3)
		a = m.M
		return G
	case 15:
		H = m.G1
		I = Fn439(m, l1, H+52879, 9)
		a = m.M
		return I
	case 16:
		J = m.G1
		K = Fn439(m, l1, J+43841, 5)
		a = m.M
		return K
	case 17:
		L = m.G1
		N = Fn439(m, l1, L+52897, 4)
		a = m.M
		return N
	case 18:
		O = m.G1
		P = Fn439(m, l1, O+52901, 10)
		a = m.M
		return P
	case 19:
		Q = m.G1
		R = Fn439(m, l1, Q+67805, 12)
		a = m.M
		return R
	case 20:
		S = m.G1
		T = Fn439(m, l1, S+52923, 7)
		a = m.M
		return T
	case 21:
		U = m.G1
		V = Fn439(m, l1, U+52854, 8)
		a = m.M
		return V
	case 22:
		W = m.G1
		X = Fn439(m, l1, W+52871, 4)
		a = m.M
		return X
	case 23:
		Y = m.G1
		Z = Fn439(m, l1, Y+51170, 4)
		a = m.M
		return Z
	case 24:
		aa = m.G1
		ab = Fn439(m, l1, aa+52862, 9)
		a = m.M
		return ab
	case 25:
		ac = m.G1
		ad = Fn439(m, l1, ac+42339, 3)
		a = m.M
		return ad
	case 26:
		ae = m.G1
		af = Fn439(m, l1, ae+67817, 14)
		a = m.M
		return af
	case 27:
		ag = m.G1
		ah = Fn439(m, l1, ag+67831, 21)
		a = m.M
		return ah
	case 28:
		ai = m.G1
		aj = Fn439(m, l1, ai+41386, 9)
		a = m.M
		return aj
	case 29:
		ak = m.G1
		al = Fn439(m, l1, ak+43846, 4)
		a = m.M
		return al
	case 30:
		am = m.G1
		an = Fn439(m, l1, am+52888, 9)
		a = m.M
		return an
	case 31:
		ao = m.G1
		ap = Fn439(m, l1, ao+53372, 4)
		a = m.M
		return ap
	case 32:
		aq = m.G1
		ar = Fn439(m, l1, aq+210784, 7)
		a = m.M
		return ar
	case 33:
		as = m.G1
		at = Fn439(m, l1, as+43161, 4)
		a = m.M
		return at
	case 34:
		au = m.G1
		av = Fn439(m, l1, au+53006, 7)
		a = m.M
		return av
	case 35:
		aw = m.G1
		ax = Fn439(m, l1, aw+67852, 12)
		a = m.M
		return ax
	case 36:
		ay = m.G1
		az = Fn439(m, l1, ay+67864, 12)
		a = m.M
		return az
	case 37:
		aA = m.G1
		aB = Fn439(m, l1, aA+67876, 12)
		a = m.M
		return aB
	case 38:
		aC = m.G1
		aD = Fn439(m, l1, aC+67888, 12)
		a = m.M
		return aD
	case 39:
		aE = m.G1
		aF = Fn439(m, l1, aE+330755, 7)
		a = m.M
		return aF
	}
}
func Fn947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, b, z, A, B, C, j, k, D, E, F, G, H, I, g, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, c, l int32
	var n, h, d, o, p, q, r, s, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, e, t, u, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, i, v, w, a7, a8, f, a9, x int32
	var ba, bb, bc, bd int64
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	if l4 != l6 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, l1, l2)
	a = m.M
	if C != 0 {
		c = 1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if D&128 == 0 {
		goto f
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75296, 3)
	a = m.M
	if I != 0 {
		c = 1
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 521948
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	K = Fn840(m, b, k, j)
	a = m.M
	if K != 0 {
		c = g
		goto a
	}
	L = m.G1
	N = Fn840(m, b, L+209496, 2)
	a = m.M
	if N != 0 {
		c = g
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	P = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, O, b+16)
	a = m.M
	if R != 0 {
		c = g
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75299, 2)
	a = m.M
	c = W
a:
	l = 12
	n = l4 + -1
	h = l3 + l
	d = l5 + l
	o = c
g:
	if o&1 != 0 {
		goto b
	}
	p = -4
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(h+p)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ap&128 != 0 {
		goto h
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, aq+208740, 2)
	a = m.M
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, r, s)
	a = m.M
	if ay != 0 {
		goto b
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, az+209496, 2)
	a = m.M
	if aD != 0 {
		e = 1
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, aE, l0)
	a = m.M
	e = aH
c:
	t = 8
	u = n + -1
	if u != 0 {
		n = u
		h = h + t
		d = d + t
		o = e
		goto g
	}
	if e != 0 {
		i = 1
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aW&128 != 0 {
		goto i
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aY, aX+75474, 2)
	a = m.M
	i = a1
d:
	m.G0 = b + 32
	return i
e:
	v = 0
	w = 16
	a7 = m.G1
	a8 = m.G0
	f = a8 - w
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	a9 = m.G1
	x = a9 + 521820
	Fn784(m, v, f+8, x, f+12, x, v, l4, a7+522036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+75293, 3)
	a = m.M
	if ab != 0 {
		c = 1
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, k, j)
	a = m.M
	if af != 0 {
		c = 1
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+209496, 2)
	a = m.M
	if ak != 0 {
		c = 1
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l5)))
	am = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, al, l0)
	a = m.M
	c = ao
	goto a
b:
	e = 1
	goto c
h:
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ + 521948
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aK = Fn840(m, b, r, s)
	a = m.M
	if aK != 0 {
		goto b
	}
	aL = m.G1
	aM = Fn840(m, b, aL+209496, 2)
	a = m.M
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, aN, b+16)
	a = m.M
	if aQ != 0 {
		goto b
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aS, aR+75299, 2)
	a = m.M
	e = aV
	goto c
i:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, a2+208778, 1)
	a = m.M
	i = a6
	goto d
}
func Fn1020(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, U, b, r, V, W, z, X, Y, i, e, l, Z, aa, ab, ac int32
	var ad, n, A, ae, B, c, af, ag, C, D, ah, j, f, o, ai, aj int32
	var ak, al, am, p, E, an, F, d, ao, ap, G, H, q, I, J, K int32
	var L, N, O, aq, ar, k, as, g, s, P, at, au, av, Q, t, R int32
	var h, u, S, v, aw, ax, ay, w int32
	var T, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, x int64
	y = 0
	T = 0
	U = m.G0
	b = U - 128
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.Env.PyEval_RestoreThread(m, W)
	a = m.M
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))))
	if X == y {
		goto j
	}
	Fn186(m)
	a = m.M
j:
	Y = m.G1
	i = m.Env.PyUnicode_FromStringAndSize(m, Y+43083, int32(8))
	a = m.M
	if i == 0 {
		goto k
	}
	e = m.Env.PyImport_Import(m, i)
	a = m.M
	if e != 0 {
		goto c
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto l
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if ab == 2 {
		goto m
	}
	Fn187(m, b+127)
	a = m.M
m:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if aa == ad {
		goto n
	}
	n = b + 16
	A = 0
	ae = m.G0
	B = 48
	c = ae - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(af)
	Fn3039(m, c+36, c+47)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aC
	m.G0 = c + B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
c:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	if e != 0 {
		goto o
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
p:
	k = -1
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as == 0 {
		h = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto r
	}
	m.T0[P].(func(*base.Module, int32))(m, s)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if at == 0 {
		h = k
		goto a
	}
	m.Env.Free(m, s)
	a = m.M
	h = k
a:
	u = h
	x = T
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if aw < 1 {
		w = v
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v+4)))
	m.Env.Free(m, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	w = ay
s:
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = u
	m.G0 = b + 128
	return 1
n:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn189(m, b+48)
	a = m.M
	goto c
k:
	ag = m.G1
	Fn167(m, ag+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ah = m.G1
	j = m.Env.PyUnicode_FromStringAndSize(m, ah+43072, int32(11))
	a = m.M
	if j == 0 {
		goto t
	}
	f = m.Env.PyObject_GetAttr(m, e, j)
	a = m.M
	if f != 0 {
		goto f
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto u
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	if ak == 2 {
		goto v
	}
	Fn187(m, b+127)
	a = m.M
v:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	if aj == am {
		goto w
	}
	p = b + 88
	E = 0
	an = m.G0
	F = 48
	d = an - F
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(E)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ao)
	Fn3039(m, d+36, d+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aO
	m.G0 = d + F
f:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if f != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = b + 88
	aP = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J == 0 {
		goto h
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		goto p
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = ar
	x = aT
	goto e
w:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn189(m, b+88)
	a = m.M
	goto f
t:
	ap = m.G1
	Fn167(m, ap+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
x:
	Fn434(m, b+8, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto b
	}
	goto h
q:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	if !(0 < av) {
		Fn224(m, g)
		a = m.M
		h = k
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		u = k
		x = T
		goto e
	}
	t = -1
	R = Q + t
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = t
	goto a
}
func Fn1029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, S, T, b, f, i, v, l, w, d, x, y, n, z, o, p int32
	var U, V, q, r, A, s, e, t, j, B, k, W, X, Y, Z, aa int32
	var C, ab, D, c, ac, E, F, G, H, I, ad, g, u, J, ae, af int32
	var ag, K, L, ah, N, ai, h, aj, O, P, Q int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG int64
	R = l3
	S = l4
	T = m.G0
	b = T - 224
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(R)
	Fn991(m, b, l2)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	v = f * 56
	l = i + v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	w = b + 223
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	d = m.Env.PyList_New(m, f)
	a = m.M
	if d == 0 {
		goto g
	}
	x = b + 108
	if f == 0 {
		s = i
		goto c
	}
	y = 0
	n = y
	z = v
	o = y
	p = i
h:
	U = Fn1030(m, x, p)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(V+o))) = U
	q = p + 56
	if f+-1 == n {
		goto i
	}
	r = n + 1
	A = z + -56
	if A == 0 {
		goto j
	}
	n = r
	z = A
	o = o + 4
	p = q
	goto h
a:
	m.G0 = b + 224
	return
b:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if aC != 1 {
		goto k
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	if f == r {
		goto b
	}
	N = m.G1
	ai = m.G0
	h = ai - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 136
	aj = m.G1
	O = aj + 595240
	Fn784(m, 0, h+8, O, h+12, O, N+202171, 205, N+496920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G1
	Fn167(m, ah+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if s == l {
		goto b
	}
	e = b + 184
	t = s
m:
	j = Fn1030(m, x, t)
	a = m.M
	B = m.Env.PyList_Append(m, d, j)
	a = m.M
	if -1 < B {
		goto d
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto n
	}
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if Y == 2 {
		goto o
	}
	Fn187(m, b+223)
	a = m.M
o:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if X == aa {
		goto l
	}
	C = 0
	ab = m.G0
	D = 48
	c = ab - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(C)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ac)
	Fn3039(m, c+36, c+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ao
	m.G0 = c + D
	ap = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
d:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if B < 0 {
		goto p
	}
	G = t + 56
	if G != l {
		t = G
		goto m
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	s = q
	goto c
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if aB == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ad == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == 0 {
		goto r
	}
	m.T0[J].(func(*base.Module, int32))(m, u)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae == 0 {
		goto a
	}
	m.Env.Free(m, u)
	a = m.M
	goto a
n:
	Fn189(m, b+144)
	a = m.M
	goto d
q:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	if !(0 < ag) {
		Fn224(m, g)
		a = m.M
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
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
}
func Fn1060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, l, n, H, I, o, J, K, p, q, g, L, N, O, P int32
	var Q, h, r, R, s, c, S, i, d, T, U, V, t, W, u, j int32
	var X, v, Y, e, Z, aa, k, w, ab, f, ac, ad, ae, af, ag, ah int32
	var x, ai, aj, ak, al, am, y, z, A, B, an, ao, C, ap, aq, ar int32
	var D, as, at, au, E, av, F int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR int64
	G = m.G0
	b = G - 176
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	l = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aw
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if n != 2 {
		goto h
	}
	o = l + 499272
i:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	q = m.Env.PyDict_GetItemRef(m, K, J, b+128)
	a = m.M
	if q < p {
		goto j
	}
	if q != 0 {
		goto k
	}
c:
	at = m.G1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[6]))))
	if au == 3 {
		goto l
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E + 500840
	Fn1058(m, E+500844, b+128)
	a = m.M
l:
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av + 500840
d:
	F = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 176
	return
h:
	H = m.G1
	I = Fn272(m, H+499268, b+128)
	a = m.M
	o = I
	goto i
n:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	switch z & 255 {
	default:
		goto c
	case 1:
		goto q
	case 2:
		goto r
	}
e:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	F = 1
	goto m
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if U&16 != 0 {
		goto s
	}
	V = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < t {
		goto t
	}
	W = m.G6
	*(*int32)(unsafe.Add(a, uint32(W))) = t + 1
t:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
u:
	j = m.Env.Malloc(m, int32(8))
	a = m.M
	if j == 0 {
		goto n
	}
	X = m.G6
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(v)
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 526564
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	y = 1
	z = n
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if y == 0 {
		goto p
	}
	goto e
j:
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto w
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if O == 2 {
		goto x
	}
	Fn187(m, b+175)
	a = m.M
x:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if N == Q {
		goto o
	}
	h = b + 96
	r = 0
	R = m.G0
	s = 48
	c = R - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(S)
	Fn3039(m, c+36, c+47)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aA
	m.G0 = c + s
y:
	i = b + 96
	aB = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	goto e
w:
	Fn189(m, b+96)
	a = m.M
	goto y
z:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	y = 0
	z = am
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+168)
	a = m.M
	if e == 0 {
		Fn239(m, b+136)
		a = m.M
		aF = *(*int64)(unsafe.Add(a, uint32(b)+140))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(b)+148))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+156))
		*(*int64)(unsafe.Add(a, uint32(b)+76)) = aH
		Z = *(*int32)(unsafe.Add(a, uint32(b)+164))
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(b)+136))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
		goto f
	}
	k = b + 48
	w = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ab = m.G0
	f = ab - 16
	m.G0 = f
	switch w + -4 {
	case 0:
		goto A
	default:
	case 3:
		goto B
	case 5:
		goto C
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	ah = m.G2
	x = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(ah+x)<<32 | base.I64_extend_i32_u(f)
	ai = m.G1
	Fn975(m, b+56, ai+34089, f+x)
	a = m.M
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aj)
b:
	m.G0 = f + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if al != 1 {
		goto z
	}
	goto f
D:
	ak = 512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ak)
	goto b
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if af^1769108595|(ag^1936158313) == 0 {
		goto D
	}
	goto a
C:
	aI = *(*int64)(unsafe.Add(a, uint32(e)))
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aI^8389750308618530659|(aJ^115) != 0 {
		goto a
	}
	ae = 256
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ae)
	goto b
A:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac != 1819047278 {
		goto a
	}
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ad)
	goto b
r:
	aq = m.G1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[9]))))
	if ar == 3 {
		goto E
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D + 500848
	Fn1058(m, D+500852, b+128)
	a = m.M
E:
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as + 500848
	goto d
q:
	an = m.G1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[10]))))
	if ao == 3 {
		goto F
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C + 500856
	Fn1058(m, C+500860, b+128)
	a = m.M
F:
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap + 500856
	goto d
}
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, h, B, C, D, j, k, E, F, d, f, G, H, I, J int32
	var l, n, o, K, L, p, N, O, P, q, Q, r, s, R, S, T int32
	var U, V, W, t, X, u, v, Y, Z, g, w, x, c, i, aa, ab int32
	var ac, y, ad, z, ae, e, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	A = m.G0
	b = A - 64
	m.G0 = b
	h = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ag
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if B != 2 {
		goto g
	}
	j = h + 507684
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn1091(m, b+8, k, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
a:
	m.G0 = b + 64
	return
g:
	C = m.G1
	D = Fn272(m, C+507680, b+48)
	a = m.M
	j = D
	goto h
j:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != -1 {
		goto k
	}
	c = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ap
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if aa != 2 {
		goto l
	}
	y = i + 507700
m:
	Fn974(m, b+8, k, y)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad == 0 {
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + -1
	if z != 1 {
		goto e
	}
	Fn489(m, b+4)
	a = m.M
e:
	if !(uint32(f+-1) <= 4294967293) {
		goto a
	}
c:
	m.Env.Free(m, d)
	a = m.M
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch G + -3 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
f:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 56
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 59840
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x + 493600
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if f != 0 {
		goto c
	}
	goto a
q:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	p = d + 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if (L^28265|(N^116))&65535 != 0 {
		goto s
	}
	O = m.G1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[17]))))
	if P == 3 {
		goto t
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 502048
	Fn1058(m, q+502052, b+8)
	a = m.M
t:
	Q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	if s < 0 {
		goto d
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	c = S
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if H^1634692198|(I^116) != 0 {
		goto f
	}
	Fn1060(m, b+8, l2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 1 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	c = K
	goto b
s:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if (T^29811|(U^114))&65535 != 0 {
		goto f
	}
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))))
	if W == 3 {
		goto u
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 500872
	Fn1058(m, t+500876, b+8)
	a = m.M
u:
	X = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v < 0 {
		goto d
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	c = Z
	goto b
l:
	ab = m.G1
	ac = Fn272(m, ab+507696, b+48)
	a = m.M
	y = ac
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	af = 43
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if 4294967293 < uint32(f+-1) {
		goto a
	}
	goto c
	goto c
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, A, b, c, d, e, f, g, h, B, l, j, n, i, k int64
	var o, C, D, x, E, q, F, y, W int64
	var X, Y, t, p, G, u, H, I, z, J, K, Z, aa, v, L, N int32
	var ab, O, w, P, Q, ac, R, ad, S, T, U, V int32
	_ = Y
	r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s = r ^ base.I64_extend_i32_u(l1)
	A = 3278503208170049880
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	B = -6364136223846793006
	l = (s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))) * B
	j = s*A ^ base.I64_extend_i32_u(l2) ^ (l<<(uint(b)%64) | l&c<<(uint(d)%64) | (l&e<<(uint(f)%64) | l&g<<(uint(h)%64)) | (int64(uint64(l)>>(uint(h)%64))&g | int64(uint64(l)>>(uint(f)%64))&e | (int64(uint64(l)>>(uint(d)%64))&c | int64(uint64(l)>>(uint(b)%64)))))
	n = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * B
	i = n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64)))) ^ j*A
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	C = base.I64_rotl(o<<(uint(b)%64)|o&c<<(uint(d)%64)|(o&e<<(uint(f)%64)|o&g<<(uint(h)%64))|(int64(uint64(o)>>(uint(h)%64))&g|int64(uint64(o)>>(uint(f)%64))&e|(int64(uint64(o)>>(uint(d)%64))&c|int64(uint64(o)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X != 0 {
		goto c
	}
	Y = Fn1249(m, l0, l0+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int64(uint64(C) >> 25)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 0
	u = t & base.I32_wrap_i64(C)
	H = G
	I = G
	z = 0
d:
	x = *(*int64)(unsafe.Add(a, uint32(p+u)))
	E = x ^ D&127*72340172838076673
	q = (E ^ -1) & (E + -72340172838076673) & -9187201950435737472
a:
	if q == 0 {
		goto e
	}
	F = (q + -1) & q
	J = 3
	K = p - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(q)))>>(uint(J)%32))+u)&t<<(uint(J)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(K+-8)))
	if l1 != Z {
		q = F
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(K+-4)))
	if l2 != aa {
		q = F
		goto a
	}
f:
	return base.B2i32(q != 0)
b:
	V = I + 8
	u = (V + u) & t
	H = T
	I = V
	z = U
	goto d
g:
	T = 0
	U = z
	goto b
e:
	y = x & -9187201950435737472
	if H == 1 {
		v = z
		goto h
	}
	if y == 0 {
		goto g
	}
	v = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(y)))>>3) + u) & t
h:
	if y&(x<<1) == 0 {
		T = 1
		U = v
		goto b
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(p+v))))
	if L < 0 {
		O = L
		w = v
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(p)))
	N = int32(uint32(base.I32_wrap_i64(base.I64_ctz(W&-9187201950435737472))) >> 3)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p+N))))
	O = ab
	w = N
i:
	P = base.I32_wrap_i64(D) & 127
	*(*uint8)(unsafe.Add(a, uint32(p+w))) = uint8(P)
	Q = -8
	*(*uint8)(unsafe.Add(a, uint32(p+(w+Q)&t+8))) = uint8(P)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac - O&R
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + R
	S = p - w<<3
	*(*int32)(unsafe.Add(a, uint32(S+Q))) = l1
	*(*int32)(unsafe.Add(a, uint32(S+-4))) = l2
	goto f
}
func Fn1260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, l, E, F, f, G, H, I, J, n, K, L, g, N, O int32
	var P, e, o, Q, R, h, S, T, U, V, i, W, X, Y, Z, j int32
	var r, aa, s, ab, t, u, v, ac, ad, ae, af, p, ag, ah, ai, aj int32
	var ak, d, q, al, am, c, w, x, k int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, y, z, A, B, C int64
	D = m.G0
	b = D - 128
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = m.G25
	if l == E {
		goto h
	}
	F = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f {
		n = l
		goto c
	}
	G = m.G25
	*(*int32)(unsafe.Add(a, uint32(G))) = f + 1
	if f == 1073741823 {
		n = l
		goto c
	}
	H = m.G25
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	if f != 0 {
		n = l
		goto c
	}
	I = m.G25
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = J
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if K&8 != 0 {
		goto i
	}
	L = m.G25
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= g {
		goto d
	}
	N = m.G25
	*(*int32)(unsafe.Add(a, uint32(N))) = g + 1
	if g == 1073741823 {
		goto d
	}
	O = m.G25
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	if g != 0 {
		goto d
	}
	P = m.G25
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
d:
	if l2 != 0 {
		goto b
	}
	e = b + 40 | 4
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if Q&16 != 0 {
		goto j
	}
	R = m.G6
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741824 <= h {
		i = o
		goto e
	}
	S = m.G6
	*(*int32)(unsafe.Add(a, uint32(S))) = h + 1
	if h == 1073741823 {
		i = o
		goto e
	}
	T = m.G6
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	if h != 0 {
		i = o
		goto e
	}
	U = m.G6
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = V
e:
	W = m.G21
	if i == W {
		goto g
	}
	X = m.G21
	Y = m.Env.PyType_IsSubtype(m, i, X)
	a = m.M
	if Y != 0 {
		goto g
	}
	Z = m.G21
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	if j < 1073741824 {
		goto k
	}
b:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	x = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	k = m.G1
	y = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 128
	return
l:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = av
	goto a
g:
	ak = m.Env.PyByteArray_AsString(m, l1)
	a = m.M
	d = m.Env.PyByteArray_Size(m, l1)
	a = m.M
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	goto f
k:
	ah = m.G21
	*(*int32)(unsafe.Add(a, uint32(ah))) = j + 1
	if j == 1073741823 {
		goto b
	}
	ai = m.G21
	*(*int32)(unsafe.Add(a, uint32(ai))) = j
	if j != 0 {
		goto b
	}
	aj = m.G21
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto b
j:
	Fn1265(m, b+80, l1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == -1 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	an = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
p:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967297
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
q:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967297
	goto a
o:
	Fn1266(m, b, l3, u, t)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad != -1 {
		Fn1267(m, b+40, b, l1)
		a = m.M
		aq = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aq
		ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
		af = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(l0))) = af
		p = b + 56
		ar = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
		at = *(*int64)(unsafe.Add(a, uint32(p)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	au = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	goto f
n:
	q = m.Env.Malloc(m, d)
	a = m.M
	if q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto s
	}
	base.MemoryCopy(m, q, ak, d)
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	goto f
r:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, t, O, P, g, u, l, Q, v, e, R, S, T, U, V int32
	var h, w, W, x, c, X, Y, n, Z, aa, d, o, i, p, j, ab int32
	var ac, ad, y, z, ae, q, af, f, r, ag, A, ah, B, k, ai, C int32
	var aj, ak, al, D, E, F, G, am, H, I, J int32
	var an, ao, ap, aq, K, ar, as, at, au, L, s, av int64
	N = m.G0
	b = N - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 51523
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 51878
	if l1 == 0 {
		goto e
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.Env.PyUnicode_FromStringAndSize(m, O+51523, int32(13))
	a = m.M
	if g == 0 {
		goto f
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	l = m.Env.PyDict_GetItemRef(m, P, g, b+64)
	a = m.M
	if l < u {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l != 0 {
		goto h
	}
	v = 0
i:
	d = v
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		p = o
		goto d
	}
	i = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i != 0 {
		p = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = i
d:
	if 0 <= l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 32
	ar = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
b:
	m.G0 = b + 128
	return
k:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G1
	Fn167(m, aa+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G2
	n = 8
	K = base.I64_extend_i32_u(Y+n) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K | base.I64_extend_i32_u(b+n)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K | base.I64_extend_i32_u(b+16)
	Z = m.G1
	Fn351(m, l0+n, Z+3932, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
g:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto m
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if T == 2 {
		goto n
	}
	Fn187(m, b+127)
	a = m.M
n:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	if S == V {
		goto l
	}
	h = b + 32
	w = 0
	W = m.G0
	x = 48
	c = W - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aq
	m.G0 = c + x
	d = e
	goto c
h:
	v = Q
	goto i
m:
	Fn189(m, b+32)
	a = m.M
	d = e
	goto c
j:
	if d == 0 {
		goto o
	}
	ab = m.G15
	if d != ab {
		goto p
	}
	y = 0
	z = p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	H = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
s:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 13
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A + 43198
	ah = m.G2
	B = 8
	s = base.I64_extend_i32_u(ah+B) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s | base.I64_extend_i32_u(b+B)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s | base.I64_extend_i32_u(b+16)
	Fn214(m, b+112, A+2208, b+64)
	a = m.M
	k = m.Env.Malloc(m, int32(12))
	a = m.M
	if k == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(k))) = av
	if ag == 0 {
		goto a
	}
	if r == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == 0 {
		goto u
	}
	m.T0[C].(func(*base.Module, int32))(m, r)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj == 0 {
		goto a
	}
	m.Env.Free(m, r)
	a = m.M
a:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = am + 493136
	H = G
	goto r
o:
	ae = m.G2
	q = 8
	L = base.I64_extend_i32_u(ae+q) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L | base.I64_extend_i32_u(b+q)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L | base.I64_extend_i32_u(b+16)
	af = m.G1
	Fn351(m, l0+q, af+3932, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
p:
	Fn484(m, b+64, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac != 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = 1
	z = ad
	goto q
t:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	if !(0 < al) {
		Fn224(m, f)
		a = m.M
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
}
func Fn1465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, c, j, e, s, t, u, v, w, x, y, k, b, z, f int32
	var l, A, n, o, p, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, q, U, V, W, X, Y, g, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, d int32
	var aZ, a0 int64
	i = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, j+65501, 16)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = m.G2
	x = Fn302(m, c+8, j+64619, 6, e+24, w+240)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y == i {
		goto c
	}
	d = 1
a:
	m.G0 = c + 32
	return d
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if z&128 != 0 {
		goto d
	}
	f = 1
	l = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = k & f
	if n != 0 {
		goto e
	}
	o = l + 75293
f:
	if n != 0 {
		goto g
	}
	p = 3
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, o, p)
	a = m.M
	if D != 0 {
		d = f
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+65294, 13)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209496, 2)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn786(m, P, Q, R, S)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aj&128 != 0 {
		goto j
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+208740, 2)
	a = m.M
	if ao == 0 {
		goto k
	}
	d = 1
	goto a
d:
	q = 1
	if k&q != 0 {
		goto l
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75296, 3)
	a = m.M
	if Y != 0 {
		d = q
		goto a
	}
l:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aa = Fn840(m, c+16, Z+65294, 13)
	a = m.M
	if aa != 0 {
		d = g
		goto a
	}
	ab = m.G1
	ac = Fn840(m, c+16, ab+209496, 2)
	a = m.M
	if ac != 0 {
		d = g
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = Fn786(m, ae, af, c+16, ad+521948)
	a = m.M
	if ag != 0 {
		d = g
		goto a
	}
	ah = m.G1
	ai = Fn840(m, c+16, ah+75299, 2)
	a = m.M
	if ai == 0 {
		goto i
	}
	d = 1
	goto a
e:
	o = l + 208740
	goto f
g:
	p = 2
	goto h
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aO&128 != 0 {
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, aP+75474, 2)
	a = m.M
	d = aT
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = Fn786(m, aJ, aK, aL, aM)
	a = m.M
	if aN != 0 {
		d = 1
		goto a
	}
	goto b
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a0
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(h)
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aA = Fn840(m, c+16, az+480022, 4)
	a = m.M
	if aA != 0 {
		d = h
		goto a
	}
	aB = m.G1
	aC = Fn840(m, c+16, aB+209496, 2)
	a = m.M
	if aC != 0 {
		d = h
		goto a
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = Fn786(m, aE, aF, c+16, aD+521948)
	a = m.M
	if aG != 0 {
		d = h
		goto a
	}
	aH = m.G1
	aI = Fn840(m, c+16, aH+75299, 2)
	a = m.M
	if aI == 0 {
		goto b
	}
	d = 1
	goto a
k:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+480022, 4)
	a = m.M
	if at != 0 {
		d = 1
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, au+209496, 2)
	a = m.M
	if ay == 0 {
		goto n
	}
	d = 1
	goto a
m:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+208778, 1)
	a = m.M
	d = aY
	goto a
}
func Fn1480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, c, j, e, s, t, u, v, w, x, y, k, b, z, f int32
	var l, A, n, o, p, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, q, U, V, W, X, Y, g, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, d int32
	var aZ, a0 int64
	i = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, j+62276, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = m.G2
	x = Fn302(m, c+8, j+51596, 5, e+24, w+89)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y == i {
		goto c
	}
	d = 1
a:
	m.G0 = c + 32
	return d
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if z&128 != 0 {
		goto d
	}
	f = 1
	l = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = k & f
	if n != 0 {
		goto e
	}
	o = l + 75293
f:
	if n != 0 {
		goto g
	}
	p = 3
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, o, p)
	a = m.M
	if D != 0 {
		d = f
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+62295, 10)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209496, 2)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn786(m, P, Q, R, S)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aj&128 != 0 {
		goto j
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+208740, 2)
	a = m.M
	if ao == 0 {
		goto k
	}
	d = 1
	goto a
d:
	q = 1
	if k&q != 0 {
		goto l
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75296, 3)
	a = m.M
	if Y != 0 {
		d = q
		goto a
	}
l:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aa = Fn840(m, c+16, Z+62295, 10)
	a = m.M
	if aa != 0 {
		d = g
		goto a
	}
	ab = m.G1
	ac = Fn840(m, c+16, ab+209496, 2)
	a = m.M
	if ac != 0 {
		d = g
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = Fn786(m, ae, af, c+16, ad+521948)
	a = m.M
	if ag != 0 {
		d = g
		goto a
	}
	ah = m.G1
	ai = Fn840(m, c+16, ah+75299, 2)
	a = m.M
	if ai == 0 {
		goto i
	}
	d = 1
	goto a
e:
	o = l + 208740
	goto f
g:
	p = 2
	goto h
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aO&128 != 0 {
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, aP+75474, 2)
	a = m.M
	d = aT
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = Fn786(m, aJ, aK, aL, aM)
	a = m.M
	if aN != 0 {
		d = 1
		goto a
	}
	goto b
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a0
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(h)
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aA = Fn840(m, c+16, az+480022, 4)
	a = m.M
	if aA != 0 {
		d = h
		goto a
	}
	aB = m.G1
	aC = Fn840(m, c+16, aB+209496, 2)
	a = m.M
	if aC != 0 {
		d = h
		goto a
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = Fn786(m, aE, aF, c+16, aD+521948)
	a = m.M
	if aG != 0 {
		d = h
		goto a
	}
	aH = m.G1
	aI = Fn840(m, c+16, aH+75299, 2)
	a = m.M
	if aI == 0 {
		goto b
	}
	d = 1
	goto a
k:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+480022, 4)
	a = m.M
	if at != 0 {
		d = 1
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, au+209496, 2)
	a = m.M
	if ay == 0 {
		goto n
	}
	d = 1
	goto a
m:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+208778, 1)
	a = m.M
	d = aY
	goto a
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, c, j, e, s, t, u, v, w, x, y, k, b, z, f int32
	var l, A, n, o, p, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, q, U, V, W, X, Y, g, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, d int32
	var aZ, a0 int64
	i = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, j+62305, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = m.G2
	x = Fn302(m, c+8, j+51596, 5, e+24, w+89)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y == i {
		goto c
	}
	d = 1
a:
	m.G0 = c + 32
	return d
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if z&128 != 0 {
		goto d
	}
	f = 1
	l = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = k & f
	if n != 0 {
		goto e
	}
	o = l + 75293
f:
	if n != 0 {
		goto g
	}
	p = 3
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, o, p)
	a = m.M
	if D != 0 {
		d = f
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+62295, 10)
	a = m.M
	if I != 0 {
		d = f
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209496, 2)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn786(m, P, Q, R, S)
	a = m.M
	if T != 0 {
		d = f
		goto a
	}
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aj&128 != 0 {
		goto j
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+208740, 2)
	a = m.M
	if ao == 0 {
		goto k
	}
	d = 1
	goto a
d:
	q = 1
	if k&q != 0 {
		goto l
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75296, 3)
	a = m.M
	if Y != 0 {
		d = q
		goto a
	}
l:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aa = Fn840(m, c+16, Z+62295, 10)
	a = m.M
	if aa != 0 {
		d = g
		goto a
	}
	ab = m.G1
	ac = Fn840(m, c+16, ab+209496, 2)
	a = m.M
	if ac != 0 {
		d = g
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = Fn786(m, ae, af, c+16, ad+521948)
	a = m.M
	if ag != 0 {
		d = g
		goto a
	}
	ah = m.G1
	ai = Fn840(m, c+16, ah+75299, 2)
	a = m.M
	if ai == 0 {
		goto i
	}
	d = 1
	goto a
e:
	o = l + 208740
	goto f
g:
	p = 2
	goto h
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aO&128 != 0 {
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, aP+75474, 2)
	a = m.M
	d = aT
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = Fn786(m, aJ, aK, aL, aM)
	a = m.M
	if aN != 0 {
		d = 1
		goto a
	}
	goto b
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a0
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(h)
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	aA = Fn840(m, c+16, az+480022, 4)
	a = m.M
	if aA != 0 {
		d = h
		goto a
	}
	aB = m.G1
	aC = Fn840(m, c+16, aB+209496, 2)
	a = m.M
	if aC != 0 {
		d = h
		goto a
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = Fn786(m, aE, aF, c+16, aD+521948)
	a = m.M
	if aG != 0 {
		d = h
		goto a
	}
	aH = m.G1
	aI = Fn840(m, c+16, aH+75299, 2)
	a = m.M
	if aI == 0 {
		goto b
	}
	d = 1
	goto a
k:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+480022, 4)
	a = m.M
	if at != 0 {
		d = 1
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, au+209496, 2)
	a = m.M
	if ay == 0 {
		goto n
	}
	d = 1
	goto a
m:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+208778, 1)
	a = m.M
	d = aY
	goto a
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, h, E, F, G, o, H, I, d, J, p, q, f, r, s int32
	var K, L, e, g, N, O, P, t, u, Q, R, v, w, S, i, x int32
	var T, U, V, j, y, k, z, l, A, n, c, W, B int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, C, aq int64
	D = m.G0
	b = D - 224
	m.G0 = b
	h = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = X
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 223
	if E != 2 {
		goto g
	}
	o = h + 511796
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1114(m, b+72, H, o)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I != 1 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
g:
	F = m.G1
	G = Fn272(m, F+511792, b+208)
	a = m.M
	o = G
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn1428(m, b+24, b+68, l2, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J != 1 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	Fn1730(m, b+112, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K != 1 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + -1
	if B != 1 {
		goto a
	}
	Fn1374(m, b+20)
	a = m.M
	goto a
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn1051(m, b+152, b+112|4)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if N != 1 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if 0 < P {
		goto m
	}
	Fn224(m, g)
	a = m.M
c:
	if e == 0 {
		goto b
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if 0 < R {
		goto n
	}
	Fn224(m, e)
	a = m.M
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	i = 8
	Fn1429(m, b+i, f+i)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	x = m.G2
	C = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(x+i)<<(uint(C)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(x+33)<<(uint(C)%64) | base.I64_extend_i32_u(b+24)
	T = m.G1
	Fn214(m, b+196, T+30823, b+72)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, V)
	a = m.M
o:
	if l2 == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y < 1073741824 {
		l = j
		A = y
		goto e
	}
	n = j
f:
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 31
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	aq = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aq
	W = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
	n = l
	goto f
p:
	k = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		n = k
		goto f
	}
	l = k
	A = z
	goto e
q:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, h, E, F, G, o, H, I, d, J, p, q, f, r, s int32
	var K, L, e, g, N, O, P, t, u, Q, R, v, w, S, i, x int32
	var T, U, V, j, y, k, z, l, A, n, c, W, B int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, C, aq int64
	D = m.G0
	b = D - 224
	m.G0 = b
	h = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = X
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 223
	if E != 2 {
		goto g
	}
	o = h + 510052
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1114(m, b+72, H, o)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I != 1 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
g:
	F = m.G1
	G = Fn272(m, F+510048, b+208)
	a = m.M
	o = G
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn1428(m, b+24, b+68, l2, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J != 1 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	Fn1730(m, b+112, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K != 1 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + -1
	if B != 1 {
		goto a
	}
	Fn1374(m, b+20)
	a = m.M
	goto a
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn1051(m, b+152, b+112|4)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if N != 1 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if 0 < P {
		goto m
	}
	Fn224(m, g)
	a = m.M
c:
	if e == 0 {
		goto b
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if 0 < R {
		goto n
	}
	Fn224(m, e)
	a = m.M
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	i = 8
	Fn1429(m, b+i, f+i)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	x = m.G2
	C = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(x+i)<<(uint(C)%64) | base.I64_extend_i32_u(b+208)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(x+33)<<(uint(C)%64) | base.I64_extend_i32_u(b+24)
	T = m.G1
	Fn214(m, b+196, T+30849, b+72)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, V)
	a = m.M
o:
	if l2 == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y < 1073741824 {
		l = j
		A = y
		goto e
	}
	n = j
f:
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 30
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	aq = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aq
	W = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
	n = l
	goto f
p:
	k = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		n = k
		goto f
	}
	l = k
	A = z
	goto e
q:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, c, k, I, d, h, l, i, n, j, o, g int32
	var J, K, L, p, q, N, O, r, s, P, Q, t, u, R, S, v int32
	var w, T, U, V, W, X, Y, Z, x, aa, ab, ac, ad, f, e, ae int32
	var y, af, ag, z, A, ah, ai, B, C, D int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as int64
	E = m.G0
	b = E - 128
	m.G0 = b
	Fn1730(m, b+48, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F != 1 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
k:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	if H <= 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l2 == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l < 1073741824 {
		j = h
		o = l
		goto f
	}
	g = h
g:
	Fn1051(m, b+88, b+48|4)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J != 1 {
		goto o
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	if 0 < L {
		goto p
	}
	Fn224(m, g)
	a = m.M
h:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if 0 < O {
		goto i
	}
	Fn224(m, c)
	a = m.M
b:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	if 0 < Q {
		goto q
	}
	Fn224(m, c)
	a = m.M
c:
	if d == 0 {
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	if S <= 0 {
		B = d
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
r:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	Fn224(m, B)
	a = m.M
	goto a
d:
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 32
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	as = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = as
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	if y < ag {
		goto t
	}
	Fn224(m, c)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if 0 < ai {
		goto s
	}
	B = f
	goto j
u:
	ac = m.G1
	ad = m.G1
	Fn217(m, ad+206209, 145, ac+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aa = m.G1
	ab = m.G1
	Fn217(m, ab+206209, 145, aa+515988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
	g = j
	goto g
n:
	i = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		g = i
		goto g
	}
	j = i
	o = n
	goto f
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	ar = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	U = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(U+33)<<32 | base.I64_extend_i32_u(b+24)
	V = m.G1
	Fn214(m, b+12, V+30435, b+40)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, X)
	a = m.M
v:
	if d != 0 {
		goto w
	}
	f = 0
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
p:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto i
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
w:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	if Z <= 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	f = d
	goto d
t:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, k, J, K, L, o, p, N, l, g, O, P, Q, q, R int32
	var S, r, f, h, T, U, V, W, X, i, s, Y, t, c, Z, j int32
	var u, v, w, x, y, aa, ab, ac, z, A, B, C, D, ad, e, n int32
	var ae, d, E, F, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, G, aE, aF, aG, aH, H int64
	I = m.G0
	b = I - 192
	m.G0 = b
	k = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ag
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if J != 2 {
		goto c
	}
	o = k + 504844
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn969(m, b+144, p, o)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if N != 1 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 192
	return
c:
	K = m.G1
	L = Fn272(m, K+504840, b+64)
	a = m.M
	o = L
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = m.G1
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 191
	E = m.G2
	H = 32
	F = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(E+28)<<(uint(H)%64) | base.I64_extend_i32_u(d+F)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(E+F)<<(uint(H)%64) | base.I64_extend_i32_u(d)
	af = m.G1
	Fn217(m, af+3518, d+16, n+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	al = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = al
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if O != 2 {
		goto i
	}
	q = l + 504860
j:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn1091(m, b+144, p, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if S != 1 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	P = m.G1
	Q = Fn272(m, P+504856, b+64)
	a = m.M
	q = Q
	goto j
b:
	B = m.G2
	G = 32
	C = 8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(B+33)<<(uint(G)%64) | base.I64_extend_i32_u(b+C)
	D = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(B+C)<<(uint(G)%64) | base.I64_extend_i32_u(D+515052)
	Fn214(m, b+36, D+30594, b+144)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 51
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967296
	x = m.Env.PyObject_Str(m, f)
	a = m.M
	if x != 0 {
		goto n
	}
	Fn239(m, b+152)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	y = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aa = m.G1
	ab = Fn425(m, f, b+64, b+52, aa+518148)
	a = m.M
	if ab != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	aD = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if r != -1 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		goto b
	}
	f = m.Env.PyType_GetQualName(m, g)
	a = m.M
	if f != 0 {
		goto m
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto p
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if V == 2 {
		goto q
	}
	Fn187(m, b+191)
	a = m.M
q:
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if U == X {
		goto h
	}
	i = b + 112
	s = 0
	Y = m.G0
	t = 48
	c = Y - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Z)
	Fn3039(m, c+36, c+47)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = au
	m.G0 = c + t
r:
	j = b + 112
	av = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	goto l
p:
	Fn189(m, b+112)
	a = m.M
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	y = w
	goto o
}
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, j, Q, R, S, p, T, q, r, s, e, U, V, W, X int32
	var Y, f, t, Z, u, c, aa, g, h, v, ab, k, w, x, y, z int32
	var l, ac, ad, ae, A, B, af, n, ag, ah, ai, i, d, C, D, E int32
	var F, G int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, H, I, J int64
	var K, aw, ax, ay, az, aA, o, L, N, O int64
	P = m.G0
	b = P - 208
	m.G0 = b
	j = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aj
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if Q != 2 {
		goto f
	}
	p = j + 508356
g:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = m.Env.PyDict_GetItemRef(m, q, T, b+4)
	a = m.M
	if s < r {
		goto h
	}
	if s != 0 {
		goto i
	}
	z = 0
j:
	l = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aw
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if ac != 2 {
		goto k
	}
	A = l + 502540
l:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn973(m, b+160, q, B)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if af != 1 {
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
n:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+10)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
f:
	R = m.G1
	S = Fn272(m, R+508352, b+160)
	a = m.M
	p = S
	goto g
o:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G1
	Fn217(m, G+211340, 81, G+518196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = k & 255
	if 7 < uint32(y) {
		goto b
	}
	if int32(base.Ui32(int32(253))>>(uint(y)%32))&1 == 0 {
		goto b
	}
	z = base.I32_wrap_i64(int64(base.Ui64(int64(578437695752306689)) >> (uint(base.I64_extend_i32_u(k<<3)&248) % 64)))
	goto j
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+149))
	*(*int64)(unsafe.Add(a, uint32(b)+71)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+141))
	*(*int64)(unsafe.Add(a, uint32(b)+63)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(b)+55)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+125))
	*(*int64)(unsafe.Add(a, uint32(b)+47)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn815(m, b+160, h)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if v != 1 {
		goto r
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+149)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+141)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+125)) = av
	k = 0
s:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if v == 0 {
		goto q
	}
	goto c
h:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto t
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	if W == 2 {
		goto u
	}
	Fn187(m, b+207)
	a = m.M
u:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if V == Y {
		goto p
	}
	f = b + 88
	t = 0
	Z = m.G0
	u = 48
	c = Z - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aa)
	Fn3039(m, c+36, c+47)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	m.G0 = c + u
v:
	g = b + 88
	ao = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+125)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+141)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+149)) = ar
	goto c
t:
	Fn189(m, b+88)
	a = m.M
	goto v
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	k = ab + -1
	goto s
k:
	ad = m.G1
	ae = Fn272(m, ad+502536, b+160)
	a = m.M
	A = ae
	goto l
m:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		i = n
		goto e
	}
	if n&255 != 2 {
		i = n
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+120, ag, B)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ah != 0 {
		goto n
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	i = ai
e:
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 63
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = 255
	E = z & D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	if i&D == 2 {
		goto w
	}
	F = i
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.B2i32(E != 0)
	goto a
w:
	F = C
	goto x
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, s, Z, aa, ab, y, ac, ad, h, z, ae, af, A, B, d int32
	var k, t, e, f, ag, C, l, D, j, E, c, n, u, F, v, w int32
	var G, H, I, J, ah, o, K, L, N, ai, O, aj, p, ak, x, q int32
	var al, i, r, am, P, Q, R, S, an, g, T, U, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, V, az, W, X, aA int64
	Y = m.G0
	b = Y - 64
	m.G0 = b
	s = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aq
	Z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if Z != 2 {
		goto c
	}
	y = s + 508164
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn968(m, b+8, ac, y)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 1 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
c:
	aa = m.G1
	ab = Fn272(m, aa+508160, b+48)
	a = m.M
	y = ab
	goto d
f:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = m.G1
	ap = m.G1
	Fn217(m, ap+69374, 41, ao+497560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2748(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2748(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	z = m.Env.PyUnicode_AsUTF8AndSize(m, h, b+48)
	a = m.M
	if z != 0 {
		goto m
	}
	Fn239(m, b+16)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ax
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
n:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d != 0 {
		goto o
	}
	t = 1
b:
	e = m.Env.Malloc(m, int32(20))
	a = m.M
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967298
	Fn1123(m, b+8, l2, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = m.Env.Malloc(m, int32(16))
	a = m.M
	if l == 0 {
		goto j
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	j = m.Env.Malloc(m, int32(28))
	a = m.M
	if j == D {
		goto i
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = n & C
	ay = *(*int64)(unsafe.Add(a, uint32(c+u)))
	V = ay & -9187201950435737472
	if V != 0 {
		G = u
		X = V
		goto q
	}
	F = u
	v = 8
r:
	w = (F + v) & n
	az = *(*int64)(unsafe.Add(a, uint32(c+w)))
	W = az & -9187201950435737472
	if W == 0 {
		F = w
		v = v + 8
		goto r
	}
	G = w
	X = W
q:
	H = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(X)))>>3) + G) & n
	I = int32(*(*int8)(unsafe.Add(a, uint32(c+H))))
	if I < 0 {
		o = H
		K = I
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	J = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aA&-9187201950435737472))) >> 3)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	o = J
	K = ah
s:
	L = int32(uint32(C) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(L)
	N = -8
	*(*uint8)(unsafe.Add(a, uint32(c+(o+N)&n+8))) = uint8(L)
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai - K&O
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj + O
	p = c + (0-o)*12
	*(*int32)(unsafe.Add(a, uint32(p+-4))) = j
	*(*int32)(unsafe.Add(a, uint32(p+N))) = l
	*(*int32)(unsafe.Add(a, uint32(p+-12))) = ag
	x = p
t:
	q = *(*int32)(unsafe.Add(a, uint32(x+-8)))
u:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = al
v:
	if i == -1 {
		goto u
	}
	if i < 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = base.B2i32(r == i)
	if r == i {
		goto w
	}
	P = r
x:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = P
	if am == 0 {
		i = r
		goto v
	}
	Q = x + -4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	if S <= -1 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = m.Env.Malloc(m, int32(112))
	a = m.M
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 64
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	goto n
o:
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto l
	}
	if d == 0 {
		t = k
		goto b
	}
	base.MemoryCopy(m, k, z, d)
	t = k
	goto b
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = ak
	goto t
w:
	P = i + 1
	goto x
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, ba, b, am, an, C, bb, bc, bd, be, bf, ao, ap, aq, ar, as int32
	var at, au, c, av, l, D, E, bg, aw, d, ax, p, ay, bh, e, F int32
	var az, aA, bi, aB, aC, G, H, bj, bk, bl, bm, bn, bo, bp, q, I int32
	var r, J, s, K, L, aD, N, t, aE, aF, u, aG, aH, bq, f, O int32
	var aI, aJ, br, aK, aL, P, Q, bs, bt, bu, bv, bw, bx, R, S, by int32
	var n, bz, aM, g, T, v, aN, bA, h, U, aO, aP, bB, aQ, aR, V int32
	var W, bC, bD, bE, bF, bG, bH, w, X, Y, Z, x, aa, ab, aS, y int32
	var aT, ac, z, aU, bI, i, ad, aV, aW, bJ, aX, aY, ae, af, bK, bL int32
	var bM, bN, bO, ag, aZ, a0, o, a1, bP, a2, bQ, j, bR, A, a3, bS int32
	var k, ah, a4, a5, bT, a6, a7, ai, aj, bU, bV, bW, bX, bY, bZ, B int32
	var a8, ak, a9, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	al = 0
	ba = m.G0
	b = ba - 64
	m.G0 = b
	if l2 == al {
		aq = al
		goto d
	}
	am = 0
	an = l2 << 2
	C = l1
m:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	bc = m.Env.PyUnicode_AsUTF8AndSize(m, bb, b+4)
	a = m.M
	if bc != 0 {
		goto n
	}
	Fn239(m, b+24)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b8
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
a:
	m.G0 = b + 64
	return
d:
	ar = l2 + -2
	if uint32(l2) < uint32(ar) {
		goto o
	}
	as = ar
p:
	at = 1
	if uint32(at) < uint32(l2) {
		goto q
	}
	au = 0
r:
	c = as<<(uint(at)%32) + au + aq
	if c <= -1 {
		goto s
	}
	if c == 0 {
		l = 1
		goto t
	}
	av = m.Env.Malloc(m, c)
	a = m.M
	if av == 0 {
		goto u
	}
	l = av
t:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l2 == D {
		goto v
	}
	E = l2 + -1
	if E == 0 {
		o = D
		a1 = l
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aw = m.Env.PyUnicode_AsUTF8AndSize(m, bg, b+60)
	a = m.M
	if aw != 0 {
		goto w
	}
	Fn239(m, b+24)
	a = m.M
x:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cf
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b2
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b4 == 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, b5)
	a = m.M
	goto a
z:
	aq = ao
	goto d
n:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = bf + am
	ap = an + -4
	if ap != 0 {
		am = ao
		an = ap
		C = C + 4
		goto m
	}
	goto z
v:
	b0 = m.G1
	b1 = m.G1
	Fn296(m, b1+76355, 43, b0+500280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a9 = m.G1
	Fn217(m, a9+202154, 35, a9+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	as = 0
	goto p
q:
	au = 4
	goto r
e:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+E<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	a2 = m.Env.PyUnicode_AsUTF8AndSize(m, bP, b+60)
	a = m.M
	if a2 != 0 {
		goto A
	}
	Fn239(m, b+24)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cb
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ
	goto y
w:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(c) < uint32(d) {
		goto B
	}
	ax = 0
	if d != 0 {
		q = ax
		I = c
		r = l
		goto f
	}
	J = ax
	s = c
	K = l
g:
	L = J + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	if E == 1 {
		y = L
		aT = s
		goto h
	}
	aD = l2<<2 + -8
	N = l1 + 4
	t = L
	aE = s
	aF = K
C:
	if 1 < uint32(aE-t) {
		R = t
		S = aF
		goto i
	}
	u = b + 4
	aG = 2
	aH = 1
	bq = m.G0
	f = bq - 16
	m.G0 = f
	O = aG + t
	if uint32(aG) <= uint32(O) {
		goto D
	}
	aI = 0
	Fn257(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 0 {
		J = q
		s = I
		K = r
		goto g
	}
	base.MemoryCopy(m, r+q, aw, d)
	J = q
	s = I
	K = r
	goto g
B:
	p = b + 4
	ay = 1
	bh = m.G0
	e = bh - 16
	m.G0 = e
	F = d + 0
	if uint32(d) <= uint32(F) {
		goto E
	}
	az = 0
	Fn257(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = bp
	I = bn
	r = bo
	goto f
E:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aB = 8
	aC = aA << 1
	if uint32(F) < uint32(aC) {
		goto G
	}
	G = F
H:
	if uint32(G) < uint32(aB) {
		goto I
	}
	H = G
J:
	Fn259(m, e+4, aA, bi, H, ay, ay)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bj != 1 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, bk, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	G = aC
	goto H
I:
	H = aB
	goto J
K:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bm
	m.G0 = e + 16
	goto F
h:
	if 3 < uint32(aT-y) {
		ag = y
		goto j
	}
	ac = 4
	z = b + ac
	aU = 1
	bI = m.G0
	i = bI - 16
	m.G0 = i
	ad = ac + y
	if uint32(ac) <= uint32(ad) {
		goto L
	}
	aV = 0
	Fn257(m, aV, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	y = ab
	aT = x
	goto h
i:
	by = 8236
	*(*uint16)(unsafe.Add(a, uint32(S+R))) = uint16(by)
	n = R + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aM = m.Env.PyUnicode_AsUTF8AndSize(m, bz, b+60)
	a = m.M
	if aM != 0 {
		goto N
	}
	Fn239(m, b+24)
	a = m.M
	goto x
O:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = bx
	S = bw
	goto i
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aK = 8
	aL = aJ << 1
	if uint32(O) < uint32(aL) {
		goto P
	}
	P = O
Q:
	if uint32(P) < uint32(aK) {
		goto R
	}
	Q = P
S:
	Fn259(m, f+4, aJ, br, Q, aH, aH)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs != 1 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	P = aL
	goto Q
R:
	Q = aK
	goto S
T:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bv
	m.G0 = f + 16
	goto O
N:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(g) <= uint32(T-n) {
		goto U
	}
	v = b + 4
	aN = 1
	bA = m.G0
	h = bA - 16
	m.G0 = h
	U = g + n
	if uint32(g) <= uint32(U) {
		goto V
	}
	aO = 0
	Fn257(m, aO, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = Z + g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	aS = aD + -4
	if aS != 0 {
		aD = aS
		N = N + 4
		t = ab
		aE = x
		aF = aa
		goto C
	}
	goto M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		Z = w
		x = X
		aa = Y
		goto b
	}
	base.MemoryCopy(m, Y+w, aM, g)
	Z = w
	x = X
	aa = Y
	goto b
U:
	if g == 0 {
		Z = n
		x = T
		aa = S
		goto b
	}
	w = n
	X = T
	goto k
W:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = bH
	X = bG
	goto k
V:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aQ = 8
	aR = aP << 1
	if uint32(U) < uint32(aR) {
		goto X
	}
	V = U
Y:
	if uint32(V) < uint32(aQ) {
		goto Z
	}
	W = V
aa:
	Fn259(m, h+4, aP, bB, W, aN, aN)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bC != 1 {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bD, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = aR
	goto Y
Z:
	W = aQ
	goto aa
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bF
	m.G0 = h + 16
	goto W
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ+ag))) = 544370464
	a0 = ag + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	o = a0
	a1 = aZ
	goto e
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = bO
	goto j
L:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aX = 8
	aY = aW << 1
	if uint32(ad) < uint32(aY) {
		goto ad
	}
	ae = ad
ae:
	if uint32(ae) < uint32(aX) {
		goto af
	}
	af = ae
ag:
	Fn259(m, i+4, aW, bJ, af, aU, aU)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bK != 1 {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bL, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ae = aY
	goto ae
af:
	af = aX
	goto ag
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bN
	m.G0 = i + 16
	goto ac
A:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(j) <= uint32(bR-o) {
		goto ai
	}
	A = b + 4
	a3 = 1
	bS = m.G0
	k = bS - 16
	m.G0 = k
	ah = j + o
	if uint32(j) <= uint32(ah) {
		goto aj
	}
	a4 = 0
	Fn257(m, a4, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak + j
	goto a
l:
	if j == 0 {
		ak = B
		goto c
	}
	base.MemoryCopy(m, a8+B, a2, j)
	ak = B
	goto c
ai:
	if j == 0 {
		ak = o
		goto c
	}
	B = o
	a8 = a1
	goto l
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = bZ
	a8 = bY
	goto l
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	bT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a6 = 8
	a7 = a5 << 1
	if uint32(ah) < uint32(a7) {
		goto al
	}
	ai = ah
am:
	if uint32(ai) < uint32(a6) {
		goto an
	}
	aj = ai
ao:
	Fn259(m, k+4, a5, bT, aj, a3, a3)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bU != 1 {
		goto ap
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bV, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ai = a7
	goto am
an:
	aj = a6
	goto ao
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bX
	m.G0 = k + 16
	goto ak
}
func Fn1741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, h, E, F, G, n, o, H, I, d, e, J, K, p, L int32
	var N, O, P, Q, f, R, q, S, r, i, T, U, V, s, c, W int32
	var t, j, g, u, X, Y, Z, aa, ab, k, v, w, l, ac, x, y int32
	var z, A, B, C int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax int64
	D = m.G0
	b = D - 112
	m.G0 = b
	h = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ad
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if E != 2 {
		goto h
	}
	n = h + 502012
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn963(m, b+64, o, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I != 1 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
h:
	F = m.G1
	G = Fn272(m, F+502008, b+8)
	a = m.M
	n = G
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+8)
	a = m.M
	if e != 0 {
		goto l
	}
	Fn239(m, b+72)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ak
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
m:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	goto m
n:
	z = j
	A = 0
	goto c
d:
	i = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = am
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 111
	if T != 2 {
		goto o
	}
	s = i + 502028
p:
	c = b + 32 | 4
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	j = m.Env.PyDict_GetItemRef(m, o, W, b+8)
	a = m.M
	if j < t {
		goto q
	}
	if j == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1778(m, b+64, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto r
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = Y
s:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if u == 0 {
		z = k
		A = 1
		goto c
	}
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	goto b
t:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	switch p + -4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
g:
	P = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(P+132)<<32 | base.I64_extend_i32_u(b+24)
	Q = m.G1
	Fn214(m, b+64, Q+1511, b+8)
	a = m.M
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S + 493616
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	goto b
v:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if N^1970566502|(O^25970) != 0 {
		goto g
	}
	r = 1
	goto d
u:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L != 1953718640 {
		goto g
	}
	r = 0
	goto d
o:
	U = m.G1
	V = Fn272(m, U+502024, b+64)
	a = m.M
	s = V
	goto p
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = ab
	goto s
q:
	Fn286(m, b+64)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if aq == 1 {
		ar = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
		Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
		l = Z
		goto f
	}
	Fn189(m, b+32)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = aa
	goto f
}
func Fn1744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, p, L, N, O, t, P, Q, u, v, h, R, S, T, U int32
	var V, q, i, w, W, c, X, j, e, Y, Z, aa, f, ab, ac, ad int32
	var x, y, z, k, ae, af, ag, ah, ai, g, aj, ak, A, al, B, am int32
	var an, ao, ap, aq, l, ar, C, as, n, D, at, E, d, au, o, F int32
	var G, H, r, s, I, J int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP int64
	K = m.G0
	b = K - 144
	m.G0 = b
	p = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = av
	L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 143
	if L != 2 {
		goto h
	}
	t = p + 502132
i:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.Env.PyDict_GetItemRef(m, Q, P, b)
	a = m.M
	if v < u {
		goto j
	}
	if v != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
a:
	m.G0 = b + 144
	return
h:
	N = m.G1
	O = Fn272(m, N+502128, b)
	a = m.M
	t = O
	goto i
e:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	goto e
f:
	r = 0
	s = H
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	goto e
l:
	n = b + 104
	D = 0
	at = m.G0
	E = 48
	d = at - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(D)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(au)
	Fn3039(m, d+36, d+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aL
	m.G0 = d + E
	o = b + 104
	aM = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	goto c
m:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if Z&16 != 0 {
		goto o
	}
	aa = m.G6
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= f {
		goto d
	}
	ab = m.G6
	*(*int32)(unsafe.Add(a, uint32(ab))) = f + 1
	if f == 1073741823 {
		goto d
	}
	ac = m.G6
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	if f != 0 {
		goto d
	}
	ad = m.G6
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
d:
	x = -1
	y = 1
	z = m.Env.PyLong_AsLong(m, e)
	a = m.M
	if z == x {
		goto p
	}
	r = z
	s = y
	goto b
j:
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto q
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if T == 2 {
		goto r
	}
	Fn187(m, b+143)
	a = m.M
r:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	if S == V {
		goto n
	}
	q = 48
	i = b + q
	w = 0
	W = m.G0
	c = W - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = az
	m.G0 = c + q
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 48
	aA = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	goto a
q:
	Fn189(m, b+48)
	a = m.M
	goto s
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyUnicode_AsUTF8AndSize(m, e, b+88)
	a = m.M
	if g != 0 {
		goto t
	}
	Fn239(m, b+8)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aG
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	goto c
p:
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		r = x
		s = y
		goto b
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if ag == 2 {
		goto u
	}
	Fn187(m, b+143)
	a = m.M
u:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	if af != ai {
		goto l
	}
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if A != 5 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	B = g + 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al^1986617710|(am^101) != 0 {
		goto v
	}
	H = 2
	goto f
g:
	ap = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(ap+132)<<32 | base.I64_extend_i32_u(b+80)
	aq = m.G1
	Fn214(m, b, aq+1036, b+88)
	a = m.M
	l = m.Env.Malloc(m, int32(12))
	a = m.M
	if l == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aH
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(C)
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as + 493616
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	goto c
v:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an^1918990177|(ao^101) != 0 {
		goto g
	}
	H = 0
	goto f
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, aK, aL, X, s, H, aM, Y, Z, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aa, ab, t, ac, ad, ae, af, ag, ah, I, u, J, aV, ai int32
	var aj, aW, aX, K, c, f, d, p, h, k, ak, v, w, aY, al, am int32
	var x, aZ, an, ao, ap, y, aq, ar, as, at, au, av, L, z, A, a0 int32
	var aw, N, q, r, a1, l, a2, B, ax, a3, i, O, ay, az, a4, aA int32
	var aB, P, Q, a5, a6, a7, a8, a9, ba, C, D, R, E, S, e, n int32
	var g, o, bb, F, aC, bc, j, T, aD, aE, bd, aF, aG, U, V, be int32
	var bf, bg, bh, bi, bj, G, aH, W, aI int32
	var bk int64
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK == 95 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))))
	if aL == 95 {
		goto a
	}
	if uint32(l2) < 8 {
		goto p
	}
	X = (l1 + 3) & -4
	if X == l1 {
		goto q
	}
	s = X - l1
	H = 0
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+H))))
	if aM == 95 {
		goto b
	}
	Y = H + 1
	if s != Y {
		H = Y
		goto r
	}
	Z = l2 + -8
	if uint32(Z) < uint32(s) {
		u = s
		goto i
	}
	aa = s
	ab = Z
s:
	t = aa
t:
	ac = 16843008
	ad = l1 + t
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = 1600085855
	ag = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ah = -2139062144
	if (ac-(ae^af)|ae)&(ac-(ag^af)|ag)&ah != ah {
		u = t
		goto i
	}
	I = t + 8
	if uint32(I) <= uint32(ab) {
		t = I
		goto t
	}
	u = I
i:
	if l2 == u {
		goto a
	}
	J = u
u:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if aV == 95 {
		goto b
	}
	ai = J + 1
	if l2 == ai {
		goto a
	}
	J = ai
	goto u
j:
	m.G0 = b + 96
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
d:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967296
	c = K
	f = 1
	d = K
v:
	p = d
w:
	h = l1 + p
	k = l2 - p
	if 7 < uint32(k) {
		goto x
	}
	if l2 != p {
		goto y
	}
	e = c
	n = f
	g = d
c:
	o = l2 - g
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(o) <= uint32(bb-e) {
		goto z
	}
	F = b + 84
	aC = 1
	bc = m.G0
	j = bc - 16
	m.G0 = j
	T = o + e
	if uint32(o) <= uint32(T) {
		goto A
	}
	aD = 0
	Fn257(m, aD, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = b + 16
	aW = m.G1
	Fn253(m, aj, l1, l2, aW+55240, 2)
	a = m.M
	Fn254(m, b+4, aj)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aX != 0 {
		goto a
	}
	goto d
q:
	aa = 0
	ab = l2 + -8
	goto s
p:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aN == 95 {
		goto k
	}
	if l2 == 1 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aO == 95 {
		goto k
	}
	if l2 == 2 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aP == 95 {
		goto b
	}
	if l2 == 3 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aQ == 95 {
		goto b
	}
	if l2 == 4 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aR == 95 {
		goto b
	}
	if l2 == 5 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aS == 95 {
		goto b
	}
	if l2 == 6 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aT != 95 {
		goto a
	}
	goto b
k:
	if 2 < uint32(l2) {
		goto b
	}
	if l2 != 2 {
		goto d
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aU == 24415 {
		goto a
	}
	goto d
B:
	e = c
	n = f
	g = d
	goto c
e:
	q = N + p
	r = q + 1
	if uint32(l2) <= uint32(q) {
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	if a1 != 95 {
		goto l
	}
	l = q - d
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(l) <= uint32(a2-c) {
		goto C
	}
	B = b + 84
	ax = 1
	a3 = m.G0
	i = a3 - 16
	m.G0 = i
	O = l + c
	if uint32(l) <= uint32(O) {
		goto D
	}
	ay = 0
	Fn257(m, ay, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if k != z {
		goto E
	}
	e = c
	n = f
	g = d
	goto c
m:
	y = ao
F:
	aq = 16843008
	ar = h + y
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = 1600085855
	au = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	av = -2139062144
	if (aq-(as^at)|as)&(aq-(au^at)|au)&av != av {
		z = y
		goto f
	}
	L = y + 8
	if uint32(L) <= uint32(ap) {
		y = L
		goto F
	}
	z = L
	goto f
G:
	ao = 0
	ap = k + -8
	goto m
y:
	x = 0
H:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	if aZ == 95 {
		N = x
		goto e
	}
	an = x + 1
	if k != an {
		x = an
		goto H
	}
	e = c
	n = f
	g = d
	goto c
x:
	ak = (h + 3) & -4
	if ak == h {
		goto G
	}
	v = ak - h
	w = 0
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h+w))))
	if aY == 95 {
		N = w
		goto e
	}
	al = w + 1
	if v != al {
		w = al
		goto I
	}
	am = k + -8
	if uint32(am) < uint32(v) {
		z = v
		goto f
	}
	ao = v
	ap = am
	goto m
E:
	A = z
J:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	if a0 != 95 {
		goto K
	}
	N = A
	goto e
L:
	e = c
	n = f
	g = d
	goto c
K:
	aw = A + 1
	if k != aw {
		A = aw
		goto J
	}
	goto L
l:
	if uint32(r) <= uint32(l2) {
		p = r
		goto w
	}
	goto B
g:
	S = R + l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	if uint32(r) <= uint32(l2) {
		c = S
		f = E
		d = r
		goto v
	}
	e = S
	n = E
	g = r
	goto c
n:
	if l == 0 {
		R = C
		E = D
		goto g
	}
	base.MemoryCopy(m, D+C, l1+d, l)
	R = C
	E = D
	goto g
C:
	if q == d {
		R = c
		E = f
		goto g
	}
	C = c
	D = f
	goto n
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	C = ba
	D = a9
	goto n
D:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aA = 8
	aB = az << 1
	if uint32(O) < uint32(aB) {
		goto N
	}
	P = O
O:
	if uint32(P) < uint32(aA) {
		goto P
	}
	Q = P
Q:
	Fn259(m, i+4, az, a4, Q, ax, ax)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a5 != 1 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, a6, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	P = aB
	goto O
P:
	Q = aA
	goto Q
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a8
	m.G0 = i + 16
	goto M
h:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	aI = W + o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	goto j
o:
	if o == 0 {
		W = G
		goto h
	}
	base.MemoryCopy(m, aH+G, l1+g, o)
	W = G
	goto h
z:
	if l2 == g {
		W = e
		goto h
	}
	G = e
	aH = n
	goto o
S:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	G = bj
	aH = bi
	goto o
A:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aF = 8
	aG = aE << 1
	if uint32(T) < uint32(aG) {
		goto T
	}
	U = T
U:
	if uint32(U) < uint32(aF) {
		goto V
	}
	V = U
W:
	Fn259(m, j+4, aE, bd, V, aC, aC)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if be != 1 {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bf, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	U = aG
	goto U
V:
	V = aF
	goto W
X:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bh
	m.G0 = j + 16
	goto S
}
func Fn1948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, B, b, i, C, D, j, E, l, n, F, G, H, I, J, o int32
	var d, K, p, c, q, L, N, e, f, r, O, P, Q, s, R, k int32
	var S, t, T, u, U, V, W, X, g, Y, Z, aa, ab, v, w, x int32
	var y, z int32
	var ac, ad, ae, af, A, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA int64
	h = 0
	B = m.G0
	b = B - 208
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1260(m, b+152, i, h, h)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch C + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	l = base.I32_wrap_i64(A)
	if l == -1 {
		goto c
	}
	n = l
i:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+25)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(G)
	ag = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ah
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	ai = *(*int64)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
a:
	m.G0 = b + 208
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch K {
	default:
	case 1:
		goto j
	case 2:
		p = o
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == -2 {
		goto k
	}
	q = 0
l:
	if d == -2 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = L
n:
	f = c + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 0 {
		goto o
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn1871(m, b+48, f, e, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if P == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	al = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	s = b + 72
	Fn1872(m, s, i, b+152, f, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	k = s | 4
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ao
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	t = b + 96
	ap = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
q:
	if d == -2 {
		goto r
	}
	if 4294967293 < uint32(d+-1) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
g:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ak
	goto c
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+164))
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	E = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j + D*72
	Fn1870(m, b+8|4, b+192)
	a = m.M
	n = h
	goto i
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(p)
	goto e
j:
	if o&255 != 0 {
		goto e
	}
	p = 0
	goto d
k:
	q = 16
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = N
	goto n
b:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	if d == -2 {
		goto s
	}
	if 4294967293 < uint32(d+-1) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
p:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+13)) = uint8(Z)
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+16)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	v = 8
	Fn1873(m, l0, r+v, b+v, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aa | ab<<16
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ay
	Fn1269(m, b+56)
	a = m.M
	goto f
o:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(T)
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(u)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(V)
	Fn1262(m, b+8, b+192, f, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != -1 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
		ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
		Fn1872(m, b+112, i, b+152, f, e)
		a = m.M
		at = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0))) = at
		g = b + 120
		au = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
		av = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(g)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(g)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	goto f
s:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		goto b
	}
	goto a
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, t, r, L, N, O, P, Q, u, R, f, h, S, T, U int32
	var V, W, i, v, X, w, c, Y, j, s, Z, aa, ab, x, ac, g int32
	var k, ad, ae, af, ag, ah, l, y, ai, z, d, aj, n, A, B, C int32
	var o, ak, al, am, an, ao, p, D, ap, E, e, aq, q, F, G, H int32
	var I, J int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	K = m.G0
	b = K - 160
	m.G0 = b
	if l1 != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
a:
	m.G0 = b + 160
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9
	t = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 51170
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 51174
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 159
	if L != 2 {
		goto e
	}
	N = m.G1
	u = N + 604428
f:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	f = m.Env.PyObject_CallNoArgs(m, R)
	a = m.M
	if f != 0 {
		goto g
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto h
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if U == 2 {
		goto i
	}
	Fn187(m, b+159)
	a = m.M
i:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if T == W {
		goto j
	}
	i = b + 40
	v = 0
	X = m.G0
	w = 48
	c = X - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn3039(m, c+36, c+47)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = au
	m.G0 = c + w
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 40
	az = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	goto a
l:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aD
	Z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if Z != 2 {
		goto n
	}
	x = s + 501996
o:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	g = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	if g != 0 {
		goto p
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto q
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if af == 2 {
		goto r
	}
	Fn187(m, b+159)
	a = m.M
r:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	if ae == ah {
		goto m
	}
	l = b + 80
	y = 0
	ai = m.G0
	z = 48
	d = ai - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(y)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aj)
	Fn3039(m, d+36, d+47)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aH
	m.G0 = d + z
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 80
	aI = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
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
h:
	Fn189(m, b+40)
	a = m.M
	goto k
t:
	av = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e:
	O = m.G1
	Fn453(m, b+112, O+604424, b+20)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P != 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	u = Q
	goto f
n:
	aa = m.G1
	ab = Fn272(m, aa+501992, b+112)
	a = m.M
	x = ab
	goto o
p:
	C = m.Env.PyLong_AsLong(m, g)
	a = m.M
	if C != -1 {
		goto b
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto b
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	if am == 2 {
		goto u
	}
	Fn187(m, b+159)
	a = m.M
u:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	if al == ao {
		goto l
	}
	p = b + 120
	D = 0
	ap = m.G0
	E = 48
	e = ap - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(D)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aq)
	Fn3039(m, e+36, e+47)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aP
	m.G0 = e + E
	q = b + 120
	aQ = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	F = 1
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
q:
	Fn189(m, b+80)
	a = m.M
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	F = 0
	goto v
}
func Fn2055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bV, b, bW, bX, am, bY, bZ, an, K, b0, k, ao, ap, b1, aq, r int32
	var L, N, b2, s, t, w, ar, b3, b4, as, O, at, au, b5, b6, b7 int32
	var av, aw, P, Q, x, ax, R, o, b8, ay, B, az, b9, ca, aA, aB int32
	var aC, aD, C, aE, cb, cc, S, aF, T, cd, ce, cf, cg, aG, aH, c int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, e, f, ch, ci, cj int32
	var D, y, ck, aT, aU, aV, U, aW, cl, aX, cm, aY, V, z, cn, co int32
	var aZ, i, l, cp, j, a0, cq, cr, a1, a2, W, a3, A, E, cs, n int32
	var a4, a5, ct, a6, a7, a8, p, cu, a9, F, ba, cv, cw, bb, bc, bd int32
	var be, G, bf, cx, cy, X, bg, Y, cz, cA, cB, cC, bh, bi, d, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, g, h, cD, cE, cF, H int32
	var Z, cG, bu, cH, bv, bw, cI int32
	var cJ, aa, cK, ab, ac, cL, cM, bx, ad, by, cN, q, bz, bA, bB, ae int64
	var I, bC, bD, u, bE, bF, cO, bG, af, cP, cQ, bH, bI, ag, bJ, cR int64
	var cS, bK, bL, bM, J, bN, bO, ah, ai, aj, v, bP, bQ, cT, bR, ak int64
	var cU, cV, bS, bT, al, bU int64
	_ = b4
	bV = m.G0
	b = bV - 64
	m.G0 = b
	bW = m.G44
	bX = m.Env.Clock_gettime(m, bW, b+40)
	a = m.M
	if bX != -1 {
		goto m
	}
	am = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47])))
	bZ = m.G45
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	if bY == am+595508 {
		goto n
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[47]))) = an + 595508
n:
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ << (uint(aa) % 64)
	K = m.G1
	b0 = m.G0
	k = b0 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 475994
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K + 595552
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 24
	ao = m.G2
	ap = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(ao+28)<<(uint(aa)%64) | base.I64_extend_i32_u(k+ap)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(ao+ap)<<(uint(aa)%64) | base.I64_extend_i32_u(k)
	b1 = m.G1
	Fn217(m, b1+3518, k+16, K+595584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 1000000000 <= uint32(aq) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	cK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	r = b + 40
	L = b + 8
	N = b + 24
	b2 = m.G0
	s = b2 - 32
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(L)+8))
	w = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(L)))
	ac = *(*int64)(unsafe.Add(a, uint32(N)))
	if ab == ac {
		goto p
	}
	ar = base.B2i32(ac <= ab)
q:
	if ar != 0 {
		goto r
	}
	Fn3831(m, s+8, N, L)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = b3
	cL = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = cM ^ 1
s:
	m.G0 = s + 32
	cN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cN != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b5 = 19
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b5)
d:
	m.G0 = b + 64
	return
u:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bu = 60
	cH = base.I32_rem_u_s(H, bu)
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(cH)
	bv = 3600
	bw = base.I32_div_u_s(H, bv)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bw)
	cI = base.I32_div_u_s((H-bw*bv)&65535, bu)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(cI)
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Z)
	goto d
g:
	p = b + 24
	if v < -62167219200 {
		goto v
	}
	if 253402300799 < v {
		goto w
	}
	bP = v + 62167219200
	bQ = base.I64_div_u_s(bP, int64(31536000))
	cT = base.I64_div_u_s(bP, int64(86400))
	if v < -62135683200 {
		bS = 0
		goto x
	}
	bR = -1
	ak = bQ + bR
	cU = base.I64_div_u_s(ak, int64(100))
	cV = base.I64_div_u_s(ak, int64(400))
	bS = int64(uint64(ak)>>2) - cU + cV ^ bR
x:
	cu = base.I32_rem_u_s(base.I32_wrap_i64(cT), int32(365))
	a9 = base.I32_wrap_i64(bS + base.I64_extend_i32_u(cu))
	F = base.I32_wrap_i64(bQ)
	ba = F & 65535
	cv = base.I32_rem_u_s(ba, int32(100))
	if cv == 0 {
		goto y
	}
	bb = F & 3
z:
	bc = a9 + 1
	if 32767 <= uint32(a9&65535) {
		goto A
	}
	bh = base.B2i32(bb == 0)
	bi = F
	d = bc
B:
	if bh != 0 {
		goto C
	}
	bj = d & 65535
	if uint32(bj) < 32 {
		goto D
	}
	if uint32(bj) < 60 {
		goto E
	}
	bk = d & 65535
	if uint32(bk) < 91 {
		goto F
	}
	if uint32(bk) < 121 {
		goto G
	}
	bl = d & 65535
	if uint32(bl) < 152 {
		goto H
	}
	if uint32(bl) < 182 {
		goto I
	}
	bm = d & 65535
	if uint32(bm) < 213 {
		goto J
	}
	if uint32(bm) < 244 {
		goto K
	}
	bn = d & 65535
	if uint32(bn) < 274 {
		goto L
	}
	if uint32(bn) < 305 {
		goto M
	}
	if uint32(d&65535) < 335 {
		goto N
	}
	g = 786432
	h = d + -78
a:
	bT = 86400
	al = base.I64_rem_s(v, bT)
	if al < 0 {
		goto O
	}
	bU = al
P:
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(bU)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h<<24 | g | bi&65535
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cD)
h:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cE == 0 {
		goto Q
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	Z = cF
	goto f
R:
	a6 = 1000000
	a7 = base.I32_div_u_s(A, a6)
	a8 = A - a7*a6
	v = ai + base.I64_extend_i32_u(a7)
	goto g
o:
	E = m.G1
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(E+595540)<<(uint(aj)%64) | 2
	cs = m.G0
	n = cs - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 475994
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E + 595552
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 24
	a4 = m.G2
	a5 = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(a4+28)<<(uint(aj)%64) | base.I64_extend_i32_u(n+a5)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(a4+a5)<<(uint(aj)%64) | base.I64_extend_i32_u(n)
	ct = m.G1
	Fn217(m, ct+3518, n+16, E+595568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	au = m.G1
	Fn191(m, au+474592, 25, au+595492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b4 = base.B2i32(uint32(t) < uint32(w))
	if uint32(t) < uint32(w) {
		goto T
	}
	bx = 0
U:
	ad = bx - ac + ab
	if uint32(t) < uint32(w) {
		goto V
	}
	as = t
W:
	O = as - w
	if uint32(O) < 1000000000 {
		at = O
		by = ad
		goto X
	}
	if ad == -1 {
		goto S
	}
	at = O + -1000000000
	by = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto s
p:
	ar = base.B2i32(uint32(w) <= uint32(t))
	goto q
T:
	bx = -1
	goto U
V:
	as = t + 1000000000
	goto W
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b7 = base.I32_div_u_s(b6, int32(1000))
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if -1 < q {
		bz = q
		goto i
	}
	if q != int64(-9223372036854775807-1) {
		goto Y
	}
	y = 37
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(y)
	goto d
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	aT = 60
	aU = base.I32_rem_u_s(D, aT)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(aU)
	aV = 3600
	U = base.I32_div_u_s(D, aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(U)
	aW = base.I32_div_u_s((D-U*aV)&65535, aT)
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aW)
	if l1 != 0 {
		goto aa
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cl
	cR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
	goto d
i:
	if uint64(bz) < 20000000001 {
		I = q
		P = 0
		goto ab
	}
	bA = 1000
	bB = base.I64_div_s(q, bA)
	ae = q - bB*bA
	av = base.I32_wrap_i64(ae) * 1000
	if ae < 0 {
		goto ac
	}
	aw = av
ad:
	I = ae>>63 + bB
	P = aw
ab:
	Q = 39
	x = P + b7
	if uint32(x) < uint32(P) {
		y = Q
		goto e
	}
	if 1000000 <= uint32(x) {
		goto ae
	}
	R = x
	u = I
af:
	o = b + 24
	if u < -62167219200 {
		goto ag
	}
	if 253402300799 < u {
		goto ah
	}
	bE = u + 62167219200
	bF = base.I64_div_u_s(bE, int64(31536000))
	cO = base.I64_div_u_s(bE, int64(86400))
	if u < -62135683200 {
		bH = 0
		goto ai
	}
	bG = -1
	af = bF + bG
	cP = base.I64_div_u_s(af, int64(100))
	cQ = base.I64_div_u_s(af, int64(400))
	bH = int64(uint64(af)>>2) - cP + cQ ^ bG
ai:
	b8 = base.I32_rem_u_s(base.I32_wrap_i64(cO), int32(365))
	ay = base.I32_wrap_i64(bH + base.I64_extend_i32_u(b8))
	B = base.I32_wrap_i64(bF)
	az = B & 65535
	b9 = base.I32_rem_u_s(az, int32(100))
	if b9 == 0 {
		goto aj
	}
	aA = B & 3
ak:
	aB = ay + 1
	if 32767 <= uint32(ay&65535) {
		goto al
	}
	aG = base.B2i32(aA == 0)
	aH = B
	c = aB
am:
	if aG != 0 {
		goto an
	}
	aI = c & 65535
	if uint32(aI) < 32 {
		goto ao
	}
	if uint32(aI) < 60 {
		goto ap
	}
	aJ = c & 65535
	if uint32(aJ) < 91 {
		goto aq
	}
	if uint32(aJ) < 121 {
		goto ar
	}
	aK = c & 65535
	if uint32(aK) < 152 {
		goto as
	}
	if uint32(aK) < 182 {
		goto at
	}
	aL = c & 65535
	if uint32(aL) < 213 {
		goto au
	}
	if uint32(aL) < 244 {
		goto av
	}
	aM = c & 65535
	if uint32(aM) < 274 {
		goto aw
	}
	if uint32(aM) < 305 {
		goto ax
	}
	if uint32(c&65535) < 335 {
		goto ay
	}
	e = 786432
	f = c + -78
b:
	bI = 86400
	ag = base.I64_rem_s(u, bI)
	if ag < 0 {
		goto az
	}
	bJ = ag
aA:
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(bJ)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f<<24 | e | aH&65535
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ch)
j:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ci == 0 {
		goto aB
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	y = cj
	goto e
Y:
	bz = 0 - q
	goto i
ac:
	aw = av + 1000000
	goto ad
ae:
	ax = base.I32_div_u_s(x, int32(1000000))
	bC = base.I64_extend_i32_u(ax)
	bD = I + bC
	if base.B2i32(bC < 0)^base.B2i32(bD < I) != 0 {
		y = Q
		goto e
	}
	R = x - ax*1000000
	u = bD
	goto af
ah:
	cf = 38
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(cf)
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cg)
	goto j
ag:
	cd = 37
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(cd)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ce)
	goto j
aj:
	ca = base.I32_rem_u_s(az, int32(400))
	aA = ca
	goto ak
al:
	aC = B
	aD = aB
aC:
	C = aC + -1
	aE = C & 65535
	cb = base.I32_rem_u_s(aE, int32(100))
	if cb == 0 {
		goto aD
	}
	S = C & 3
aE:
	if S != 0 {
		goto aF
	}
	aF = 366
aG:
	T = base.I32_extend16_s(aF + aD)
	if T < 1 {
		aC = C
		aD = T
		goto aC
	}
	aG = base.B2i32(S == 0)
	aH = C
	c = T
	goto am
aD:
	cc = base.I32_rem_u_s(aE, int32(400))
	S = cc
	goto aE
aF:
	aF = 365
	goto aG
aH:
	e = 655360
	f = c + -18
	goto b
aI:
	e = 589824
	f = c + 12
	goto b
aJ:
	e = 524288
	f = c + 43
	goto b
aK:
	e = 458752
	f = c + 74
	goto b
aL:
	e = 393216
	f = c + 104
	goto b
aM:
	e = 327680
	f = c + -121
	goto b
aN:
	e = 262144
	f = c + -91
	goto b
aO:
	e = 196608
	f = c + -60
	goto b
aP:
	e = 131072
	f = c + -31
	goto b
aQ:
	e = 65536
	f = c
	goto b
ax:
	e = 655360
	f = c + -17
	goto b
aw:
	e = 589824
	f = c + 13
	goto b
av:
	e = 524288
	f = c + 44
	goto b
au:
	e = 458752
	f = c + 75
	goto b
at:
	e = 393216
	f = c + 105
	goto b
as:
	e = 327680
	f = c + -120
	goto b
ar:
	e = 262144
	f = c + -90
	goto b
aq:
	e = 196608
	f = c + -59
	goto b
ap:
	e = 131072
	f = c + -31
	goto b
ao:
	e = 65536
	f = c
	goto b
k:
	e = 720896
	f = aS
	goto b
an:
	aN = c & 65535
	if uint32(aN) < 32 {
		goto aQ
	}
	if uint32(aN) < 61 {
		goto aP
	}
	aO = c & 65535
	if uint32(aO) < 92 {
		goto aO
	}
	if uint32(aO) < 122 {
		goto aN
	}
	aP = c & 65535
	if uint32(aP) < 153 {
		goto aM
	}
	if uint32(aP) < 183 {
		goto aL
	}
	aQ = c & 65535
	if uint32(aQ) < 214 {
		goto aK
	}
	if uint32(aQ) < 245 {
		goto aJ
	}
	aR = c & 65535
	if uint32(aR) < 275 {
		goto aI
	}
	if uint32(aR) < 306 {
		goto aH
	}
	if uint32(c&65535) < 336 {
		goto aR
	}
	e = 786432
	f = c + -79
	goto b
ay:
	aS = c + -48
	goto k
aR:
	aS = c + -49
	goto k
az:
	bJ = ag + bI
	goto aA
aB:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(D) < 86400 {
		goto Z
	}
	y = Q
	goto e
aa:
	aX = l1 >> 31
	if !(l1^aX-aX < 86400) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		cm = 17
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cm)
		goto d
	}
	aY = 0
	V = b + 56
	z = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	cn = base.I32_rem_u_s(z, int32(100))
	if cn == aY {
		goto aS
	}
	aZ = z & 3
aT:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	l = base.B2i32(aZ == 0)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	switch cp + -1 {
	case 0:
		j = i
		goto c
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	case 5:
		goto aY
	case 6:
		goto aZ
	case 7:
		goto a0
	case 8:
		goto a1
	case 9:
		goto a2
	case 10:
		goto a3
	default:
	}
	j = l + i + 334
c:
	bK = base.I64_extend_i32_u(z)
	if z != 0 {
		goto a4
	}
	bM = 0
a5:
	J = (bK*365+base.I64_extend_i32_u(j+-1)&65535+bM)*86400 + -62167219200 + base.I64_extend_i32_s(l1) + base.I64_extend_i32_u(U*3600) + base.I64_extend_i32_u(aW*60)&65532 + base.I64_extend_i32_u(aU)
	if uint64(J+20000000000) < 40000000001 {
		ai = J
		W = aY
		goto a6
	}
	bN = 1000
	bO = base.I64_div_s(J, bN)
	ah = J - bO*bN
	a1 = base.I32_wrap_i64(ah) * 1000
	if ah < 0 {
		goto a7
	}
	a2 = a1
a8:
	ai = ah>>63 + bO
	W = a2
a6:
	a3 = 39
	A = W + R
	if uint32(A) < uint32(W) {
		Z = a3
		goto f
	}
	if 999999 < uint32(A) {
		goto R
	}
	a8 = A
	v = ai
	goto g
aS:
	co = base.I32_rem_u_s(z, int32(400))
	aZ = co
	goto aT
a3:
	j = l + i + 304
	goto c
a2:
	j = l + i + 273
	goto c
a1:
	j = l + i + 243
	goto c
a0:
	j = l + i + 212
	goto c
aZ:
	j = l + i + 181
	goto c
aY:
	j = l + i + 151
	goto c
aX:
	j = l + i + 120
	goto c
aW:
	j = l + i + 90
	goto c
aV:
	j = l + i + 59
	goto c
aU:
	j = i + 31
	goto c
a4:
	bL = bK + -1
	a0 = base.I32_wrap_i64(bL) & 65535
	cq = base.I32_div_u_s(a0, int32(100))
	cr = base.I32_div_u_s(a0, int32(400))
	bM = int64(uint64(bL)>>2) - base.I64_extend_i32_u(cq) + base.I64_extend_i32_u(cr) + 1
	goto a5
a7:
	a2 = a1 + 1000000
	goto a8
w:
	cB = 38
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(cB)
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cC)
	goto h
v:
	cz = 37
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(cz)
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cA)
	goto h
y:
	cw = base.I32_rem_u_s(ba, int32(400))
	bb = cw
	goto z
A:
	bd = F
	be = bc
a9:
	G = bd + -1
	bf = G & 65535
	cx = base.I32_rem_u_s(bf, int32(100))
	if cx == 0 {
		goto ba
	}
	X = G & 3
bb:
	if X != 0 {
		goto bc
	}
	bg = 366
bd:
	Y = base.I32_extend16_s(bg + be)
	if Y < 1 {
		bd = G
		be = Y
		goto a9
	}
	bh = base.B2i32(X == 0)
	bi = G
	d = Y
	goto B
ba:
	cy = base.I32_rem_u_s(bf, int32(400))
	X = cy
	goto bb
bc:
	bg = 365
	goto bd
be:
	g = 655360
	h = d + -18
	goto a
bf:
	g = 589824
	h = d + 12
	goto a
bg:
	g = 524288
	h = d + 43
	goto a
bh:
	g = 458752
	h = d + 74
	goto a
bi:
	g = 393216
	h = d + 104
	goto a
bj:
	g = 327680
	h = d + -121
	goto a
bk:
	g = 262144
	h = d + -91
	goto a
bl:
	g = 196608
	h = d + -60
	goto a
bm:
	g = 131072
	h = d + -31
	goto a
bn:
	g = 65536
	h = d
	goto a
M:
	g = 655360
	h = d + -17
	goto a
L:
	g = 589824
	h = d + 13
	goto a
K:
	g = 524288
	h = d + 44
	goto a
J:
	g = 458752
	h = d + 75
	goto a
I:
	g = 393216
	h = d + 105
	goto a
H:
	g = 327680
	h = d + -120
	goto a
G:
	g = 262144
	h = d + -90
	goto a
F:
	g = 196608
	h = d + -59
	goto a
E:
	g = 131072
	h = d + -31
	goto a
D:
	g = 65536
	h = d
	goto a
l:
	g = 720896
	h = bt
	goto a
C:
	bo = d & 65535
	if uint32(bo) < 32 {
		goto bn
	}
	if uint32(bo) < 61 {
		goto bm
	}
	bp = d & 65535
	if uint32(bp) < 92 {
		goto bl
	}
	if uint32(bp) < 122 {
		goto bk
	}
	bq = d & 65535
	if uint32(bq) < 153 {
		goto bj
	}
	if uint32(bq) < 183 {
		goto bi
	}
	br = d & 65535
	if uint32(br) < 214 {
		goto bh
	}
	if uint32(br) < 245 {
		goto bg
	}
	bs = d & 65535
	if uint32(bs) < 275 {
		goto bf
	}
	if uint32(bs) < 306 {
		goto be
	}
	if uint32(d&65535) < 336 {
		goto bo
	}
	g = 786432
	h = d + -79
	goto a
N:
	bt = d + -48
	goto l
bo:
	bt = d + -49
	goto l
O:
	bU = al + bT
	goto P
Q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(H) < 86400 {
		goto u
	}
	Z = a3
	goto f
}
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, J, ai, K, g, o, e, aj, L, l, s, t, ak, N, al int32
	var am, d, c, f, u, O, h, i, an, ao, P, ap, aq, ar, as, at int32
	var Q, au, R, av, aw, ax, ay, y, p, q, az, S, aA, r, aB, aC int32
	var aD, aE, z, v, T, U, aF, j, A, V, W, aG, X, Y, B, C int32
	var aH, aI, aJ, aK, aL, D, aM, Z, aa, aN, aO, aP, aQ, w, E, aR int32
	var n, aS, aT, aU, aV, ab, x, ac, aW, k, F, ad, ae, aX, af, ag int32
	var G, H, aY, aZ, a0, a1, a2, I, a3, a4, a5, a6 int32
	var a7, a8 int64
	ah = m.G0
	b = ah - 64
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 1 {
		goto p
	}
	K = l0 + 4
q:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	if e == 0 {
		goto c
	}
	if uint32(e) < uint32(g) {
		goto r
	}
	if g == e {
		goto c
	}
s:
	a6 = m.G1
	Fn2785(m, o, g, e, g, a6+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = h + O
	if i == 0 {
		goto e
	}
	if uint32(i) < uint32(d) {
		goto t
	}
	if i == d {
		goto e
	}
u:
	a5 = m.G1
	Fn2785(m, c, d, i, d, a5+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	d = e
	c = o
	f = l
	u = t
	goto d
v:
	Fn194(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = am
	c = al
	f = 0
	u = 1
	goto d
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai == 0 {
		goto w
	}
	K = l0 + 12
	goto q
c:
	L = o + e
	l = g - e
	if g == e {
		t = 1
		goto j
	}
	s = m.Env.Malloc(m, l)
	a = m.M
	if s == 0 {
		goto v
	}
	if l == 0 {
		t = s
		goto j
	}
	base.MemoryCopy(m, s, L, l)
	t = s
j:
	if uint32(e) <= uint32(g) {
		goto x
	}
	d = g
	c = o
	f = l
	u = t
	goto d
r:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(o+e))))
	if aj < -64 {
		goto s
	}
	goto c
x:
	if e == 0 {
		goto f
	}
	if uint32(g) <= uint32(e) {
		goto f
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if -65 < ak {
		goto f
	}
	N = m.G1
	Fn217(m, N+476100, 97, N+596744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == i {
		P = O
		goto y
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	P = base.B2i32(ao != 47)
y:
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(d) {
		goto z
	}
	if h == d {
		goto g
	}
A:
	a4 = m.G1
	Fn2785(m, c, d, 0, h, a4+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	an = int32(*(*int8)(unsafe.Add(a, uint32(c+i))))
	if an < -64 {
		goto u
	}
	goto e
g:
	switch h + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
a:
	p = 2
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(d) < uint32(q) {
		goto k
	}
	if q == 0 {
		goto h
	}
	if uint32(d) <= uint32(q) {
		goto h
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(c+q))))
	if -65 < az {
		goto h
	}
	S = m.G1
	Fn217(m, S+476100, 97, S+596840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c+h))))
	if ap < -64 {
		goto A
	}
	goto g
i:
	p = y
	goto b
F:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay != 1701603686 {
		goto a
	}
	y = 0
	goto i
C:
	Q = 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	R = c + 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if (au^29559|(av^115))&65535 == 0 {
		y = Q
		goto i
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if (aw^29798|(ax^112))&65535 == 0 {
		y = Q
		goto i
	}
	goto a
B:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if at != 29559 {
		goto a
	}
	p = 1
	goto b
E:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ar^1886680168|(as^115) != 0 {
		goto a
	}
	p = 1
	goto b
D:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq != 1886680168 {
		goto F
	}
	p = 1
	goto b
k:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	r = l0 + 16
	aB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	a7 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	if P != 0 {
		goto G
	}
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(aC)
	Fn3926(m, b+16, b+24, p&255, b+63, l1, l1+l2)
	a = m.M
H:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aR
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(r))) = a8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n - d + aS
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aT != 1 {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - d + aU
J:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(f) <= uint32(aV-n) {
		goto K
	}
	ab = 16
	x = l0 + ab
	ac = 1
	aW = m.G0
	k = aW - ab
	m.G0 = k
	F = f + n
	if uint32(f) <= uint32(F) {
		goto L
	}
	ad = 0
	Fn257(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	goto k
G:
	if l2 != 0 {
		goto M
	}
	w = l1
	E = 0
l:
	Fn3913(m, b+8, b+24, w, w+E)
	a = m.M
	goto H
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aD != 47 {
		w = l1
		E = l2
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 2 < uint32(aE-z) {
		D = z
		goto m
	}
	v = b + 24
	T = 3
	U = 1
	aF = m.G0
	j = aF - 16
	m.G0 = j
	A = T + z
	if uint32(T) <= uint32(A) {
		goto N
	}
	V = 0
	Fn257(m, V, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = aM + D
	aa = m.G1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 3
	if l2 == 1 {
		goto O
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if aP < -64 {
		goto P
	}
O:
	w = l1 + 1
	E = l2 + -1
	goto l
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = aL
	goto m
N:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = 8
	Y = W << 1
	if uint32(A) < uint32(Y) {
		goto R
	}
	B = A
S:
	if uint32(B) < uint32(X) {
		goto T
	}
	C = B
U:
	Fn3910(m, j+4, W, aG, C, U, U)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aH != 1 {
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	B = Y
	goto S
T:
	C = X
	goto U
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aK
	m.G0 = j + 16
	goto Q
P:
	aQ = m.G1
	Fn2785(m, l1, l2, 1, l2, aQ+596104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 64
	return
o:
	if f == 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, a3+I, u, f)
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I + f
	m.Env.Free(m, u)
	a = m.M
	goto n
K:
	if f != 0 {
		I = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + f
	goto n
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = a2
	goto o
L:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	af = 8
	ag = ae << 1
	if uint32(F) < uint32(ag) {
		goto Y
	}
	G = F
Z:
	if uint32(G) < uint32(af) {
		goto aa
	}
	H = G
ab:
	Fn3910(m, k+4, ae, aX, H, ac, ac)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aY != 1 {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, aZ, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	G = ag
	goto Z
aa:
	H = af
	goto ab
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a1
	m.G0 = k + 16
	goto X
}
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, P, d, l, e, Q, R, S, T, U, f, s int32
	var V, t, c, W, g, u, h, X, Y, v, n, w, i, o, x, p int32
	var q, y, Z, aa, ab, r, j, z, ac, ad, ae, af, ag, ah, ai, A int32
	var B, k, aj int32
	var C, D, E, F, ak, al, am, an, ao, ap, aq, ar, G, H, I, J int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	K = m.G0
	b = K - 208
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if L != 0 {
		goto j
	}
	Fn2187(m, b+160, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if N == 0 {
		goto k
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = F
	ak = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = E
	al = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = D
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = an
	O = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
a:
	m.G0 = b + 208
	return
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	goto f
b:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	Fn2194(m, l0, b+160, l2)
	a = m.M
	goto a
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if l != 0 {
		goto l
	}
	k = b + 128
	ay = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if j == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ac)
	Fn2187(m, b+160, l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ad != 1 {
		goto m
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = J
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = I
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = H
	au = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = av
	ae = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae
	Fn2217(m, b+44)
	a = m.M
	goto a
n:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	r = ab
	goto d
p:
	Z = m.G1
	aa = m.G1
	Fn217(m, aa+206209, 145, Z+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn189(m, b+128)
	a = m.M
	goto c
j:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if g == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < 1073741824 {
		n = g
		w = u
		goto i
	}
	i = g
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
s:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p != 0 {
		goto t
	}
	r = 0
	goto d
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l = m.Env.PyObject_CallOneArg(m, P, d)
	a = m.M
	if l != 0 {
		goto c
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto q
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if S == 2 {
		goto u
	}
	Fn187(m, b+207)
	a = m.M
u:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if R == U {
		goto n
	}
	f = b + 128
	s = 0
	V = m.G0
	t = 48
	c = V - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(W)
	Fn3039(m, c+36, c+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = ar
	m.G0 = c + t
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	i = n
	goto e
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		i = 0
		goto e
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	if Y <= 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		i = h
		goto e
	}
	n = h
	w = v
	goto i
t:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y < 1073741824 {
		goto o
	}
	r = q
	goto d
m:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ax
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn2040(m, b, ah, b+64)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, l, n, D, E, F, G, h, o, p, i, q, r, s int32
	var d, H, e, j, k, t, I, J, K, f, g, L, N, u, v, c int32
	var O, P, w, Q, R int32
	var x, y, z, A, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	B = m.G0
	b = B - 144
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if l == 2 {
		goto g
	}
	n = l
h:
	if n&1 == 0 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if D&255 == 0 {
		goto j
	}
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((E+-1)&255) {
		goto k
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(F)
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2219(m, b+40, G, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p != -1 {
		goto l
	}
	if o == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= q {
		s = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto b
	}
	s = r
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
a:
	m.G0 = b + 144
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if g != 0 {
		goto n
	}
	c = b + 8
	O = Fn2051(m, c)
	a = m.M
	if O != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ao
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	goto a
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
p:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	goto e
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	W = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
q:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2187(m, b+40, l2)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if I != 1 {
		goto s
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	S = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = z
	T = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = y
	U = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = x
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = V
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	goto a
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto t
	}
	j = 1
f:
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto q
	}
	Fn2183(m, b, l2)
	a = m.M
	t = b + 40
	Fn2184(m, t, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -2147483564
	base.MemoryCopy(m, k, t, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	n = C
	goto h
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto r
	}
	if d == 0 {
		j = e
		goto f
	}
	base.MemoryCopy(m, e, H, d)
	j = e
	goto f
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = m.Env.PyObject_CallOneArg(m, K, f)
	a = m.M
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
		goto c
	}
	Fn286(m, b+40)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L != 0 {
		goto p
	}
	Fn189(m, b+112)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
o:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	w = b + 40
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1291(m, w|4, Q, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fn2204(m, l0, w, l2)
	a = m.M
	Fn659(m, b+112)
	a = m.M
	goto a
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, A, b, B, C, h, D, k, l, E, F, G, H, I, n, d int32
	var J, o, c, p, K, L, e, f, q, N, O, P, r, Q, i, R int32
	var s, S, t, T, U, V, W, g, X, Y, Z, aa, u, v, w, x int32
	var y int32
	var ab, ac, ad, ae, z, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az int64
	j = 0
	A = m.G0
	b = A - 208
	m.G0 = b
	Fn2222(m, b+152, l2, j)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch B + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	k = base.I32_wrap_i64(z)
	if k == -1 {
		goto c
	}
	l = k
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+25)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(F)
	af = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ag
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	ah = *(*int64)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
a:
	m.G0 = b + 208
	return
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch J {
	default:
	case 1:
		goto j
	case 2:
		o = n
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == -2 {
		goto k
	}
	p = 0
l:
	if d == -2 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = K
n:
	f = c + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn1871(m, b+48, f, e, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if O == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = P
	ak = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	r = b + 72
	Fn2232(m, r, l2, b+152, f, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	i = r | 4
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = an
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	s = b + 96
	ao = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
q:
	if d == -2 {
		goto r
	}
	if 4294967293 < uint32(d+-1) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h + C*72
	Fn1870(m, b+8|4, b+192)
	a = m.M
	l = j
	goto i
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(o)
	goto e
j:
	if n&255 != 0 {
		goto e
	}
	o = 0
	goto d
k:
	p = 16
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = L
	goto n
b:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	if d == -2 {
		goto s
	}
	if 4294967293 < uint32(d+-1) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
p:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+13)) = uint8(Y)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+16)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	u = 8
	Fn1873(m, l0, q+u, b+u, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = Z | aa<<16
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ax
	Fn1269(m, b+56)
	a = m.M
	goto f
o:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(S)
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(t)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(U)
	Fn1262(m, b+8, b+192, f, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != -1 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
		aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
		Fn2232(m, b+112, l2, b+152, f, e)
		a = m.M
		as = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0))) = as
		g = b + 120
		at = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
		au = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
		av = *(*int64)(unsafe.Add(a, uint32(g)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(g)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aw
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	goto f
s:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		goto b
	}
	goto a
r:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, y, z, d, A, B, j, e, Z, C, q, l, D, E, F int32
	var G, H, f, I, k, g, aa, J, r, K, n, L, o, c, N, ab int32
	var p, O, P, Q, s, t, R, S, h, ac, T, U, i, V, W, X int32
	var u, v, w, x int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	Y = m.G0
	b = Y - 64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y < 0 {
		goto f
	}
	z = 3
g:
	switch z {
	default:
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
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
a:
	m.G0 = b + 64
	return
o:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	goto a
p:
	if d != 0 {
		goto q
	}
	X = 0
	v = X
	w = X
	x = 1
	goto b
c:
	W = m.G1
	Fn217(m, W+202154, 35, W+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 8, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 67108864 <= uint32(g) {
		goto c
	}
	if g != 0 {
		goto t
	}
	U = 8
u:
	i = m.Env.Malloc(m, int32(20))
	a = m.M
	if i == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483641
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + -1
	if V != 1 {
		goto a
	}
	Fn1270(m, b+8)
	a = m.M
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 134217728 <= uint32(e) {
		goto c
	}
	if e != 0 {
		goto w
	}
	H = 8
x:
	f = m.Env.Malloc(m, int32(20))
	a = m.M
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I + -1
	if I != 1 {
		goto a
	}
	Fn1271(m, b+8)
	a = m.M
	goto a
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == -1 {
		goto p
	}
	v = B
	w = d
	x = A
	goto b
k:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto a
j:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
i:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto a
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto a
f:
	z = y ^ -2147483648
	goto g
w:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = e << 4
	q = m.Env.Malloc(m, C)
	a = m.M
	if q == 0 {
		goto r
	}
	l = 0
	D = e
y:
	E = b + 48
	Fn2183(m, E, Z+l)
	a = m.M
	Fn2184(m, b+32, E)
	a = m.M
	F = q + l
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(F))) = am
	G = D + -1
	if G != 0 {
		l = l + 16
		D = G
		goto y
	}
	H = q
	goto x
z:
	Fn194(m, 8, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	J = g << 5
	r = m.Env.Malloc(m, J)
	a = m.M
	if r == 0 {
		goto z
	}
	K = b + 16
	n = 0
	L = g
B:
	o = aa + n
	c = *(*int32)(unsafe.Add(a, uint32(o+8)))
	N = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab == -1 {
		goto C
	}
	if c == 0 {
		goto d
	}
	p = m.Env.Malloc(m, c)
	a = m.M
	if p == 0 {
		goto D
	}
	if c == 0 {
		goto E
	}
	base.MemoryCopy(m, p, N, c)
E:
	O = -1
	if c != O {
		t = p
		goto e
	}
	P = p
	Q = O
F:
	s = m.Env.Malloc(m, Q)
	a = m.M
	if s == 0 {
		goto A
	}
	if c == 0 {
		goto G
	}
	base.MemoryCopy(m, s, P, c)
G:
	t = s
e:
	R = b + 48
	Fn2183(m, R, o+16)
	a = m.M
	S = 32
	Fn2184(m, b+S, R)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(K))) = ao
	h = r + n
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	*(*int32)(unsafe.Add(a, uint32(h+4))) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	ap = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h+12))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h+20))) = aq
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ac
	T = L + -1
	if T != 0 {
		n = n + S
		L = T
		goto B
	}
	U = r
	goto u
D:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 1
	goto e
C:
	if c != 0 {
		P = N
		Q = c
		goto F
	}
	goto d
q:
	u = m.Env.Malloc(m, d)
	a = m.M
	if u == 0 {
		goto o
	}
	if d == 0 {
		goto H
	}
	base.MemoryCopy(m, u, A, d)
H:
	v = d
	w = d
	x = u
	goto b
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bu, c, bv, t, f, o, T, u, bw, U, bx, V, W, X, by, Y int32
	var bz, Z, aa, ab, ac, ad, bA, ae, af, ag, ah, ai, aj, ak, z, al int32
	var A, am, an, bB, bC, ao, ap, B, aq, ar, g, h, i, bD, bE, C int32
	var v, bF, as, D, at, au, s, av, aw, ax, ay, az, aA, l, aB, p int32
	var E, bG, aC, bH, F, G, aD, bI, aE, aF, aG, aH, aI, H, I, bJ int32
	var aJ, aK, aL, aM, aN, aO, w, q, bK, aP, x, aQ, bL, bM, aR, aS int32
	var aT, aU, y, aV, bN, bO, J, aW, K, bP, bQ, bR, bS, aX, aY, b int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, d, e, bT, bU, bV int32
	var bW, bX, j, ba, bb, bY, bZ, L, bc, bd, N, b0, be int32
	var b1, b2, b3, b4, b5, bf, bg, bh, bi, r, O, b6, bj, bk, k, P int64
	var b7, bl, bm, bn, Q, n, bo, bp, b8, bq, R, b9, ca, br, bs, S int64
	var bt int64
	_ = bH
	bu = m.G0
	c = bu - 112
	m.G0 = c
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bv != -2147483643 {
		goto o
	}
	t = c + 24
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 10 <= uint32(o) {
		goto p
	}
	T = 1
	g = T
	h = 0
	i = T
b:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(h)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bD != 0 {
		goto q
	}
	if 10 < uint32(o) {
		v = 1
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+26))
	N = bE
r:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	be = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(N) >> (uint(be) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N << (uint(be) % 32)
f:
	m.G0 = c + 112
	return
c:
	ba = m.G1
	bb = j & 255
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+490756+bb))))
	bZ = *(*int32)(unsafe.Add(a, uint32(ba+599472+bb<<2)))
	L = m.Env.Malloc(m, int32(72))
	a = m.M
	if L != 0 {
		goto s
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = bG + -48
	if 9 < uint32(aC&255) {
		j = l
		goto c
	}
	bf = base.I64_extend_i32_u(aC) & 255
	bH = base.B2i32(17 < uint32(p))
	if 17 < uint32(p) {
		goto t
	}
	F = p
u:
	if F == 0 {
		bi = bf
		goto v
	}
	G = E
	aD = F
	bg = bf
w:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aE = bI + -48
	if 9 < uint32(aE&255) {
		j = l
		goto c
	}
	bh = bg*10 + base.I64_extend_i32_u(aE)&255
	aF = aD + -1
	if aF != 0 {
		G = G + 1
		aD = aF
		bg = bh
		goto w
	}
	bi = bh
v:
	if 17 < uint32(p) {
		goto x
	}
	aG = 1
y:
	aH = p + -18
	if uint32(p) < uint32(aH) {
		goto z
	}
	aI = aH
A:
	H = aI
	I = aG
	r = bi
B:
	if H == 0 {
		goto C
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aJ = bJ + -48
	if 9 < uint32(aJ&255) {
		j = l
		goto c
	}
	O = 0
	m.Env.X__multi3(m, c, r, O, int64(10), O)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if b6 != O {
		j = l
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = bj + base.I64_extend_i32_u(aJ)&255
	if uint64(bj) <= uint64(bk) {
		H = H + -1
		I = I + 1
		r = bk
		goto B
	}
	j = l
	goto c
h:
	aA = aw
	l = ax
	aB = 0
	p = ay
	E = az
	goto g
i:
	aw = f
	ax = av
	ay = o + -1
	az = f + 1
	goto h
o:
	D = m.Env.Malloc(m, int32(72))
	a = m.M
	if D == 0 {
		goto D
	}
	at = c + 96
	Fn2183(m, at, l1)
	a = m.M
	au = c + 24
	Fn2184(m, au, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = -1
	s = m.G1
	b1 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b5
	base.MemoryCopy(m, D, au, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto f
p:
	u = 5
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	U = (bw + -48) & 255
	if !(uint32(U) <= 9) {
		g = 1
		h = u
		i = 1
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	V = bx + -48
	if !(uint32(V&255) <= 9) {
		g = 1
		h = u
		i = 1
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if !(uint32((W+-48)&255) <= 9) {
		g = 1
		h = u
		i = 1
		goto b
	}
	X = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	Y = by + -48
	if 9 < uint32(Y&255) {
		g = X
		h = u
		i = X
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bz != 45 {
		g = 1
		h = 3
		i = 1
		goto b
	}
	Z = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if !(uint32((aa+-48)&255) <= 9) {
		g = 1
		h = Z
		i = 1
		goto b
	}
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if 9 < uint32((ac+-48)&255) {
		g = ab
		h = Z
		i = ab
		goto b
	}
	ad = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if bA != 45 {
		g = ad
		h = 3
		i = ad
		goto b
	}
	ae = 7
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if !(uint32((af+-48)&255) <= 9) {
		g = 1
		h = ae
		i = 1
		goto b
	}
	ag = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if 9 < uint32((ah+-48)&255) {
		g = ag
		h = ae
		i = ag
		goto b
	}
	ai = 1
	aj = 20
	ak = aa*10 + ac + -16
	z = ak & 255
	if !(uint32(z) <= 12) {
		g = ai
		h = aj
		i = 1
		goto b
	}
	al = 255
	A = V&al*100 + U*1000 + (W*10+32)&254 + Y&al
	am = int32(1) << (uint(z) % 32)
	if am&5546 != 0 {
		B = 31
		goto j
	}
	if am&2640 != 0 {
		goto E
	}
	if z != 2 {
		g = ai
		h = aj
		i = 1
		goto b
	}
	an = A & 65535
	bB = base.I32_rem_u_s(an, int32(100))
	if bB == 0 {
		goto F
	}
	ao = A & 3
G:
	if ao != 0 {
		goto H
	}
	ap = 29
I:
	B = ap
j:
	aq = ah + af*10
	if uint32((aq+-17)&255) < uint32(B) {
		goto J
	}
	ar = 1
	g = ar
	h = 21
	i = ar
	goto b
F:
	bC = base.I32_rem_u_s(an, int32(400))
	ao = bC
	goto G
E:
	B = 30
	goto j
H:
	ap = 28
	goto I
J:
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(A)
	g = 5
	h = aq + -16
	i = 0
	goto b
e:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bF + -43 {
	case 0:
		goto K
	default:
		av = v
		goto i
	case 2:
		goto L
	}
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if 1 < uint32(o) {
		v = C
		goto e
	}
	if o == 0 {
		j = C
		goto c
	}
	av = C
	goto i
K:
	aw = f + 1
	ax = v
	ay = o + -2
	az = f + 2
	goto h
L:
	as = 1
	aA = f + as
	l = v
	aB = as
	p = o + -2
	E = f + 2
	goto g
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = 18
	goto u
x:
	aG = E + 18
	goto y
z:
	aI = 0
	goto A
C:
	if aB != 0 {
		goto M
	}
	if 0 <= r {
		k = r
		goto k
	}
	j = l
	goto c
k:
	aK = l2 & 255
	switch aK {
	default:
		w = aK
		n = k
	case 1:
		goto N
	case 2:
		goto O
	}
d:
	q = c + 24
	if n < -62167219200 {
		goto P
	}
	if 253402300799 < n {
		goto Q
	}
	bo = n + 62167219200
	bp = base.I64_div_u_s(bo, int64(31536000))
	b8 = base.I64_div_u_s(bo, int64(86400))
	if n < -62135683200 {
		br = 0
		goto R
	}
	bq = -1
	R = bp + bq
	b9 = base.I64_div_u_s(R, int64(100))
	ca = base.I64_div_u_s(R, int64(400))
	br = int64(uint64(R)>>2) - b9 + ca ^ bq
R:
	bK = base.I32_rem_u_s(base.I32_wrap_i64(b8), int32(365))
	aP = base.I32_wrap_i64(br + base.I64_extend_i32_u(bK))
	x = base.I32_wrap_i64(bp)
	aQ = x & 65535
	bL = base.I32_rem_u_s(aQ, int32(100))
	if bL == 0 {
		goto S
	}
	aR = x & 3
T:
	aS = aP + 1
	if 32767 <= uint32(aP&65535) {
		goto U
	}
	aX = base.B2i32(aR == 0)
	aY = x
	b = aS
V:
	if aX != 0 {
		goto W
	}
	aZ = b & 65535
	if uint32(aZ) < 32 {
		goto X
	}
	if uint32(aZ) < 60 {
		goto Y
	}
	a0 = b & 65535
	if uint32(a0) < 91 {
		goto Z
	}
	if uint32(a0) < 121 {
		goto aa
	}
	a1 = b & 65535
	if uint32(a1) < 152 {
		goto ab
	}
	if uint32(a1) < 182 {
		goto ac
	}
	a2 = b & 65535
	if uint32(a2) < 213 {
		goto ad
	}
	if uint32(a2) < 244 {
		goto ae
	}
	a3 = b & 65535
	if uint32(a3) < 274 {
		goto af
	}
	if uint32(a3) < 305 {
		goto ag
	}
	if uint32(b&65535) < 335 {
		goto ah
	}
	d = 786432
	e = b + -78
a:
	bs = 86400
	S = base.I64_rem_s(n, bs)
	if S < 0 {
		goto ai
	}
	bt = S
aj:
	*(*uint32)(unsafe.Add(a, uint32(q)+8)) = uint32(bt)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e<<24 | d | aY&65535
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bT)
l:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bU != 1 {
		goto ak
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	j = bV
	goto c
M:
	if 9223372036854775808 < uint64(r) {
		j = l
		goto c
	}
	k = 0 - r
	goto k
O:
	if -1 < k {
		bl = k
		goto m
	}
	if k != int64(-9223372036854775807-1) {
		goto al
	}
	j = 37
	goto c
N:
	P = base.I64_rem_s(k, int64(1000))
	aL = base.I32_wrap_i64(P) * 1000
	if P < 0 {
		goto am
	}
	aM = aL
an:
	b7 = base.I64_div_s(k, int64(1000))
	w = aM
	n = P>>63 + b7
	goto d
am:
	aM = aL + 1000000
	goto an
m:
	if uint64(bl) < 20000000001 {
		w = 0
		n = k
		goto d
	}
	bm = 1000
	bn = base.I64_div_s(k, bm)
	Q = k - bn*bm
	aN = base.I32_wrap_i64(Q) * 1000
	if Q < 0 {
		goto ao
	}
	aO = aN
ap:
	w = aO
	n = Q>>63 + bn
	goto d
al:
	bl = 0 - k
	goto m
ao:
	aO = aN + 1000000
	goto ap
Q:
	bR = 38
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(bR)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bS)
	goto l
P:
	bP = 37
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(bP)
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bQ)
	goto l
S:
	bM = base.I32_rem_u_s(aQ, int32(400))
	aR = bM
	goto T
U:
	aT = x
	aU = aS
aq:
	y = aT + -1
	aV = y & 65535
	bN = base.I32_rem_u_s(aV, int32(100))
	if bN == 0 {
		goto ar
	}
	J = y & 3
as:
	if J != 0 {
		goto at
	}
	aW = 366
au:
	K = base.I32_extend16_s(aW + aU)
	if K < 1 {
		aT = y
		aU = K
		goto aq
	}
	aX = base.B2i32(J == 0)
	aY = y
	b = K
	goto V
ar:
	bO = base.I32_rem_u_s(aV, int32(400))
	J = bO
	goto as
at:
	aW = 365
	goto au
av:
	d = 655360
	e = b + -18
	goto a
aw:
	d = 589824
	e = b + 12
	goto a
ax:
	d = 524288
	e = b + 43
	goto a
ay:
	d = 458752
	e = b + 74
	goto a
az:
	d = 393216
	e = b + 104
	goto a
aA:
	d = 327680
	e = b + -121
	goto a
aB:
	d = 262144
	e = b + -91
	goto a
aC:
	d = 196608
	e = b + -60
	goto a
aD:
	d = 131072
	e = b + -31
	goto a
aE:
	d = 65536
	e = b
	goto a
ag:
	d = 655360
	e = b + -17
	goto a
af:
	d = 589824
	e = b + 13
	goto a
ae:
	d = 524288
	e = b + 44
	goto a
ad:
	d = 458752
	e = b + 75
	goto a
ac:
	d = 393216
	e = b + 105
	goto a
ab:
	d = 327680
	e = b + -120
	goto a
aa:
	d = 262144
	e = b + -90
	goto a
Z:
	d = 196608
	e = b + -59
	goto a
Y:
	d = 131072
	e = b + -31
	goto a
X:
	d = 65536
	e = b
	goto a
n:
	d = 720896
	e = a9
	goto a
W:
	a4 = b & 65535
	if uint32(a4) < 32 {
		goto aE
	}
	if uint32(a4) < 61 {
		goto aD
	}
	a5 = b & 65535
	if uint32(a5) < 92 {
		goto aC
	}
	if uint32(a5) < 122 {
		goto aB
	}
	a6 = b & 65535
	if uint32(a6) < 153 {
		goto aA
	}
	if uint32(a6) < 183 {
		goto az
	}
	a7 = b & 65535
	if uint32(a7) < 214 {
		goto ay
	}
	if uint32(a7) < 245 {
		goto ax
	}
	a8 = b & 65535
	if uint32(a8) < 275 {
		goto aw
	}
	if uint32(a8) < 306 {
		goto av
	}
	if uint32(b&65535) < 336 {
		goto aF
	}
	d = 786432
	e = b + -79
	goto a
ah:
	a9 = b + -48
	goto n
aF:
	a9 = b + -49
	goto n
ai:
	bt = S + bs
	goto aj
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bW|w == 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
		N = bX
		goto r
	}
	j = 4
	goto c
s:
	bc = c + 96
	Fn2183(m, bc, l1)
	a = m.M
	bd = c + 24
	Fn2184(m, bd, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bZ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -2147483583
	base.MemoryCopy(m, L, bd, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto f
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, j, C, n, o, D, E, g, F, p, G, q, r, H, I int32
	var e, s, d, J, h, k, c, i, l, K, L, N, O, P, Q, R int32
	var t, u, S, T, f, U, v, w int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x, y, z int64
	var A, ai, aj, ak, al, am, an, ao, ap, aq int64
	B = m.G0
	b = B - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2216(m, b+40, C+8, l2, l3, l4)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == -1 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = j
a:
	m.G0 = b + 80
	return
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if q == 2 {
		goto g
	}
	r = q
h:
	if r&1 == 0 {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if H&255 == 0 {
		goto j
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2216(m, b+40, I+8, l2, l3, l4)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == -1 {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2346(m, b+40, D, E, g, n, l2, l3)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != -1 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto b
m:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if K != 2 {
		goto p
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(L)
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn1994(m, b+40, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 1 {
		goto q
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = al
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if 0 < R {
		goto r
	}
	Fn224(m, e)
	a = m.M
	goto a
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto s
	}
	k = 1
c:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto n
	}
	if l3 == 0 {
		l = 1
		goto d
	}
	i = m.Env.Malloc(m, l3)
	a = m.M
	if i == 0 {
		goto m
	}
	if l3 == 0 {
		l = i
		goto d
	}
	base.MemoryCopy(m, i, l2, l3)
	l = i
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483633
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	r = G
	goto h
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = m.Env.Malloc(m, d)
	a = m.M
	if h == 0 {
		goto o
	}
	if d == 0 {
		k = h
		goto c
	}
	base.MemoryCopy(m, h, J, d)
	k = h
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2346(m, b+40, S, T, f, e, l2, l3)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == -1 {
		goto t
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
}
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, l int64
	var aF, b, t, u, c, n, o, d, v, w, p, aG, x, i, aH, aI int32
	var aJ, aK, aL, y, aM, z, e, aN, h, A, B, C, q, aO, j, aP int32
	var aQ, aR, aS, aT, D, aU, E, f, aV, F, G, H, I, J, r, aW int32
	var k, aX, aY, aZ, a0, a1, K, a2, L, g, a3, N, O, P, Q int32
	_, _ = aO, aW
	s = 0
	aF = m.G0
	b = aF - 192
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == u {
		l = s
		goto b
	}
	c = b + 152
	n = t
k:
	o = n + 76
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	d = *(*int32)(unsafe.Add(a, uint32(n+56)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
l:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	p = m.Env.PyDict_GetItemRef(m, l2, d, b+44)
	a = m.M
	if p < w {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != 0 {
		goto n
	}
	x = 0
o:
	h = x
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if -1 < p {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
a:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	l = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 192
	return
q:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	l = s
	goto b
m:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto t
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	if aJ == 2 {
		goto u
	}
	Fn187(m, b+191)
	a = m.M
u:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5])))
	if aI == aL {
		goto v
	}
	y = 0
	aM = m.G0
	z = 48
	e = aM - z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(y)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aN)
	Fn3039(m, e+36, e+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	m.G0 = e + z
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	h = i
	goto c
n:
	x = aG
	goto o
v:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn189(m, b+48)
	a = m.M
	h = i
	goto c
e:
	if o != u {
		n = o
		goto k
	}
	goto s
p:
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
w:
	q = m.Env.PyDict_DelItem(m, l2, d)
	a = m.M
	aO = base.B2i32(-1 < q)
	if -1 < q {
		goto f
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto x
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if aR == 2 {
		goto y
	}
	Fn187(m, b+191)
	a = m.M
y:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[5])))
	if aQ == aT {
		goto r
	}
	D = 0
	aU = m.G0
	E = 48
	f = aU - E
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(D)
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(aV)
	Fn3039(m, f+36, f+47)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	m.G0 = f + E
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if -1 < q {
		goto z
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
x:
	Fn189(m, b+80)
	a = m.M
	goto f
z:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
A:
	r = m.Env.PyDict_SetItem(m, l3, d, h)
	a = m.M
	aW = base.B2i32(-1 < r)
	if -1 < r {
		goto h
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto B
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	if aZ == 2 {
		goto C
	}
	Fn187(m, b+191)
	a = m.M
C:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	if aY == a1 {
		goto q
	}
	K = 0
	a2 = m.G0
	L = 48
	g = a2 - L
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(K)
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(a3)
	Fn3039(m, g+36, g+47)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.G0 = g + L
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
h:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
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
	if -1 < r {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	goto a
B:
	Fn189(m, b+112)
	a = m.M
	goto h
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, i, D, l, n, E, F, g, G, H, o, I, p, q, J int32
	var K, e, r, d, L, h, j, k, c, s, t, N, O, P, Q, R int32
	var S, T, u, v, U, V, f, W, X, w, x int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, y, z, A int64
	var B, al, am, an, ao, ap, aq, ar, as, at int64
	C = m.G0
	b = C - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1876(m, b+40, D+8, l2, l3)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n == -1 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = i
a:
	m.G0 = b + 80
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if p == 2 {
		goto f
	}
	q = p
g:
	if q&1 == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if J&255 == 0 {
		goto i
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1876(m, b+40, K+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == -1 {
		goto j
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1993(m, b+40, E, F, g, l, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != -1 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ag
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto b
l:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if N != 2 {
		goto n
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(O)
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn1994(m, b+40, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Q != 1 {
		goto o
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ao
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	if 0 < T {
		goto p
	}
	Fn224(m, e)
	a = m.M
	goto a
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto q
	}
	j = 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
r:
	t = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483633
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	q = I
	goto g
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = m.Env.Malloc(m, d)
	a = m.M
	if h == 0 {
		goto m
	}
	if d == 0 {
		j = h
		goto c
	}
	base.MemoryCopy(m, h, L, d)
	j = h
	goto c
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1993(m, b+40, U, V, f, e, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if X == -1 {
		goto s
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
p:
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
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
}
func Fn2513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, z, b, A, B, h, C, k, l, D, E, F, G, H, n, d int32
	var I, o, c, p, J, K, e, f, L, N, O, q, P, i, Q, r int32
	var R, s, S, T, U, V, g, W, X, Y, Z, t, u, v, w, x int32
	var aa, ab, ac, ad, y, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay int64
	j = 0
	z = m.G0
	b = z - 208
	m.G0 = b
	Fn2534(m, b+152, l2, l3, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch A + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	k = base.I32_wrap_i64(y)
	if k == -1 {
		goto c
	}
	l = k
i:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+25)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(E)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = af
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
a:
	m.G0 = b + 208
	return
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch I {
	default:
	case 1:
		goto j
	case 2:
		o = n
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == -2 {
		goto k
	}
	p = 0
l:
	if d == -2 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = J
n:
	f = c + p
	if l1 == 0 {
		goto o
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	Fn1871(m, b+48, f, e, L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if N == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	aj = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	q = b + 72
	Fn1872(m, q, l3, b+152, f, e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	i = q | 4
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = am
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	r = b + 96
	an = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
q:
	if d == -2 {
		goto r
	}
	if 4294967293 < uint32(d+-1) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ai
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h = *(*int32)(unsafe.Add(a, uint32(b)+160))
	C = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h + B*72
	Fn1870(m, b+8|4, b+192)
	a = m.M
	l = j
	goto i
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(o)
	goto e
j:
	if n&255 != 0 {
		goto e
	}
	o = 0
	goto d
k:
	p = 16
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = K
	goto n
b:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	if d == -2 {
		goto s
	}
	if 4294967293 < uint32(d+-1) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
p:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(X)
	ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+16)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
	t = 8
	Fn1873(m, l0, l1+t, b+t, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = Y | Z<<16
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aw
	Fn1269(m, b+56)
	a = m.M
	goto f
o:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(R)
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(s)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(T)
	Fn1262(m, b+8, b+192, f, e)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
		ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
		Fn1872(m, b+112, l3, b+152, f, e)
		a = m.M
		ar = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ar
		g = b + 120
		as = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
		at = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
		au = *(*int64)(unsafe.Add(a, uint32(g)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
		av = *(*int64)(unsafe.Add(a, uint32(g)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	goto f
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		goto b
	}
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2546(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, b, W, q, y, X, o, Y, Z, aa, ab, ac, ad, z, A, B int32
	var ae, af, p, i, r, C, ag, ah, ai, aj, D, ak, al, am, j, k int32
	var l, n, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, E int32
	var F, e, f, g, aA, aB, s, G, aC, h, aD, H, aE, aF, aG, t int32
	var I, aH, aI, u, aJ, J, v, K, w, aK, c, L, N, aL, x, aM int32
	var d, O, P, aN, aO int32
	var aP, aQ, Q, R, aR, S, T, U int64
	V = m.G0
	b = V - 160
	m.G0 = b
	W = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	if q <= -1 {
		goto d
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = q + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))))
	if X == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	o = l0 + 40
	Fn1000(m, b+104, o, 0)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y != 1 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	p = aa
	i = Z
	r = ab
b:
	if r != 1 {
		goto g
	}
	if p != 0 {
		goto h
	}
	m.Env.PyErr_SetRaisedException(m, i)
	a = m.M
i:
	t = 0
c:
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))) = aH + -1
	m.G0 = b + 160
	return t
j:
	aO = m.G1
	Fn167(m, aO+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = m.G1
	aM = m.G0
	d = aM - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 159
	O = m.G2
	U = 32
	P = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(O+28)<<(uint(U)%64) | base.I64_extend_i32_u(d+P)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(O+P)<<(uint(U)%64) | base.I64_extend_i32_u(d)
	aN = m.G1
	Fn217(m, aN+3518, d+16, x+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = m.G1
	aK = m.G0
	c = aK - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 159
	L = m.G2
	T = 32
	N = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(L+28)<<(uint(T)%64) | base.I64_extend_i32_u(c+N)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(L+N)<<(uint(T)%64) | base.I64_extend_i32_u(c)
	aL = m.G1
	Fn217(m, aL+3518, c+16, w+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = m.G0
	u = aI - 16
	m.G0 = u
	if q != -1 {
		goto m
	}
	aJ = m.G2
	J = 8
	v = m.G1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(aJ+J)<<32 | base.I64_extend_i32_u(v+525876)
	Fn217(m, v+3861, u+J, v+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn190(m, p, aF, aG)
	a = m.M
	goto i
g:
	G = m.G1
	aC = m.G0
	h = aC - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 205295
	aD = m.G2
	H = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(aD+H)<<32 | base.I64_extend_i32_u(h)
	aE = m.G1
	Fn217(m, aE+3861, h+H, G+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if C == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 144
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = Fn1001(m, ah, b+24)
	a = m.M
	if ai != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	D = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 20
	Q = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(D+124)<<(uint(Q)%64) | base.I64_extend_i32_u(b+144)
	R = base.I64_extend_i32_u(D+33) << (uint(Q) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R | base.I64_extend_i32_u(b+8)
	ak = m.G1
	Fn214(m, b+64, ak+30601, b+24)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, am)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		e = k
		f = j
		g = l
		goto a
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	if 0 < ao {
		goto q
	}
	Fn224(m, n)
	a = m.M
	e = k
	f = j
	g = l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aB)
	a = m.M
r:
	s = m.Env.PyUnicode_FromStringAndSize(m, e, f)
	a = m.M
	if s == 0 {
		goto j
	}
	if g == 0 {
		t = s
		goto c
	}
	m.Env.Free(m, e)
	a = m.M
	t = s
	goto c
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	aP = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn1033(m, b+24, o)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad != 1 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == 0 {
		p = A
		i = z
		r = B
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, af)
	a = m.M
	p = A
	i = z
	r = B
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		e = k
		f = j
		g = l
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		e = k
		f = j
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = k
	f = j
	g = l
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 144
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = Fn1001(m, aq, b+24)
	a = m.M
	if ar != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	aR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	at = m.G2
	S = base.I64_extend_i32_u(at+33) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S | base.I64_extend_i32_u(b+8)
	au = m.G1
	Fn214(m, b+76, au+30387, b+24)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, aw)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = ay
	f = ax
	g = az
	goto a
m:
	K = m.G1
	Fn217(m, K+205496, 125, K+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, b, f, R, h, l, i, ap, L, N, S, aq, ar, o, p, as int32
	var at, C, D, au, av, O, aw, ax, T, U, d, j, k, ay, E, w int32
	var az, aA, q, aB, x, aC, r, aD, aE, y, z, aF, aG, aH, aI, aJ int32
	var aK, aL, F, G, s, n, aM, aN, aO, V, W, aP, aQ, aR, aS, X int32
	var aT, e, g, P, aU, aV, aW, aX, aY, Y, aZ, Q, a0, a1, a2, t int32
	var A, B, a3, a4, a5, a6, H, Z, aa, ab, a7, ac, ad, ae, u, v int32
	var af, I, a8, a9, ba, bb, bc, J, ag, bd, ah, c, be, ai, aj, ak int32
	var al, K, am, an, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD int64
	ao = m.G0
	b = ao - 112
	m.G0 = b
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto w
	}
	R = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if i == 0 {
		goto h
	}
	if uint32(i) < uint32(h) {
		goto x
	}
	if h == i {
		goto h
	}
y:
	av = m.G1
	Fn258(m, l, h, i, h, av+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bg = m.G1
	Fn167(m, bg+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	Fn2785(m, G, F, n, s, bf+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 112
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
n:
	aP = m.G1
	Fn2621(m, b+24, f, aP+53348, 4, W, V)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if br != 1 {
		goto C
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	goto e
i:
	V = s - n
	W = G + n
	goto n
o:
	if s == F {
		goto i
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(G+s))))
	if aO <= -65 {
		goto c
	}
	goto i
D:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(G+n))))
	if aN <= -65 {
		goto c
	}
	goto o
w:
	aM = m.G1
	Fn167(m, aM+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = m.G1
	if O != 0 {
		goto F
	}
	T = 0
G:
	Fn2621(m, b+24, f, ax+53352, 8, T, O)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if bh != 1 {
		goto H
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	goto e
h:
	L = 1
	N = 0
	if uint32(h-i) < 3 {
		C = L
		D = N
		goto j
	}
	S = l + i
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if (aq^12090|(ar^47))&65535 != 0 {
		C = L
		D = N
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	p = i + 3
	if uint32(o) <= uint32(p) {
		C = L
		D = N
		goto j
	}
	if uint32(h) < uint32(o) {
		goto k
	}
	if p == 0 {
		goto I
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(l+p))))
	if as <= -65 {
		goto k
	}
I:
	if o == h {
		goto J
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(l+o))))
	if at <= -65 {
		goto k
	}
J:
	C = l + p
	D = o - p
j:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	goto E
x:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l+i))))
	if ap < -64 {
		goto y
	}
	goto h
k:
	au = m.G1
	Fn258(m, l, h, p, o, au+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	T = aw
	goto G
H:
	U = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if k == 0 {
		goto l
	}
	if uint32(k) < uint32(d) {
		goto K
	}
	if d == k {
		goto l
	}
L:
	aH = m.G1
	Fn258(m, j, d, k, d, aH+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2621(m, b+24, f, aI+53360, 8, aJ, aK)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if bm != 1 {
		goto N
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	goto e
l:
	E = 0
	if 3 <= uint32(d-k) {
		goto O
	}
	y = k
	z = E
f:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	goto M
K:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(j+k))))
	if ay < -64 {
		goto L
	}
	goto l
g:
	aG = m.G1
	Fn258(m, j, d, x, r, aG+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aF = m.G1
	Fn234(m, q, d, aF+596152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	w = j + k
	az = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if (az^12090|(aA^47))&65535 != 0 {
		y = w
		z = E
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == d {
		y = w
		z = E
		goto f
	}
	if uint32(d) <= uint32(q) {
		goto P
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+q))))
	if aB != 58 {
		y = w
		z = E
		goto f
	}
	x = q + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	r = aC + -1
	if uint32(r) <= uint32(q) {
		goto g
	}
	if uint32(d) < uint32(r) {
		goto g
	}
	if x == d {
		goto p
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(j+x))))
	if aD < -64 {
		goto g
	}
	if r == d {
		goto p
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(j+r))))
	if aE <= -65 {
		goto g
	}
p:
	y = r - x
	z = j + x
	goto f
N:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if aL == 0 {
		V = O
		W = 0
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(s) < uint32(n) {
		goto c
	}
	if uint32(F) < uint32(s) {
		goto c
	}
	if n == F {
		goto i
	}
	if n != 0 {
		goto D
	}
	goto o
C:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	if aQ != 1 {
		goto Q
	}
	aR = m.G1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	X = m.Env.PyUnicode_FromStringAndSize(m, aR+53368, int32(4))
	a = m.M
	if X != 0 {
		Z = aS
		aa = X
		goto q
	}
	aT = m.G1
	Fn167(m, aT+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = m.Env.PyDict_SetItem(m, f, v, u)
	a = m.M
	if -1 < af {
		goto r
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto R
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	if ba == 2 {
		goto S
	}
	Fn187(m, b+111)
	a = m.M
S:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	if a9 == bc {
		goto z
	}
	J = b + 72
	ag = 0
	bd = m.G0
	ah = 48
	c = bd - ah
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ag)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(be)
	Fn3039(m, c+36, c+47)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = bz
	m.G0 = c + ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1
r:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if -1 < af {
		goto B
	}
	K = b + 72
	bA = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	goto e
T:
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		u = ac
		v = H
		goto m
	}
	ae = m.G15
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	u = ae
	v = H
	goto m
q:
	ab = m.Env.PyLong_FromLong(m, Z&65535)
	a = m.M
	if ab != 0 {
		u = ab
		v = aa
		goto m
	}
	a7 = m.G1
	Fn167(m, a7+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e == 0 {
		t = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(e) < uint32(P) {
		goto U
	}
	if e == P {
		goto u
	}
V:
	a3 = m.G1
	Fn258(m, g, P, 0, e, a3+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a4 = m.G1
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	H = m.Env.PyUnicode_FromStringAndSize(m, a4+53368, int32(4))
	a = m.M
	if H == 0 {
		goto A
	}
	if a6&1 == 0 {
		goto T
	}
	Z = a5
	aa = H
	goto q
b:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(A)
	goto W
v:
	A = 1
	B = 80
	goto b
a:
	A = 0
	B = t
	goto b
u:
	switch e + -2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
		t = e
		goto a
	}
U:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g+e))))
	if aU < -64 {
		goto V
	}
	goto u
Y:
	Y = 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	Q = g + 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if (aZ^29559|(a0^115))&65535 != 0 {
		goto ab
	}
	A = Y
	B = 443
	goto b
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if aX^1886680168|(aY^115) != 0 {
		t = e
		goto a
	}
	A = 1
	B = 443
	goto b
X:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aW == 29559 {
		goto v
	}
	t = e
	goto a
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV != 1886680168 {
		t = e
		goto a
	}
	goto v
ab:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if (a1^29798|(a2^112))&65535 != 0 {
		t = Q
		goto a
	}
	A = Y
	B = 21
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn189(m, b+72)
	a = m.M
	goto r
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, Y, q, A, Z, aa, ab, ac, ad, c, ae, af, ag, B, ah int32
	var C, p, ai, D, E, aj, ak, al, F, j, g, am, an, ao, ap, G int32
	var aq, H, ar, as, r, s, t, I, J, K, at, i, au, u, L, v int32
	var av, N, e, aw, ax, ay, l, n, o, az, O, P, aA, aB, Q, R int32
	var f, d, h, aC, aD, S, aE, k, aF, T, aG, w, x, U, aH, aI int32
	var y, aJ, V, z, W int32
	var aK int64
	X = m.G0
	b = X - 128
	m.G0 = b
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	if q <= -1 {
		goto e
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))) = q + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))))
	if Z == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aa = m.G1
	Fn232(m, b+88, aa+496704, l1, l2, b, 2)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aK != 1 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = ac
	d = ab
	h = ad
a:
	if h != 1 {
		goto h
	}
	if f != 0 {
		goto i
	}
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	x = 0
d:
	U = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = aH + -1
	m.G0 = b + 128
	return x
j:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G0
	y = aI - 16
	m.G0 = y
	if q != -1 {
		goto k
	}
	aJ = m.G2
	V = 8
	z = m.G1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(aJ+V)<<32 | base.I64_extend_i32_u(z+525876)
	Fn217(m, z+3861, y+V, z+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	x = w
	goto d
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto n
	}
	ag = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < B {
		goto o
	}
	ah = m.G16
	*(*int32)(unsafe.Add(a, uint32(ah))) = B + 1
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
p:
	p = m.Env.Malloc(m, int32(8))
	a = m.M
	if p == 0 {
		goto j
	}
	ai = m.G16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(D)
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E + 526564
	Fn265(m, b+16, E+53179, 4, b+88)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = ak
	d = aj
	h = al
	goto a
b:
	aw = m.G8
	Fn222(m, b+88, aw, l0)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax != 1 {
		goto l
	}
	ay = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	if 0 < az {
		goto q
	}
	Fn224(m, c)
	a = m.M
c:
	if e == 0 {
		f = n
		d = l
		h = o
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	if 0 < aB {
		goto r
	}
	Fn224(m, e)
	a = m.M
	f = n
	d = l
	h = o
	goto a
s:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		v = u
		goto t
	}
	L = u + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	v = L
t:
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if av == 0 {
		goto u
	}
	e = g
	goto b
m:
	K = m.G1
	at = m.G0
	i = at - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K + 202413
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = K + 523828
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
v:
	j = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == j {
		e = j
		goto b
	}
	am = m.G15
	if g == am {
		e = j
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao&32 != 0 {
		goto s
	}
	ap = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < G {
		goto w
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = G + 1
w:
	H = b + 88
	ar = m.G14
	Fn274(m, H, g, ar)
	a = m.M
	as = m.G1
	Fn265(m, b+56, as+53183, 6, H)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = s
		d = r
		h = t
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		f = s
		d = r
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	d = r
	h = t
	goto a
u:
	if 1073741823 < v {
		e = j
		goto b
	}
	N = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		e = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = j
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
r:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		f = n
		d = l
		h = o
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		f = n
		d = l
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = n
	d = l
	h = o
	goto a
h:
	S = m.G1
	aE = m.G0
	k = aE - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 205295
	aF = m.G2
	T = 8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aF+T)<<32 | base.I64_extend_i32_u(k)
	aG = m.G1
	Fn217(m, aG+3861, k+T, S+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Fn190(m, f, aC, aD)
	a = m.M
	x = 0
	goto d
k:
	W = m.G1
	Fn217(m, W+205496, 125, W+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, x, aW, V, G, W, aX, X, Y, Z, aY, aa, H, e, I, J int32
	var ab, aZ, a0, ac, ad, ae, K, y, z, A, af, a1, a2, ag, ah, ai int32
	var aj, a3, a4, ak, L, a5, al, a6, am, w, an, c, ao, b, N, ap int32
	var B, t, a7, a8, aq, q, ar, a9, ba, bb, bc, as, f, bd, be, at int32
	var O, bf, bg, bh, bi, au, g, bj, bk, P, Q, R, av, aw, ax, ay int32
	var bl, bm, az, h, bn, bo, bp, bq, aA, i, br, bs, bt, bu, aB, j int32
	var bv, bw, bx, by, aC, k, bz, bA, aD, u, d, S, v, bB, bC, aE int32
	var T, C, U, bD, bE, bF, bG, aF, l, bH, bI, bJ, bK, aG, n, bL int32
	var bM, aH, aI, bN, bO, aJ, o, bP, bQ, bR, bS, aK, p, bT, bU, aL int32
	var D, E, r, s int32
	var bV, bW, aM, aN, aO, aP, aQ, aR, bX, bY, aS, aT, aU, aV int64
	F = 0
	if uint32(l4) < 16 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aW == 0 {
		goto l
	}
	if l6 != 0 {
		goto m
	}
n:
	r = 0
	s = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	return
b:
	r = E
	s = 0
	goto a
m:
	if uint32(l4) < uint32(l6) {
		E = F
		goto b
	}
	aD = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 0
o:
	S = l6 + aD + d
	if uint32(l4) <= uint32(S) {
		goto p
	}
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(l3+S))))
	if int64(uint64(bX)>>(uint(bY)%64))&1 == 0 {
		aL = l6
		goto c
	}
	if uint32(l6) <= uint32(u) {
		goto q
	}
	v = u
r:
	if uint32(l4) <= uint32(d+v) {
		goto s
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l5+v))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d+v))))
	if bB != bC {
		goto t
	}
	aE = v + 1
	if l6 != aE {
		v = aE
		goto r
	}
q:
	T = u
u:
	if T != 0 {
		goto v
	}
	r = d
	s = 1
	goto a
l:
	if l6 == 0 {
		goto n
	}
	if uint32(l4) < uint32(l6) {
		E = F
		goto b
	}
	am = l6 - x
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	an = 0
	c = an
	ao = l6
	b = an
w:
	N = l6 + -1 + b
	if uint32(l4) <= uint32(N) {
		goto x
	}
	ap = 0
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(l3+N))))
	if int64(uint64(bV)>>(uint(bW)%64))&1 == 0 {
		R = ao
		av = ap
		goto y
	}
	if uint32(c) < uint32(w) {
		goto z
	}
	B = c
A:
	if uint32(l6) <= uint32(B) {
		goto B
	}
	t = B
C:
	if uint32(l4) <= uint32(b+t) {
		goto D
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+t))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b+t))))
	if a7 != a8 {
		goto E
	}
	aq = t + 1
	if l6 != aq {
		t = aq
		goto C
	}
B:
	if uint32(w) <= uint32(c) {
		goto d
	}
	q = w
F:
	if uint32(l6) <= uint32(q) {
		goto G
	}
	ar = b + q
	if uint32(l4) <= uint32(ar) {
		goto H
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+q))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b+q))))
	if a9 == ba {
		goto I
	}
	P = x
	Q = am
e:
	R = P + b
	av = Q
y:
	aw = R + l6
	if uint32(aw) <= uint32(l4) {
		c = av
		ao = aw
		b = R
		goto w
	}
	r = b
	s = ap
	goto a
k:
	if uint32(l4) < uint32(l6) {
		E = F
		goto b
	}
	if l6 != 0 {
		goto J
	}
	Z = 0
K:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	H = Z
	e = l3
L:
	if aa != H {
		goto f
	}
	if uint32(l6) < 4 {
		y = e
		z = l5
		A = l6
		goto g
	}
	I = e
	J = l5
	ab = l6
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if aZ == a0 {
		goto N
	}
	L = 0
h:
	if L == 0 {
		goto f
	}
	r = e - l3
	s = 1
	goto a
J:
	V = 0
	G = l3
O:
	W = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	X = V<<(uint(W)%32) + aX
	Y = G + W
	if uint32(Y) < uint32(l3+l6) {
		V = X
		G = Y
		goto O
	}
	Z = X
	goto K
f:
	if uint32(l3+l4-l6) <= uint32(e) {
		E = aa
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+l6))))
	H = (H-aY*a5)<<(uint(al)%32) + a6
	e = e + al
	goto L
g:
	af = 1
	if uint32(A) <= uint32(af) {
		ah = y
		ai = z
		aj = A
		goto i
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if a1 == a2 {
		goto P
	}
	L = 0
	goto h
Q:
	y = ae
	z = ad
	A = K
	goto g
N:
	ac = 4
	ad = J + ac
	ae = I + ac
	K = ab + -4
	if 3 < uint32(K) {
		I = ae
		J = ad
		ab = K
		goto M
	}
	goto Q
i:
	if aj == 0 {
		ak = af
		goto R
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = base.B2i32(a3 == a4)
R:
	L = ak
	goto h
P:
	ag = 2
	ah = y + ag
	ai = z + ag
	aj = A + -2
	goto i
x:
	bx = m.G1
	by = m.G0
	aC = 32
	k = by - aC
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	bz = m.G2
	aR = base.I64_extend_i32_u(bz+aC) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aR | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aR | base.I64_extend_i32_u(k+12)
	bA = m.G1
	Fn217(m, bA+1375, k+16, bx+524684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bt = m.G1
	bu = m.G0
	aB = 32
	j = bu - aB
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	bv = m.G2
	aQ = base.I64_extend_i32_u(bv+aB) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aQ | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aQ | base.I64_extend_i32_u(j+12)
	bw = m.G1
	Fn217(m, bw+1375, j+16, bt+524748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bp = m.G1
	bq = m.G0
	aA = 32
	i = bq - aA
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	br = m.G2
	aP = base.I64_extend_i32_u(br+aA) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aP | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aP | base.I64_extend_i32_u(i+12)
	bs = m.G1
	Fn217(m, bs+1375, i+16, bp+524716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ax = b + B
	if uint32(ax) < uint32(l4) {
		goto U
	}
	ay = ax
V:
	bl = m.G1
	bm = m.G0
	az = 32
	h = bm - az
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ay
	bn = m.G2
	aO = base.I64_extend_i32_u(bn+az) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aO | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aO | base.I64_extend_i32_u(h+12)
	bo = m.G1
	Fn217(m, bo+1375, h+16, bl+524700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto T
E:
	P = t + (1 - w)
	Q = 0
	goto e
z:
	B = w
	goto A
d:
	if uint32(l6) <= uint32(c) {
		goto S
	}
	O = b + c
	if uint32(l4) <= uint32(O) {
		goto W
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l5+c))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3+O))))
	if bf != bg {
		P = x
		Q = am
		goto e
	}
	r = b
	s = 1
	goto a
I:
	at = q + -1
	if uint32(c) < uint32(at) {
		q = at
		goto F
	}
	goto d
H:
	bb = m.G1
	bc = m.G0
	as = 32
	f = bc - as
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	bd = m.G2
	aM = base.I64_extend_i32_u(bd+as) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aM | base.I64_extend_i32_u(f+12)
	be = m.G1
	Fn217(m, be+1375, f+16, bb+524732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bh = m.G1
	bi = m.G0
	au = 32
	g = bi - au
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	bj = m.G2
	aN = base.I64_extend_i32_u(bj+au) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aN | base.I64_extend_i32_u(g+12)
	bk = m.G1
	Fn217(m, bk+1375, g+16, bh+524764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ay = l4
	goto V
j:
	if uint32(D+l6) <= uint32(l4) {
		d = D
		goto o
	}
	r = D
	s = 0
	goto a
c:
	D = aL + d
	goto j
X:
	bR = m.G1
	bS = m.G0
	aK = 32
	p = bS - aK
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	bT = m.G2
	aV = base.I64_extend_i32_u(bT+aK) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aV | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aV | base.I64_extend_i32_u(p+12)
	bU = m.G1
	Fn217(m, bU+1375, p+16, bR+524636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	D = d + (1 - u) + v
	goto j
s:
	aH = u + d
	if uint32(aH) < uint32(l4) {
		goto Y
	}
	aI = aH
Z:
	bN = m.G1
	bO = m.G0
	aJ = 32
	o = bO - aJ
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aI
	bP = m.G2
	aU = base.I64_extend_i32_u(bP+aJ) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aU | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aU | base.I64_extend_i32_u(o+12)
	bQ = m.G1
	Fn217(m, bQ+1375, o+16, bN+524620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bJ = m.G1
	bK = m.G0
	aG = 32
	n = bK - aG
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	bL = m.G2
	aT = base.I64_extend_i32_u(bL+aG) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aT | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aT | base.I64_extend_i32_u(n+12)
	bM = m.G1
	Fn217(m, bM+1375, n+16, bJ+524604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bF = m.G1
	bG = m.G0
	aF = 32
	l = bG - aF
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	bH = m.G2
	aS = base.I64_extend_i32_u(bH+aF) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aS | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aS | base.I64_extend_i32_u(l+12)
	bI = m.G1
	Fn217(m, bI+1375, l+16, bF+524652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aL = x
	goto c
v:
	C = T + -1
	if uint32(l6) <= uint32(u+aD) {
		goto X
	}
	U = C + d
	if uint32(l4) <= uint32(U) {
		goto aa
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l5+C))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l3+U))))
	if bD == bE {
		T = C
		goto u
	}
	goto ab
Y:
	aI = l4
	goto Z
}
func Fn2823(m *base.Module, l0 int32, l1 int64) {
	f := m.M
	var a, l, b, d, n, c, o, p, q, r, s, t, g, e, u, v int64
	var w, x, y, z, A, B, h, C, D, E, F, G, H, I, J, i int64
	var K, L, N, O, P, Q, R, S, j, T, U, V, W, X, Y, Z int64
	var aa, k, ab, ac, ad, ae, af, ag, ah, ai int64
	a = 32
	l = int64(uint64(l1) >> (uint(a) % 64))
	b = 3193202383
	d = 4294967295
	n = l1 & d
	c = 887688300
	o = l*b ^ n*c ^ base.I64_rotl(l*c^n*b, a)
	p = int64(uint64(o) >> (uint(a) % 64))
	q = o & d
	r = p*b ^ q*c ^ base.I64_rotl(p*c^q*b, a)
	s = int64(uint64(r) >> (uint(a) % 64))
	t = r & d
	g = s*b ^ t*c ^ base.I64_rotl(s*c^t*b, a)
	e = -9223372034707292159
	*(*int64)(unsafe.Add(f, uint32(l0))) = g | e
	u = int64(uint64(g) >> (uint(a) % 64))
	v = g & d
	w = u*b ^ v*c ^ base.I64_rotl(u*c^v*b, a)
	x = int64(uint64(w) >> (uint(a) % 64))
	y = w & d
	z = x*b ^ y*c ^ base.I64_rotl(x*c^y*b, a)
	A = int64(uint64(z) >> (uint(a) % 64))
	B = z & d
	h = A*b ^ B*c ^ base.I64_rotl(A*c^B*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+8)) = h | e
	C = int64(uint64(h) >> (uint(a) % 64))
	D = h & d
	E = C*b ^ D*c ^ base.I64_rotl(C*c^D*b, a)
	F = int64(uint64(E) >> (uint(a) % 64))
	G = E & d
	H = F*b ^ G*c ^ base.I64_rotl(F*c^G*b, a)
	I = int64(uint64(H) >> (uint(a) % 64))
	J = H & d
	i = I*b ^ J*c ^ base.I64_rotl(I*c^J*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+16)) = i | e
	K = int64(uint64(i) >> (uint(a) % 64))
	L = i & d
	N = K*b ^ L*c ^ base.I64_rotl(K*c^L*b, a)
	O = int64(uint64(N) >> (uint(a) % 64))
	P = N & d
	Q = O*b ^ P*c ^ base.I64_rotl(O*c^P*b, a)
	R = int64(uint64(Q) >> (uint(a) % 64))
	S = Q & d
	j = R*b ^ S*c ^ base.I64_rotl(R*c^S*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+24)) = j | e
	T = int64(uint64(j) >> (uint(a) % 64))
	U = j & d
	V = T*b ^ U*c ^ base.I64_rotl(T*c^U*b, a)
	W = int64(uint64(V) >> (uint(a) % 64))
	X = V & d
	Y = W*b ^ X*c ^ base.I64_rotl(W*c^X*b, a)
	Z = int64(uint64(Y) >> (uint(a) % 64))
	aa = Y & d
	k = Z*b ^ aa*c ^ base.I64_rotl(Z*c^aa*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+32)) = k | e
	ab = int64(uint64(k) >> (uint(a) % 64))
	ac = k & d
	ad = ab*b ^ ac*c ^ base.I64_rotl(ab*c^ac*b, a)
	ae = int64(uint64(ad) >> (uint(a) % 64))
	af = ad & d
	ag = ae*b ^ af*c ^ base.I64_rotl(ae*c^af*b, a)
	ah = int64(uint64(ag) >> (uint(a) % 64))
	ai = ag & d
	*(*int64)(unsafe.Add(f, uint32(l0)+40)) = ah*b ^ ai*c ^ base.I64_rotl(ah*c^ai*b, a) | e
	return
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bm, f, ag, ah, ai, aj, D, ak, al, E, am, an, F, G, H, ao int32
	var ap, c, b, bn, aq, bo, bp, bq, br, bs, bt, bu, ar, as, g, bv int32
	var h, bw, at, bx, I, au, av, aw, ax, by, bz, J, bA, ay, az, bB int32
	var aA, K, bC, bD, aB, d, bE, i, bF, bG, aC, j, bH, aD, aE, u int32
	var aF, bI, k, aG, aH, aI, L, aJ, aK, bJ, bK, N, bL, bM, l, aL int32
	var aM, aN, O, aO, aP, bN, bO, bP, aQ, P, aR, bQ, aS, Q, aT, R int32
	var aU, n, v, w, x, e, y, bR, aV, bS, z, S, aW, aX, T, aY int32
	var bT, A, o, bU, bV, aZ, U, p, B, V, W, X, Y, a0, a1, a2 int32
	var a3, bW, Z, a4, a5, a6, aa, a7, ab, C, a8, bX, q, a9, ba, bb int32
	var ac, bc, bd, bY, bZ, ad, b0, b1, r, be, bf, bg, ae, bh, bi, b2 int32
	var b3, b4, bj, af, bk, b5, bl, s, t int32
	_, _ = bH, bR
	bm = m.G0
	f = bm - 16
	m.G0 = f
	ag = int32(uint32(l2&57344) >> 13)
	ah = l3 + (ag + 2)
	if uint32(ah) < uint32(l3) {
		goto d
	}
	if uint32(l5) < uint32(ah) {
		goto d
	}
	ai = l4 + l3<<1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if uint32(aj^-1058816) < 4293855232 {
		goto p
	}
	D = aj
q:
	ak = ag + 1
	al = ai + 2
	if l2&4096 != 0 {
		n = ak
		v = al
		w = D
		goto e
	}
	E = l1 + 4
	am = l1 + 72
	an = 1
	F = an
	G = 0
	H = al
	ao = ak << (uint(an) % 32)
r:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(ap^-1058816) < 4293855232 {
		goto s
	}
	c = ap
t:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bn != 1 {
		goto u
	}
	if 4095 < uint32(c) {
		goto v
	}
u:
	aq = int32(uint32(c) >> 6)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aq) < uint32(bo) {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = bp + -1
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(bG) {
		goto x
	}
	aC = b
y:
	j = *(*int32)(unsafe.Add(a, uint32(aC)))
	bH = base.B2i32(j&-256 == 55296)
	if j&-256 == 55296 {
		goto z
	}
	aD = 0
A:
	aE = aD | c
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(u) < 18 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if aF != u {
		N = aF
		goto f
	}
	bI = m.G0
	k = bI - 16
	m.G0 = k
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(aG) < 18 {
		aI = aG
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aH < 0 {
		goto D
	}
	aI = aH
C:
	Fn2870(m, k+8, l1, int32(1)<<(uint(32-base.I32_clz(aI))%32))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if L == -1 {
		goto E
	}
	if L != 0 {
		goto F
	}
	aJ = m.G1
	Fn296(m, aJ+202154, 17, aJ+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = f + 16
	return
e:
	x = l1 + 72
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	y = 17
	bR = base.B2i32(uint32(y) < uint32(e))
	if uint32(y) < uint32(e) {
		goto G
	}
	aV = y
H:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(y) < uint32(e) {
		goto I
	}
	z = e
J:
	if uint32(n) <= uint32(aV-z) {
		A = e
		goto g
	}
	S = z + n
	if uint32(S) < uint32(z) {
		goto h
	}
	aW = 0
	aX = S - base.B2i32(S != aW)
	if aX < aW {
		goto h
	}
	Fn2870(m, f+8, l1, int32(1)<<(uint(32-base.I32_clz(aX))%32))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if T == -1 {
		goto K
	}
	if T != 0 {
		goto L
	}
h:
	aY = m.G1
	Fn217(m, aY+202154, 35, aY+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = 0
	aU = 65533
	if l2&4096 == R {
		s = R
		t = aU
		goto a
	}
	n = R
	v = 1
	w = aU
	goto e
p:
	D = 65533
	goto q
s:
	c = 65533
	goto t
v:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bs) <= uint32(c) {
		goto M
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bt != 0 {
		goto N
	}
	ar = 1020
O:
	as = int32(uint32(c)>>14) + ar
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(as) < uint32(g) {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = bv + -1
b:
	i = d
	goto c
w:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+aq<<1))))
	i = c&63 + br
	goto c
M:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = bE + -2
	goto c
i:
	d = aB + c&15
	goto b
Q:
	K = 1
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(h+J<<(uint(K)%32)))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(h+az<<(uint(K)%32)))))
	aB = bC<<(uint(ay<<(uint(K)%32)+2)%32)&196608 | bD
	goto i
R:
	aA = m.G1
	Fn296(m, aA+201183, 93, aA+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bu) <= uint32(c) {
		goto R
	}
	ar = 64
	goto O
P:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(h+as<<1))))
	at = int32(uint32(c)>>9)&31 + bw
	if !(uint32(at) < uint32(g)) {
		bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
		d = bx + -1
		goto b
	}
	I = int32(uint32(c) >> 4)
	au = I & 31
	av = int32(*(*int16)(unsafe.Add(a, uint32(h+at<<1))))
	aw = av & 65535
	if av < 0 {
		goto S
	}
	ax = au + aw
	if uint32(ax) < uint32(g) {
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = by + -1
	goto b
S:
	J = int32(uint32(au)>>3) | I&24 + aw&32767
	if uint32(J) < uint32(g) {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = bA + -1
	goto b
T:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(h+ax<<1))))
	aB = bz
	goto i
U:
	ay = I & 7
	az = ay + J + 1
	if uint32(az) < uint32(g) {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = bB + -1
	goto b
x:
	aC = bF + i<<2
	goto y
z:
	aD = j << 24
	goto A
j:
	if j&-256 == 55296 {
		goto V
	}
	aS = F
W:
	if j == 2 {
		goto X
	}
	Q = aS
Y:
	aT = ao + -2
	if aT != 0 {
		F = F + 1
		G = Q
		H = H + 2
		ao = aT
		goto r
	}
	s = Q
	t = D
	goto a
B:
	if u != 17 {
		aQ = u
		P = am
		aR = E
		goto k
	}
	bM = m.G0
	l = bM - 16
	m.G0 = l
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(aL) < 18 {
		aN = aL
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aM < 0 {
		goto aa
	}
	aN = aM
Z:
	Fn2870(m, l+8, l1, int32(1)<<(uint(32-base.I32_clz(aN))%32))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if O == -1 {
		goto ab
	}
	if O != 0 {
		goto ac
	}
	aO = m.G1
	Fn296(m, aO+202154, 17, aO+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bL+N<<2))) = aE
	goto j
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = bK
	goto f
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn194(m, L, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aK = m.G1
	Fn191(m, aK+202154, 17, aK+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = k + 16
	goto ad
k:
	*(*int32)(unsafe.Add(a, uint32(aR+aQ<<2))) = aE
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ + 1
	goto j
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = bO
	P = E
	aR = bP
	goto k
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn194(m, O, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aP = m.G1
	Fn191(m, aP+202154, 17, aP+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = l + 16
	goto ae
V:
	aS = G
	goto W
X:
	Q = G
	goto Y
l:
	*(*int32)(unsafe.Add(a, uint32(U))) = a4
	a5 = 0
	a6 = v + n<<1
	if Z == a6 {
		s = a5
		t = w
		goto a
	}
	aa = Z
af:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if uint32(a7^-1058816) < 4293855232 {
		goto ag
	}
	ab = a7 | -16777216
ah:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(C) < 18 {
		goto ai
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 != C {
		ad = a8
		goto m
	}
	bX = m.G0
	q = bX - 16
	m.G0 = q
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(a9) < 18 {
		bb = a9
		goto aj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ba < 0 {
		goto ak
	}
	bb = ba
aj:
	Fn2870(m, q+8, l1, int32(1)<<(uint(32-base.I32_clz(bb))%32))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ac == -1 {
		goto al
	}
	if ac != 0 {
		goto am
	}
	bc = m.G1
	Fn296(m, bc+202154, 17, bc+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn2748(m, bW, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = l1 + 4
	if 18 <= uint32(A) {
		goto an
	}
	aZ = o
	U = x
	p = A
	B = 17
ao:
	if uint32(p) < uint32(B) {
		goto ap
	}
	Z = v
	a4 = p
	goto l
G:
	aV = e
	goto H
I:
	z = bS
	goto J
K:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	A = bT
	goto g
an:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = bV
	U = o
	p = bU
	B = A
	goto ao
ap:
	V = n << 1
	W = v
	X = aZ + p<<2
	Y = p
aq:
	if V == 0 {
		goto ar
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if uint32(a0^-1058816) < 4293855232 {
		goto as
	}
	a1 = a0 | -16777216
at:
	*(*int32)(unsafe.Add(a, uint32(X))) = a1
	a2 = W + 2
	a3 = Y + 1
	if B != a3 {
		V = V + -2
		W = a2
		X = X + 4
		Y = a3
		goto aq
	}
	Z = a2
	a4 = B
	goto l
ar:
	*(*int32)(unsafe.Add(a, uint32(U))) = Y
	s = 0
	t = w
	goto a
as:
	a1 = -16711683
	goto at
au:
	s = a5
	t = w
	goto a
ag:
	ab = -16711683
	goto ah
n:
	bl = aa + 2
	if bl != a6 {
		aa = bl
		goto af
	}
	goto au
ai:
	if C != 17 {
		bj = C
		af = x
		bk = o
		goto o
	}
	b1 = m.G0
	r = b1 - 16
	m.G0 = r
	be = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(be) < 18 {
		bg = be
		goto av
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bf < 0 {
		goto aw
	}
	bg = bf
av:
	Fn2870(m, r+8, l1, int32(1)<<(uint(32-base.I32_clz(bg))%32))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ae == -1 {
		goto ax
	}
	if ae != 0 {
		goto ay
	}
	bh = m.G1
	Fn296(m, bh+202154, 17, bh+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b0+ad<<2))) = ab
	goto n
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = bZ
	goto m
am:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn194(m, ac, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bd = m.G1
	Fn191(m, bd+202154, 17, bd+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.G0 = q + 16
	goto az
o:
	*(*int32)(unsafe.Add(a, uint32(bk+bj<<2))) = ab
	b5 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b5 + 1
	goto n
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = b3
	af = o
	bk = b4
	goto o
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn194(m, ae, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bi = m.G1
	Fn191(m, bi+202154, 17, bi+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.G0 = r + 16
	goto aA
}
func Fn2904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, b, ay, C, Q, az, aA, R, k, l, aB, S, T, D, aC, aD int32
	var U, aE, aF, s, aG, aH, aI, aJ, aK, V, n, g, f, W, E, d int32
	var t, u, v, X, aL, aM, F, aN, aO, G, Y, Z, aP, w, H, aa int32
	var aQ, I, aR, J, aS, K, o, x, aT, ab, p, aU, y, ac, aV, ad int32
	var aW, aX, q, L, z, aY, aZ, a0, a1, a2, A, ae, a3, af, e, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, N, be, ag, O, ah, P, bf int32
	var i, ai, aj, bg, bh, ak, al, am, an, ao, bi, ap, aq, ar, bj, B int32
	var r, as, bk, j, bl, at, bm, bn, bo, au, av, bp int32
	var bq, br, h, c, bs, bt, bu, bv, aw int64
	ax = m.G0
	b = ax - 128
	m.G0 = b
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	if C <= -1 {
		goto l
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))) = C + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))))
	if az == 0 {
		goto m
	}
	Fn186(m)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = b + 93
	k = aA
n:
	if k == -1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = base.B2i32(l == k)
	if l == k {
		goto p
	}
	S = l
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	if aB == 0 {
		k = l
		goto n
	}
	T = 7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D + 203044
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D + 203051
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 127
	if aC != 2 {
		goto r
	}
	aD = m.G1
	V = aD + 604856
s:
	n = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto f
	}
	W = f + -7
	if uint32(f) < uint32(W) {
		goto t
	}
	E = W
u:
	d = 0
v:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	u = base.I32_extend8_s(t)
	if u < 0 {
		goto w
	}
	if ((g+3)&-4-g-d)&3 != 0 {
		goto x
	}
	if uint32(E) <= uint32(d) {
		o = d
		goto g
	}
	v = d
y:
	X = g + v
	aL = *(*int32)(unsafe.Add(a, uint32(X+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if (aL|aM)&-2139062144 != 0 {
		o = v
		goto g
	}
	F = v + 8
	if uint32(F) < uint32(E) {
		v = F
		goto y
	}
	o = F
g:
	if uint32(f) <= uint32(o) {
		p = o
		goto b
	}
	x = o
z:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g+x))))
	if aT < 0 {
		p = x
		goto b
	}
	ab = x + 1
	if f != ab {
		x = ab
		goto z
	}
f:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aU != 1 {
		goto B
	}
	y = m.Env.Malloc(m, int32(8))
	a = m.M
	if y == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 13
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 202792
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + -1
	B = y
	r = ac + 524020
h:
	if B != 0 {
		goto D
	}
	m.Env.PyErr_SetRaisedException(m, r)
	a = m.M
E:
	au = 0
F:
	av = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2]))) = bp + -1
	m.G0 = b + 128
	return au
D:
	bn = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Fn190(m, B, bn, bo)
	a = m.M
	goto E
G:
	as = m.G1
	bk = m.G0
	j = bk - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 205295
	bl = m.G2
	at = 8
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(bl+at)<<32 | base.I64_extend_i32_u(j)
	bm = m.G1
	Fn217(m, bm+3861, j+at, as+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bj + -1
	if ar != 1 {
		goto G
	}
	B = ap
	r = aq
	goto h
j:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if L == 0 {
		ap = ak
		aq = al
		ar = am
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi + -1
	au = L
	goto F
H:
	Fn193(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bh = m.G1
	Fn167(m, bh+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	P = m.G1
	bf = m.G0
	i = bf - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 461977
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P + 526252
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 127
	ai = m.G2
	aw = 32
	aj = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(ai+28)<<(uint(aw)%64) | base.I64_extend_i32_u(i+aj)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(ai+aj)<<(uint(aw)%64) | base.I64_extend_i32_u(i)
	bg = m.G1
	Fn217(m, bg+3518, i+16, P+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G0
	N = bd - 16
	m.G0 = N
	if C != -1 {
		goto L
	}
	be = m.G2
	ag = 8
	O = m.G1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(be+ag)<<32 | base.I64_extend_i32_u(O+525876)
	Fn217(m, O+3861, N+ag, O+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	*(*uint8)(unsafe.Add(a, uint32(R)+2)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = bb
	aq = ba
	ar = bc
	goto i
r:
	aI = m.G1
	Fn2874(m, b+16, aI+604852, b+112)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aJ != 0 {
		goto M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aK
	goto s
o:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	aE = Fn439(m, b+16, U+206518, 24)
	a = m.M
	if aE != 0 {
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	bq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	s = m.Env.Malloc(m, int32(12))
	a = m.M
	if s == 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aG
	br = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(s))) = br
	aH = m.G1
	B = s
	r = aH + 526220
	goto h
p:
	S = k + 1
	goto q
t:
	E = 0
	goto u
b:
	if uint32(p) < uint32(f) {
		d = p
		goto v
	}
	goto f
x:
	p = d + 1
	goto b
w:
	h = 1103806595072
	aN = m.G1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+76402+t))))
	switch aO + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto A
d:
	p = K + 1
	goto b
c:
	J = d + 2
	if uint32(f) <= uint32(J) {
		c = 0
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g+J))))
	if aS <= -65 {
		K = J
		goto d
	}
	c = 2203318222848
	goto a
Q:
	H = int32(*(*int8)(unsafe.Add(a, uint32(g+Z))))
	switch t + -240 {
	case 0:
		goto R
	default:
	case 4:
		goto S
	}
	if 2 < uint32((u+15)&255) {
		c = h
		goto a
	}
	if H < -64 {
		goto e
	}
	c = h
	goto a
T:
	w = int32(*(*int8)(unsafe.Add(a, uint32(g+Y))))
	switch t + -224 {
	case 0:
		goto U
	default:
	case 13:
		goto V
	}
	if uint32((u+31)&255) < 12 {
		goto W
	}
	if u&-2 != -18 {
		c = h
		goto a
	}
	if w < -64 {
		goto c
	}
	c = h
	goto a
X:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(g+G))))
	if -65 < aP {
		c = h
		goto a
	}
	K = G
	goto d
P:
	Z = d + 1
	if uint32(Z) < uint32(f) {
		goto Q
	}
	c = 0
	goto a
O:
	Y = d + 1
	if uint32(Y) < uint32(f) {
		goto T
	}
	c = 0
	goto a
N:
	G = d + 1
	if uint32(G) < uint32(f) {
		goto X
	}
	c = 0
	goto a
V:
	if -97 < w {
		c = h
		goto a
	}
	goto c
U:
	if w&-32 == -96 {
		goto c
	}
	c = h
	goto a
W:
	if w < -64 {
		goto c
	}
	c = h
	goto a
e:
	aa = d + 2
	if uint32(aa) < uint32(f) {
		goto Y
	}
	c = 0
	goto a
S:
	if -113 < H {
		c = h
		goto a
	}
	goto e
R:
	if uint32((H+112)&255) < 48 {
		goto e
	}
	c = h
	goto a
Y:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g+aa))))
	if !(aQ <= -65) {
		c = 2203318222848
		goto a
	}
	I = d + 3
	if uint32(f) <= uint32(I) {
		c = 0
		goto a
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g+I))))
	if aR < -64 {
		K = I
		goto d
	}
	c = 3302829850624
	goto a
B:
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = m.Env.PyUnicode_FromStringAndSize(m, aW, aX)
	a = m.M
	if q == 0 {
		goto I
	}
	L = m.Env.PyObject_CallOneArg(m, ad, q)
	a = m.M
	if L != 0 {
		ak = ad
		al = l
		am = 0
		goto j
	}
	z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if z == 0 {
		goto Z
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4])))
	if a0 == 2 {
		goto aa
	}
	Fn187(m, b+127)
	a = m.M
aa:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if aZ == a2 {
		goto H
	}
	A = b + 64
	ae = 0
	a3 = m.G0
	af = 48
	e = a3 - af
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ae)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a4)
	Fn3039(m, e+36, e+47)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = bv
	m.G0 = e + af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = a6
	al = a5
	am = a7
	goto j
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Fn189(m, b+64)
	a = m.M
	goto ab
L:
	ah = m.G1
	Fn217(m, ah+205496, 125, ah+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2999(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, e, g, h, ac, i, j, t, k, l, c, d, K, f, u int32
	var v, L, ad, ae, af, ag, N, O, P, n, o, w, x, y, z, Q int32
	var R, ah, S, T, U, V, W, X, p, A, ai, Y, Z, aj, ak, B int32
	var C, D, E, aa, F, G, H, I, q, al, r, s, J, am int32
	var an, ao, ap, aq, ar int64
	ab = m.G0
	b = ab - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if g != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto k
	}
	t = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
a:
	m.G0 = b + 48
	return
j:
	switch e {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	if g == 0 {
		goto e
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn3013(m, b+12, ad, ae, af, ag)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	if N != 0 {
		goto o
	}
	O = 1
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(O)
	goto a
q:
	Fn194(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = h << 2
	j = m.Env.Malloc(m, i)
	a = m.M
	if j == 0 {
		goto q
	}
	if i == 0 {
		t = j
		goto d
	}
	base.MemoryCopy(m, j, ac, i)
	t = j
	goto d
l:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		goto r
	}
	J = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	am = 2 - g
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(am)
	goto a
s:
	Fn194(m, 4, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(G)
	goto a
u:
	if uint32(z) < 4 {
		F = z
		G = x
		H = y
		I = 0
		goto b
	}
	m.Env.Free(m, y)
	a = m.M
	aa = 0
	F = aa
	G = x
	H = 4
	I = aa
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(D)
	goto a
g:
	if d != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 17179869184
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	ar = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	Fn3007(m, b+24, l, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y != 0 {
		goto x
	}
	Z = 1
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = aj
	C = Y
	D = Z
	E = ak
	goto c
z:
	X = 0
	goto g
A:
	Fn3014(m, b+36, k, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	aq = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn3007(m, b+24, l, c)
	a = m.M
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(S) <= uint32(V) {
		goto B
	}
	B = T
	C = 0
	D = U
	E = V
	goto c
C:
	if c != 0 {
		goto D
	}
	w = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn3007(m, b+36, k, d)
	a = m.M
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e == x {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q != 0 {
		goto E
	}
	R = 1
F:
	F = z
	G = R
	H = y
	I = Q
	goto b
i:
	P = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto a
G:
	switch e {
	default:
		X = 2
		goto g
	case 1:
		goto A
	case 2:
		goto z
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c == d {
		goto H
	}
	L = base.B2i32(uint32(d) < uint32(c)) - base.B2i32(uint32(c) < uint32(d))
I:
	switch L & 255 {
	case 0:
		goto i
	case 1:
		goto C
	default:
		goto G
	}
m:
	if g == 0 {
		goto n
	}
	goto e
H:
	K = -4
	f = c << 2
J:
	if f == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+K+f)))
	v = *(*int32)(unsafe.Add(a, uint32(k+K+f)))
	if u == v {
		f = f + -4
		goto J
	}
	L = base.B2i32(uint32(v) < uint32(u)) - base.B2i32(uint32(u) < uint32(v))
	goto I
o:
	O = e
	goto p
D:
	n = c << 2
	o = m.Env.Malloc(m, n)
	a = m.M
	if o == 0 {
		goto t
	}
	if n == 0 {
		w = o
		goto h
	}
	base.MemoryCopy(m, o, l, n)
	w = o
	goto h
E:
	R = e
	goto F
B:
	m.Env.Free(m, T)
	a = m.M
	W = 0
	B = S
	C = W
	D = U
	E = W
	goto c
v:
	p = d << 2
	A = Fn252(m, p, 4)
	a = m.M
	if A == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if p == 0 {
		goto K
	}
	base.MemoryCopy(m, A, k, p)
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	goto w
x:
	Z = X
	goto y
L:
	Fn194(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = q << 2
	s = m.Env.Malloc(m, r)
	a = m.M
	if s == 0 {
		goto L
	}
	if r == 0 {
		J = s
		goto f
	}
	base.MemoryCopy(m, s, al, r)
	J = s
	goto f
}
func Fn3057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn3092(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, S, b, h, w, x, T, U, y, V, W, X, i, e, l, Y int32
	var Z, aa, ab, ac, s, n, z, ad, c, ae, af, A, B, o, ag, ah int32
	var j, t, p, ai, aj, ak, al, am, q, C, an, D, d, ao, ap, E int32
	var F, r, G, H, f, aq, g, u, I, ar, J, K, L, as, k, at int32
	var au, av, aw, N, O, P, Q, ax, R int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS int64
	v = 0
	S = m.G0
	b = S - 128
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.Env.PyEval_RestoreThread(m, U)
	a = m.M
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))))
	if V == v {
		goto i
	}
	Fn186(m)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = m.Env.PyUnicode_FromStringAndSize(m, W, X)
	a = m.M
	if i == 0 {
		goto j
	}
	e = m.Env.PyImport_Import(m, i)
	a = m.M
	if e != 0 {
		goto d
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto k
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	if aa == 2 {
		goto l
	}
	Fn187(m, b+127)
	a = m.M
l:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if Z == ac {
		goto m
	}
	s = 48
	n = b + s
	z = 0
	ad = m.G0
	c = ad - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ae)
	Fn3039(m, c+36, c+47)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aB
	m.G0 = c + s
d:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if e != 0 {
		goto n
	}
	o = b + 48
	aC = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aq == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	u = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if u == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == 0 {
		goto p
	}
	m.T0[I].(func(*base.Module, int32))(m, u)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ar == 0 {
		goto a
	}
	m.Env.Free(m, u)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aS
	R = 0
q:
	m.G0 = b + 128
	return R
m:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+48)
	a = m.M
	goto d
j:
	af = m.G1
	Fn167(m, af+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = t
	R = 1
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
o:
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	if 0 < aw {
		goto s
	}
	Fn224(m, g)
	a = m.M
	goto a
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	if k == 0 {
		goto b
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	if 0 < au {
		goto r
	}
	Fn224(m, k)
	a = m.M
	goto b
n:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = m.Env.PyUnicode_FromStringAndSize(m, ag, ah)
	a = m.M
	if j == 0 {
		goto u
	}
	t = m.Env.PyObject_GetAttr(m, e, j)
	a = m.M
	if t != 0 {
		goto g
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto v
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	if ak == 2 {
		goto w
	}
	Fn187(m, b+127)
	a = m.M
w:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	if aj == am {
		goto x
	}
	q = b + 88
	C = 0
	an = m.G0
	D = 48
	d = an - D
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(C)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ao)
	Fn3039(m, d+36, d+47)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aJ
	m.G0 = d + D
g:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if t != 0 {
		goto t
	}
	r = b + 88
	aK = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
x:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn189(m, b+88)
	a = m.M
	goto g
u:
	ap = m.G1
	Fn167(m, ap+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn3272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, an, b, ao, G, r, H, I, J, K, s, L, ap, N, O, P int32
	var d, e, Q, t, f, c, aq, u, R, v, S, T, w, h, U, V int32
	var x, W, y, X, z, Y, j, A, Z, aa, B, C, ab, ac, D, ad int32
	var k, ar, l, ae, as, at, af, ag, E, i, n, ah, g, au, o, F int32
	var p, av, ai, aj, q, ak, aw, ax, al int32
	var ay, az, aA, aB, aC, aD int64
	am = 0
	an = m.G0
	b = an - 464
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1073741824100
	*(*int64)(unsafe.Add(a, uint32(b))) = 42949672970
	Fn3233(m, b+20, b, l1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = 4
	I = G << (uint(H) % 32)
	J = I + -16
	K = (int32(uint32(J)>>(uint(H)%32)) + 1) & 7
	if K == 0 {
		P = r
		goto f
	}
	s = r
	L = K << 4
g:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(s+12))) = uint8(ap)
	N = s + 16
	O = L + -16
	if O != 0 {
		s = N
		L = O
		goto g
	}
	P = N
f:
	if uint32(J) < 112 {
		goto a
	}
	d = P
h:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d+124))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+108))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+92))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+76))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+60))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+44))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(e)
	Q = d + 128
	if Q != r+I {
		d = Q
		goto h
	}
a:
	Fn3235(m, b+20, 1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == -1 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3238(m, b+64, f, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == -1 {
		goto j
	}
	if c != 0 {
		goto k
	}
	k = 0
b:
	Fn3252(m, b+32, b+64, k)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ar != 2 {
		goto l
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	if c == 0 {
		goto m
	}
	l = f
	ae = c
n:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if as == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.Env.Free(m, at)
	a = m.M
o:
	af = ae + -1
	if af != 0 {
		l = l + 16
		ae = af
		goto n
	}
m:
	if t != 0 {
		goto d
	}
c:
	m.G0 = b + 464
	return
p:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn194(m, 4, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	goto c
d:
	m.Env.Free(m, f)
	a = m.M
	goto c
l:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	if c == 0 {
		goto r
	}
	ag = c << 4
	E = m.Env.Malloc(m, ag)
	a = m.M
	if E == 0 {
		goto q
	}
	i = f
	n = 0
	ah = c
s:
	if c<<4 == n {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g != 0 {
		goto u
	}
	F = 1
e:
	p = E + n
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	*(*uint8)(unsafe.Add(a, uint32(p+12))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(p+8))) = g
	*(*int32)(unsafe.Add(a, uint32(p+4))) = F
	ai = 16
	aj = ah + -1
	if aj != 0 {
		i = i + ai
		n = n + ai
		ah = aj
		goto s
	}
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	q = f
	ak = c
v:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if aw == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q+4)))
	m.Env.Free(m, ax)
	a = m.M
w:
	al = ak + -1
	if al != 0 {
		q = q + 16
		ak = al
		goto v
	}
x:
	if t == 0 {
		goto c
	}
	goto d
k:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if c == 1 {
		k = u
		goto b
	}
	R = 268435455
	v = c + R
	S = 3
	T = v & S
	if uint32(v&R+-1) < uint32(S) {
		Z = u
		aa = 0
		goto y
	}
	w = u
	h = f + 72
	U = 0
z:
	V = *(*int32)(unsafe.Add(a, uint32(h+-48)))
	if uint32(V) < uint32(w) {
		goto A
	}
	x = V
B:
	W = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	if uint32(W) < uint32(x) {
		goto C
	}
	y = W
D:
	X = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if uint32(X) < uint32(y) {
		goto E
	}
	z = X
F:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(Y) < uint32(z) {
		goto G
	}
	j = Y
H:
	A = U + 4
	if v&268435452 != A {
		w = j
		h = h + 64
		U = A
		goto z
	}
	if T == 0 {
		k = j
		goto b
	}
	Z = j
	aa = A
y:
	B = Z
	C = aa<<4 + f + 24
	ab = T
I:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ac) < uint32(B) {
		goto J
	}
	D = ac
K:
	ad = ab + -1
	if ad != 0 {
		B = D
		C = C + 16
		ab = ad
		goto I
	}
	k = D
	goto b
A:
	x = w
	goto B
C:
	y = x
	goto D
E:
	z = y
	goto F
G:
	j = z
	goto H
J:
	D = B
	goto K
r:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 17179869184
	goto x
u:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = m.Env.Malloc(m, g)
	a = m.M
	if o == 0 {
		goto p
	}
	if g == 0 {
		F = o
		goto e
	}
	base.MemoryCopy(m, o, au, g)
	F = o
	goto e
}
func Fn3282(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, l, d, h, i, n, o, e, j, p, q, r, k int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3285(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == -1 {
		goto c
	}
	if 1114111 < uint32(c) {
		goto d
	}
	f = 2
e:
	switch f {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = l
	h = g
i:
	Fn3283(m, d)
	a = m.M
	i = h + -1
	if i != 0 {
		d = d + 88
		h = i
		goto i
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, o)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(b+4+k)))
	m.Env.Free(m, s)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
a:
	m.Env.Free(m, b)
	a = m.M
	return
c:
	Fn3286(m, b+4)
	a = m.M
	Fn3286(m, b+8)
	a = m.M
	goto a
g:
	Fn3282(m, b+4)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < 0 {
		goto j
	}
	j = 2
k:
	switch j {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if e == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q == 0 {
		goto a
	}
	k = 16
	goto b
d:
	f = c + -1114112
	goto e
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto a
	}
	k = 8
	goto b
j:
	j = e ^ -2147483648
	goto k
}
func Fn3283(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, i, j, o, c, k, p, q, r, l, n, s int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114111 < uint32(e) {
		goto d
	}
	f = 2
e:
	switch f {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto h
	}
	b = g
	i = h
i:
	Fn3283(m, b)
	a = m.M
	j = i + -1
	if j != 0 {
		b = b + 88
		i = j
		goto i
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto a
	}
	d = g
b:
	m.Env.Free(m, d)
	a = m.M
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4+n)))
	d = s
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3284(m, l)
	a = m.M
	d = l
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < 0 {
		goto j
	}
	k = 2
k:
	switch k {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if c == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto a
	}
	n = 16
	goto c
d:
	f = e + -1114112
	goto e
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto a
	}
	n = 8
	goto c
j:
	k = c ^ -2147483648
	goto k
}
func Fn3284(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, h, i, l, d, j, n, o, p, k, q int32
	Fn3285(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == -1 {
		goto c
	}
	if 1114111 < uint32(b) {
		goto d
	}
	e = 2
e:
	switch e {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto h
	}
	c = f
	h = g
i:
	Fn3283(m, c)
	a = m.M
	i = h + -1
	if i != 0 {
		c = c + 88
		h = i
		goto i
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto a
	}
	m.Env.Free(m, f)
	a = m.M
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4+k)))
	m.Env.Free(m, q)
	a = m.M
	return
a:
	return
c:
	Fn3286(m, l0+4)
	a = m.M
	Fn3286(m, l0+8)
	a = m.M
	goto a
g:
	Fn3282(m, l0+4)
	a = m.M
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < 0 {
		goto j
	}
	j = 2
k:
	switch j {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if d == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto a
	}
	k = 16
	goto b
d:
	e = b + -1114112
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto a
	}
	k = 8
	goto b
j:
	j = d ^ -2147483648
	goto k
}
func Fn3286(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, h, d, i, j, n, e, k, o, p, q, l, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3285(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == -1 {
		goto c
	}
	if 1114111 < uint32(c) {
		goto d
	}
	f = 2
e:
	switch f {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto h
	}
	d = g
	i = h
i:
	Fn3283(m, d)
	a = m.M
	j = i + -1
	if j != 0 {
		d = d + 88
		i = j
		goto i
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(b+4+l)))
	m.Env.Free(m, r)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
a:
	m.Env.Free(m, b)
	a = m.M
	return
c:
	Fn3286(m, b+4)
	a = m.M
	Fn3286(m, b+8)
	a = m.M
	goto a
g:
	Fn3282(m, b+4)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < 0 {
		goto j
	}
	k = 2
k:
	switch k {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if e == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto a
	}
	l = 16
	goto b
d:
	f = c + -1114112
	goto e
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto a
	}
	l = 8
	goto b
j:
	k = e ^ -2147483648
	goto k
}
func Fn3354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, d, H, i, j, I, J, K, L, N, l, n, O, P, o int32
	var p, q, e, Q, R, S, T, U, V, W, X, Y, Z, aa, r, s int32
	var ab, t, ac, ad, ae, af, ag, ah, u, v, w, f, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, x, y, at, au, av, aw, ax, ay, az int32
	var z, A, B, g, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, k int32
	var C, aL, aM, aN, aO, aP, aQ, aR, D, E, F, h, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, c int32
	G = m.G0
	b = G - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch H {
	default:
		i = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + i
		j = m.G1
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		K = *(*int32)(unsafe.Add(a, uint32(J)+12))
		L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, j+209171, i)
		a = m.M
		N = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(N)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		l = 1
		n = m.G2
		O = Fn302(m, b+8, j+209175, i, d+l, n+271)
		a = m.M
		P = Fn302(m, O, j+209179, 6, b+i, n+113)
		a = m.M
		o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		q = o | p
		if o != l {
			c = q
		} else {
			if p&1 != 0 {
				c = q
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(P)))
				Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
				if Q&128 != 0 {
					W = m.G1
					X = *(*int32)(unsafe.Add(a, uint32(e)))
					Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
					Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
					aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+208778, 1)
					a = m.M
					c = aa
				} else {
					R = m.G1
					S = *(*int32)(unsafe.Add(a, uint32(e)))
					T = *(*int32)(unsafe.Add(a, uint32(e)+4))
					U = *(*int32)(unsafe.Add(a, uint32(T)+12))
					V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75474, 2)
					a = m.M
					c = V
				}
			}
		}
	case 1:
		r = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + r
		s = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = 6
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, s+209185, t)
		a = m.M
		af = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(af)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ae)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		ag = m.G2
		ah = Fn302(m, b+8, s+209179, t, b+r, ag+113)
		a = m.M
		u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		w = u | v
		if u != 1 {
			c = w
		} else {
			if v&1 != 0 {
				c = w
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(ah)))
				ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
				if ai&128 != 0 {
					ao = m.G1
					ap = *(*int32)(unsafe.Add(a, uint32(f)))
					aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
					ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
					as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+208778, 1)
					a = m.M
					c = as
				} else {
					aj = m.G1
					ak = *(*int32)(unsafe.Add(a, uint32(f)))
					al = *(*int32)(unsafe.Add(a, uint32(f)+4))
					am = *(*int32)(unsafe.Add(a, uint32(al)+12))
					an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+75474, 2)
					a = m.M
					c = an
				}
			}
		}
	case 2:
		x = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + x
		y = m.G1
		at = *(*int32)(unsafe.Add(a, uint32(l1)))
		au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		av = *(*int32)(unsafe.Add(a, uint32(au)+12))
		aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, y+209191, 15)
		a = m.M
		ax = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ax)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aw)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		ay = m.G2
		az = Fn302(m, b+8, y+209206, 3, b+x, ay+113)
		a = m.M
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		B = z | A
		if z != 1 {
			c = B
		} else {
			if A&1 != 0 {
				c = B
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(az)))
				aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
				if aA&128 != 0 {
					aG = m.G1
					aH = *(*int32)(unsafe.Add(a, uint32(g)))
					aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
					aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
					aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+208778, 1)
					a = m.M
					c = aK
				} else {
					aB = m.G1
					aC = *(*int32)(unsafe.Add(a, uint32(g)))
					aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
					aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
					aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+75474, 2)
					a = m.M
					c = aF
				}
			}
		}
	case 3:
		k = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + k
		C = m.G1
		aL = *(*int32)(unsafe.Add(a, uint32(l1)))
		aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
		aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, C+209209, 19)
		a = m.M
		aP = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aP)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aO)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		aQ = m.G2
		aR = Fn302(m, b+8, C+209228, k, b+k, aQ+371)
		a = m.M
		D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		F = D | E
		if D != 1 {
			c = F
		} else {
			if E&1 != 0 {
				c = F
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(aR)))
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
				if aS&128 != 0 {
					aY = m.G1
					aZ = *(*int32)(unsafe.Add(a, uint32(h)))
					a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
					a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
					a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, aZ, aY+208778, 1)
					a = m.M
					c = a2
				} else {
					aT = m.G1
					aU = *(*int32)(unsafe.Add(a, uint32(h)))
					aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
					aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
					aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, aU, aT+75474, 2)
					a = m.M
					c = aX
				}
			}
		}
	}
	m.G0 = b + 16
	return c & 1
}
func Fn3396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, v, i, w, j, x, y, k, z, A, B, C, D, E, F int32
	var G, H, I, J, K, d, l, L, N, O, g, n, o, P, Q, R int32
	var e, p, S, T, U, V, W, X, c, Y, Z, q, aa, r, s, t int32
	var f, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, an int64
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 656
	v = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, v+209647, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if x != 0 {
		c = 1
	} else {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if y&128 != 0 {
			N = m.G1
			O = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, N+75296, 3)
			a = m.M
			if O != 0 {
				c = 1
			} else {
				am = *(*int64)(unsafe.Add(a, uint32(l1)))
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(g)
				*(*int64)(unsafe.Add(a, uint32(b)+20)) = am
				n = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = n + 521948
				an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+44)) = an
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
				o = b + 20
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
				P = Fn840(m, o, n+209652, 7)
				a = m.M
				if P != 0 {
					c = g
				} else {
					Q = m.G1
					R = Fn840(m, b+20, Q+209496, 2)
					a = m.M
					if R != 0 {
						c = g
					} else {
						e = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 533316
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = e + 533820
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = e + 533804
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = e + 533788
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = e + 533300
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + 533772
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = e + 533756
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 608
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 352
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 96
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 644
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 640
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 648
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 52
						p = 7
						S = Fn947(m, b+36, e+210058, 3, e+533836, p, b+56, p)
						a = m.M
						if S != 0 {
							c = g
						} else {
							T = m.G1
							U = *(*int32)(unsafe.Add(a, uint32(b)+36))
							V = *(*int32)(unsafe.Add(a, uint32(b)+40))
							W = *(*int32)(unsafe.Add(a, uint32(V)+12))
							X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+75299, 2)
							a = m.M
							c = X
						}
					}
				}
			}
		} else {
			k = 1
			z = m.G1
			A = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, z+75293, 3)
			a = m.M
			if A != 0 {
				c = k
			} else {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(l1)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+209652, 7)
				a = m.M
				if F != 0 {
					c = k
				} else {
					G = m.G1
					H = *(*int32)(unsafe.Add(a, uint32(l1)))
					I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					J = *(*int32)(unsafe.Add(a, uint32(I)+12))
					K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+209496, 2)
					a = m.M
					if K != 0 {
						c = k
					} else {
						d = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + 533316
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = d + 533820
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = d + 533804
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = d + 533788
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 533300
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = d + 533772
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + 533756
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 608
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 352
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 96
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 644
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 640
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 648
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 36
						l = 7
						L = Fn947(m, l1, d+210058, 3, d+533836, l, b+56, l)
						a = m.M
						c = L
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c)
	Y = m.G2
	Z = m.G1
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(q)
	aa = Fn302(m, b+12, Z+209659, 7, b+8, Y+380)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	t = r | s
	if r != q {
		h = t
	} else {
		if s&1 != 0 {
			h = t
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(aa)))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
			if ab&128 != 0 {
				ah = m.G1
				ai = *(*int32)(unsafe.Add(a, uint32(f)))
				aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
				ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
				al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+208778, 1)
				a = m.M
				h = al
			} else {
				ac = m.G1
				ad = *(*int32)(unsafe.Add(a, uint32(f)))
				ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
				af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
				ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+75474, 2)
				a = m.M
				h = ag
			}
		}
	}
	m.G0 = b + 112
	return h & 1
}
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, r, s, h, t, k, F, G, l, H, I, f, c, u int32
	var n, v, i, w, x, J, K, L, N, O, P, o, e, p, d, y int32
	var q, z, j, A, Q, R, S, T, U, V, B, C, W, X, g int32
	var Y int64
	D = m.G0
	b = D - 144
	m.G0 = b
	E = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(t)+12))
	F = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, E+208855, 10)
	a = m.M
	if F != 0 {
		g = s
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if G&128 != 0 {
		goto b
	}
	l = 1
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, H+75301, l)
	a = m.M
	if I != 0 {
		g = l
		goto a
	}
	f = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f + 527340
	u = f + 533364
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c + 49
	n = f + 533332
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f + 533300
	v = 44
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c + v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c + 48
	i = f + 533348
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	w = 28
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c + w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 50
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + w
	x = 12
	J = Fn947(m, l1, f+209042, 11, f+533380, x, b+v, x)
	a = m.M
	if J != 0 {
		g = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	B = N
	C = K
c:
	W = m.G1
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, C, W+209296, 1)
	a = m.M
	g = X
a:
	m.G0 = b + 144
	return g
b:
	O = m.G1
	P = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, O+75302, 2)
	a = m.M
	if P != 0 {
		g = s
		goto a
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521948
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	p = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + p
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e + 527340
	y = e + 533364
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d + 49
	q = e + 533332
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e + 533300
	z = 44
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d + 48
	j = e + 533348
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	A = 28
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d + A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + 50
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 140
	Q = Fn947(m, b+A, e+209042, 11, e+533380, p, b+z, p)
	a = m.M
	if Q != 0 {
		g = o
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75299, 2)
	a = m.M
	if V != 0 {
		g = o
		goto a
	}
	B = k
	C = h
	goto c
}
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, Q, R, S, q, r, T, U, s, t, k, u, v, V, j int32
	var W, X, w, Y, d, Z, aa, ab, x, y, ac, z, ad, A, l, g int32
	var c, n, B, ae, af, o, C, ag, D, E, F, i, ah, G, H, ai int32
	var aj, ak, al, I, am, an, ao, ap, p, J, aq, e, ar, K, L, N int32
	var as, f, at, h int32
	var au, av, aw, ax, O int64
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if R == 1 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if au^2|av == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if S == 2 {
		goto h
	}
	q = l1 + 216
	r = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+354)))
	if T != 1 {
		s = 0
		goto i
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+355)))
	s = U
i:
	Fn3162(m, b+8, l0, q, l2)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 2 {
		j = t
		goto j
	}
	if k&s&1 == 0 {
		x = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3161(m, b+48, l2, t, u, u, l0, q)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v != 2 {
		x = v
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = V
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(W) < 2 {
		goto k
	}
	X = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(X+369)<<32 | base.I64_extend_i32_u(b+36)
	w = m.G1
	Y = m.G0
	d = Y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w + 3000
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w + 534108
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	K = m.G2
	L = 32
	O = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(K+L)<<(uint(O)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(K+358)<<(uint(O)%64) | base.I64_extend_i32_u(b+36)
	N = m.G1
	as = m.G0
	f = as - L
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N + 1606
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N + 526796
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if uint32(g) < uint32(p) {
		goto b
	}
	if uint32(p+1) < uint32(c) {
		goto b
	}
	J = m.G1
	aq = m.G0
	e = aq - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J + 208036
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J + 530824
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = 0
	goto a
n:
	ao = m.G1
	ap = m.G1
	Fn296(m, ap+76355, 43, ao+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = m.G1
	an = m.G1
	Fn296(m, an+76355, 43, am+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = m.G1
	Fn217(m, I+211340, 81, I+530792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = 8
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+1712))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1716))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = ac + (ad+-1)&-8 + y
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	B = *(*int32)(unsafe.Add(a, uint32(z)+20))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+y, A, l, g, c, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae != 1 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if af&1 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if uint32(g) < uint32(o) {
		goto b
	}
	if uint32(o+1) < uint32(c) {
		goto b
	}
	C = m.G1
	Fn217(m, C+211340, 81, C+530856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = base.B2i32(x == 1)
	goto a
k:
	m.Env.Free(m, j)
	a = m.M
	ab = Fn3338(m, l0, l1, l2)
	a = m.M
	h = ab
	goto a
g:
	aa = Fn3338(m, l0, l1, l2)
	a = m.M
	h = aa
	goto a
p:
	al = Fn3338(m, l0, l1, l2)
	a = m.M
	h = al
	goto a
q:
	aj = m.G1
	ak = m.G1
	Fn296(m, ak+76355, 43, aj+530808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 0
	goto a
o:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aw^2|ax == 0 {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	D = 0
	E = c
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if uint32(g) < uint32(i) {
		goto b
	}
	if uint32(i+1) < uint32(c) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if ah == 2 {
		goto n
	}
	Fn3330(m, b+48, l0+656, l1+408, b+8, D)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if G == 0 {
		goto s
	}
	if G == 2 {
		goto p
	}
	h = 1
	goto a
s:
	if uint32(n) <= uint32(E) {
		goto m
	}
	if F == -1 {
		goto q
	}
	H = F + 1
	m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+8, A, l, g, H, n)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai != 0 {
		D = i
		E = H
		goto r
	}
	goto c
	goto c
}
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b {
	default:
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)+12))
		h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, d, e)
		a = m.M
		return h
	case 1:
		i = Fn756(m, l0+4, l1)
		a = m.M
		return i
	case 2:
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, j+462594, 24)
		a = m.M
		return o
	case 3:
		p = m.G1
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		s = *(*int32)(unsafe.Add(a, uint32(r)+12))
		t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, p+462618, 27)
		a = m.M
		return t
	case 4:
		u = m.G1
		v = *(*int32)(unsafe.Add(a, uint32(l1)))
		w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		x = *(*int32)(unsafe.Add(a, uint32(w)+12))
		y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+462645, 26)
		a = m.M
		return y
	case 5:
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = *(*int32)(unsafe.Add(a, uint32(B)+12))
		D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+462671, 25)
		a = m.M
		return D
	case 6:
		E = m.G1
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		H = *(*int32)(unsafe.Add(a, uint32(G)+12))
		I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+462696, 12)
		a = m.M
		return I
	case 7:
		J = m.G1
		K = *(*int32)(unsafe.Add(a, uint32(l1)))
		L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		N = *(*int32)(unsafe.Add(a, uint32(L)+12))
		O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+462708, 19)
		a = m.M
		return O
	case 8:
		P = m.G1
		Q = *(*int32)(unsafe.Add(a, uint32(l1)))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		S = *(*int32)(unsafe.Add(a, uint32(R)+12))
		T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+462727, 19)
		a = m.M
		return T
	case 9:
		U = m.G1
		V = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		X = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+462746, 14)
		a = m.M
		return Y
	case 10:
		Z = m.G1
		aa = *(*int32)(unsafe.Add(a, uint32(l1)))
		ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, Z+462760, 14)
		a = m.M
		return ad
	case 11:
		ae = m.G1
		af = *(*int32)(unsafe.Add(a, uint32(l1)))
		ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+462774, 12)
		a = m.M
		return ai
	case 12:
		aj = m.G1
		ak = *(*int32)(unsafe.Add(a, uint32(l1)))
		al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		am = *(*int32)(unsafe.Add(a, uint32(al)+12))
		an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+462786, 14)
		a = m.M
		return an
	case 13:
		ao = m.G1
		ap = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+462800, 14)
		a = m.M
		return as
	case 14:
		at = m.G1
		au = *(*int32)(unsafe.Add(a, uint32(l1)))
		av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
		ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+462814, 19)
		a = m.M
		return ax
	case 15:
		ay = m.G1
		az = *(*int32)(unsafe.Add(a, uint32(l1)))
		aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
		aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, ay+462833, 26)
		a = m.M
		return aC
	case 16:
		aD = m.G1
		aE = *(*int32)(unsafe.Add(a, uint32(l1)))
		aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
		aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, aD+462859, 62)
		a = m.M
		return aH
	case 17:
		aI = m.G1
		aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
		aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
		aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, aI+462921, 20)
		a = m.M
		return aM
	case 18:
		aN = m.G1
		aO = *(*int32)(unsafe.Add(a, uint32(l1)))
		aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN+462941, 52)
		a = m.M
		return aR
	case 19:
		aS = m.G1
		aT = *(*int32)(unsafe.Add(a, uint32(l1)))
		aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
		aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS+462993, 44)
		a = m.M
		return aW
	case 20:
		aX = m.G1
		aY = *(*int32)(unsafe.Add(a, uint32(l1)))
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
		a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aY, aX+463037, 36)
		a = m.M
		return a1
	case 21:
		a2 = m.G1
		a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
		a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
		a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, a2+463073, 14)
		a = m.M
		return a6
	case 22:
		a7 = m.G1
		a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
		a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
		bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, a7+463087, 19)
		a = m.M
		return bb
	case 23:
		bc = m.G1
		bd = *(*int32)(unsafe.Add(a, uint32(l1)))
		be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
		bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, bc+463106, 28)
		a = m.M
		return bg
	case 24:
		bh = m.G1
		bi = *(*int32)(unsafe.Add(a, uint32(l1)))
		bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
		bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, bi, bh+463134, 24)
		a = m.M
		return bl
	}
}
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, aE, s, h, v, aF, aG, aa, i, ab, y, ac, aH, aI, ad, aJ int32
	var b, aK, ae, aL, z, A, c, B, aM, C, af, aN, j, D, ag, ah int32
	var aO, ai, aj, E, F, aP, aQ, aR, aS, aT, G, aU, t, k, w, aV int32
	var aW, ak, l, al, H, am, aX, aY, an, aZ, d, a0, ao, a1, I, J int32
	var e, K, a2, L, ap, a3, n, N, aq, ar, a4, as, at, O, P, a5 int32
	var a6, a7, a8, a9, Q, ba, u, o, x, bb, bc, au, p, av, R, aw int32
	var bd, be, ax, bf, f, bg, ay, bh, S, T, g, U, bi, V, az, bj int32
	var q, W, aA, aB, bk, aC, aD, X, Y, bl, bm, bn, bo, bp, Z, bq int32
	var br int32
	if l2 == l3 {
		goto a
	}
	r = l2 - l3
	if uint32(r) < uint32(l2) {
		goto l
	}
	if l3 == 0 {
		goto b
	}
m:
	br = m.G1
	Fn2785(m, l1, l2, 0, r, br+597000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	if l4&255 == 2 {
		goto n
	}
	s = l1
	h = r
o:
	if h == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.I32_extend8_s(v) <= -1 {
		goto c
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+476460+int32(uint32(v)>>3)&28)))
	if int32(uint32(aG)>>(uint(v)%32))&1 != 0 {
		goto c
	}
	aa = 1
	i = aa
p:
	if h != i {
		goto q
	}
	z = s
	A = 0
	c = h
	B = aa
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(aM-C) {
		G = C
		goto e
	}
	af = 1
	aN = m.G0
	j = aN - 16
	m.G0 = j
	D = c + C
	if uint32(c) <= uint32(D) {
		goto r
	}
	ag = 0
	Fn257(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(l1+r))))
	if aE <= -65 {
		goto m
	}
	goto b
n:
	if l5&255 != 2 {
		goto s
	}
	t = l1
	k = r
t:
	if k == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.I32_extend8_s(w) <= -1 {
		goto f
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV+476476+int32(uint32(w)>>3)&28)))
	if int32(uint32(aW)>>(uint(w)%32))&1 != 0 {
		goto f
	}
	ak = 1
	l = ak
u:
	if k != l {
		goto v
	}
	I = t
	J = 0
	e = k
	K = ak
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(e) <= uint32(a2-L) {
		Q = L
		goto h
	}
	ap = 1
	a3 = m.G0
	n = a3 - 16
	m.G0 = n
	N = e + L
	if uint32(e) <= uint32(N) {
		goto w
	}
	aq = 0
	Fn257(m, aq, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 3
	aL = m.G1
	z = aL + 203716 + v*ae
	A = h + -1
	c = ae
	B = s + 1
	goto d
x:
	if uint32(h) <= uint32(i+-1) {
		goto y
	}
	z = s
	A = h - i
	c = i
	B = ab
	goto d
q:
	ab = s + i
	y = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if y <= -1 {
		goto z
	}
	ac = 1
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+476460+int32(uint32(y)>>3)&536870908)))
	if int32(uint32(aI)>>(uint(y)%32))&ac == 0 {
		i = i + ac
		goto p
	}
z:
	goto x
y:
	ad = m.G1
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 211082
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad + 525388
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if c == 0 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aU+G, z, c)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G + c
	s = B
	h = A
	goto o
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = aT
	goto e
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = 8
	aj = ah << 1
	if uint32(D) < uint32(aj) {
		goto C
	}
	E = D
D:
	if uint32(E) < uint32(ai) {
		goto E
	}
	F = E
F:
	Fn3910(m, j+4, ah, aO, F, af, af)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aP != 1 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, aQ, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	E = aj
	goto D
E:
	F = ai
	goto F
G:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	m.G0 = j + 16
	goto B
s:
	u = l1
	o = r
H:
	if o == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.I32_extend8_s(x) <= -1 {
		goto i
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb+476040+int32(uint32(x)>>3)&28)))
	if int32(uint32(bc)>>(uint(x)%32))&1 != 0 {
		goto i
	}
	au = 1
	p = au
I:
	if o != p {
		goto J
	}
	S = u
	T = 0
	g = o
	U = au
j:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(bi-V) {
		Z = V
		goto k
	}
	az = 1
	bj = m.G0
	q = bj - 16
	m.G0 = q
	W = g + V
	if uint32(g) <= uint32(W) {
		goto K
	}
	aA = 0
	Fn257(m, aA, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = 3
	a1 = m.G1
	I = a1 + 203716 + w*ao
	J = k + -1
	e = ao
	K = t + 1
	goto g
L:
	if uint32(k) <= uint32(l+-1) {
		goto M
	}
	I = t
	J = k - l
	e = l
	K = al
	goto g
v:
	al = t + l
	H = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if H <= -1 {
		goto N
	}
	am = 1
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX+476476+int32(uint32(H)>>3)&536870908)))
	if int32(uint32(aY)>>(uint(H)%32))&am == 0 {
		l = l + am
		goto u
	}
N:
	goto L
M:
	an = m.G1
	aZ = m.G0
	d = aZ - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an + 211082
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an + 525388
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ba+Q, I, e)
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + e
	t = K
	k = J
	goto t
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = a9
	goto h
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = 8
	at = ar << 1
	if uint32(N) < uint32(at) {
		goto Q
	}
	O = N
R:
	if uint32(O) < uint32(as) {
		goto S
	}
	P = O
T:
	Fn3910(m, n+4, ar, a4, P, ap, ap)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a5 != 1 {
		goto U
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, a6, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	O = at
	goto R
S:
	P = as
	goto T
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	m.G0 = n + 16
	goto P
i:
	ay = 3
	bh = m.G1
	S = bh + 203716 + x*ay
	T = o + -1
	g = ay
	U = u + 1
	goto j
V:
	if uint32(o) <= uint32(p+-1) {
		goto W
	}
	S = u
	T = o - p
	g = p
	U = av
	goto j
J:
	av = u + p
	R = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if R <= -1 {
		goto X
	}
	aw = 1
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd+476040+int32(uint32(R)>>3)&536870908)))
	if int32(uint32(be)>>(uint(R)%32))&aw == 0 {
		p = p + aw
		goto I
	}
X:
	goto V
W:
	ax = m.G1
	bf = m.G0
	f = bf - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax + 211082
	bg = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ax + 525388
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == 0 {
		goto Y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bq+Z, S, g)
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z + g
	u = U
	o = T
	goto H
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = bp
	goto k
K:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = 8
	aD = aB << 1
	if uint32(W) < uint32(aD) {
		goto aa
	}
	X = W
ab:
	if uint32(X) < uint32(aC) {
		goto ac
	}
	Y = X
ad:
	Fn3910(m, q+4, aB, bk, Y, az, az)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bl != 1 {
		goto ae
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	X = aD
	goto ab
ac:
	Y = aC
	goto ad
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	m.G0 = q + 16
	goto Z
}
func Fn3943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, g, z, A, B, C, D, n, E, f, o, p, q, d int32
	var F, r, G, s, t, u, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, v, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, j, w, am, an, ao, k, l, c, ap, aq, h int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, e int32
	var a1, a2 int64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	g = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, g+480013, 5)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	D = m.G2
	n = Fn302(m, b+8, g+480018, 4, l0, D+270)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if E != 0 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	o = *(*int32)(unsafe.Add(a, uint32(g+603756+f<<2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+492544+f))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if F&128 != 0 {
		goto e
	}
	r = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	s = q & 1
	if s != 0 {
		goto f
	}
	t = r + 75293
g:
	if s != 0 {
		goto h
	}
	u = 3
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, t, u)
	a = m.M
	if J != 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+480022, 4)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+209496, 2)
	a = m.M
	if U != 0 {
		goto a
	}
	v = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(v+604064+f<<2)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v+492624+f))))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = Fn786(m, o, p, X, Y)
	a = m.M
	if Z == 0 {
		k = W
		l = V
		goto c
	}
a:
	e = 1
b:
	m.G0 = b + 32
	return e
c:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ap&128 != 0 {
		goto j
	}
	aq = m.G1
	h = 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, aq+208740, 2)
	a = m.M
	if au != 0 {
		e = h
		goto b
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, av+480026, 7)
	a = m.M
	if az != 0 {
		e = h
		goto b
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+209496, 2)
	a = m.M
	if aE != 0 {
		e = h
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = Fn786(m, l, k, aF, aG)
	a = m.M
	if aH == 0 {
		goto d
	}
	e = h
	goto b
e:
	if q&1 != 0 {
		goto k
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+75296, 3)
	a = m.M
	if ae != 0 {
		goto a
	}
k:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(af)
	a1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ah = Fn840(m, b+16, ag+480022, 4)
	a = m.M
	if ah != 0 {
		goto a
	}
	ai = m.G1
	aj = Fn840(m, b+16, ai+209496, 2)
	a = m.M
	if aj != 0 {
		goto a
	}
	ak = m.G1
	al = Fn786(m, o, p, b+16, ak+521948)
	a = m.M
	if al != 0 {
		goto a
	}
	j = m.G1
	w = 2
	am = *(*int32)(unsafe.Add(a, uint32(j+604064+f<<(uint(w)%32))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j+492624+f))))
	ao = Fn840(m, b+16, j+75299, w)
	a = m.M
	if ao != 0 {
		goto a
	}
	k = an
	l = am
	goto c
f:
	t = r + 208740
	goto g
h:
	u = 2
	goto i
d:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aQ&128 != 0 {
		goto l
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aS, aR+75474, 2)
	a = m.M
	e = aV
	goto b
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(i)
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aJ = Fn840(m, b+16, aI+480026, 7)
	a = m.M
	if aJ != 0 {
		e = i
		goto b
	}
	aK = m.G1
	aL = Fn840(m, b+16, aK+209496, 2)
	a = m.M
	if aL != 0 {
		e = i
		goto b
	}
	aM = m.G1
	aN = Fn786(m, l, k, b+16, aM+521948)
	a = m.M
	if aN != 0 {
		e = i
		goto b
	}
	aO = m.G1
	aP = Fn840(m, b+16, aO+75299, 2)
	a = m.M
	if aP != 0 {
		goto a
	}
	goto d
l:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aX, aW+208778, 1)
	a = m.M
	e = a0
	goto b
}
