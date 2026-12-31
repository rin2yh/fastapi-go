//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p55"
	"unsafe"
)

func Fn221(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, w, b, g, x, y, k, z, l, A, B, n, d, f, C, o int32
	var D, E, p, F, G, H, q, I, h, i, J, c, r, K, s, L int32
	var e, N, O, t, u, P, Q int32
	var R, S, T, U, v int64
	j = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.Env.PyEval_RestoreThread(m, y)
	a = m.M
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if z == j {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	l = m.G1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))))
	if A != 3 {
		goto c
	}
	p = l + 512632
d:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = m.G8
	Fn222(m, b+40, G, F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q != 0 {
		goto f
	}
	I = m.G1
	Fn167(m, I+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G1
	Fn225(m, b+48, Q+40613, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G0
	n = 16
	d = B - n
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + 513008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + 67804
	C = m.G2
	o = 21
	Fn196(m, b+40, f+512592, C+o, f+40613, o, d+4)
	a = m.M
	m.G0 = d + n
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = E
	goto d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	if e == 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	if 0 < O {
		goto h
	}
	Fn224(m, e)
	a = m.M
a:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	m.G0 = b + 80
	return 1
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	h = m.G1
	i = 8
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 492608
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + i
	r = m.G2
	v = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(r+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(r+i)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	K = m.G1
	Fn217(m, K+3518, c+16, h+494576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, j, k, d, l, n, o, e, p, q, r, f, v, w, x int32
	var y, z, g, s, A, t, b, B, h, C, i int32
	var D, E, F, G, H, I, J, K int64
	u = m.G0
	c = u - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if j == 0 {
		goto c
	}
	k = 0
	d = m.Env.PyTuple_New(m, k)
	a = m.M
	if d == k {
		goto d
	}
	l = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l2, d, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	i = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 48
	return
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G1
	Fn167(m, C+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto h
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if x == 2 {
		goto i
	}
	Fn187(m, c+47)
	a = m.M
i:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if w == z {
		goto f
	}
	g = c + 8
	s = 0
	A = m.G0
	t = 48
	b = A - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
	Fn3039(m, b+36, b+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	m.G0 = b + t
j:
	h = c + 8
	H = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	i = 1
	goto b
c:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 205985
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r + 526276
	i = q
	goto b
h:
	Fn189(m, c+8)
	a = m.M
	goto j
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, v, e, k, w, x, y, z, A, B, C, f, l, D, E int32
	var F, g, n, o, G, d, H, p, I, J, K, h, q, L, N, i int32
	var O, r, j, s, t, P, c, Q, R, S int32
	u = m.G0
	b = u - 48
	m.G0 = b
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if e <= -1 {
		goto b
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = e + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if w == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	x = m.G1
	Fn249(m, b+8, x+497464, l1, l2, l3, b+4, 1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto e
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if B != 2 {
		goto f
	}
	C = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= l {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	h = E
a:
	q = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = L + -1
	m.G0 = b + 48
	return h
f:
	R = m.G1
	S = m.G1
	Fn296(m, S+76155, 43, R+497280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = m.G1
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 202213
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t + 523636
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G0
	i = N - 16
	m.G0 = i
	if e != -1 {
		goto g
	}
	O = m.G2
	r = 8
	j = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(O+r)<<32 | base.I64_extend_i32_u(j+525684)
	Fn217(m, j+3861, i+r, j+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != 0 {
		goto i
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
j:
	h = 0
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	K = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, n, J, K)
	a = m.M
	goto j
h:
	o = m.G1
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 205095
	H = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(H+p)<<32 | base.I64_extend_i32_u(d)
	I = m.G1
	Fn217(m, I+3861, d+p, o+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = m.G1
	Fn217(m, s+205296, 125, s+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, f, i, x, j, k, l, e, n, g, o, d, y, z, A, h int32
	var p, B, b, C, q, D, c, E, r, s, t, u int32
	var F, G, v int64
	w = m.G0
	f = w - 16
	m.G0 = f
	if l2 != 0 {
		goto b
	}
	i = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
c:
	m.G0 = f + 16
	return
b:
	if uint32(l2) < 15 {
		goto d
	}
	if 536870911 < uint32(l2) {
		goto e
	}
	x = base.I32_div_u_s(l2<<3, int32(7))
	e = int32(1) << (uint(32-base.I32_clz(x+-1)) % 32)
f:
	v = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(v)>>32)) != 0 {
		goto a
	}
	n = base.I32_wrap_i64(v)
	if 4294967288 < uint32(n) {
		goto a
	}
	g = e + 8
	o = (n + 7) & -8
	d = g + o
	if uint32(d) < uint32(g) {
		goto a
	}
	if 2147483640 < uint32(d) {
		goto a
	}
	if d != 0 {
		goto g
	}
	r = 8
h:
	s = r + o
	if g == 0 {
		goto i
	}
	base.MemoryFill(m, s, int32(255), g)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	t = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if uint32(e) < 9 {
		goto j
	}
	u = int32(uint32(e)>>3) * 7
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	goto c
a:
	q = m.G1
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 86659
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q + 522824
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = m.G1
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 86659
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p + 522824
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2771(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 4
	k = 8
	if uint32(l2) < uint32(j) {
		goto l
	}
	l = l2&k + k
m:
	e = l
	goto f
l:
	l = j
	goto m
g:
	if 7 < uint32(d) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	y = m.Env.Posix_memalign(m, f+12, int32(8), d)
	a = m.M
	if y != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = z
p:
	if h != 0 {
		r = h
		goto h
	}
o:
	Fn2746(m, d, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	A = m.Env.Malloc(m, d)
	a = m.M
	h = A
	goto p
j:
	u = t
	goto k
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, o, g, c, p, e, h, q, i, j, k, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, l, E, F, G, H, I, f int32
	var J, K, L, N, O, P, Q, R, S, T, d, U int32
	var V, W int64
	n = m.G0
	b = n - 32
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o != 0 {
		d = 1
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if p&128 != 0 {
		goto b
	}
	e = 1
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	i = g & e
	if i != 0 {
		goto c
	}
	j = h + 75093
d:
	if i != 0 {
		goto e
	}
	k = 3
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, j, k)
	a = m.M
	if t != 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, l1, l2)
	a = m.M
	if x != 0 {
		d = e
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+209296, 2)
	a = m.M
	if C != 0 {
		d = e
		goto a
	}
	D = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, c)
	a = m.M
	d = D
a:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	m.G0 = b + 32
	return l0
b:
	l = 1
	if g&l != 0 {
		goto g
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75096, 3)
	a = m.M
	if I != 0 {
		d = l
		goto a
	}
g:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 521756
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	K = Fn838(m, b, l1, l2)
	a = m.M
	if K != 0 {
		d = f
		goto a
	}
	L = m.G1
	N = Fn838(m, b, L+209296, 2)
	a = m.M
	if N != 0 {
		d = f
		goto a
	}
	O = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if O != 0 {
		d = f
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+75099, 2)
	a = m.M
	d = T
	goto a
c:
	j = h + 208540
	goto d
e:
	k = 2
	goto f
}
func Fn304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c int32
	d = m.G17
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn318(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, h, n, B, C, i, o, D, b, p, q, c, r, s int32
	var d, e, t, u, v, w, E, F, f, x, y, g, z, A int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if k == 0 {
	} else {
		l = k
		h = j
		for {
			Fn418(m, h)
			a = m.M
			n = l + -1
			if n != 0 {
				l = n
				h = h + 36
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if B == 0 {
	} else {
		m.Env.Free(m, j)
		a = m.M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if i == 0 {
		} else {
			o = i << 3
			if o+i == -17 {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				m.Env.Free(m, D-o+-8)
				a = m.M
			}
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if b == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if c == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if e == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	if d == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if E < 1 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		m.Env.Free(m, F)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if f == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if g == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	return
}
func Fn325(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, t, c, j, u, v, w, l, n, x, y, h, z, A, B, C int32
	var D, i, o, E, p, b, F, G, H, I, f, k, q, J, g, K int32
	var L, r, s, d int32
	var N, O, P, Q, R int64
	e = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	if l0 == e {
		d = e
		goto a
	}
	j = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 63
	if u != 2 {
		goto b
	}
	l = j + 503580
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = m.Env.PyObject_HasAttrWithError(m, n, x)
	a = m.M
	switch y {
	case 0:
		d = e
		goto a
	case 1:
		goto d
	default:
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto e
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if B == 2 {
		goto f
	}
	Fn187(m, c+63)
	a = m.M
f:
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if A == D {
		goto g
	}
	i = c + 24
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn3039(m, b+36, b+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	m.G0 = b + p
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto j
	}
	m.T0[q].(func(*base.Module, int32))(m, k)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == 0 {
		d = e
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	d = e
a:
	m.G0 = c + 64
	return d
g:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G1
	w = Fn272(m, v+503576, c+4)
	a = m.M
	l = w
	goto c
e:
	Fn189(m, c+24)
	a = m.M
	goto h
d:
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	d = base.B2i32(-1 < H)
	goto a
i:
	g = 0
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	if !(g < L) {
		Fn224(m, f)
		a = m.M
		d = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		d = g
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = g
	goto a
}
func Fn326(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, t, c, j, u, v, w, l, n, x, y, h, z, A, B, C int32
	var D, i, o, E, p, b, F, G, H, I, f, k, q, J, g, K int32
	var L, r, s, d int32
	var N, O, P, Q, R int64
	e = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	if l0 == e {
		d = e
		goto a
	}
	j = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 63
	if u != 2 {
		goto b
	}
	l = j + 503564
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = m.Env.PyObject_HasAttrWithError(m, n, x)
	a = m.M
	switch y {
	case 0:
		d = e
		goto a
	case 1:
		goto d
	default:
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto e
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if B == 2 {
		goto f
	}
	Fn187(m, c+63)
	a = m.M
f:
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if A == D {
		goto g
	}
	i = c + 24
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn3039(m, b+36, b+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	m.G0 = b + p
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto j
	}
	m.T0[q].(func(*base.Module, int32))(m, k)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == 0 {
		d = e
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	d = e
a:
	m.G0 = c + 64
	return d
g:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G1
	w = Fn272(m, v+503560, c+4)
	a = m.M
	l = w
	goto c
e:
	Fn189(m, c+24)
	a = m.M
	goto h
d:
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	d = base.B2i32(-1 < H)
	goto a
i:
	g = 0
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	if !(g < L) {
		Fn224(m, f)
		a = m.M
		d = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		d = g
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = g
	goto a
}
func Fn454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, d, c, t, u, v, j, w, k, e, x, l, n, o, p, y int32
	var f, z, A, B, C, D, g, q, E, r, b, F, h, i int32
	var G, H, I, J, K, L, N, O int64
	s = m.G0
	d = s - 48
	m.G0 = d
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u&1 != 0 {
		goto e
	}
	v = m.G30
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j {
		goto f
	}
	w = m.G30
	*(*int32)(unsafe.Add(a, uint32(w))) = j + 1
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
g:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto h
	}
	x = m.G30
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y + 526372
	i = p
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = d + 48
	return
h:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = d + 8
	K = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	i = 1
	goto b
i:
	Fn189(m, d+8)
	a = m.M
	goto c
j:
	g = d + 8
	q = 0
	E = m.G0
	r = 48
	b = E - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn3039(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + r
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	i = 0
	goto b
d:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto i
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if B == 2 {
		goto k
	}
	Fn187(m, d+47)
	a = m.M
k:
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if A != D {
		goto j
	}
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn540(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, f, b, x, e, g, l, h, i, d, y, z, A, j, n, k int32
	var o, p, q, B, C, r, s, t, u, v, D, c, E int32
	var F, G, H, I int64
	w = m.G0
	f = w - 16
	m.G0 = f
	b = m.Env.Malloc(m, int32(48))
	a = m.M
	if b == 0 {
		goto c
	}
	x = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto d
	}
	g = 0
	r = x + 206480
	s = g
	t = g
	u = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	F = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	m.G0 = f + 16
	return b
b:
	Fn2746(m, d, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G1
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v + 86659
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 522824
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2746(m, 48, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = e + 1
	if 1073741822 < uint32(l) {
		goto a
	}
	h = (l<<2 + 4) & -8
	i = e + 9
	d = h + i
	if uint32(d) < uint32(h) {
		goto a
	}
	if 2147483640 < uint32(d) {
		goto a
	}
	if d != 0 {
		goto f
	}
	n = 8
g:
	k = n + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto h
	}
	base.MemoryCopy(m, k, o, i)
h:
	p = e<<2 + 4
	if p == 0 {
		goto i
	}
	q = (e ^ -1) << 2
	base.MemoryCopy(m, k+q, o+q, p)
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = k
	s = e
	t = C
	u = B
	goto e
f:
	if 7 < uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	y = m.Env.Posix_memalign(m, f+12, int32(8), d)
	a = m.M
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = z
k:
	if j == 0 {
		goto b
	}
	n = j
	goto g
j:
	A = m.Env.Malloc(m, d)
	a = m.M
	j = A
	goto k
}
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, ar, as, at, au, G, av, r, H, f, aw, i, I, ax, g int32
	var s, J, K, ay, L, N, t, u, az, aA, aB, aC, aD, j, aE, v int32
	var aF, e, w, O, P, aG, Q, R, S, T, U, V, aH, aI, W, x int32
	var X, aJ, Y, Z, aa, ab, aK, y, k, ac, aL, aM, ad, aN, z, ae int32
	var aO, l, h, aP, n, af, aQ, o, aR, A, B, aS, c, ag, ah, aT int32
	var ai, aj, aU, C, aV, d, ak, al, aW int32
	var D, am, E, p, an, F, q, ao, aX, ap int64
	aq = m.G0
	b = aq - 48
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	at = Fn756(m, l1, b+28)
	a = m.M
	if at != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn757(m, b+4, G, av)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H == -1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(f) <= uint32(aw-i) {
		goto h
	}
	I = 1
	ax = m.G0
	g = ax - 16
	m.G0 = g
	s = f + i
	if uint32(f) <= uint32(s) {
		goto i
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = 28
	aj = b + ai
	Fn758(m, aj, r)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aX
	C = m.G1
	aV = m.G0
	d = aV - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 41576
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 493848
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = m.G2
	ap = 32
	al = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(ak+ai)<<(uint(ap)%64) | base.I64_extend_i32_u(d+al)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ak+al)<<(uint(ap)%64) | base.I64_extend_i32_u(d)
	aW = m.G1
	Fn217(m, aW+3518, d+16, C+493864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = m.G1
	aS = m.G0
	c = aS - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	ag = m.G2
	ao = 32
	ah = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ag+28)<<(uint(ao)%64) | base.I64_extend_i32_u(c+ah)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ag+ah)<<(uint(ao)%64) | base.I64_extend_i32_u(c)
	aT = m.G1
	Fn217(m, aT+3518, c+16, B+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = m.G0
	e = aF - 48
	m.G0 = e
	am = D >> 63
	E = D ^ am - am
	if uint64(E) < 10000 {
		x = 20
		q = E
		goto j
	}
	w = 20
	p = E
k:
	O = e + 8 + w
	P = -4
	aG = m.G1
	Q = aG + 489720
	an = 10000
	F = base.I64_div_u_s(p, an)
	R = base.I32_wrap_i64(p - F*an)
	S = 65535
	T = 100
	U = base.I32_div_u_s(R&S, T)
	V = 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(Q+U<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(O+P))) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Q+(R-U*T)&S<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(O+-2))) = uint16(aI)
	W = w + P
	if 99999999 < uint64(p) {
		w = W
		p = F
		goto k
	}
	x = W
	q = F
j:
	if 99 < uint64(q) {
		goto l
	}
	y = x
	k = base.I32_wrap_i64(q)
m:
	if uint32(k) < 10 {
		goto n
	}
	ac = y + -2
	aL = m.G1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+489720+k<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+ac))) = uint16(aM)
	z = ac
o:
	if -1 < D {
		l = z
		goto p
	}
	ae = z + -1
	aO = 45
	*(*uint8)(unsafe.Add(a, uint32(e+8+ae))) = uint8(aO)
	l = ae
p:
	h = 20 - l
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(h) <= uint32(aP-n) {
		goto q
	}
	af = 1
	Fn255(m, l2, n, h, af, af)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = aQ
r:
	if h == 0 {
		A = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aR+o, e+8+l, h)
	A = o
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A + h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = e + 48
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v + f
	if H == 0 {
		goto s
	}
	m.Env.Free(m, r)
	a = m.M
s:
	if au == 0 {
		goto a
	}
	m.Env.Free(m, G)
	a = m.M
	goto a
d:
	if f == 0 {
		v = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aE+j, r, f)
	v = j
	goto b
h:
	if f == 0 {
		v = i
		goto b
	}
	j = i
	goto d
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = aD
	goto d
i:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = 8
	N = K << 1
	if uint32(s) < uint32(N) {
		goto u
	}
	t = s
v:
	if uint32(t) < uint32(L) {
		goto w
	}
	u = t
x:
	Fn259(m, g+4, K, ay, u, I, I)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if az != 1 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = N
	goto v
w:
	u = L
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aC
	m.G0 = g + 16
	goto t
l:
	X = x + -2
	aJ = m.G1
	Y = base.I32_wrap_i64(q)
	Z = 65535
	aa = 100
	ab = base.I32_div_u_s(Y&Z, aa)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+489720+(Y-ab*aa)&Z<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+X))) = uint16(aK)
	y = X
	k = ab
	goto m
n:
	ad = y + -1
	aN = k | 48
	*(*uint8)(unsafe.Add(a, uint32(e+8+ad))) = uint8(aN)
	z = ad
	goto o
q:
	if l == 20 {
		A = n
		goto c
	}
	o = n
	goto r
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var U, b, k, v, w, V, x, y, z, A, B, C, W, X, D, l int32
	var E, Y, F, G, H, I, Z, n, e, J, aa, ab, K, ac, o, L int32
	var ad, f, d, ae, g, N, af, c, p, O, P, ag, Q, R, q, r int32
	var ah, ai, aj, ak, al, h, am, s int32
	var S, t, i, T, u, j int64
	U = m.G0
	b = U - 48
	m.G0 = b
	S = l2 >> 63
	t = l2 ^ S - S
	if uint64(t) < 10000 {
		l = 20
		j = t
		goto c
	}
	k = 20
	i = t
d:
	v = b + 8 + k
	w = -4
	V = m.G1
	x = V + 489720
	T = 10000
	u = base.I64_div_u_s(i, T)
	y = base.I32_wrap_i64(i - u*T)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(x+B<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x+(y-B*A)&z<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(X)
	D = k + w
	if 99999999 < uint64(i) {
		k = D
		i = u
		goto d
	}
	l = D
	j = u
c:
	if 99 < uint64(j) {
		goto e
	}
	n = l
	e = base.I32_wrap_i64(j)
f:
	if uint32(e) < 10 {
		goto g
	}
	J = n + -2
	aa = m.G1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+489720+e<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+J))) = uint16(ab)
	o = J
h:
	if -1 < l2 {
		f = o
		goto i
	}
	L = o + -1
	ad = 45
	*(*uint8)(unsafe.Add(a, uint32(b+8+L))) = uint8(ad)
	f = L
i:
	d = 20 - f
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(ae-g) {
		goto j
	}
	N = 1
	af = m.G0
	c = af - 16
	m.G0 = c
	p = d + g
	if uint32(d) <= uint32(p) {
		goto k
	}
	O = 0
	Fn257(m, O, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = l + -2
	Y = m.G1
	F = base.I32_wrap_i64(j)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+489720+(F-I*H)&G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+E))) = uint16(Z)
	n = E
	e = I
	goto f
g:
	K = n + -1
	ac = e | 48
	*(*uint8)(unsafe.Add(a, uint32(b+8+K))) = uint8(ac)
	o = K
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = b + 48
	return
b:
	if d == 0 {
		s = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, am+h, b+8+f, d)
	s = h
	goto a
j:
	if f == 20 {
		s = g
		goto a
	}
	h = g
	goto b
l:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = al
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = 8
	R = P << 1
	if uint32(p) < uint32(R) {
		goto m
	}
	q = p
n:
	if uint32(q) < uint32(Q) {
		goto o
	}
	r = q
p:
	Fn259(m, c+4, P, ag, r, N, N)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah != 1 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = R
	goto n
o:
	r = Q
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	m.G0 = c + 16
	goto l
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, ar, as, at, au, G, av, r, H, f, aw, i, I, ax, g int32
	var s, J, K, ay, L, N, t, u, az, aA, aB, aC, aD, j, aE, v int32
	var aF, e, w, O, P, aG, Q, R, S, T, U, V, aH, aI, W, x int32
	var X, aJ, Y, Z, aa, ab, aK, y, k, ac, aL, aM, ad, aN, z, ae int32
	var aO, l, h, aP, n, af, aQ, o, aR, A, B, aS, c, ag, ah, aT int32
	var ai, aj, aU, C, aV, d, ak, al, aW int32
	var D, am, E, p, an, F, q, ao, aX, ap int64
	aq = m.G0
	b = aq - 48
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	at = Fn756(m, l1, b+28)
	a = m.M
	if at != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn757(m, b+4, G, av)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H == -1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(f) <= uint32(aw-i) {
		goto h
	}
	I = 1
	ax = m.G0
	g = ax - 16
	m.G0 = g
	s = f + i
	if uint32(f) <= uint32(s) {
		goto i
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = 28
	aj = b + ai
	Fn758(m, aj, r)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aX
	C = m.G1
	aV = m.G0
	d = aV - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 41576
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 493848
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = m.G2
	ap = 32
	al = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(ak+ai)<<(uint(ap)%64) | base.I64_extend_i32_u(d+al)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ak+al)<<(uint(ap)%64) | base.I64_extend_i32_u(d)
	aW = m.G1
	Fn217(m, aW+3518, d+16, C+493864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = m.G1
	aS = m.G0
	c = aS - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	ag = m.G2
	ao = 32
	ah = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ag+28)<<(uint(ao)%64) | base.I64_extend_i32_u(c+ah)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ag+ah)<<(uint(ao)%64) | base.I64_extend_i32_u(c)
	aT = m.G1
	Fn217(m, aT+3518, c+16, B+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = m.G0
	e = aF - 48
	m.G0 = e
	am = D >> 63
	E = D ^ am - am
	if uint64(E) < 10000 {
		x = 20
		q = E
		goto j
	}
	w = 20
	p = E
k:
	O = e + 8 + w
	P = -4
	aG = m.G1
	Q = aG + 489720
	an = 10000
	F = base.I64_div_u_s(p, an)
	R = base.I32_wrap_i64(p - F*an)
	S = 65535
	T = 100
	U = base.I32_div_u_s(R&S, T)
	V = 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(Q+U<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(O+P))) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Q+(R-U*T)&S<<(uint(V)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(O+-2))) = uint16(aI)
	W = w + P
	if 99999999 < uint64(p) {
		w = W
		p = F
		goto k
	}
	x = W
	q = F
j:
	if 99 < uint64(q) {
		goto l
	}
	y = x
	k = base.I32_wrap_i64(q)
m:
	if uint32(k) < 10 {
		goto n
	}
	ac = y + -2
	aL = m.G1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+489720+k<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+ac))) = uint16(aM)
	z = ac
o:
	if -1 < D {
		l = z
		goto p
	}
	ae = z + -1
	aO = 45
	*(*uint8)(unsafe.Add(a, uint32(e+8+ae))) = uint8(aO)
	l = ae
p:
	h = 20 - l
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(h) <= uint32(aP-n) {
		goto q
	}
	af = 1
	Fn255(m, l2, n, h, af, af)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = aQ
r:
	if h == 0 {
		A = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aR+o, e+8+l, h)
	A = o
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A + h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = e + 48
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v + f
	if H == 0 {
		goto s
	}
	m.Env.Free(m, r)
	a = m.M
s:
	if au == 0 {
		goto a
	}
	m.Env.Free(m, G)
	a = m.M
	goto a
d:
	if f == 0 {
		v = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aE+j, r, f)
	v = j
	goto b
h:
	if f == 0 {
		v = i
		goto b
	}
	j = i
	goto d
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = aD
	goto d
i:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = 8
	N = K << 1
	if uint32(s) < uint32(N) {
		goto u
	}
	t = s
v:
	if uint32(t) < uint32(L) {
		goto w
	}
	u = t
x:
	Fn259(m, g+4, K, ay, u, I, I)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if az != 1 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = N
	goto v
w:
	u = L
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aC
	m.G0 = g + 16
	goto t
l:
	X = x + -2
	aJ = m.G1
	Y = base.I32_wrap_i64(q)
	Z = 65535
	aa = 100
	ab = base.I32_div_u_s(Y&Z, aa)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+489720+(Y-ab*aa)&Z<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+X))) = uint16(aK)
	y = X
	k = ab
	goto m
n:
	ad = y + -1
	aN = k | 48
	*(*uint8)(unsafe.Add(a, uint32(e+8+ad))) = uint8(aN)
	z = ad
	goto o
q:
	if l == 20 {
		A = n
		goto c
	}
	o = n
	goto r
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, c, h, O, P, i, u, Q, j, v, R, S, k, l int32
	var T, n, w, U, o, x, y, e, V, W, p, f, z, A, B, X int32
	var Y, Z, C, q, r, D, E, aa, ab, ac, ad, ae, F, af, ag, ah int32
	var ai, G, aj, ak, al, am, an, ao, H, s, ap, d, I, J, aq, ar int32
	var as, g, at, au int32
	var t, av, aw, K int64
	L = m.G0
	b = L - 64
	m.G0 = b
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = c + 12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if O == 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(P-i) {
		j = i
		goto e
	}
	u = 1
	Fn255(m, c, i, 2, u, u)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = Q
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 2604
	*(*uint16)(unsafe.Add(a, uint32(v+j))) = uint16(R)
	o = j + 2
	x = v
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if y == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	p = W
	f = o
	z = x
	A = y
g:
	if uint32(e) <= uint32(p-f) {
		C = p
		q = f
		r = z
		goto h
	}
	B = 1
	Fn255(m, c, f, e, B, B)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = Y
	q = Z
	r = X
h:
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, r+q, V, e)
i:
	D = q + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	E = A + -1
	if E != 0 {
		p = C
		f = D
		z = r
		A = E
		goto g
	}
a:
	aa = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto j
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ad = Fn753(m, b+24, b+44)
	a = m.M
	if ad != 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	if t&255 != 3 {
		goto l
	}
	F = base.I32_wrap_i64(int64(uint64(t) >> 32))
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[af].(func(*base.Module, int32))(m, F)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
b:
	m.G0 = b + 64
	return
m:
	ar = m.G1
	as = m.G0
	g = as - 16
	m.G0 = g
	at = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(at+68)<<32 | base.I64_extend_i32_u(g+15)
	au = m.G1
	Fn217(m, au+3861, g, ar+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = m.G1
	ap = m.G0
	d = ap - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	I = m.G2
	K = 32
	J = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(I+28)<<(uint(K)%64) | base.I64_extend_i32_u(d+J)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(I+J)<<(uint(K)%64) | base.I64_extend_i32_u(d)
	aq = m.G1
	Fn217(m, aq+3518, d+16, s+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G1
	Fn217(m, H+211140, 81, H+494080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != k {
		n = k
		goto n
	}
	l = 1
	Fn255(m, c, k, l, l, l)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = T
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 10
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(U)
	o = n + 1
	x = w
	goto f
j:
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai != 0 {
		goto m
	}
	G = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn618(m, l0, aj, ak, c, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != G {
		goto b
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ao)
	goto b
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var U, b, k, v, w, V, x, y, z, A, B, C, W, X, D, l int32
	var E, Y, F, G, H, I, Z, n, e, J, aa, ab, K, ac, o, L int32
	var ad, f, d, ae, g, N, af, c, p, O, P, ag, Q, R, q, r int32
	var ah, ai, aj, ak, al, h, am, s int32
	var S, t, i, T, u, j int64
	U = m.G0
	b = U - 48
	m.G0 = b
	S = l2 >> 63
	t = l2 ^ S - S
	if uint64(t) < 10000 {
		l = 20
		j = t
		goto c
	}
	k = 20
	i = t
d:
	v = b + 8 + k
	w = -4
	V = m.G1
	x = V + 489720
	T = 10000
	u = base.I64_div_u_s(i, T)
	y = base.I32_wrap_i64(i - u*T)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(x+B<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x+(y-B*A)&z<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(X)
	D = k + w
	if 99999999 < uint64(i) {
		k = D
		i = u
		goto d
	}
	l = D
	j = u
c:
	if 99 < uint64(j) {
		goto e
	}
	n = l
	e = base.I32_wrap_i64(j)
f:
	if uint32(e) < 10 {
		goto g
	}
	J = n + -2
	aa = m.G1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+489720+e<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+J))) = uint16(ab)
	o = J
h:
	if -1 < l2 {
		f = o
		goto i
	}
	L = o + -1
	ad = 45
	*(*uint8)(unsafe.Add(a, uint32(b+8+L))) = uint8(ad)
	f = L
i:
	d = 20 - f
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(ae-g) {
		goto j
	}
	N = 1
	af = m.G0
	c = af - 16
	m.G0 = c
	p = d + g
	if uint32(d) <= uint32(p) {
		goto k
	}
	O = 0
	Fn257(m, O, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = l + -2
	Y = m.G1
	F = base.I32_wrap_i64(j)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+489720+(F-I*H)&G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+E))) = uint16(Z)
	n = E
	e = I
	goto f
g:
	K = n + -1
	ac = e | 48
	*(*uint8)(unsafe.Add(a, uint32(b+8+K))) = uint8(ac)
	o = K
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = b + 48
	return
b:
	if d == 0 {
		s = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, am+h, b+8+f, d)
	s = h
	goto a
j:
	if f == 20 {
		s = g
		goto a
	}
	h = g
	goto b
l:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = al
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = 8
	R = P << 1
	if uint32(p) < uint32(R) {
		goto m
	}
	q = p
n:
	if uint32(q) < uint32(Q) {
		goto o
	}
	r = q
p:
	Fn259(m, c+4, P, ag, r, N, N)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah != 1 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = R
	goto n
o:
	r = Q
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	m.G0 = c + 16
	goto l
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, c, h, O, P, i, u, Q, j, v, R, S, k, l int32
	var T, n, w, U, o, x, y, e, V, W, p, f, z, A, B, X int32
	var Y, Z, C, q, r, D, E, aa, ab, ac, ad, ae, F, af, ag, ah int32
	var ai, G, aj, ak, al, am, an, ao, H, s, ap, d, I, J, aq, ar int32
	var as, g, at, au int32
	var t, av, aw, K int64
	L = m.G0
	b = L - 64
	m.G0 = b
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = c + 12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if O == 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(P-i) {
		j = i
		goto e
	}
	u = 1
	Fn255(m, c, i, 2, u, u)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = Q
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 2604
	*(*uint16)(unsafe.Add(a, uint32(v+j))) = uint16(R)
	o = j + 2
	x = v
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if y == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	p = W
	f = o
	z = x
	A = y
g:
	if uint32(e) <= uint32(p-f) {
		C = p
		q = f
		r = z
		goto h
	}
	B = 1
	Fn255(m, c, f, e, B, B)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = Y
	q = Z
	r = X
h:
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, r+q, V, e)
i:
	D = q + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	E = A + -1
	if E != 0 {
		p = C
		f = D
		z = r
		A = E
		goto g
	}
a:
	aa = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto j
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ad = Fn753(m, b+24, b+44)
	a = m.M
	if ad != 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	if t&255 != 3 {
		goto l
	}
	F = base.I32_wrap_i64(int64(uint64(t) >> 32))
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[af].(func(*base.Module, int32))(m, F)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
b:
	m.G0 = b + 64
	return
m:
	ar = m.G1
	as = m.G0
	g = as - 16
	m.G0 = g
	at = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(at+68)<<32 | base.I64_extend_i32_u(g+15)
	au = m.G1
	Fn217(m, au+3861, g, ar+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = m.G1
	ap = m.G0
	d = ap - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	I = m.G2
	K = 32
	J = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(I+28)<<(uint(K)%64) | base.I64_extend_i32_u(d+J)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(I+J)<<(uint(K)%64) | base.I64_extend_i32_u(d)
	aq = m.G1
	Fn217(m, aq+3518, d+16, s+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G1
	Fn217(m, H+211140, 81, H+494080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != k {
		n = k
		goto n
	}
	l = 1
	Fn255(m, c, k, l, l, l)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = T
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 10
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(U)
	o = n + 1
	x = w
	goto f
j:
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai != 0 {
		goto m
	}
	G = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn619(m, l0, aj, ak, c, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != G {
		goto b
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ao)
	goto b
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var X, g, z, Y, b, Z, k, A, aa, c, l, B, C, ab, D, E int32
	var n, o, ac, ad, ae, af, ag, p, ah, F, G, H, f, ai, i, I int32
	var aj, d, q, J, K, ak, L, N, r, s, al, am, an, ao, ap, j int32
	var aq, t, ar, u, O, P, as, e, v, Q, R, at, S, T, w, x int32
	var au, av, aw, ax, ay, y, az, U, V, aA, aB int32
	var h, W int64
	_ = Y
	X = m.G0
	g = X - 32
	m.G0 = g
	h = base.I64_reinterpret_f64(l2)
	W = h & 9218868437227405312
	if h&4503599627370495 != 0 {
		goto g
	}
	if W != 9218868437227405312 {
		goto c
	}
	z = m.G1
	Y = base.B2i32(-1 < h)
	if -1 < h {
		goto h
	}
	b = 9
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) <= uint32(Z-k) {
		p = k
		goto d
	}
	A = 1
	aa = m.G0
	c = aa - 16
	m.G0 = c
	l = b + k
	if uint32(b) <= uint32(l) {
		goto j
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = g + 32
	return
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint32(ar-u) {
		y = u
		goto e
	}
	O = 3
	P = 1
	as = m.G0
	e = as - 16
	m.G0 = e
	v = O + u
	if uint32(O) <= uint32(v) {
		goto l
	}
	Q = 0
	Fn257(m, Q, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = g + 8
	H = Fn820(m, l2, G)
	a = m.M
	f = H - G
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(ai-i) {
		goto m
	}
	I = 1
	aj = m.G0
	d = aj - 16
	m.G0 = d
	q = f + i
	if uint32(f) <= uint32(q) {
		goto n
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if W == 9218868437227405312 {
		goto k
	}
	goto c
d:
	if b == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < h {
		goto p
	}
	F = z + 41899
q:
	base.MemoryCopy(m, ah+p, F, b)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + b
	goto a
h:
	b = 8
	goto i
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ag
	goto d
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	E = C << 1
	if uint32(l) < uint32(E) {
		goto s
	}
	n = l
t:
	if uint32(n) < uint32(D) {
		goto u
	}
	o = n
v:
	Fn259(m, c+4, C, ab, o, A, A)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac != 1 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = E
	goto t
u:
	o = D
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = af
	m.G0 = c + 16
	goto r
p:
	F = z + 41908
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t + f
	goto a
f:
	if f == 0 {
		t = j
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, aq+j, g+8, f)
	t = j
	goto b
m:
	if H == g+8 {
		t = i
		goto b
	}
	j = i
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = ap
	goto f
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = 8
	N = K << 1
	if uint32(q) < uint32(N) {
		goto y
	}
	r = q
z:
	if uint32(r) < uint32(L) {
		goto A
	}
	s = r
B:
	Fn259(m, d+4, K, ak, s, I, I)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r = N
	goto z
A:
	s = L
	goto B
C:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao
	m.G0 = d + 16
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y + 3
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = az + y
	V = m.G1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(aB)
	goto a
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = ay
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = 8
	T = R << 1
	if uint32(v) < uint32(T) {
		goto E
	}
	w = v
F:
	if uint32(w) < uint32(S) {
		goto G
	}
	x = w
H:
	Fn259(m, e+4, R, at, x, P, P)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au != 1 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	w = T
	goto F
G:
	x = S
	goto H
I:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax
	m.G0 = e + 16
	goto D
}
func Fn778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, q, r, E, c, F, s, k, G, H, h, p, e, I, J int32
	var t, l, n, g, f, K, L, u, v, N, w, i, O, x, y, P int32
	var Q, z, R, d, S, A, T, U, V, W, X, j, o, B int32
	var C, Y int64
	D = m.G0
	b = D - 64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch E + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(F)
	if c == 0 {
		goto h
	}
	Fn779(m, r, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto i
	}
	t = c + 4
j:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(g) < uint32(f) {
		goto a
	}
	if uint32(l) < uint32(g) {
		goto a
	}
	if f == l {
		goto c
	}
	if f == 0 {
		goto k
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(n+f))))
	if K <= -65 {
		goto a
	}
k:
	if g == l {
		goto c
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(n+g))))
	if L <= -65 {
		goto a
	}
c:
	u = g - f
	v = n + f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if w != 1 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O != 47 {
		goto d
	}
	if uint32(i) < uint32(k) {
		goto m
	}
	x = i + 1
	if uint32(x) <= uint32(k+s) {
		goto n
	}
m:
	y = m.G1
	Fn217(m, y+54202, 279, y+499824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G0
	j = X - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 24
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o + 493632
	B = o + 493600
	Fn781(m, 0, j+8, B, j+12, B, o+54146, 113, o+499808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 64
	return
g:
	Fn779(m, r, q)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	A = i - k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + (A ^ -1)
	T = m.G2
	C = base.I64_extend_i32_u(T+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C | base.I64_extend_i32_u(b+32)
	U = m.G1
	Fn214(m, b+12, U+300, b+48)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	Y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	W = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	goto e
f:
	z = m.G1
	R = m.G0
	d = R - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + 204326
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z + 525852
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = m.G1
	Q = m.G1
	Fn296(m, Q+76155, 43, P+525460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = m.G1
	Fn258(m, n, l, f, g, N+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		t = c + 12
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e == 0 {
		goto b
	}
	if uint32(e) < uint32(h) {
		goto o
	}
	if h == e {
		goto b
	}
p:
	J = m.G1
	Fn258(m, p, h, e, h, J+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = h - e
	v = p + e
	goto l
o:
	I = int32(*(*int8)(unsafe.Add(a, uint32(p+e))))
	if I < -64 {
		goto p
	}
	goto b
	goto b
}
func Fn826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, k, K, al, am, f, L, i, an, ao, l, ap, aq, ar, c int32
	var n, N, g, O, as, P, Q, at, o, p, R, au, av, q, S, aw int32
	var ax, r, s, ay, T, az, t, U, aA, aB, aC, u, v, aD, V, aE int32
	var w, W, aF, aG, x, aH, aI, aJ, aK, aL, y, aM, X, j, aN, d int32
	var z, Y, h, Z, aO, aa, ab, aP, A, B, ac, aQ, aR, C, ad, aS int32
	var aT, D, E, aU, ae, aV, F, af, aW, aX, aY, G, H, aZ, ag, a0 int32
	var I, ah, a1, a2, J, a3, a4, a5, a6, a7, ai, aj, a8, a9, ba, bb int32
	var bc, bd, be, e int32
	var bf int64
	ak = m.G0
	b = ak - 48
	m.G0 = b
	k = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if al != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 1
	am = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(L)+12))
	an = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, am+473920, 4)
	a = m.M
	if an != 0 {
		e = k
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ao&128 != 0 {
		goto e
	}
	l = 1
	ap = m.G1
	aq = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, ap+75101, l)
	a = m.M
	if aq != 0 {
		e = l
		goto a
	}
	ar = m.G0
	c = ar - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N&33554432 != 0 {
		goto f
	}
	if N&67108864 != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(g) < 10 {
		o = 3
		p = g
		goto h
	}
	O = 1
	as = m.G1
	P = 100
	Q = base.I32_div_u_s(g, P)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as+489720+(g-Q*P)&255<<(uint(O)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(at)
	o = O
	p = Q
h:
	if g == 0 {
		goto i
	}
	if p == 0 {
		q = o
		goto j
	}
i:
	R = o + -1
	au = m.G1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+489720+p<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+R))) = uint8(av)
	q = R
j:
	S = 1
	aw = Fn786(m, l1, S, S, 0, c+11+q, q^3)
	a = m.M
	x = aw
b:
	m.G0 = c + 16
	if x != 0 {
		e = l
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	ai = aJ
	aj = aH
k:
	a8 = m.G1
	a9 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, aj, a8+209096, 1)
	a = m.M
	e = a9
a:
	m.G0 = b + 48
	return e
d:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, bb, ba+473916, 4)
	a = m.M
	e = be
	goto a
e:
	aK = m.G1
	aL = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, aK+75102, 2)
	a = m.M
	if aL != 0 {
		e = k
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 521756
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	X = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + X
	j = b + 32
	aN = m.G0
	d = aN - X
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Y&33554432 != 0 {
		goto l
	}
	if Y&67108864 != 0 {
		goto m
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(h) < 10 {
		A = 3
		B = h
		goto n
	}
	Z = 1
	aO = m.G1
	aa = 100
	ab = base.I32_div_u_s(h, aa)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+489720+(h-ab*aa)&255<<(uint(Z)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aP)
	A = Z
	B = ab
n:
	if h == 0 {
		goto o
	}
	if B == 0 {
		C = A
		goto p
	}
o:
	ac = A + -1
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+489720+B<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ac))) = uint8(aR)
	C = ac
p:
	ad = 1
	aS = Fn786(m, j, ad, ad, 0, d+11+C, C^3)
	a = m.M
	J = aS
c:
	m.G0 = d + 16
	if J != 0 {
		e = y
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, a3+75099, 2)
	a = m.M
	if a7 != 0 {
		e = y
		goto a
	}
	ai = i
	aj = f
	goto k
g:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = 3
	v = aC
q:
	aD = m.G1
	V = 15
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+85823+v&V))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+u+-2))) = uint8(aE)
	w = u + -1
	W = int32(uint32(v)>>4) & V
	if W != 0 {
		u = w
		v = W
		goto q
	}
	aF = m.G1
	aG = Fn786(m, l1, 1, aF+476257, 2, c+14+w+-1, 3-w)
	a = m.M
	x = aG
	goto b
f:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = 3
	s = ax
r:
	ay = m.G1
	T = 15
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+477012+s&T))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+r+-2))) = uint8(az)
	t = r + -1
	U = int32(uint32(s)>>4) & T
	if U != 0 {
		r = t
		s = U
		goto r
	}
	aA = m.G1
	aB = Fn786(m, l1, 1, aA+476257, 2, c+9+t+-1, 3-t)
	a = m.M
	x = aB
	goto b
m:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	G = 3
	H = aY
s:
	aZ = m.G1
	ag = 15
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85823+H&ag))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+G+-2))) = uint8(a0)
	I = G + -1
	ah = int32(uint32(H)>>4) & ag
	if ah != 0 {
		G = I
		H = ah
		goto s
	}
	a1 = m.G1
	a2 = Fn786(m, j, 1, a1+476257, 2, d+14+I+-1, 3-I)
	a = m.M
	J = a2
	goto c
l:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	D = 3
	E = aT
t:
	aU = m.G1
	ae = 15
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+477012+E&ae))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+D+-2))) = uint8(aV)
	F = D + -1
	af = int32(uint32(E)>>4) & ae
	if af != 0 {
		D = F
		E = af
		goto t
	}
	aW = m.G1
	aX = Fn786(m, j, 1, aW+476257, 2, d+9+F+-1, 3-F)
	a = m.M
	J = aX
	goto c
}
func Fn827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, d, p, c, q, A, r, s, B, e, f, t, C, D, g int32
	var u, E, F, h, i, G, v, H, j, w, I, J, K, k, l, L int32
	var x, N, n, y, O, P, o int32
	z = m.G0
	b = z - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&33554432 != 0 {
		goto b
	}
	if p&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) < 10 {
		e = 3
		f = c
		goto d
	}
	q = 1
	A = m.G1
	r = 100
	s = base.I32_div_u_s(c, r)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+489720+(c-s*r)&255<<(uint(q)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(B)
	e = q
	f = s
d:
	if c == 0 {
		goto e
	}
	if f == 0 {
		g = e
		goto f
	}
e:
	t = e + -1
	C = m.G1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+489720+f<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+11+t))) = uint8(D)
	g = t
f:
	u = 1
	E = Fn786(m, l1, u, u, 0, b+11+g, g^3)
	a = m.M
	o = E
a:
	m.G0 = b + 16
	return o
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = 3
	l = K
g:
	L = m.G1
	x = 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+85823+l&x))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+k+-2))) = uint8(N)
	n = k + -1
	y = int32(uint32(l)>>4) & x
	if y != 0 {
		k = n
		l = y
		goto g
	}
	O = m.G1
	P = Fn786(m, l1, 1, O+476257, 2, b+14+n+-1, 3-n)
	a = m.M
	o = P
	goto a
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = 3
	i = F
h:
	G = m.G1
	v = 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+477012+i&v))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+h+-2))) = uint8(H)
	j = h + -1
	w = int32(uint32(i)>>4) & v
	if w != 0 {
		h = j
		i = w
		goto h
	}
	I = m.G1
	J = Fn786(m, l1, 1, I+476257, 2, b+9+j+-1, 3-j)
	a = m.M
	o = J
	goto a
}
func Fn837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, f, d, h, e, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, g, A, B, C, D, E, F, G, H, I int32
	var J, K, L, b int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, j+66988, 21)
	a = m.M
	if k != 0 {
		b = f
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if l&128 != 0 {
			y = m.G1
			z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75096, 3)
			a = m.M
			if z != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				A = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				B = Fn838(m, c, A+479834, 7)
				a = m.M
				if B != 0 {
					b = g
				} else {
					C = m.G1
					D = Fn838(m, c, C+209296, 2)
					a = m.M
					if D != 0 {
						b = g
					} else {
						E = m.G1
						F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						H = Fn783(m, F, G, c, E+521756)
						a = m.M
						if H != 0 {
							b = g
						} else {
							I = m.G1
							J = Fn838(m, c, I+75099, 2)
							a = m.M
							if J != 0 {
								b = 1
							} else {
								K = m.G1
								L = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, K+208578, 1)
								a = m.M
								b = L
							}
						}
					}
				}
			}
		} else {
			n = m.G1
			o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+75093, 3)
			a = m.M
			if o != 0 {
				b = f
			} else {
				p = m.G1
				q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+479834, 7)
				a = m.M
				if q != 0 {
					b = f
				} else {
					r = m.G1
					s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+209296, 2)
					a = m.M
					if s != 0 {
						b = f
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						v = Fn783(m, t, u, d, h)
						a = m.M
						if v != 0 {
							b = f
						} else {
							w = m.G1
							x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75274, 2)
							a = m.M
							b = x
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, J, n, d, o, p, K, q, e, f, r, g, h, s, t int32
	var u, i, v, w, j, x, y, z, A, B, C, D, L, E, N, O int32
	var k int32
	var F, P, l, Q, G, H, c int64
	I = m.G0
	b = I - 32
	m.G0 = b
	J = m.G1
	n = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	K = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, J+476292, n)
	a = m.M
	if K != 0 {
		k = n
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 8
	r = m.G2
	F = 32
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + f
	s = q
	l = (P ^ -1) & -9187201950435737472
	t = 1
c:
	if l != 0 {
		j = g
		x = h
		c = l
		goto d
	}
	u = g
	i = h
e:
	v = i + 8
	w = u + -96
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	G = -9187201950435737472
	H = Q & G
	if H == G {
		u = w
		i = v
		goto e
	}
	j = w
	x = v
	c = H ^ -9187201950435737472
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + (y-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*12 + -8
	z = 1
	A = t & z
	if A != 0 {
		goto f
	}
	B = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = m.G1
	if A != 0 {
		goto h
	}
	D = C + 208540
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(r+83)<<(uint(F)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(r+f)<<(uint(F)%64) | base.I64_extend_i32_u(b+f)
	L = Fn421(m, d, o, C+300, b+16)
	a = m.M
	if L != 0 {
		k = z
		goto a
	}
	E = s + -1
	if E != 0 {
		g = j
		h = x
		s = E
		l = (c + -1) & c
		t = 0
		goto c
	}
b:
	N = m.G1
	O = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, N+476293, 1)
	a = m.M
	k = O
a:
	m.G0 = b + 32
	return k
f:
	B = y
	goto g
h:
	D = 1
	goto i
}
func Fn903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, i, P, C, Q, f, D, g, R, S, j, T, U, V, d int32
	var k, E, W, X, l, n, Y, Z, o, F, aa, ab, ac, p, q, ad int32
	var ae, r, G, af, ag, s, ah, ai, aj, ak, al, t, am, H, h, an int32
	var e, u, I, ao, ap, v, w, aq, ar, x, J, as, at, au, y, z int32
	var av, aw, A, K, ax, ay, B, az, aA, aB, aC, aD, L, N, aE, aF int32
	var aG, aH, aI, aJ, aK, c int32
	var aL int64
	O = m.G0
	b = O - 48
	m.G0 = b
	i = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != i {
		goto d
	}
	C = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + C
	Q = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(D)+12))
	R = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, Q+473920, C)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if S&128 != 0 {
		goto e
	}
	j = 1
	T = m.G1
	U = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, T+75101, j)
	a = m.M
	if U != 0 {
		c = j
		goto a
	}
	V = m.G0
	d = V - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto f
	}
	if E&67108864 != 0 {
		goto g
	}
	W = Fn521(m, k, l1)
	a = m.M
	s = W
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	L = aj
	N = ah
h:
	aE = m.G1
	aF = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, N, aE+209096, 1)
	a = m.M
	c = aF
a:
	m.G0 = b + 48
	return c
d:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+473916, 4)
	a = m.M
	c = aK
	goto a
e:
	ak = m.G1
	al = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, ak+75102, 2)
	a = m.M
	if al != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 521756
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	h = b + 32
	an = m.G0
	e = an - H
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if I&33554432 != 0 {
		goto i
	}
	if I&67108864 != 0 {
		goto j
	}
	ao = Fn521(m, u, h)
	a = m.M
	B = ao
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, az+75099, 2)
	a = m.M
	if aD != 0 {
		c = t
		goto a
	}
	L = g
	N = f
	goto h
g:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = ac
k:
	ad = m.G1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+85823+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(ae)
	r = p + -1
	G = int32(uint32(q) >> 4)
	if G != 0 {
		p = r
		q = G
		goto k
	}
	af = m.G1
	ag = Fn786(m, l1, 1, af+476257, 2, d+8+r+-1, 9-r)
	a = m.M
	s = ag
	goto b
f:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = X
l:
	Y = m.G1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+477012+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(Z)
	o = l + -1
	F = int32(uint32(n) >> 4)
	if F != 0 {
		l = o
		n = F
		goto l
	}
	aa = m.G1
	ab = Fn786(m, l1, 1, aa+476257, 2, d+8+o+-1, 9-o)
	a = m.M
	s = ab
	goto b
j:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = au
m:
	av = m.G1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+85823+z&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(aw)
	A = y + -1
	K = int32(uint32(z) >> 4)
	if K != 0 {
		y = A
		z = K
		goto m
	}
	ax = m.G1
	ay = Fn786(m, h, 1, ax+476257, 2, e+8+A+-1, 9-A)
	a = m.M
	B = ay
	goto c
i:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = ap
n:
	aq = m.G1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+477012+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(ar)
	x = v + -1
	J = int32(uint32(w) >> 4)
	if J != 0 {
		v = x
		w = J
		goto n
	}
	as = m.G1
	at = Fn786(m, h, 1, as+476257, 2, e+8+x+-1, 9-x)
	a = m.M
	B = at
	goto c
}
func Fn952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, p, i, d, j, e, q, r, f, s, t, u, v int32
	var w, x, y, z, g, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+473920, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	f = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75101, f)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = Fn922(m, b+12, l1)
	a = m.M
	if u != 0 {
		c = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209096, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 48
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+473916, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75102, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 521756
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	B = Fn922(m, b+12, b+32)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75099, 2)
	a = m.M
	if G != 0 {
		c = g
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, b, o, p, E, e, f, F, G, H, q, g, h, r, s int32
	var i, t, u, j, v, w, x, I, y, J, K, L, z, N, O, P int32
	var Q, k, A, R, c, S int32
	var T, l, U, B, C, d int64
	_ = I
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	E = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+76201, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if p == n {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	r = p
	l = (T ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		v = h
		d = l
		goto e
	}
	s = g
	i = h
f:
	t = i + 8
	u = s + -128
	U = *(*int64)(unsafe.Add(a, uint32(i)))
	B = -9187201950435737472
	C = U & B
	if C == B {
		s = u
		i = t
		goto f
	}
	j = u
	v = t
	d = C ^ -9187201950435737472
e:
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -4
	x = m.G2
	I = Fn956(m, b, b+8, x+93, b+12, x+112)
	a = m.M
	y = r + -1
	if y != 0 {
		g = j
		h = v
		r = y
		l = (d + -1) & d
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	A = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 75105
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if K == 1 {
		goto g
	}
	L = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	O = *(*int32)(unsafe.Add(a, uint32(z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+208578, 1)
	a = m.M
	k = Q
	goto b
c:
	if q != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, c, v, e, i, w, j, k, l, d, x, f, y, z, A, B int32
	var C, g, n, D, o, b, E, h, p, q, r, s, F int32
	var G, H, I, J, K, L, N, O, t int64
	u = m.G0
	c = u - 48
	m.G0 = c
	v = m.G1
	e = m.Env.PyUnicode_FromStringAndSize(m, v+51331, int32(13))
	a = m.M
	if e == 0 {
		goto d
	}
	if l2 != 1 {
		goto e
	}
	i = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l3))
	a = m.M
	if i != 0 {
		d = i
		goto a
	}
	w = m.G1
	Fn167(m, w+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G1
	Fn167(m, F+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.Env.PyDict_SetItem(m, l1, e, d)
	a = m.M
	if -1 < x {
		t = 0
		goto g
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto h
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if A == 2 {
		goto i
	}
	Fn187(m, c+47)
	a = m.M
i:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if z == C {
		goto f
	}
	g = c + 8
	n = 0
	D = m.G0
	o = 48
	b = D - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(E)
	Fn3039(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + o
j:
	h = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	t = 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	m.G0 = c + 48
	return
e:
	j = m.G15
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
		d = j
		goto a
	}
	l = m.G15
	*(*int32)(unsafe.Add(a, uint32(l))) = k + 1
	d = l
	goto a
h:
	Fn189(m, c+8)
	a = m.M
	goto j
}
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, c, w, e, k, i, l, j, n, d, x, f, y, z, A, B int32
	var C, g, o, D, p, b, E, h, q, r, s, t, F int32
	var G, H, I, J, K, L, N, O, u int64
	v = m.G0
	c = v - 48
	m.G0 = c
	w = m.G1
	e = m.Env.PyUnicode_FromStringAndSize(m, w+461482, int32(5))
	a = m.M
	if e == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < 1073741824 {
		j = l2
		n = k
		goto a
	}
	d = l2
b:
	x = m.Env.PyDict_SetItem(m, l1, e, d)
	a = m.M
	if -1 < x {
		u = 0
		goto g
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto h
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if A == 2 {
		goto i
	}
	Fn187(m, c+47)
	a = m.M
i:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if z == C {
		goto j
	}
	g = c + 8
	o = 0
	D = m.G0
	p = 48
	b = D - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(E)
	Fn3039(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + p
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
k:
	h = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	u = 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	m.G0 = c + 48
	return
j:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = m.G1
	Fn167(m, F+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 1
	d = j
	goto b
f:
	i = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		d = i
		goto b
	}
	j = i
	n = l
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn189(m, c+8)
	a = m.M
	goto k
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, b, r, i, d, s, e, t, u, v, w, x, f, j, y int32
	var k, c, z, g, A, l, B, C, n, o, p int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	h = 0
	q = m.G0
	b = q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, r, b+8)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn431(m, b+8, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Q
	n = 0
	goto e
c:
	A = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(A+123)<<32 | base.I64_extend_i32_u(b+4)
	l = 8
	B = m.G1
	Fn1055(m, l0+l, B+3861, b+l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	if v == 2 {
		goto h
	}
	Fn187(m, b+95)
	a = m.M
h:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if u == x {
		goto f
	}
	f = b + 56
	j = 0
	y = m.G0
	k = 48
	c = y - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(z)
	Fn3039(m, c+36, c+47)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = K
	m.G0 = c + k
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 56
	L = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	goto a
g:
	Fn189(m, b+56)
	a = m.M
	goto i
}
func Fn1150(m *base.Module, l0 int32) {
	a := m.M
	var r, b, e, h, s, t, u, i, j, v, c, f, k, w, x, y int32
	var l, n, z, d, g, o, A, B, C, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto e
	}
	m.T0[h].(func(*base.Module, int32))(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto g
	}
	m.T0[k].(func(*base.Module, int32))(m, f)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		goto b
	}
	m.Env.Free(m, f)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if g == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto i
	}
	m.T0[o].(func(*base.Module, int32))(m, g)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 0 {
		goto c
	}
	m.Env.Free(m, g)
	a = m.M
	return
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if !(0 < u) {
		Fn224(m, b)
		a = m.M
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
f:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if !(0 < y) {
		Fn224(m, c)
		a = m.M
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
c:
	return
h:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if !(0 < C) {
		Fn224(m, d)
		a = m.M
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, y, l, d, z, A, n, B, e, C, b, D, o, p, i, q int32
	var E, f, r, F, c, g, s, t, u, v, w, x, G, h, H, j int32
	var I int32
	k = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = l
f:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if A != z+136 {
		goto g
	}
	n = d
h:
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if e != 0 {
		goto i
	}
	o = 0
	p = B + 136
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if o != 0 {
		f = i
		goto b
	}
	if i == 0 {
		q = p
		goto c
	}
	f = i
b:
	if f != 0 {
		j = f
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = F
k:
	if c != -1 {
		goto l
	}
	j = 0
d:
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0]))) = y
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if r != 0 {
		d = r
		goto f
	}
	goto e
c:
	E = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = E
	goto b
m:
	if b == 0 {
		goto e
	}
	q = b
	goto c
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if D&2 != 0 {
		goto m
	}
	o = base.B2i32(b == 0)
	p = b
	goto j
i:
	C = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == C+136 {
		n = e
		goto h
	}
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		goto p
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		h = u
		goto a
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if v == 0 {
		goto q
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		h = w
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto r
	}
	h = 0
a:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = H + -1
	j = h
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == c {
		goto s
	}
	s = g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = s
	if g != c {
		c = g
		goto k
	}
	goto o
s:
	s = c + 1
	goto t
r:
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	h = G
	goto a
}
func Fn1192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, d, e, y, l, f, n, o, z, A, g, B, p, C int32
	var q, h, r, i, s, j, D, k, E, c, t, u, F int32
	var G, H, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = x
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	if y == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 1073741824 {
		i = f
		s = n
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = D + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	j = i
	goto b
g:
	h = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		j = h
		goto b
	}
	i = h
	s = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	z = Fn436(m, b+28, o+206318, 24)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto h
e:
	l = d + 1
	goto f
}
func Fn1193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, d, e, y, l, f, n, o, z, A, g, B, p, C int32
	var q, h, r, i, s, j, D, k, E, c, t, u, F int32
	var G, H, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = x
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	if y == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 1073741824 {
		i = f
		s = n
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = D + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	j = i
	goto b
g:
	h = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		j = h
		goto b
	}
	i = h
	s = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	z = Fn436(m, b+28, o+206318, 24)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto h
e:
	l = d + 1
	goto f
}
func Fn1194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, d, e, y, l, f, n, o, z, A, g, B, p, C int32
	var q, h, r, i, s, j, D, k, E, c, t, u, F int32
	var G, H, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = x
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	if y == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 1073741824 {
		i = f
		s = n
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = D + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	j = i
	goto b
g:
	h = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		j = h
		goto b
	}
	i = h
	s = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	z = Fn436(m, b+28, o+206318, 24)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto h
e:
	l = d + 1
	goto f
}
func Fn1196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, d, e, z, l, n, A, B, f, o, p, C, D, g int32
	var E, q, F, r, h, s, i, t, j, G, k, H, c, u, v, I int32
	var J, K, w int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = y
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	z = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	if z == 0 {
		d = e
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if n == 2 {
		goto g
	}
	A = m.G31
	B = m.G19
	if n&1 != 0 {
		goto h
	}
	f = A
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o < 1073741824 {
		i = f
		t = o
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	G = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = G + -1
j:
	m.G0 = b + 48
	return
k:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = m.G1
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	u = m.G2
	w = 32
	v = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(u+28)<<(uint(w)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(u+v)<<(uint(w)%64) | base.I64_extend_i32_u(c)
	I = m.G1
	Fn217(m, I+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	j = i
	goto b
g:
	h = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		j = h
		goto b
	}
	i = h
	t = s
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	C = Fn436(m, b+28, p+206318, 24)
	a = m.M
	if C != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto j
e:
	l = d + 1
	goto f
h:
	f = B
	goto i
}
func Fn1203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, d, e, z, l, n, A, B, f, o, p, C, D, g int32
	var E, q, F, r, h, s, i, t, j, G, k, H, c, u, v, I int32
	var J, K, w int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = y
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	z = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	if z == 0 {
		d = e
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+51)))
	if n == 2 {
		goto g
	}
	A = m.G31
	B = m.G19
	if n&1 != 0 {
		goto h
	}
	f = A
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o < 1073741824 {
		i = f
		t = o
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	G = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = G + -1
j:
	m.G0 = b + 48
	return
k:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = m.G1
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	u = m.G2
	w = 32
	v = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(u+28)<<(uint(w)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(u+v)<<(uint(w)%64) | base.I64_extend_i32_u(c)
	I = m.G1
	Fn217(m, I+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	j = i
	goto b
g:
	h = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		j = h
		goto b
	}
	i = h
	t = s
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	C = Fn436(m, b+28, p+206318, 24)
	a = m.M
	if C != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto j
e:
	l = d + 1
	goto f
h:
	f = B
	goto i
}
func Fn1227(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var X, g, z, Y, b, Z, k, A, aa, c, l, B, C, ab, D, E int32
	var n, o, ac, ad, ae, af, ag, p, ah, F, G, H, f, ai, i, I int32
	var aj, d, q, J, K, ak, L, N, r, s, al, am, an, ao, ap, j int32
	var aq, t, ar, u, O, P, as, e, v, Q, R, at, S, T, w, x int32
	var au, av, aw, ax, ay, y, az, U, V, aA, aB int32
	var h, W int64
	_ = Y
	X = m.G0
	g = X - 32
	m.G0 = g
	h = base.I64_reinterpret_f64(l2)
	W = h & 9218868437227405312
	if h&4503599627370495 != 0 {
		goto g
	}
	if W != 9218868437227405312 {
		goto c
	}
	z = m.G1
	Y = base.B2i32(-1 < h)
	if -1 < h {
		goto h
	}
	b = 9
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) <= uint32(Z-k) {
		p = k
		goto d
	}
	A = 1
	aa = m.G0
	c = aa - 16
	m.G0 = c
	l = b + k
	if uint32(b) <= uint32(l) {
		goto j
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = g + 32
	return
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 < uint32(ar-u) {
		y = u
		goto e
	}
	O = 3
	P = 1
	as = m.G0
	e = as - 16
	m.G0 = e
	v = O + u
	if uint32(O) <= uint32(v) {
		goto l
	}
	Q = 0
	Fn257(m, Q, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = g + 8
	H = Fn820(m, l2, G)
	a = m.M
	f = H - G
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(ai-i) {
		goto m
	}
	I = 1
	aj = m.G0
	d = aj - 16
	m.G0 = d
	q = f + i
	if uint32(f) <= uint32(q) {
		goto n
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if W == 9218868437227405312 {
		goto k
	}
	goto c
d:
	if b == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < h {
		goto p
	}
	F = z + 41899
q:
	base.MemoryCopy(m, ah+p, F, b)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + b
	goto a
h:
	b = 8
	goto i
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ag
	goto d
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	E = C << 1
	if uint32(l) < uint32(E) {
		goto s
	}
	n = l
t:
	if uint32(n) < uint32(D) {
		goto u
	}
	o = n
v:
	Fn259(m, c+4, C, ab, o, A, A)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac != 1 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = E
	goto t
u:
	o = D
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = af
	m.G0 = c + 16
	goto r
p:
	F = z + 41908
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t + f
	goto a
f:
	if f == 0 {
		t = j
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, aq+j, g+8, f)
	t = j
	goto b
m:
	if H == g+8 {
		t = i
		goto b
	}
	j = i
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = ap
	goto f
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = 8
	N = K << 1
	if uint32(q) < uint32(N) {
		goto y
	}
	r = q
z:
	if uint32(r) < uint32(L) {
		goto A
	}
	s = r
B:
	Fn259(m, d+4, K, ak, s, I, I)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r = N
	goto z
A:
	s = L
	goto B
C:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao
	m.G0 = d + 16
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y + 3
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = az + y
	V = m.G1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(aB)
	goto a
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = ay
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = 8
	T = R << 1
	if uint32(v) < uint32(T) {
		goto E
	}
	w = v
F:
	if uint32(w) < uint32(S) {
		goto G
	}
	x = w
H:
	Fn259(m, e+4, R, at, x, P, P)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au != 1 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	w = T
	goto F
G:
	x = S
	goto H
I:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax
	m.G0 = e + 16
	goto D
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, F, s, G, c, H, I, h, f, J, d, i, t int32
	var u, K, v, w, j, k, L, N, O, P, Q, l, R, S, T, U int32
	var V, n, g, W, e, o, x, y, X, z, A, p, q, Y, Z, aa int32
	var ab, ac, r, ad, ae, af, ag, B int32
	var ah, ai, aj, ak, al int64
	C = m.G0
	b = C - 80
	m.G0 = b
	Fn769(m, b+8, l3, l2, l6)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != 1 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn623(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
h:
	B = m.G1
	Fn217(m, B+211140, 81, B+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 1 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if H == 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != h {
		l = h
		goto c
	}
	f = 1
	J = m.G0
	d = J - 16
	m.G0 = d
	i = f + h
	if uint32(f) <= uint32(i) {
		goto i
	}
	t = 0
	Fn257(m, t, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(T)
	Fn673(m, b+8, c, s, F)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != n {
		r = n
		goto e
	}
	g = 1
	W = m.G0
	e = W - 16
	m.G0 = e
	o = g + n
	if uint32(g) <= uint32(o) {
		goto j
	}
	x = 0
	Fn257(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 44
	*(*uint8)(unsafe.Add(a, uint32(R+l))) = uint8(S)
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = Q
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 8
	w = u << 1
	if uint32(i) < uint32(w) {
		goto l
	}
	j = i
m:
	if uint32(j) < uint32(v) {
		goto n
	}
	k = j
o:
	Fn259(m, d+4, u, K, k, f, f)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L != 1 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = w
	goto m
n:
	k = v
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	m.G0 = d + 16
	goto k
f:
	if 4294967293 < uint32(G+-1) {
		goto a
	}
	m.Env.Free(m, s)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = 58
	*(*uint8)(unsafe.Add(a, uint32(ad+r))) = uint8(ae)
	Fn617(m, b+8, l5, l4, c, l6)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == -1 {
		goto q
	}
	goto d
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = ac
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(o) < uint32(A) {
		goto s
	}
	p = o
t:
	if uint32(p) < uint32(z) {
		goto u
	}
	q = p
v:
	Fn259(m, e+4, y, X, q, g, g)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y != 1 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = A
	goto t
u:
	q = z
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	m.G0 = e + 16
	goto r
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, F, s, G, c, H, I, h, f, J, d, i, t int32
	var u, K, v, w, j, k, L, N, O, P, Q, l, R, S, T, U int32
	var V, n, g, W, e, o, x, y, X, z, A, p, q, Y, Z, aa int32
	var ab, ac, r, ad, ae, af, ag, B int32
	var ah, ai, aj, ak, al int64
	C = m.G0
	b = C - 80
	m.G0 = b
	Fn769(m, b+8, l3, l2, l6)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != 1 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn623(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
h:
	B = m.G1
	Fn217(m, B+211140, 81, B+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 1 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if H == 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != h {
		l = h
		goto c
	}
	f = 1
	J = m.G0
	d = J - 16
	m.G0 = d
	i = f + h
	if uint32(f) <= uint32(i) {
		goto i
	}
	t = 0
	Fn257(m, t, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(T)
	Fn644(m, b+8, c, s, F)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != n {
		r = n
		goto e
	}
	g = 1
	W = m.G0
	e = W - 16
	m.G0 = e
	o = g + n
	if uint32(g) <= uint32(o) {
		goto j
	}
	x = 0
	Fn257(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 44
	*(*uint8)(unsafe.Add(a, uint32(R+l))) = uint8(S)
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = Q
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 8
	w = u << 1
	if uint32(i) < uint32(w) {
		goto l
	}
	j = i
m:
	if uint32(j) < uint32(v) {
		goto n
	}
	k = j
o:
	Fn259(m, d+4, u, K, k, f, f)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L != 1 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = w
	goto m
n:
	k = v
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	m.G0 = d + 16
	goto k
f:
	if 4294967293 < uint32(G+-1) {
		goto a
	}
	m.Env.Free(m, s)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = 58
	*(*uint8)(unsafe.Add(a, uint32(ad+r))) = uint8(ae)
	Fn615(m, b+8, l5, l4, c, l6)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == -1 {
		goto q
	}
	goto d
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = ac
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(o) < uint32(A) {
		goto s
	}
	p = o
t:
	if uint32(p) < uint32(z) {
		goto u
	}
	q = p
v:
	Fn259(m, e+4, y, X, q, g, g)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y != 1 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = A
	goto t
u:
	q = z
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	m.G0 = e + 16
	goto r
}
func Fn1274(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, a, j, c, g, k, f, e, l, n, o, p, q, r, s, h int32
	var t, u, v, w, x, y, z, d, A, B int32
	i = m.G0
	a = i - 16
	m.G0 = a
	j = m.G1
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j+85737+c&g))))
	*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(k)
	f = int32(uint32(c) >> (uint(g) % 32))
	e = base.I32_clz(f) + -24
	if f != 0 {
		l = m.G1
		n = int32(*(*uint8)(unsafe.Add(b, uint32(l+85737+f&1))))
		*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(n)
		if e != 7 {
			o = m.G1
			p = int32(*(*uint8)(unsafe.Add(b, uint32(o+85737+int32(uint32(c)>>2)&1))))
			*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(p)
			if e != 6 {
				q = m.G1
				r = int32(*(*uint8)(unsafe.Add(b, uint32(q+85737+int32(uint32(c)>>3)&1))))
				*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(r)
				if e != 5 {
					s = m.G1
					h = 4
					t = int32(*(*uint8)(unsafe.Add(b, uint32(s+85737+int32(uint32(c)>>(uint(h)%32))&1))))
					*(*uint8)(unsafe.Add(b, uint32(a)+11)) = uint8(t)
					if e != h {
						u = m.G1
						v = int32(*(*uint8)(unsafe.Add(b, uint32(u+85737+int32(uint32(c)>>5)&1))))
						*(*uint8)(unsafe.Add(b, uint32(a)+10)) = uint8(v)
						if e != 3 {
							w = m.G1
							x = int32(*(*uint8)(unsafe.Add(b, uint32(w+85737+int32(uint32(c)>>6)&1))))
							*(*uint8)(unsafe.Add(b, uint32(a)+9)) = uint8(x)
							if e != 2 {
								y = m.G1
								z = int32(*(*uint8)(unsafe.Add(b, uint32(y+85737+int32(uint32(c)>>7)))))
								*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(z)
								d = a + 8
							} else {
								d = a + 9
							}
						} else {
							d = a + 10
						}
					} else {
						d = a + 11
					}
				} else {
					d = a + 12
				}
			} else {
				d = a + 13
			}
		} else {
			d = a + 14
		}
	} else {
		d = a + 15
	}
	A = m.G1
	B = Fn786(m, l1, 1, A+85739, 2, d, (9-e)&255)
	b = m.M
	m.G0 = a + 16
	return B
}
func Fn1292(m *base.Module, l0 int32) {
	a := m.M
	var w, e, h, x, y, z, d, A, i, j, B, k, C, c, l, n int32
	var o, D, p, E, q, F, r, G, H, f, I, s, g, t, J, u int32
	var K, b, L, v, N int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	if e <= -1 {
		H = m.G0
		f = H - 16
		m.G0 = f
		if e != -1 {
			t = m.G1
			Fn217(m, t+205296, 125, t+525932)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			I = m.G2
			s = 8
			g = m.G1
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(I+s)<<32 | base.I64_extend_i32_u(g+525684)
			Fn217(m, g+3861, f+s, g+525916)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		h = m.G1
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = e + 1
		x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[1]))))
		if x == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn979(m, l0+8)
		a = m.M
		y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if y == -1 {
		} else {
			Fn980(m, l0+52)
			a = m.M
		}
		z = m.G1
		d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
		if 0 < A {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		} else {
			Fn224(m, d)
			a = m.M
		}
		B = m.G8
		k = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < k {
		} else {
			C = m.G8
			*(*int32)(unsafe.Add(a, uint32(C))) = k + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			J = m.G1
			Fn167(m, J+525396)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if l == 0 {
				u = m.G1
				K = m.G0
				b = K - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = u + 205917
				L = m.G2
				v = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(L+v)<<32 | base.I64_extend_i32_u(b)
				N = m.G1
				Fn217(m, N+3861, b+v, u+526156)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[l].(func(*base.Module, int32))(m, l0)
				a = m.M
				n = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < n {
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = o
					if o != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
				D = m.G8
				p = *(*int32)(unsafe.Add(a, uint32(D)))
				if 1073741823 < p {
				} else {
					E = m.G8
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(E))) = q
					if q != 0 {
					} else {
						F = m.G8
						m.Env.X_Py_Dealloc(m, F)
						a = m.M
					}
				}
				r = m.G1
				G = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
				*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0]))) = G + -1
				return
			}
		}
	}
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, f, L, b, N, O, j, g, P, c, k, v, w, Q, x, y int32
	var l, n, R, S, T, U, V, o, W, X, Y, Z, aa, p, h, ab int32
	var d, q, z, A, ac, B, C, r, s, ad, ae, af, ag, ah, t, ai int32
	var aj, ak, al, D, u, am, e, E, an, F, ao, G, H, I, ap, aq int32
	var ar, J, as, at, i, au, av int32
	K = m.G0
	f = K - 16
	m.G0 = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L == 1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if N == 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != j {
		o = j
		goto b
	}
	g = 1
	P = m.G0
	c = P - 16
	m.G0 = c
	k = g + j
	if uint32(g) <= uint32(k) {
		goto g
	}
	v = 0
	Fn257(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G1
	at = m.G0
	i = at - 16
	m.G0 = i
	au = m.G2
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(au+68)<<32 | base.I64_extend_i32_u(i+15)
	av = m.G1
	Fn217(m, av+3861, i, as+494304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = m.G1
	Fn217(m, J+211140, 81, J+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(Y)
	Fn644(m, l0, b, l2, l3)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != -1 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa != p {
		t = p
		goto d
	}
	h = 1
	ab = m.G0
	d = ab - 16
	m.G0 = d
	q = h + p
	if uint32(h) <= uint32(q) {
		goto i
	}
	z = 0
	Fn257(m, z, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = 44
	*(*uint8)(unsafe.Add(a, uint32(W+o))) = uint8(X)
	goto a
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = V
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = 8
	y = w << 1
	if uint32(k) < uint32(y) {
		goto k
	}
	l = k
l:
	if uint32(l) < uint32(x) {
		goto m
	}
	n = l
n:
	Fn259(m, c+4, w, Q, n, g, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R != 1 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, S, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = y
	goto l
m:
	n = x
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	m.G0 = c + 16
	goto j
c:
	m.G0 = f + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = 58
	*(*uint8)(unsafe.Add(a, uint32(ai+t))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ak != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = -1
	al = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int32)(unsafe.Add(a, uint32(al)+180))
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(am)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	an = Fn314(m, D, u, f+12)
	a = m.M
	F = an & 255
	if F != 39 {
		G = F
		goto q
	}
	ao = Fn315(m, D, u)
	a = m.M
	G = ao & 255
q:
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
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn632(m, l0, G, ap, b, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ar + 1
	goto c
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = ah
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 8
	C = A << 1
	if uint32(q) < uint32(C) {
		goto s
	}
	r = q
t:
	if uint32(r) < uint32(B) {
		goto u
	}
	s = r
v:
	Fn259(m, d+4, A, ac, s, h, h)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad != 1 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ae, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = C
	goto t
u:
	s = B
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	m.G0 = d + 16
	goto r
}
func Fn1338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, d, i, j, B, C, k, l, n, o, e, p, q, r, s int32
	var f, t, u, D, g, E, c, v, w, F, G int32
	var x, h, y, z, H int64
	A = m.G0
	b = A - 64
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	d = m.Env.Malloc(m, int32(3))
	a = m.M
	if d == 0 {
		goto c
	}
	i = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = m.G1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(B)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
d:
	m.G0 = b + 64
	return
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto d
c:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = m.G1
	if -1 < l1 {
		goto e
	}
	l = 473874
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + l
	n = base.I32_div_s(l1, int32(3600))
	if l1 < -3599 {
		goto g
	}
	o = n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	e = 60
	p = base.I32_div_s(l1, e)
	q = base.I32_rem_s(p, e)
	r = q >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q ^ r - r
	s = m.G2
	x = 32
	h = base.I64_extend_i32_u(s+65) << (uint(x) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h | base.I64_extend_i32_u(b+24)
	y = base.I64_extend_i32_u(b + 16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(s+8)<<(uint(x)%64) | y
	Fn214(m, b+4, k+53290, b+32)
	a = m.M
	f = l1 - p*e
	if f == 0 {
		goto a
	}
	t = f >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f ^ t - t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h | y
	u = m.G1
	D = Fn421(m, b+4, u+517956, u+53308, b+32)
	a = m.M
	if D == 0 {
		goto a
	}
	g = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 53318
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	v = m.G2
	z = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(z)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(z)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, g+497296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = 75024
	goto f
g:
	o = 0 - n
	goto h
}
func Fn1429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, J, n, d, o, p, K, q, e, f, r, g, h, s, t int32
	var u, i, v, w, j, x, y, z, A, B, C, D, L, E, N, O int32
	var k int32
	var F, P, l, Q, G, H, c int64
	I = m.G0
	b = I - 32
	m.G0 = b
	J = m.G1
	n = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	K = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, J+476292, n)
	a = m.M
	if K != 0 {
		k = n
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 8
	r = m.G2
	F = 32
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + f
	s = q
	l = (P ^ -1) & -9187201950435737472
	t = 1
c:
	if l != 0 {
		j = g
		x = h
		c = l
		goto d
	}
	u = g
	i = h
e:
	v = i + 8
	w = u + -96
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	G = -9187201950435737472
	H = Q & G
	if H == G {
		u = w
		i = v
		goto e
	}
	j = w
	x = v
	c = H ^ -9187201950435737472
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + (y-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*12 + -8
	z = 1
	A = t & z
	if A != 0 {
		goto f
	}
	B = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = m.G1
	if A != 0 {
		goto h
	}
	D = C + 208540
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(r+168)<<(uint(F)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(r+f)<<(uint(F)%64) | base.I64_extend_i32_u(b+f)
	L = Fn421(m, d, o, C+300, b+16)
	a = m.M
	if L != 0 {
		k = z
		goto a
	}
	E = s + -1
	if E != 0 {
		g = j
		h = x
		s = E
		l = (c + -1) & c
		t = 0
		goto c
	}
b:
	N = m.G1
	O = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, N+476293, 1)
	a = m.M
	k = O
a:
	m.G0 = b + 32
	return k
f:
	B = y
	goto g
h:
	D = 1
	goto i
}
func Fn1498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, i, C, Q, D, R, f, E, g, S, T, j, U, V, W int32
	var d, k, F, X, Y, l, n, Z, aa, o, G, ab, ac, ad, p, q int32
	var ae, af, r, H, ag, ah, s, ai, aj, ak, al, am, t, an, I, h int32
	var ao, e, u, J, ap, aq, v, w, ar, as, x, K, at, au, av, y int32
	var z, aw, ax, A, L, ay, az, B, aA, aB, aC, aD, aE, N, O, aF int32
	var aG, aH, aI, aJ, aK, aL, c int32
	var aM int64
	P = m.G0
	b = P - 48
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != i {
		goto d
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	R = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(E)+12))
	S = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, R+473920, D)
	a = m.M
	if S != 0 {
		c = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if T&128 != 0 {
		goto e
	}
	j = 1
	U = m.G1
	V = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, U+75101, j)
	a = m.M
	if V != 0 {
		c = j
		goto a
	}
	W = m.G0
	d = W - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&33554432 != 0 {
		goto f
	}
	if F&67108864 != 0 {
		goto g
	}
	X = Fn521(m, k, l1)
	a = m.M
	s = X
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	N = ak
	O = ai
h:
	aF = m.G1
	aG = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, O, aF+209096, 1)
	a = m.M
	c = aG
a:
	m.G0 = b + 48
	return c
d:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH+473916, 4)
	a = m.M
	c = aL
	goto a
e:
	al = m.G1
	am = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, al+75102, 2)
	a = m.M
	if am != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 521756
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	I = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + I
	h = b + 32
	ao = m.G0
	e = ao - I
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J&33554432 != 0 {
		goto i
	}
	if J&67108864 != 0 {
		goto j
	}
	ap = Fn521(m, u, h)
	a = m.M
	B = ap
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+75099, 2)
	a = m.M
	if aE != 0 {
		c = t
		goto a
	}
	N = g
	O = f
	goto h
g:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = ad
k:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(af)
	r = p + -1
	H = int32(uint32(q) >> 4)
	if H != 0 {
		p = r
		q = H
		goto k
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, d+8+r+-1, 9-r)
	a = m.M
	s = ah
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = Y
l:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+477012+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(aa)
	o = l + -1
	G = int32(uint32(n) >> 4)
	if G != 0 {
		l = o
		n = G
		goto l
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, d+8+o+-1, 9-o)
	a = m.M
	s = ac
	goto b
j:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = av
m:
	aw = m.G1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+85823+z&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(ax)
	A = y + -1
	L = int32(uint32(z) >> 4)
	if L != 0 {
		y = A
		z = L
		goto m
	}
	ay = m.G1
	az = Fn786(m, h, 1, ay+476257, 2, e+8+A+-1, 9-A)
	a = m.M
	B = az
	goto c
i:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = aq
n:
	ar = m.G1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+477012+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(as)
	x = v + -1
	K = int32(uint32(w) >> 4)
	if K != 0 {
		v = x
		w = K
		goto n
	}
	at = m.G1
	au = Fn786(m, h, 1, at+476257, 2, e+8+x+-1, 9-x)
	a = m.M
	B = au
	goto c
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+67484, 5)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75101, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1543(m, b+12, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209096, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 48
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+67479, 5)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75102, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 521756
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	A = Fn1543(m, b+12, b+32)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+75099, 2)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto d
}
func Fn1543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, i, C, Q, D, R, f, E, g, S, T, j, U, V, W int32
	var d, k, F, X, Y, l, n, Z, aa, o, G, ab, ac, ad, p, q int32
	var ae, af, r, H, ag, ah, s, ai, aj, ak, al, am, t, an, I, h int32
	var ao, e, u, J, ap, aq, v, w, ar, as, x, K, at, au, av, y int32
	var z, aw, ax, A, L, ay, az, B, aA, aB, aC, aD, aE, N, O, aF int32
	var aG, aH, aI, aJ, aK, aL, c int32
	var aM int64
	P = m.G0
	b = P - 48
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != i {
		goto d
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	R = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(E)+12))
	S = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, R+473920, D)
	a = m.M
	if S != 0 {
		c = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if T&128 != 0 {
		goto e
	}
	j = 1
	U = m.G1
	V = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, U+75101, j)
	a = m.M
	if V != 0 {
		c = j
		goto a
	}
	W = m.G0
	d = W - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&33554432 != 0 {
		goto f
	}
	if F&67108864 != 0 {
		goto g
	}
	X = Fn1335(m, k, l1)
	a = m.M
	s = X
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	N = ak
	O = ai
h:
	aF = m.G1
	aG = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, O, aF+209096, 1)
	a = m.M
	c = aG
a:
	m.G0 = b + 48
	return c
d:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH+473916, 4)
	a = m.M
	c = aL
	goto a
e:
	al = m.G1
	am = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, al+75102, 2)
	a = m.M
	if am != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 521756
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	I = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + I
	h = b + 32
	ao = m.G0
	e = ao - I
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J&33554432 != 0 {
		goto i
	}
	if J&67108864 != 0 {
		goto j
	}
	ap = Fn1335(m, u, h)
	a = m.M
	B = ap
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+75099, 2)
	a = m.M
	if aE != 0 {
		c = t
		goto a
	}
	N = g
	O = f
	goto h
g:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = ad
k:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(af)
	r = p + -1
	H = int32(uint32(q) >> 4)
	if H != 0 {
		p = r
		q = H
		goto k
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, d+8+r+-1, 9-r)
	a = m.M
	s = ah
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = Y
l:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+477012+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(aa)
	o = l + -1
	G = int32(uint32(n) >> 4)
	if G != 0 {
		l = o
		n = G
		goto l
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, d+8+o+-1, 9-o)
	a = m.M
	s = ac
	goto b
j:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = av
m:
	aw = m.G1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+85823+z&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(ax)
	A = y + -1
	L = int32(uint32(z) >> 4)
	if L != 0 {
		y = A
		z = L
		goto m
	}
	ay = m.G1
	az = Fn786(m, h, 1, ay+476257, 2, e+8+A+-1, 9-A)
	a = m.M
	B = az
	goto c
i:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = aq
n:
	ar = m.G1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+477012+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(as)
	x = v + -1
	K = int32(uint32(w) >> 4)
	if K != 0 {
		v = x
		w = K
		goto n
	}
	at = m.G1
	au = Fn786(m, h, 1, at+476257, 2, e+8+x+-1, 9-x)
	a = m.M
	B = au
	goto c
}
func Fn1550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, o, c, p, z, q, r, A, d, e, s, B, C, f, t int32
	var D, E, g, h, F, u, G, i, v, H, I, J, j, k, K, w int32
	var L, l, x, N, O, n int32
	y = m.G0
	b = y - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o&33554432 != 0 {
		goto b
	}
	if o&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 10 {
		d = 3
		e = c
		goto d
	}
	p = 1
	z = m.G1
	q = 100
	r = base.I32_div_u_s(c, q)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z+489720+(c-r*q)&255<<(uint(p)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(A)
	d = p
	e = r
d:
	if c == 0 {
		goto e
	}
	if e == 0 {
		f = d
		goto f
	}
e:
	s = d + -1
	B = m.G1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+489720+e<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+11+s))) = uint8(C)
	f = s
f:
	t = 1
	D = Fn786(m, l1, t, t, 0, b+11+f, f^3)
	a = m.M
	n = D
a:
	m.G0 = b + 16
	return n
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = 3
	k = J
g:
	K = m.G1
	w = 15
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+85823+k&w))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+j+-2))) = uint8(L)
	l = j + -1
	x = int32(uint32(k)>>4) & w
	if x != 0 {
		j = l
		k = x
		goto g
	}
	N = m.G1
	O = Fn786(m, l1, 1, N+476257, 2, b+14+l+-1, 3-l)
	a = m.M
	n = O
	goto a
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 3
	h = E
h:
	F = m.G1
	u = 15
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+477012+h&u))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+g+-2))) = uint8(G)
	i = g + -1
	v = int32(uint32(h)>>4) & u
	if v != 0 {
		g = i
		h = v
		goto h
	}
	H = m.G1
	I = Fn786(m, l1, 1, H+476257, 2, b+9+i+-1, 3-i)
	a = m.M
	n = I
	goto a
}
func Fn1568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, C, b, o, D, e, f, E, F, G, p, g, h, q, r, i int32
	var s, t, j, u, v, w, H, x, I, J, K, y, L, N, O, P int32
	var k, z, Q, c, R int32
	var S, l, T, A, B, d int64
	_ = H
	n = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+76201, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if o == n {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	q = o
	l = (S ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -128
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	A = -9187201950435737472
	B = T & A
	if B == A {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = B ^ -9187201950435737472
e:
	v = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -4
	w = m.G2
	H = Fn956(m, b, b+8, w+93, b+12, w+112)
	a = m.M
	x = q + -1
	if x != 0 {
		g = j
		h = u
		q = x
		l = (d + -1) & d
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	z = m.G1
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 75105
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if J == 1 {
		goto g
	}
	K = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	N = *(*int32)(unsafe.Add(a, uint32(y+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+208578, 1)
	a = m.M
	k = P
	goto b
c:
	if p != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn1571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, C, b, o, D, e, f, E, F, G, p, g, h, q, r, i int32
	var s, t, j, u, v, w, H, x, I, J, K, y, L, N, O, P int32
	var k, z, Q, c, R int32
	var S, l, T, A, B, d int64
	_ = H
	n = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+76201, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if o == n {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	q = o
	l = (S ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -128
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	A = -9187201950435737472
	B = T & A
	if B == A {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = B ^ -9187201950435737472
e:
	v = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -8
	w = m.G2
	H = Fn956(m, b, b+8, w+276, b+12, w+112)
	a = m.M
	x = q + -1
	if x != 0 {
		g = j
		h = u
		q = x
		l = (d + -1) & d
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	z = m.G1
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 75105
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if J == 1 {
		goto g
	}
	K = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	N = *(*int32)(unsafe.Add(a, uint32(y+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+208578, 1)
	a = m.M
	k = P
	goto b
c:
	if p != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn1579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+473920, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75101, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn922(m, b+12, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209096, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 48
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+473916, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75102, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 521756
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	A = Fn922(m, b+12, b+32)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+75099, 2)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto d
}
func Fn1580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, B, P, C, f, D, g, Q, R, i, S, T, U, d, j int32
	var E, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad, p, ae int32
	var af, ag, ah, ai, q, aj, F, h, ak, e, r, G, al, s, am, an int32
	var t, ao, ap, u, aq, ar, v, as, at, w, au, av, aw, ax, ay, H int32
	var I, az, aA, aB, aC, aD, aE, aF, c int32
	var aG, aH, x, J, aI, y, K, aJ, aK, z, L, aL, A, N int64
	O = m.G0
	b = O - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int64)(unsafe.Add(a, uint32(B)))
	if aG != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 8
	P = m.G1
	C = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, P+473920, 4)
	a = m.M
	if Q != 0 {
		c = C
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if R&128 != 0 {
		goto e
	}
	i = 1
	S = m.G1
	T = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, S+75101, i)
	a = m.M
	if T != 0 {
		c = i
		goto a
	}
	U = m.G0
	d = U - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto f
	}
	if E&67108864 != 0 {
		goto g
	}
	V = Fn920(m, j, l1)
	a = m.M
	p = V
b:
	m.G0 = d + 16
	if p != 0 {
		c = i
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	H = ag
	I = ae
h:
	az = m.G1
	aA = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, I, az+209096, 1)
	a = m.M
	c = aA
a:
	m.G0 = b + 48
	return c
d:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+473916, 4)
	a = m.M
	c = aF
	goto a
e:
	ah = m.G1
	ai = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, ah+75102, 2)
	a = m.M
	if ai != 0 {
		c = C
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 521756
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	F = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + F
	h = b + 32
	ak = m.G0
	e = ak - F
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if G&33554432 != 0 {
		goto i
	}
	if G&67108864 != 0 {
		goto j
	}
	al = Fn920(m, r, h)
	a = m.M
	w = al
c:
	m.G0 = e + 16
	if w != 0 {
		c = q
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, au+75099, 2)
	a = m.M
	if ay != 0 {
		c = q
		goto a
	}
	H = g
	I = f
	goto h
g:
	aI = *(*int64)(unsafe.Add(a, uint32(j)))
	n = 17
	y = aI
k:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+85823+base.I32_wrap_i64(y)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+n+-2))) = uint8(ab)
	o = n + -1
	K = int64(uint64(y) >> 4)
	if K != 0 {
		n = o
		y = K
		goto k
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, d+o+-1, 17-o)
	a = m.M
	p = ad
	goto b
f:
	aH = *(*int64)(unsafe.Add(a, uint32(j)))
	k = 17
	x = aH
l:
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+477012+base.I32_wrap_i64(x)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+k+-2))) = uint8(X)
	l = k + -1
	J = int64(uint64(x) >> 4)
	if J != 0 {
		k = l
		x = J
		goto l
	}
	Y = m.G1
	Z = Fn786(m, l1, 1, Y+476257, 2, d+l+-1, 17-l)
	a = m.M
	p = Z
	goto b
j:
	aL = *(*int64)(unsafe.Add(a, uint32(r)))
	u = 17
	A = aL
m:
	aq = m.G1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+85823+base.I32_wrap_i64(A)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(ar)
	v = u + -1
	N = int64(uint64(A) >> 4)
	if N != 0 {
		u = v
		A = N
		goto m
	}
	as = m.G1
	at = Fn786(m, h, 1, as+476257, 2, e+v+-1, 17-v)
	a = m.M
	w = at
	goto c
i:
	aK = *(*int64)(unsafe.Add(a, uint32(r)))
	s = 17
	z = aK
n:
	am = m.G1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+477012+base.I32_wrap_i64(z)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+s+-2))) = uint8(an)
	t = s + -1
	L = int64(uint64(z) >> 4)
	if L != 0 {
		s = t
		z = L
		goto n
	}
	ao = m.G1
	ap = Fn786(m, h, 1, ao+476257, 2, e+t+-1, 17-t)
	a = m.M
	w = ap
	goto c
}
func Fn1581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, O, B, f, C, g, P, Q, i, R, S, T, d, j, D int32
	var U, k, V, W, l, X, Y, n, Z, aa, o, ab, ac, p, ad, ae int32
	var af, ag, ah, q, ai, E, h, aj, e, r, F, ak, s, al, am, t int32
	var an, ao, u, ap, aq, v, ar, as, w, at, au, av, aw, ax, G, H int32
	var ay, az, aA, aB, aC, aD, aE, c int32
	var aF, aG, x, I, aH, y, J, aI, aJ, z, K, aK, A, L int64
	N = m.G0
	b = N - 48
	m.G0 = b
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	if aF != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 8
	O = m.G1
	B = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	P = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, O+473920, 4)
	a = m.M
	if P != 0 {
		c = B
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Q&128 != 0 {
		goto e
	}
	i = 1
	R = m.G1
	S = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, R+75101, i)
	a = m.M
	if S != 0 {
		c = i
		goto a
	}
	T = m.G0
	d = T - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D&33554432 != 0 {
		goto f
	}
	if D&67108864 != 0 {
		goto g
	}
	U = Fn920(m, j, l1)
	a = m.M
	p = U
b:
	m.G0 = d + 16
	if p != 0 {
		c = i
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	G = af
	H = ad
h:
	ay = m.G1
	az = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, H, ay+209096, 1)
	a = m.M
	c = az
a:
	m.G0 = b + 48
	return c
d:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+473916, 4)
	a = m.M
	c = aE
	goto a
e:
	ag = m.G1
	ah = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, ag+75102, 2)
	a = m.M
	if ah != 0 {
		c = B
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 521756
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	E = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + E
	h = b + 32
	aj = m.G0
	e = aj - E
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F&33554432 != 0 {
		goto i
	}
	if F&67108864 != 0 {
		goto j
	}
	ak = Fn920(m, r, h)
	a = m.M
	w = ak
c:
	m.G0 = e + 16
	if w != 0 {
		c = q
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+75099, 2)
	a = m.M
	if ax != 0 {
		c = q
		goto a
	}
	G = g
	H = f
	goto h
g:
	aH = *(*int64)(unsafe.Add(a, uint32(j)))
	n = 17
	y = aH
k:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85823+base.I32_wrap_i64(y)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+n+-2))) = uint8(aa)
	o = n + -1
	J = int64(uint64(y) >> 4)
	if J != 0 {
		n = o
		y = J
		goto k
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, d+o+-1, 17-o)
	a = m.M
	p = ac
	goto b
f:
	aG = *(*int64)(unsafe.Add(a, uint32(j)))
	k = 17
	x = aG
l:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+477012+base.I32_wrap_i64(x)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+k+-2))) = uint8(W)
	l = k + -1
	I = int64(uint64(x) >> 4)
	if I != 0 {
		k = l
		x = I
		goto l
	}
	X = m.G1
	Y = Fn786(m, l1, 1, X+476257, 2, d+l+-1, 17-l)
	a = m.M
	p = Y
	goto b
j:
	aK = *(*int64)(unsafe.Add(a, uint32(r)))
	u = 17
	A = aK
m:
	ap = m.G1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+85823+base.I32_wrap_i64(A)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(aq)
	v = u + -1
	L = int64(uint64(A) >> 4)
	if L != 0 {
		u = v
		A = L
		goto m
	}
	ar = m.G1
	as = Fn786(m, h, 1, ar+476257, 2, e+v+-1, 17-v)
	a = m.M
	w = as
	goto c
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(r)))
	s = 17
	z = aJ
n:
	al = m.G1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+477012+base.I32_wrap_i64(z)&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+s+-2))) = uint8(am)
	t = s + -1
	K = int64(uint64(z) >> 4)
	if K != 0 {
		s = t
		z = K
		goto n
	}
	an = m.G1
	ao = Fn786(m, h, 1, an+476257, 2, e+t+-1, 17-t)
	a = m.M
	w = ao
	goto c
}
func Fn1597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, C, b, o, D, e, f, E, F, G, p, g, h, q, r, i int32
	var s, t, j, u, v, w, H, x, I, J, K, y, L, N, O, P int32
	var k, z, Q, c, R int32
	var S, l, T, A, B, d int64
	_ = H
	n = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+76201, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if o == n {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	q = o
	l = (S ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -128
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	A = -9187201950435737472
	B = T & A
	if B == A {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = B ^ -9187201950435737472
e:
	v = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -4
	w = m.G2
	H = Fn956(m, b, b+8, w+279, b+12, w+112)
	a = m.M
	x = q + -1
	if x != 0 {
		g = j
		h = u
		q = x
		l = (d + -1) & d
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	z = m.G1
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 75105
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if J == 1 {
		goto g
	}
	K = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	N = *(*int32)(unsafe.Add(a, uint32(y+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+208578, 1)
	a = m.M
	k = P
	goto b
c:
	if p != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn1598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, b, o, p, E, e, f, F, G, H, q, g, h, r, s int32
	var i, t, u, j, v, w, x, I, y, J, K, L, z, N, O, P int32
	var Q, k, A, R, c, S int32
	var T, l, U, B, C, d int64
	_ = I
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	E = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+76201, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if p == n {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	r = p
	l = (T ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		v = h
		d = l
		goto e
	}
	s = g
	i = h
f:
	t = i + 8
	u = s + -256
	U = *(*int64)(unsafe.Add(a, uint32(i)))
	B = -9187201950435737472
	C = U & B
	if C == B {
		s = u
		i = t
		goto f
	}
	j = u
	v = t
	d = C ^ -9187201950435737472
e:
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<2&480
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -20
	x = m.G2
	I = Fn956(m, b, b+8, x+279, b+12, x+280)
	a = m.M
	y = r + -1
	if y != 0 {
		g = j
		h = v
		r = y
		l = (d + -1) & d
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	A = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 75105
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if K == 1 {
		goto g
	}
	L = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	O = *(*int32)(unsafe.Add(a, uint32(z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+208578, 1)
	a = m.M
	k = Q
	goto b
c:
	if q != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn1600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, C, b, D, e, E, F, G, o, p, f, g, q, h, r, i int32
	var s, t, j, u, v, w, H, x, I, J, K, y, L, N, O, P int32
	var k, z, Q, c, R int32
	var S, l, T, A, B, d int64
	_ = H
	n = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	D = m.G1
	e = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+76201, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	g = f
	q = p
	h = f + 8
	l = (S ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -1088
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	A = -9187201950435737472
	B = T & A
	if B == A {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = B ^ -9187201950435737472
e:
	v = j + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + -136
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + -120
	w = m.G2
	H = Fn956(m, b, b+8, w+279, b+12, w+283)
	a = m.M
	x = q + -1
	if x != 0 {
		g = j
		q = x
		h = u
		l = (d + -1) & d
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	z = m.G1
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 75105
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if J == 1 {
		goto g
	}
	K = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	N = *(*int32)(unsafe.Add(a, uint32(y+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+208578, 1)
	a = m.M
	k = P
	goto b
c:
	if o != 0 {
		k = e
		goto b
	}
	goto a
	goto a
}
func Fn1606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, b, o, p, E, e, f, F, G, H, q, g, h, r, s int32
	var i, t, u, j, v, w, x, I, y, J, K, L, z, N, O, P int32
	var Q, k, A, R, c, S int32
	var T, l, U, B, C, d int64
	_ = I
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	E = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+76201, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if p == n {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	g = e
	h = e + 8
	r = p
	l = (T ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		v = h
		d = l
		goto e
	}
	s = g
	i = h
f:
	t = i + 8
	u = s + -1024
	U = *(*int64)(unsafe.Add(a, uint32(i)))
	B = -9187201950435737472
	C = U & B
	if C == B {
		s = u
		i = t
		goto f
	}
	j = u
	v = t
	d = C ^ -9187201950435737472
e:
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<4&1920
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -120
	x = m.G2
	I = Fn956(m, b, b+8, x+276, b+12, x+283)
	a = m.M
	y = r + -1
	if y != 0 {
		g = j
		h = v
		r = y
		l = (d + -1) & d
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	A = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 75105
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if K == 1 {
		goto g
	}
	L = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	O = *(*int32)(unsafe.Add(a, uint32(z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+208578, 1)
	a = m.M
	k = Q
	goto b
c:
	if q != 0 {
		k = f
		goto b
	}
	goto a
	goto a
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var f, g int64
	var h, e, i, j, d, k, s, l, n, t, b, o, p, u, c, q int32
	var r, v int32
	if l2 < 0 {
		goto b
	}
	f = 4294967295
	if uint64(l2) < uint64(f) {
		goto c
	}
	g = f
d:
	h = base.I32_wrap_i64(g)
	if uint32(l3) < 1000000 {
		j = l3
		d = h
		goto e
	}
	e = base.I32_div_u_s(l3, int32(1000000))
	i = e + h
	if uint32(i) < uint32(e) {
		goto a
	}
	j = l3 - e*1000000
	d = i
e:
	if 86399 < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	k = 60
	s = base.I32_rem_u_s(d, k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(s)
	l = 3600
	n = base.I32_div_u_s(d, l)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(n)
	t = base.I32_div_u_s((d-n*l)&65535, k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(t)
	return
f:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
h:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 43
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 61997
	return
b:
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
i:
	p = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u + 41832
	return
c:
	g = l2
	goto d
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, e, d, n, o, f, g, h, i, j, p, q, r, s, A int32
	var k, t, u, v, w, B, c, x, l, C, D, E, F, G int32
	var y, H int64
	z = m.G0
	b = z - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(e) < uint32(l4) {
		goto c
	}
	d = l4
d:
	n = 1
	o = 0
	f = l3
	g = l4
	h = o
	i = o
	j = n
e:
	if g != 0 {
		goto f
	}
	p = d - i
	if uint32(d) < uint32(p) {
		goto g
	}
	q = p
h:
	u = q
	v = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = m.G2
	y = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(w+144)<<(uint(y)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(w+145)<<(uint(y)%64) | base.I64_extend_i32_u(l2)
	B = m.G1
	Fn214(m, b+12, B+1321, b+32)
	a = m.M
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	l = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = H
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch D + l {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	m.G0 = b + 48
	return
c:
	d = e
	goto d
n:
	u = d + n - k
	v = t
	goto i
f:
	r = h + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = base.B2i32(s == 10)
	if s == 10 {
		goto o
	}
	k = i
p:
	t = j + A
	if h != e {
		f = f + 1
		g = g + -1
		h = r
		i = k
		j = t
		goto e
	}
	goto n
g:
	q = 0
	goto h
o:
	k = r
	goto p
b:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.Env.Free(m, G)
	a = m.M
	goto a
j:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != 0 {
		goto b
	}
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, f, j, k, s, t, u, v, w, d, x, e, g, h int32
	var c, l, n, i, o, y, p int32
	var z, A, B int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2047(m, b+8, r, l2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	z = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = b + 48
	return
d:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if j == 0 {
		goto f
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto g
	}
	v = m.G1
	w = m.G1
	Fn217(m, w+206009, 145, v+494064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		p = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	p = y
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto i
	}
	g = 1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
j:
	n = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto e
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, x, d)
	g = e
	goto b
}
func Fn1970(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, g, e, h, r, s, t, u, v, i, l, w, n, b, x int32
	var d, o, p, y, f, z, k, j int32
	var A, B, C, D, E int64
	q = m.G0
	c = q - 64
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.Env.PyMapping_Items(m, g)
	a = m.M
	if e != 0 {
		goto b
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto c
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	if t == 2 {
		goto d
	}
	Fn187(m, c+63)
	a = m.M
d:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if s == v {
		goto e
	}
	i = c + 16
	l = 0
	w = m.G0
	n = 48
	b = w - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = D
	m.G0 = b + n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
f:
	Fn2022(m, c+48, c+16)
	a = m.M
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483608
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	p = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	E = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = E
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
i:
	m.G0 = c + 64
	return
g:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 1073741824 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto i
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn189(m, c+16)
	a = m.M
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 1073741823 {
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		j = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = k
	goto a
}
func Fn1992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, v, c, d, l, i, n, e, o, p, q, f, w, x, y, z int32
	var A, g, r, B, s, b, C, h, D, j, t, u int32
	var E, F, G, H, I, J, K, L int64
	k = 0
	v = m.G0
	c = v - 48
	m.G0 = c
	d = m.Env.PyTuple_New(m, k)
	a = m.M
	if d == k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if l == 0 {
		goto d
	}
	i = 0
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, i)
	a = m.M
	if n == i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	j = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G1
	Fn167(m, D+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto h
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	if y == 2 {
		goto i
	}
	Fn187(m, c+47)
	a = m.M
i:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if x == A {
		goto f
	}
	g = c + 8
	r = 0
	B = m.G0
	s = 48
	b = B - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	Fn3039(m, b+36, b+47)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	m.G0 = b + s
j:
	h = c + 8
	I = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	j = 1
	goto a
d:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 205985
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q + 493472
	j = p
	goto a
h:
	Fn189(m, c+8)
	a = m.M
	goto j
}
func Fn1993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, p, q, r, d, s, t, u, v, w, x, c, g, h int32
	var e int32
	var y, z, i, j, k, l, n int64
	o = m.G0
	b = o - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if q&4 != 0 {
		goto d
	}
	r = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d {
		goto a
	}
	s = m.G16
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 1
	if d == 1073741823 {
		goto a
	}
	t = m.G16
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	if d != 0 {
		goto a
	}
	u = m.G16
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a:
	if l2 != 0 {
		goto b
	}
	Fn2018(m, b, l1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != -1 {
		goto e
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(w)
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 48
	return
b:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	h = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	e = m.G1
	i = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
e:
	Fn1259(m, b)
	a = m.M
	goto b
d:
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto c
f:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, d, h, e, v, w, x, y, z, f, i, A int32
	var j, c, B, k, l, g int32
	var n, o, p, q, C, D, E, F, G, H, I, J, K, L, N, O int64
	r = m.G0
	b = r - 128
	m.G0 = b
	s = m.G1
	Fn412(m, b+8, l3, s+492768)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 1 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = F
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
a:
	m.G0 = b + 128
	return
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = m.Env.PyObject_Call(m, l1, d, int32(0))
	a = m.M
	if h != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto f
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if x == 2 {
		goto g
	}
	Fn187(m, b+127)
	a = m.M
g:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if w == z {
		goto e
	}
	f = b + 88
	i = 0
	A = m.G0
	j = 48
	c = A - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(i)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	Fn3039(m, c+36, c+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	m.G0 = c + j
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if h != 0 {
		goto h
	}
	g = b + 88
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn2039(m, l0, b+8, l2)
	a = m.M
	goto a
f:
	Fn189(m, b+88)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto a
}
func Fn2036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, g, z, A, l, n, o, h, B, e, p, f, q, i int32
	var j, k, r, C, D, s, t, E, F, u, v, G, c, H, w, I int32
	var d, J int32
	var K, L, N, O, P, Q, R, S int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y != z {
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = -1
		v = m.G1
		G = m.G0
		c = G - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = v + 50068
		H = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = v + 495428
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn2771(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		if A == -1 {
			*(*int32)(unsafe.Add(a, uint32(l1)+48)) = -1
			w = m.G1
			I = m.G0
			d = I - 32
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = w + 50028
			J = 1
			*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(J)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = w + 495412
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
			Fn2771(m, d+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			l = 0
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
			n = 44
			o = m.Env.PyDict_Next(m, g, l1+n, b+40, b+n)
			a = m.M
			if o != 0 {
				h = -1
				B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
				*(*int32)(unsafe.Add(a, uint32(l1)+52)) = B + h
				e = *(*int32)(unsafe.Add(a, uint32(b)+40))
				p = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < p {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
				}
				f = *(*int32)(unsafe.Add(a, uint32(b)+44))
				q = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < q {
					i = f
					j = h
					k = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
					i = f
					j = h
					k = e
				}
			} else {
				i = g
				j = -2
				k = 0
			}
			K = *(*int64)(unsafe.Add(a, uint32(l1)+4))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
			r = *(*int32)(unsafe.Add(a, uint32(l1)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = j
			*(*int64)(unsafe.Add(a, uint32(b))) = K
			L = *(*int64)(unsafe.Add(a, uint32(l1)+12))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
			N = *(*int64)(unsafe.Add(a, uint32(l1)+20))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
			O = *(*int64)(unsafe.Add(a, uint32(l1)+28))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
			C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
			if r == -2 {
				u = -2
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(b)+32))
				*(*int32)(unsafe.Add(a, uint32(l0)+44)) = D
				P = *(*int64)(unsafe.Add(a, uint32(b)+24))
				*(*int64)(unsafe.Add(a, uint32(l0)+36)) = P
				Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
				*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Q
				R = *(*int64)(unsafe.Add(a, uint32(b)+8))
				*(*int64)(unsafe.Add(a, uint32(l0)+20)) = R
				S = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0)+12)) = S
				s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
				*(*int32)(unsafe.Add(a, uint32(l0))) = s
				*(*int32)(unsafe.Add(a, uint32(l1)+56)) = s + 1
				t = 0
				E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
				F = base.B2i32(o == t) & base.B2i32(E != t)
				*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(F)
				u = r
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
			m.G0 = b + 48
			return
		}
	}
}
func Fn2042(m *base.Module, l0 int32) {
	a := m.M
	var s, t, g, h, b, u, v, i, j, c, w, x, k, l, d, y int32
	var z, n, o, e, A, B, p, q, C, f, r, D int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if s == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		m.Env.Free(m, t)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
	if h != 1 {
	} else {
		Fn1372(m, l0+164)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b == 0 {
	} else {
		u = m.G1
		v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
		if 0 < v {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		} else {
			Fn224(m, b)
			a = m.M
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if c == 0 {
	} else {
		w = m.G1
		x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
		if 0 < x {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
				}
			}
		} else {
			Fn224(m, c)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if d == 0 {
	} else {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
		if 0 < z {
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = o
				if o != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		} else {
			Fn224(m, d)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if e == 0 {
	} else {
		A = m.G1
		B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
		if 0 < B {
			p = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < p {
			} else {
				q = p + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = q
				if q != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, e)
					a = m.M
				}
			}
		} else {
			Fn224(m, e)
			a = m.M
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if f == 0 {
		} else {
			r = f << 3
			if r+f == -17 {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				m.Env.Free(m, D-r+-8)
				a = m.M
			}
		}
	}
	return
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, g, c, e, h, i, j, y, z, k, l, n, o int32
	var p, f, q, A, B, r, d, C, D, E, s, t int32
	var F, G, H, u int64
	v = m.G0
	b = v - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if w == 0 {
		goto a
	}
	Fn1965(m, b, l2, l3, 0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != -1 {
		goto d
	}
	g = l1 + 64
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != -2 {
		goto e
	}
	Fn1263(m, b+40, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j == -1 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	m.G0 = b + 80
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(f) < uint32(q) {
		goto h
	}
	A = m.G1
	B = m.G0
	r = 32
	d = B - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	C = m.G2
	u = base.I64_extend_i32_u(C+r) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u | base.I64_extend_i32_u(d+12)
	D = m.G1
	Fn217(m, D+1375, d+16, A+492704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
d:
	Fn1259(m, b)
	a = m.M
	goto a
f:
	l = Fn2219(m, g, i, h)
	a = m.M
	if l != 0 {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn2219(m, g, c, z)
	a = m.M
	if k != 0 {
		p = k
		goto c
	}
	if e < 1 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + f<<2
	if e == -2 {
		goto g
	}
	if e < 1 {
		goto b
	}
	m.Env.Free(m, c)
	a = m.M
	goto b
}
func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, v, w, x, o, al, am, H, b, j, an, c, I, ao, ap int32
	var y, p, aq, ar, J, d, k, as, e, K, at, au, z, q, av, aw int32
	var L, f, l, ax, g, N, ay, az, A, r, aA, aB, O, h, n, aC int32
	var i, P, aD, aE, Q, R, B, C, S, T, s, aF, U, aG, V, aH int32
	var D, aI, aJ, aK, E, W, X, Y int32
	var Z, aa, ab, aL, aM, aN, aO, aP, ac, ad, ae, aQ, aR, t, af, ag int64
	var ah, aS, aT, aU, aV, aW, ai, aj, ak, aX, aY, u int64
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F&G != 0 {
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if v == w {
		goto h
	}
	s = base.B2i32(uint32(w) < uint32(v)) - base.B2i32(uint32(v) < uint32(w))
e:
	if s != 0 {
		Y = s
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	U = 60
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	V = 3600
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	D = aF*U + aG*V + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	E = aI*U + aJ*V + aK
	if D == E {
		goto i
	}
	return base.B2i32(uint32(E) < uint32(D)) - base.B2i32(uint32(D) < uint32(E))
f:
	return Y
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if B == C {
		goto j
	}
	s = base.B2i32(uint32(C) < uint32(B)) - base.B2i32(uint32(B) < uint32(C))
	goto e
g:
	if G == 0 {
		goto k
	}
	x = l0 + 16
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	al = base.I32_rem_u_s(o, int32(100))
	if al == 0 {
		goto l
	}
	H = o & 3
m:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	j = base.B2i32(H == 0)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	switch an + -1 {
	case 0:
		c = b
		goto a
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	default:
	}
	c = j + b + 334
a:
	Z = base.I64_extend_i32_u(o)
	if o != 0 {
		goto x
	}
	ab = 0
y:
	aL = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	t = (Z*365+base.I64_extend_i32_u(c+-1)&65535+ab)*86400 + -62167219200 - aL + aM*3600 + aN*60 + aO
z:
	if F == 0 {
		goto A
	}
	z = l1 + 16
	q = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	av = base.I32_rem_u_s(q, int32(100))
	if av == 0 {
		goto B
	}
	L = q & 3
C:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	l = base.B2i32(L == 0)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	switch ax + -1 {
	case 0:
		g = f
		goto b
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	default:
	}
	g = l + f + 334
b:
	af = base.I64_extend_i32_u(q)
	if q != 0 {
		goto N
	}
	ah = 0
O:
	aS = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	u = (af*365+base.I64_extend_i32_u(g+-1)&65535+ah)*86400 + -62167219200 - aS + aT*3600 + aU*60 + aV
P:
	if t == u {
		goto Q
	}
	return base.B2i32(u < t) - base.B2i32(t < u)
k:
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	y = l0 + 16
	p = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aq = base.I32_rem_u_s(p, int32(100))
	if aq == 0 {
		goto R
	}
	J = p & 3
S:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	k = base.B2i32(J == 0)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	switch as + -1 {
	case 0:
		e = d
		goto c
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	case 10:
		goto ac
	default:
	}
	e = k + d + 334
c:
	ac = base.I64_extend_i32_u(p)
	if p != 0 {
		goto ad
	}
	ae = 0
ae:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	t = aP*3600 + ((ac*365+base.I64_extend_i32_u(e+-1)&65535+ae)*86400 + -62167219200) + aQ*60 + aR
	goto z
l:
	am = base.I32_rem_u_s(o, int32(400))
	H = am
	goto m
w:
	c = j + b + 304
	goto a
v:
	c = j + b + 273
	goto a
u:
	c = j + b + 243
	goto a
t:
	c = j + b + 212
	goto a
s:
	c = j + b + 181
	goto a
r:
	c = j + b + 151
	goto a
q:
	c = j + b + 120
	goto a
p:
	c = j + b + 90
	goto a
o:
	c = j + b + 59
	goto a
n:
	c = b + 31
	goto a
x:
	aa = Z + -1
	I = base.I32_wrap_i64(aa) & 65535
	ao = base.I32_div_u_s(I, int32(100))
	ap = base.I32_div_u_s(I, int32(400))
	ab = int64(uint64(aa)>>2) - base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(ap) + 1
	goto y
R:
	ar = base.I32_rem_u_s(p, int32(400))
	J = ar
	goto S
ac:
	e = k + d + 304
	goto c
ab:
	e = k + d + 273
	goto c
aa:
	e = k + d + 243
	goto c
Z:
	e = k + d + 212
	goto c
Y:
	e = k + d + 181
	goto c
X:
	e = k + d + 151
	goto c
W:
	e = k + d + 120
	goto c
V:
	e = k + d + 90
	goto c
U:
	e = k + d + 59
	goto c
T:
	e = d + 31
	goto c
ad:
	ad = ac + -1
	K = base.I32_wrap_i64(ad) & 65535
	at = base.I32_div_u_s(K, int32(100))
	au = base.I32_div_u_s(K, int32(400))
	ae = int64(uint64(ad)>>2) - base.I64_extend_i32_u(at) + base.I64_extend_i32_u(au) + 1
	goto ae
A:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	A = l1 + 16
	r = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aA = base.I32_rem_u_s(r, int32(100))
	if aA == 0 {
		goto af
	}
	O = r & 3
ag:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	n = base.B2i32(O == 0)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	switch aC + -1 {
	case 0:
		i = h
		goto d
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	case 8:
		goto ao
	case 9:
		goto ap
	case 10:
		goto aq
	default:
	}
	i = n + h + 334
d:
	ai = base.I64_extend_i32_u(r)
	if r != 0 {
		goto ar
	}
	ak = 0
as:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	u = aW*3600 + ((ai*365+base.I64_extend_i32_u(i+-1)&65535+ak)*86400 + -62167219200) + aX*60 + aY
	goto P
B:
	aw = base.I32_rem_u_s(q, int32(400))
	L = aw
	goto C
M:
	g = l + f + 304
	goto b
L:
	g = l + f + 273
	goto b
K:
	g = l + f + 243
	goto b
J:
	g = l + f + 212
	goto b
I:
	g = l + f + 181
	goto b
H:
	g = l + f + 151
	goto b
G:
	g = l + f + 120
	goto b
F:
	g = l + f + 90
	goto b
E:
	g = l + f + 59
	goto b
D:
	g = f + 31
	goto b
N:
	ag = af + -1
	N = base.I32_wrap_i64(ag) & 65535
	ay = base.I32_div_u_s(N, int32(100))
	az = base.I32_div_u_s(N, int32(400))
	ah = int64(uint64(ag)>>2) - base.I64_extend_i32_u(ay) + base.I64_extend_i32_u(az) + 1
	goto O
af:
	aB = base.I32_rem_u_s(r, int32(400))
	O = aB
	goto ag
aq:
	i = n + h + 304
	goto d
ap:
	i = n + h + 273
	goto d
ao:
	i = n + h + 243
	goto d
an:
	i = n + h + 212
	goto d
am:
	i = n + h + 181
	goto d
al:
	i = n + h + 151
	goto d
ak:
	i = n + h + 120
	goto d
aj:
	i = n + h + 90
	goto d
ai:
	i = n + h + 59
	goto d
ah:
	i = h + 31
	goto d
ar:
	aj = ai + -1
	P = base.I32_wrap_i64(aj) & 65535
	aD = base.I32_div_u_s(P, int32(100))
	aE = base.I32_div_u_s(P, int32(400))
	ak = int64(uint64(aj)>>2) - base.I64_extend_i32_u(aD) + base.I64_extend_i32_u(aE) + 1
	goto as
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = base.B2i32(uint32(R) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(R))
	goto f
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	s = base.B2i32(uint32(T) < uint32(S)) - base.B2i32(uint32(S) < uint32(T))
	goto e
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	return base.B2i32(uint32(X) < uint32(W)) - base.B2i32(uint32(W) < uint32(X))
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, e, i, j, r, s, t, u, v, c, w, d, f, g int32
	var k, l, h, n, x, o int32
	var y, z, A int64
	p = m.G0
	b = p - 96
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2217(m, b+8, q, l2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	y = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
a:
	m.G0 = b + 96
	return
d:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if i == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if 0 < t {
		goto g
	}
	u = m.G1
	v = m.G1
	Fn217(m, v+206009, 145, u+494064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		o = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	o = x
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto i
	}
	f = 1
b:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto d
	}
	k = b + 80
	Fn2181(m, k, l2)
	a = m.M
	l = b + 8
	Fn2182(m, l, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483587
	base.MemoryCopy(m, g, l, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = m.Env.Malloc(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	if c == 0 {
		f = d
		goto b
	}
	base.MemoryCopy(m, d, w, c)
	f = d
	goto b
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, c, l, n, o, p, e, d, f int32
	var g, h, i, j, q, r, s, t int64
	k = m.G0
	b = k - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + 55058
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + 55071
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 127
	if l == 2 {
		goto a
	}
	n = m.G1
	Fn450(m, b+48, n+604404, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if o != 1 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = j
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = i
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = t
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
b:
	m.G0 = b + 128
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		Fn1871(m, l0, e+8, l2, l3)
		a = m.M
		goto b
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d != 0 {
		goto c
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2181(m, b, l2)
	a = m.M
	f = b + 48
	Fn2182(m, f, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 2147483710
	base.MemoryCopy(m, d, f, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
}
func Fn2181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, s, t, c, u, d, e, f, o, b, p, v, g, h, i int32
	var j, q, k, r int32
	var w int64
	var x float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < 0 {
		goto d
	}
	n = 3
e:
	switch n {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	if r < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	return
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	if 0 <= q {
		goto m
	}
	goto a
j:
	o = -1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v != o {
		goto p
	}
	h = p
	i = o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483644
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = x
	return
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto q
	}
	f = 4
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(s)
	return
d:
	n = l ^ -2147483648
	goto e
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c << 2
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto o
	}
	if d == 0 {
		f = e
		goto c
	}
	base.MemoryCopy(m, e, u, d)
	f = e
	goto c
p:
	if b == 0 {
		h = 1
		i = 0
		goto b
	}
	g = m.Env.Malloc(m, b)
	a = m.M
	if g == 0 {
		goto n
	}
	if b == 0 {
		goto r
	}
	base.MemoryCopy(m, g, p, b)
r:
	h = g
	i = b
	goto b
}
func Fn2200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, d, h, e, v, w, x, y, z, f, i, A int32
	var j, c, B, k, l, g int32
	var n, o, p, q, C, D, E, F, G, H, I, J, K, L, N, O int64
	r = m.G0
	b = r - 128
	m.G0 = b
	s = m.G1
	Fn412(m, b+8, l3, s+492768)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 1 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = F
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
a:
	m.G0 = b + 128
	return
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = m.Env.PyObject_Call(m, l1, d, int32(0))
	a = m.M
	if h != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto f
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if x == 2 {
		goto g
	}
	Fn187(m, b+127)
	a = m.M
g:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if w == z {
		goto e
	}
	f = b + 88
	i = 0
	A = m.G0
	j = 48
	c = A - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(i)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	Fn3039(m, c+36, c+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	m.G0 = c + j
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if h != 0 {
		goto h
	}
	g = b + 88
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn2192(m, l0, b+8, l2)
	a = m.M
	goto a
f:
	Fn189(m, b+88)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto a
}
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, d, f, g, c, e, h, i int32
	var r, s, t, u, v, w, x, y, z, A, B int64
	j = m.G0
	b = j - 128
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != -2147483643 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1264(m, b, l2, l, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	r = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = r
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 128
	return
d:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto d
	}
	h = b + 112
	Fn2181(m, h, l1)
	a = m.M
	i = b + 40
	Fn2182(m, i, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	base.MemoryCopy(m, e, i, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
b:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto e
	}
	f = b + 112
	Fn2181(m, f, l1)
	a = m.M
	g = b + 40
	Fn2182(m, g, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	c = m.G1
	s = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	base.MemoryCopy(m, d, g, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var t, b, g, d, h, i, c, j, u, k, l, v, e, n, o, w int32
	var f, p, q, x int32
	var r, s int64
	t = m.G0
	b = t - 96
	m.G0 = b
	if l2 < 0 {
		goto c
	}
	r = 4294967295
	if uint64(l2) < uint64(r) {
		goto d
	}
	s = r
e:
	g = base.I32_wrap_i64(s)
	if uint32(l3) < 1000000 {
		i = l3
		c = g
		goto f
	}
	d = base.I32_div_u_s(l3, int32(1000000))
	h = d + g
	if uint32(h) < uint32(d) {
		goto a
	}
	i = l3 - d*1000000
	c = h
f:
	if 86399 < uint32(c) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	j = 60
	u = base.I32_rem_u_s(c, j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(u)
	k = 3600
	l = base.I32_div_u_s(c, k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(l)
	v = base.I32_div_u_s((c-l*k)&65535, j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(v)
b:
	m.G0 = b + 96
	return
g:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto g
	}
	p = b + 80
	Fn2181(m, p, l1)
	a = m.M
	q = b + 8
	Fn2182(m, q, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 43
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 61997
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -2147483577
	base.MemoryCopy(m, f, q, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto h
	}
	n = b + 80
	Fn2181(m, n, l1)
	a = m.M
	o = b + 8
	Fn2182(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 41832
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -2147483577
	base.MemoryCopy(m, e, o, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
d:
	s = l2
	goto e
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, d, c, l, n, e, f, g, h, i, o, p, q, r, B int32
	var j, s, t, u, v, C, k, w, x, D, y, E, F, G, H int32
	var z, I int64
	A = m.G0
	b = A - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(d) < uint32(l4) {
		goto c
	}
	c = l4
d:
	l = 1
	n = 0
	e = l3
	f = l4
	g = n
	h = n
	i = l
e:
	if f != 0 {
		goto f
	}
	o = c - h
	if uint32(c) < uint32(o) {
		goto g
	}
	p = o
h:
	t = p
	u = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	v = m.G2
	z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(v+144)<<(uint(z)%64) | base.I64_extend_i32_u(b+96)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(v+145)<<(uint(z)%64) | base.I64_extend_i32_u(l2)
	C = m.G1
	Fn214(m, b+12, C+1321, b+24)
	a = m.M
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto j
	}
	w = b + 96
	Fn2181(m, w, l1)
	a = m.M
	x = b + 24
	Fn2182(m, x, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = I
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	y = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	base.MemoryCopy(m, k, x, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch E + y {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	m.G0 = b + 112
	return
c:
	c = d
	goto d
m:
	t = c + l - j
	u = s
	goto i
f:
	q = g + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = base.B2i32(r == 10)
	if r == 10 {
		goto n
	}
	j = h
o:
	s = i + B
	if g != d {
		e = e + 1
		f = f + -1
		g = q
		h = j
		i = s
		goto e
	}
	goto m
g:
	p = 0
	goto h
n:
	j = q
	goto o
b:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.Env.Free(m, H)
	a = m.M
	goto a
j:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G != 0 {
		goto b
	}
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, i, d, f, e, o, p, g, q, r, s, t, u int32
	var v, w, h, x, j, y, z, A, B, C, D, E, F, G, H, c int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 2 {
		goto c
	}
	n = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+473920, 4)
	a = m.M
	if o != 0 {
		c = i
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto d
	}
	g = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75101, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(s+167)<<32 | base.I64_extend_i32_u(l0+164)
	t = m.G1
	u = Fn421(m, d, f, t+3861, b+8)
	a = m.M
	if u == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+473916, 4)
	a = m.M
	c = H
	goto a
b:
	B = m.G1
	C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, B+209096, 1)
	a = m.M
	c = C
	goto a
d:
	v = m.G1
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+75102, 2)
	a = m.M
	if w != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(h)
	x = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(x+167)<<32 | base.I64_extend_i32_u(l0+164)
	j = m.G1
	y = Fn421(m, b+8, j+521756, j+3861, b+24)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	z = m.G1
	A = Fn838(m, b+8, z+75099, 2)
	a = m.M
	if A != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn2247(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var X, bA, G, bB, H, bC, Y, bD, I, bE, bF, Z, aa, ab, bG, ac int64
	var ad, ae, af, ag, ah, bH, bI, bJ, bK, J, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, bL, K, bM, L, bN, ay int64
	var bO, N, bP, O, bQ, az, bR, P, bS, bT, aA, aB, aC, bU, aD, aE int64
	var aF, aG, aH, aI, bV, bW, bX, bY, Q, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, bZ, R, b0, S, b1, aZ, b2 int64
	var a0, b3, b4, b5, b6, a1, a2, q, a3, a4, r, a5, e, a6, a7, s int64
	var a8, a9, ba, bb, t, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var b7, d, b, b8, u, l, b9, v, h, w, n, bu, x, bv, T, U int32
	var y, bw, i, z, ca, c, f, g, cb, A, o, cc, B, j, C, p int32
	var bx, D, by, V, W, E, bz, k, F int32
	_, _ = b9, cc
	X = 0
	b7 = m.G0
	d = b7 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	b = d + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + l3
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u != 0 {
		goto a
	}
	n = 0
b:
	bu = l3 - n
	x = bu & 7
	bv = bu & -8
	if uint32(bv) <= uint32(n) {
		y = n
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	T = n
	J = bI
	ai = bH
	aj = bJ
	ak = bK
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2+T)))
	am = aj ^ al
	an = ai + am
	ao = J + ak
	ap = base.I64_rotl(J, int64(13)) ^ ao
	aq = an + ap
	ar = aq ^ base.I64_rotl(ap, int64(17))
	as = an ^ base.I64_rotl(am, int64(16))
	at = 32
	au = as + base.I64_rotl(ao, at)
	av = base.I64_rotl(as, int64(21)) ^ au
	aw = base.I64_rotl(aq, at)
	ax = au ^ al
	U = T + 8
	if uint32(U) < uint32(bv) {
		T = U
		J = ar
		ai = aw
		aj = av
		ak = ax
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	y = U
c:
	bw = 4
	if uint32(bw) <= uint32(x) {
		goto e
	}
	i = 0
	K = 0
f:
	if uint32(x) <= uint32(i|1) {
		z = i
		L = K
		goto g
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(l2+y+i))))
	z = i | 2
	L = bM<<(uint(base.I64_extend_i32_u(i<<3))%64) | K
g:
	if uint32(x) <= uint32(z) {
		ay = L
		goto h
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(l2+(z+y)))))
	ay = bN<<(uint(base.I64_extend_i32_u(z<<3))%64) | L
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
i:
	ca = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(ca)
	c = d + 8
	f = d + 79
	g = 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cb + g
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if A != 0 {
		goto j
	}
	p = 0
k:
	bx = g - p
	D = bx & 7
	by = bx & -8
	if uint32(by) <= uint32(p) {
		E = p
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bY = *(*int64)(unsafe.Add(a, uint32(c)))
	V = p
	Q = bW
	aJ = bV
	aK = bX
	aL = bY
m:
	aM = *(*int64)(unsafe.Add(a, uint32(f+V)))
	aN = aK ^ aM
	aO = aJ + aN
	aP = Q + aL
	aQ = base.I64_rotl(Q, int64(13)) ^ aP
	aR = aO + aQ
	aS = aR ^ base.I64_rotl(aQ, int64(17))
	aT = aO ^ base.I64_rotl(aN, int64(16))
	aU = 32
	aV = aT + base.I64_rotl(aP, aU)
	aW = base.I64_rotl(aT, int64(21)) ^ aV
	aX = base.I64_rotl(aR, aU)
	aY = aV ^ aM
	W = V + 8
	if uint32(W) < uint32(by) {
		V = W
		Q = aS
		aJ = aX
		aK = aW
		aL = aY
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(c))) = aY
	E = W
l:
	bz = 4
	if uint32(bz) <= uint32(D) {
		goto n
	}
	k = 0
	R = 0
o:
	if uint32(D) <= uint32(k|1) {
		F = k
		S = R
		goto p
	}
	b0 = int64(*(*uint16)(unsafe.Add(a, uint32(f+E+k))))
	F = k | 2
	S = b0<<(uint(base.I64_extend_i32_u(k<<3))%64) | R
p:
	if uint32(D) <= uint32(F) {
		aZ = S
		goto q
	}
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(f+(F+E)))))
	aZ = b1<<(uint(base.I64_extend_i32_u(F<<3))%64) | S
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
r:
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a1 = b4 | b3<<56
	a2 = b5 ^ a1
	q = 16
	a3 = a2 + b6
	a4 = base.I64_rotl(a2, q) ^ a3
	r = 21
	a5 = a0 + b2
	e = 32
	a6 = a4 + base.I64_rotl(a5, e)
	a7 = base.I64_rotl(a4, r) ^ a6
	s = 13
	a8 = base.I64_rotl(a0, s) ^ a5
	a9 = a3 + a8
	ba = a7 + (base.I64_rotl(a9, e) ^ 255)
	bb = base.I64_rotl(a7, q) ^ ba
	t = 17
	bc = a9 ^ base.I64_rotl(a8, t)
	bd = a6 ^ a1 + bc
	be = bb + base.I64_rotl(bd, e)
	bf = base.I64_rotl(bb, r) ^ be
	bg = bd ^ base.I64_rotl(bc, s)
	bh = bg + ba
	bi = bf + base.I64_rotl(bh, e)
	bj = base.I64_rotl(bf, q) ^ bi
	bk = bh ^ base.I64_rotl(bg, t)
	bl = bk + be
	bm = bj + base.I64_rotl(bl, e)
	bn = base.I64_rotl(bj, r) ^ bm
	bo = base.I64_rotl(bk, s) ^ bl
	bp = bo + bi
	bq = bn + base.I64_rotl(bp, e)
	br = base.I64_rotl(bo, t) ^ bp
	bs = base.I64_rotl(br, s) ^ (br + bm)
	bt = bs + bq
	return base.I64_rotl(base.I64_rotl(bn, q)^bq, r) ^ base.I64_rotl(bs, t) ^ base.I64_rotl(bt, e) ^ bt
a:
	l = 8 - u
	b9 = base.B2i32(uint32(l3) < uint32(l))
	if uint32(l3) < uint32(l) {
		goto s
	}
	v = l
t:
	if 4 <= uint32(v) {
		goto u
	}
	h = 0
	G = 0
v:
	if uint32(v) <= uint32(h|1) {
		w = h
		H = G
		goto w
	}
	bB = int64(*(*uint16)(unsafe.Add(a, uint32(l2+h))))
	w = h | 2
	H = bB<<(uint(base.I64_extend_i32_u(h<<3))%64) | G
w:
	if uint32(v) <= uint32(w) {
		Y = H
		goto x
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(l2+w))))
	Y = bC<<(uint(base.I64_extend_i32_u(w<<3))%64) | H
x:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	I = bD | Y<<(uint(base.I64_extend_i32_u(u<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	if uint32(l3) < uint32(l) {
		goto y
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Z = bF ^ I
	aa = bE + Z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = ab + bG
	ad = base.I64_rotl(ab, int64(13)) ^ ac
	ae = aa + ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ base.I64_rotl(ad, int64(17))
	af = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ae, af)
	ag = aa ^ base.I64_rotl(Z, int64(16))
	ah = ag + base.I64_rotl(ac, af)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ag, int64(21)) ^ ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ah ^ I
	n = l
	goto b
u:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	h = 4
	G = bA
	goto v
s:
	v = l3
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + l3
	goto i
e:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l2+y))))
	i = bw
	K = bL
	goto f
j:
	o = 8 - A
	cc = base.B2i32(uint32(g) < uint32(o))
	if uint32(g) < uint32(o) {
		goto z
	}
	B = o
A:
	if 4 <= uint32(B) {
		goto B
	}
	j = 0
	N = 0
C:
	if uint32(B) <= uint32(j|1) {
		C = j
		O = N
		goto D
	}
	bP = int64(*(*uint16)(unsafe.Add(a, uint32(f+j))))
	C = j | 2
	O = bP<<(uint(base.I64_extend_i32_u(j<<3))%64) | N
D:
	if uint32(B) <= uint32(C) {
		az = O
		goto E
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(f+C))))
	az = bQ<<(uint(base.I64_extend_i32_u(C<<3))%64) | O
E:
	bR = *(*int64)(unsafe.Add(a, uint32(c)+48))
	P = bR | az<<(uint(base.I64_extend_i32_u(A<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = P
	if uint32(g) < uint32(o) {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aA = bT ^ P
	aB = bS + aA
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	aD = aC + bU
	aE = base.I64_rotl(aC, int64(13)) ^ aD
	aF = aB + aE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF ^ base.I64_rotl(aE, int64(17))
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aF, aG)
	aH = aB ^ base.I64_rotl(aA, int64(16))
	aI = aH + base.I64_rotl(aD, aG)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aH, int64(21)) ^ aI
	*(*int64)(unsafe.Add(a, uint32(c))) = aI ^ P
	p = o
	goto k
B:
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	j = 4
	N = bO
	goto C
z:
	B = g
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A + g
	goto r
n:
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(f+E))))
	k = bz
	R = bZ
	goto o
}
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, z, l, e, A, B, n, C, f, D, b, E, o, p, i, q int32
	var F, g, r, G, c, h, s, H, t, u, v, w, x, y, I, d int32
	var J, j, K int32
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l
f:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if B != A+310 {
		goto g
	}
	n = e
h:
	C = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if f != 0 {
		goto i
	}
	o = 0
	p = C + 310
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if o != 0 {
		g = i
		goto b
	}
	if i == 0 {
		q = p
		goto c
	}
	g = i
b:
	if g != 0 {
		j = g
		goto d
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = G
k:
	if c != -1 {
		goto l
	}
	j = 0
d:
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0]))) = z
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if r != 0 {
		e = r
		goto f
	}
	goto e
c:
	F = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = F
	goto b
m:
	if b == 0 {
		goto e
	}
	q = b
	goto c
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if E&2 != 0 {
		goto m
	}
	o = base.B2i32(b == 0)
	p = b
	goto j
i:
	D = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if b == D+310 {
		n = f
		goto h
	}
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if t != 0 {
		d = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto p
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		d = v
		goto a
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto q
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		d = x
		goto a
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y != 0 {
		goto r
	}
	d = 0
a:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J + -1
	j = d
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == c {
		goto s
	}
	s = h
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	if h != c {
		c = h
		goto k
	}
	goto o
s:
	s = c + 1
	goto t
r:
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	d = I
	goto a
}
func Fn2270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, d, e, y, l, f, n, o, z, A, g, B, p, C int32
	var q, h, r, i, s, j, D, k, E, c, t, u, F int32
	var G, H, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = x
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	if y == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 1073741824 {
		i = f
		s = n
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	j = i
	goto b
g:
	h = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		j = h
		goto b
	}
	i = h
	s = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	z = Fn436(m, b+28, o+206318, 24)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto h
e:
	l = d + 1
	goto f
}
func Fn2271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, d, e, y, l, f, n, o, z, A, g, B, p, C int32
	var q, h, r, i, s, j, D, k, E, c, t, u, F int32
	var G, H, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = x
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	if y == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 1073741824 {
		i = f
		s = n
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	j = i
	goto b
g:
	h = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		j = h
		goto b
	}
	i = h
	s = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	z = Fn436(m, b+28, o+206318, 24)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto h
e:
	l = d + 1
	goto f
}
func Fn2272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, d, e, y, l, f, n, o, z, A, g, B, p, C int32
	var q, h, r, i, s, j, D, k, E, c, t, u, F int32
	var G, H, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = x
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = base.B2i32(e == d)
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	if y == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 1073741824 {
		i = f
		s = n
		goto a
	}
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	j = i
	goto b
g:
	h = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		j = h
		goto b
	}
	i = h
	s = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	z = Fn436(m, b+28, o+206318, 24)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto h
e:
	l = d + 1
	goto f
}
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, y, l, d, z, A, n, B, e, C, b, D, o, p, i, q int32
	var E, f, r, F, c, g, s, t, u, v, w, x, G, h, H, j int32
	var I int32
	k = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = l
f:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if A != z+307 {
		goto g
	}
	n = d
h:
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if e != 0 {
		goto i
	}
	o = 0
	p = B + 307
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if o != 0 {
		f = i
		goto b
	}
	if i == 0 {
		q = p
		goto c
	}
	f = i
b:
	if f != 0 {
		j = f
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	c = F
k:
	if c != -1 {
		goto l
	}
	j = 0
d:
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0]))) = y
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if r != 0 {
		d = r
		goto f
	}
	goto e
c:
	E = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = E
	goto b
m:
	if b == 0 {
		goto e
	}
	q = b
	goto c
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if D&2 != 0 {
		goto m
	}
	o = base.B2i32(b == 0)
	p = b
	goto j
i:
	C = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == C+307 {
		n = e
		goto h
	}
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if t == 0 {
		goto p
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		h = u
		goto a
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if v == 0 {
		goto q
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		h = w
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if x != 0 {
		goto r
	}
	h = 0
a:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = H + -1
	j = h
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g == c {
		goto s
	}
	s = g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = s
	if g != c {
		c = g
		goto k
	}
	goto o
s:
	s = c + 1
	goto t
r:
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	h = G
	goto a
}
func Fn2325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, d, b, g, i, e, c, h, j, f int32
	var n, o, p, q, r, s, t, u, v, w int64
	k = 0
	l = m.G0
	d = l - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(k)
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == k {
		goto c
	}
	if l2 == 0 {
		i = 1
		goto a
	}
	g = m.Env.Malloc(m, l2)
	a = m.M
	if g == 0 {
		goto d
	}
	if l2 == 0 {
		i = g
		goto a
	}
	base.MemoryCopy(m, g, l1, l2)
	i = g
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	e = m.G1
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto e
	}
	if l2 == 0 {
		j = 1
		goto b
	}
	h = m.Env.Malloc(m, l2)
	a = m.M
	if h == 0 {
		goto f
	}
	if l2 == 0 {
		j = h
		goto b
	}
	base.MemoryCopy(m, h, l1, l2)
	j = h
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	f = m.G1
	s = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	Fn1259(m, d+8)
	a = m.M
	m.G0 = d + 48
	return
f:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, X, b, C, t, f, j, o, Y, D, u, Z, E, aa, c, e int32
	var l, F, ab, ac, ad, ae, G, g, h, i, n, H, I, v, J, K int32
	var L, N, O, P, Q, af, R, S, T, U, w, k, V, ag, ah, ai int32
	var aj, r, p, ak, al, am, x, y, an, ao, ap, d, s, z, q int32
	var W, aq, A float64
	var ar, as, at, au, av int64
	B = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	C = b + 8
	t = l1 + l2
	if l2 != 0 {
		goto j
	}
	g = l1
	h = B
	i = 0
a:
	if g == t {
		r = h
		p = i
		goto e
	}
	n = t
k:
	H = -1
	I = n + H
	v = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if H < v {
		w = I
		k = v
		goto l
	}
	J = n + -2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = base.I32_extend8_s(K)
	if L < -64 {
		goto m
	}
	T = J
	U = K & 31
n:
	w = T
	k = U<<6 | v&63
l:
	if uint32(k+-9) < 5 {
		goto c
	}
	if k == 32 {
		goto c
	}
	if uint32(k) < 133 {
		goto b
	}
	V = int32(uint32(k) >> 8)
	switch V + -22 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto p
	case 26:
		goto q
	default:
	}
	if V != 0 {
		goto b
	}
	ai = m.G1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+462138+k&255))))
	if aj&1 == 0 {
		goto b
	}
c:
	if g != w {
		n = w
		goto k
	}
	r = h
	p = i
e:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r - p
	*(*int32)(unsafe.Add(a, uint32(C))) = l1 + p
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2255(m, b+16, ak, al)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if am != 1 {
		goto r
	}
	Fn1823(m, b+36, l1, l2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x == -1 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2255(m, b+48, y, an)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ao == 0 {
		goto s
	}
	if x == 0 {
		goto h
	}
	m.Env.Free(m, y)
	a = m.M
h:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto t
	}
	if l2 == 0 {
		z = 1
		goto i
	}
	s = m.Env.Malloc(m, l2)
	a = m.M
	if s == 0 {
		goto u
	}
	if l2 == 0 {
		z = s
		goto i
	}
	base.MemoryCopy(m, s, l1, l2)
	z = s
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	q = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
v:
	m.G0 = b + 64
	return
j:
	f = l1
	j = B
w:
	o = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if o <= -1 {
		goto x
	}
	c = f + 1
	e = o & 255
f:
	l = c - f + j
	if uint32(e+-9) < 5 {
		goto d
	}
	if e == 32 {
		goto d
	}
	if uint32(e) < 133 {
		g = c
		h = l
		i = j
		goto a
	}
	F = int32(uint32(e) >> 8)
	switch F + -22 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		g = c
		h = l
		i = j
		goto a
	case 10:
		goto z
	case 26:
		goto A
	default:
	}
	if F != 0 {
		g = c
		h = l
		i = j
		goto a
	}
	ab = m.G1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+462138+e&255))))
	if ac&1 == 0 {
		g = c
		h = l
		i = j
		goto a
	}
d:
	if c != t {
		f = c
		j = l
		goto w
	}
	G = 0
	r = G
	p = G
	goto e
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	D = Y & 63
	u = o & 31
	if !(4294967263 < uint32(o)) {
		c = f + 2
		e = u<<6 | D
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	E = D<<6 | Z&63
	if !(4294967280 <= uint32(o)) {
		c = f + 3
		e = E | u<<12
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	c = f + 4
	e = E<<6 | aa&63 | u<<18&1835008
	goto f
z:
	ad = m.G1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+462138+e&255))))
	if ae&2 == 0 {
		g = c
		h = l
		i = j
		goto a
	}
	goto d
A:
	if e != 12288 {
		g = c
		h = l
		i = j
		goto a
	}
	goto d
y:
	if e != 5760 {
		g = c
		h = l
		i = j
		goto a
	}
	goto d
B:
	r = h - g + n
	p = i
	goto e
m:
	N = n + -3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = base.I32_extend8_s(O)
	if P < -64 {
		goto C
	}
	R = N
	S = O & 15
D:
	T = R
	U = S<<6 | L&63
	goto n
C:
	Q = n + -4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = Q
	S = af&7<<6 | P&63
	goto D
b:
	goto B
p:
	ag = m.G1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+462138+k&255))))
	if ah&2 != 0 {
		goto c
	}
	goto b
q:
	if k == 12288 {
		goto c
	}
	goto b
o:
	if k == 5760 {
		goto c
	}
	goto b
u:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto v
r:
	aq = *(*float64)(unsafe.Add(a, uint32(b)+24))
	A = aq
	goto g
s:
	W = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		A = W
		goto g
	}
	m.Env.Free(m, y)
	a = m.M
	A = W
	goto g
}
func Fn2394(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, e, s, t, i, u, d, j, k, v, c, w, l, g, f int32
	var x, n, o, y, h, z, p int32
	var A, B, C, D, q, E, F, G, H, I, J, K, L int64
	r = m.G0
	b = r - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn297(m, b+40, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch t {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	i = m.G1
	u = m.G0
	d = u - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 206143
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	j = m.G2
	q = 32
	k = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(j+28)<<(uint(q)%64) | base.I64_extend_i32_u(d+k)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(j+k)<<(uint(q)%64) | base.I64_extend_i32_u(d)
	v = m.G1
	Fn217(m, v+3518, d+16, i+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return p
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2390(m, b, w)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	if g == 1073741823 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		h = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = c
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + 1
	p = h
	goto b
e:
	p = 0
	goto b
f:
	f = b + 48
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = H
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == -1 {
		goto g
	}
	Fn1259(m, e)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = L
	h = 0
	goto a
}
func Fn2395(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, e, s, t, i, u, d, j, k, v, c, w, l, g, f int32
	var x, n, o, y, h, z, p int32
	var A, B, C, D, q, E, F, G, H, I, J, K, L int64
	r = m.G0
	b = r - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn297(m, b+40, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch t {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	i = m.G1
	u = m.G0
	d = u - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 206177
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	j = m.G2
	q = 32
	k = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(j+28)<<(uint(q)%64) | base.I64_extend_i32_u(d+k)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(j+k)<<(uint(q)%64) | base.I64_extend_i32_u(d)
	v = m.G1
	Fn217(m, v+3518, d+16, i+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return p
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2390(m, b, w)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	if g == 1073741823 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		h = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = c
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + 1
	p = h
	goto b
e:
	p = 0
	goto b
f:
	f = b + 48
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = H
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == -1 {
		goto g
	}
	Fn1259(m, e)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = L
	h = 0
	goto a
}
func Fn2446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, e, s, t, j, f, k, l, n, o, H, I, g, u int32
	var v, w, x, p, J, c, q, y, K, z, r, L, N, O, P, Q int32
	var h, A, d, B, C, i, D, E, R, S, T int32
	F = m.G0
	b = F - 144
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s == t {
		E = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = b + 128
	k = e
	l = s
d:
	n = 72
	base.MemoryCopy(m, b+n, l, n)
	o = l + n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	if I <= 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == -1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if p != x {
		goto b
	}
	J = m.G0
	c = J - 16
	m.G0 = c
	q = 4
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = y << 1
	if uint32(q) < uint32(z) {
		goto h
	}
	r = q
i:
	Fn259(m, c+q, y, K, r, 8, 16)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G1
	T = m.G1
	Fn217(m, T+206009, 145, S+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn1884(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	R = base.I32_div_u_s(E-e, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	Fn1885(m, l1)
	a = m.M
	m.G0 = b + 144
	return
l:
	E = D
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	i = 72
	base.MemoryCopy(m, b, b+i, i)
	base.MemoryCopy(m, k, b, i)
	D = k + i
	if o != t {
		k = D
		l = o
		goto d
	}
	goto l
g:
	d = m.Env.Malloc(m, int32(48))
	a = m.M
	if d == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	B = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	C = B
	goto c
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = Q + p<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	A = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	C = p + A
	goto c
h:
	r = z
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	m.G0 = c + 16
	goto b
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, f, j, k, s, t, u, v, w, d, x, e, g, h int32
	var c, l, n, i, o, y, p int32
	var z, A, B int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2531(m, b+8, r, l2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	z = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = b + 48
	return
d:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if j == 0 {
		goto f
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto g
	}
	v = m.G1
	w = m.G1
	Fn217(m, w+206009, 145, v+494064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		p = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	p = y
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto i
	}
	g = 1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
j:
	n = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto e
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, x, d)
	g = e
	goto b
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, d, o, p, q, r, f, e, c, g, h int32
	var i, j, k, l, s, t, u, v int64
	n = m.G0
	b = n - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 55058
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 55071
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if o == 2 {
		goto a
	}
	p = m.G1
	Fn450(m, b+48, p+604404, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 1 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = l
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = k
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = v
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
b:
	m.G0 = b + 96
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		Fn1874(m, l0, f+8, l2, l3)
		a = m.M
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
d:
	h = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p, c, e, f, g, h int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	i = m.G0
	b = i - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if k&16 != 0 {
		goto c
	}
	l = m.G6
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= d {
		goto a
	}
	n = m.G6
	*(*int32)(unsafe.Add(a, uint32(n))) = d + 1
	if d == 1073741823 {
		goto a
	}
	o = m.G6
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if d != 0 {
		goto a
	}
	p = m.G6
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < 1073741824 {
		goto e
	}
	f = m.G1
	q = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	h = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
f:
	m.G0 = b + 48
	return
d:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	g = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	if e == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto b
}
func Fn2558(m *base.Module, l0 int32) {
	a := m.M
	var w, e, h, x, y, z, i, j, A, b, B, C, D, E, k, F int32
	var d, l, n, o, G, p, H, q, I, r, J, K, f, L, s, g int32
	var t, N, u, O, c, P, v, Q int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	if e <= -1 {
		goto d
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = e + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[1]))))
	if x == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.Env.Free(m, z)
	a = m.M
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if uint32(i) < 2 {
		goto a
	}
	switch i + -2 {
	default:
	case 1:
		goto g
	}
	j = m.G1
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 474417
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 595332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2771(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = m.G1
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 205917
	P = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(P+v)<<32 | base.I64_extend_i32_u(c)
	Q = m.G1
	Fn217(m, Q+3861, c+v, u+526156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = m.G1
	Fn167(m, N+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	f = K - 16
	m.G0 = f
	if e != -1 {
		goto j
	}
	L = m.G2
	s = 8
	g = m.G1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(L+s)<<32 | base.I64_extend_i32_u(g+525684)
	Fn217(m, g+3861, f+s, g+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = m.G8
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < k {
		goto k
	}
	F = m.G8
	*(*int32)(unsafe.Add(a, uint32(F))) = k + 1
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if l == 0 {
		goto h
	}
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	G = m.G8
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < p {
		goto c
	}
	H = m.G8
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	if q != 0 {
		goto c
	}
	I = m.G8
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
c:
	r = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0]))) = J + -1
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.Env.Free(m, D)
	a = m.M
	goto a
j:
	t = m.G1
	Fn217(m, t+205296, 125, t+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2594(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, c, d, e, E, l, n, o, i, j, f, g, F int32
	var p, q, r, s, t, u, v, G, w, H, x, I, y, z, h, k int32
	var J, K, L int32
	var A int64
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = C
	d = D
b:
	if d != 0 {
		goto c
	}
	k = 0
a:
	m.G0 = b + 48
	return k
d:
	L = m.G1
	Fn167(m, L+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = m.G1
	Fn167(m, K+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = m.G1
	Fn167(m, J+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = 0
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if F == 61 {
		goto i
	}
	p = 1
	q = g + p
	if f != q {
		g = q
		goto h
	}
	s = 0
	t = p
	u = f
j:
	Fn2595(m, b+36, c, u)
	a = m.M
	Fn2595(m, b+20, t, s)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	v = base.I32_wrap_i64(A)
	if v != -2 {
		goto k
	}
	k = 0
	goto a
c:
	e = 0
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+e))))
	if E == 38 {
		goto m
	}
	l = 1
	n = e + l
	if d != n {
		e = n
		goto l
	}
	i = l
	j = 0
	f = d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if f == 0 {
		c = i
		d = j
		goto b
	}
	goto g
m:
	o = e + 1
	i = c + o
	j = d - o
	f = e
	goto n
i:
	r = g + 1
	s = f - r
	t = c + r
	u = g
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = m.Env.PyUnicode_FromStringAndSize(m, x, I)
	a = m.M
	if y == 0 {
		goto f
	}
	if v < 1 {
		goto o
	}
	m.Env.Free(m, x)
	a = m.M
o:
	z = m.Env.PyUnicode_FromStringAndSize(m, w, H)
	a = m.M
	if z == 0 {
		goto e
	}
	if G < 1 {
		goto p
	}
	m.Env.Free(m, w)
	a = m.M
p:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	k = h
	goto a
}
func Fn2596(m *base.Module, l0 int32) {
	a := m.M
	var y, e, h, i, z, A, B, j, d, k, l, C, n, D, c, o int32
	var p, q, E, r, F, s, G, t, H, I, f, J, u, g, v, K int32
	var w, L, b, N, x, O int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	y = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	if e <= -1 {
		I = m.G0
		f = I - 16
		m.G0 = f
		if e != -1 {
			v = m.G1
			Fn217(m, v+205296, 125, v+525932)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			J = m.G2
			u = 8
			g = m.G1
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(J+u)<<32 | base.I64_extend_i32_u(g+525684)
			Fn217(m, g+3861, f+u, g+525916)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		h = m.G1
		i = e + 1
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = i
		z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[1]))))
		if z == 0 {
			j = i
		} else {
			A = m.G1
			Fn186(m)
			a = m.M
			B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
			j = B
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if 0 < j {
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = l
				if l != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		} else {
			Fn224(m, d)
			a = m.M
		}
		C = m.G8
		n = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < n {
		} else {
			D = m.G8
			*(*int32)(unsafe.Add(a, uint32(D))) = n + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			K = m.G1
			Fn167(m, K+525396)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if o == 0 {
				w = m.G1
				L = m.G0
				b = L - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = w + 205917
				N = m.G2
				x = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(N+x)<<32 | base.I64_extend_i32_u(b)
				O = m.G1
				Fn217(m, O+3861, b+x, w+526156)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[o].(func(*base.Module, int32))(m, l0)
				a = m.M
				p = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = q
					if q != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
				E = m.G8
				r = *(*int32)(unsafe.Add(a, uint32(E)))
				if 1073741823 < r {
				} else {
					F = m.G8
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(F))) = s
					if s != 0 {
					} else {
						G = m.G8
						m.Env.X_Py_Dealloc(m, G)
						a = m.M
					}
				}
				t = m.G1
				H = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
				*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))) = H + -1
				return
			}
		}
	}
}
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, s, b, i, t, d, e, u, v, w, x, y, f, j, z, k int32
	var c, A, g, B, C, l, n, o, p int32
	var D, E, F, G, H, I, J, K, L, q, N, O, P, Q, r int64
	h = 0
	s = m.G0
	b = s - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, b+48)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	t = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t != d {
		goto d
	}
	l = -1
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	n = 0
	r = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
g:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	n = 1
	r = Q
	goto f
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -8589934592
	goto a
d:
	Fn431(m, b+48, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B != 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+56))
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = C
	q = L
	goto e
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto i
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if w == 2 {
		goto j
	}
	Fn187(m, b+95)
	a = m.M
j:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if v == y {
		goto g
	}
	f = b + 16
	j = 0
	z = m.G0
	k = 48
	c = z - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(A)
	Fn3039(m, c+36, c+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	m.G0 = c + k
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 16
	H = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
i:
	Fn189(m, b+16)
	a = m.M
	goto k
}
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, c, e, i, v, j, k, l, d, w, f, x, y, z, A, B int32
	var g, n, C, o, b, D, h, p, q, r, s, E int32
	var F, G, H, I, J, K, L, N, t int64
	u = m.G0
	c = u - 48
	m.G0 = c
	e = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if e == 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	i = m.Env.PyUnicode_FromStringAndSize(m, l4, l5)
	a = m.M
	if i != 0 {
		d = i
		goto a
	}
	v = m.G1
	Fn167(m, v+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G1
	Fn167(m, E+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.Env.PyDict_SetItem(m, l1, e, d)
	a = m.M
	if -1 < w {
		t = 0
		goto g
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto h
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if z == 2 {
		goto i
	}
	Fn187(m, c+47)
	a = m.M
i:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if y == B {
		goto f
	}
	g = c + 8
	n = 0
	C = m.G0
	o = 48
	b = C - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn3039(m, b+36, b+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	m.G0 = b + o
j:
	h = c + 8
	J = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	t = 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	m.G0 = c + 48
	return
e:
	j = m.G15
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
		d = j
		goto a
	}
	l = m.G15
	*(*int32)(unsafe.Add(a, uint32(l))) = k + 1
	d = l
	goto a
h:
	Fn189(m, c+8)
	a = m.M
	goto j
}
func Fn2626(m *base.Module, l0 int32) {
	a := m.M
	var v, c, w, x, j, y, k, e, z, A, l, n, o, B, g, f int32
	var p, h, C, D, E, F, G, H, q, I, r, J, i, K, d, L int32
	var s, N, O, t, b, P, Q int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 100
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	if x == 2 {
		goto c
	}
	Fn2625(m, c+8)
	a = m.M
c:
	j = m.G1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = uint8(k)
	if y != k {
		goto b
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = 0
	A = m.Env.PyEval_SaveThread(m)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(l)
	if l == n {
		goto d
	}
	m.Env.PyEval_RestoreThread(m, A)
	a = m.M
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))) = z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))))
	if B == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	p = f + 1
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if uint32(p) < uint32(h) {
		goto e
	}
	C = m.G1
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[49]))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	G = m.G46
	H = m.G47
	if F&16384 != 0 {
		goto f
	}
	q = G
g:
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
a:
	m.G0 = c + 16
	return
h:
	N = m.G1
	O = m.G0
	t = 32
	b = O - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	P = m.G2
	u = base.I64_extend_i32_u(P+t) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+12)
	Q = m.G1
	Fn217(m, Q+1375, b+16, N+493616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = m.G1
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + 38903
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 15
	L = m.G1
	s = L + 595032
	Fn781(m, 0, d+8, s, d+12, s, i+474670, 65, i+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(h) <= uint32(f) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(I+f<<2))) = l0
	r = m.G1
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50]))) = p
	goto a
f:
	q = H
	goto g
}
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, A, B, C, D, r, s, t, u, v, E, w, g, F, h, i int32
	var G, H, x, y, aj, I, j, J, k, l, K, L, f, n, N, O int32
	var o, p, ak, P, Q, R, S, T, U, V, q, al, W, am, X, Y int32
	var Z, an, ao, aa, b, ap, aq, ar, as, ab, c, at, au, av, aw, ac int32
	var d, ax, ay, az, aA, ad, e, aB, aC, ae int32
	var af, ag, ah, ai int64
	_ = ak
	z = 2
	A = -4
	B = l1<<(uint(z)%32) + A
	C = int32(uint32(l1) >> 1)
	D = l0 + C<<(uint(z)%32)
	r = l0
	s = l2
	t = D
	u = l2 + B
	v = l0 + B
	E = C
	w = D + A
a:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(h) <= uint32(g) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(h) <= uint32(i) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = 12
	x = *(*int32)(unsafe.Add(a, uint32(G+i*H)+8))
	y = *(*int32)(unsafe.Add(a, uint32(G+g*H)+8))
	aj = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto d
	}
	I = i
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(k) <= uint32(j) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(k) <= uint32(l) {
		goto g
	}
	K = s + 4
	L = 2
	f = r + base.B2i32(uint32(y) <= uint32(x))<<(uint(L)%32)
	n = t + aj<<(uint(L)%32)
	N = *(*int32)(unsafe.Add(a, uint32(J)+4))
	O = 12
	o = *(*int32)(unsafe.Add(a, uint32(N+l*O)+8))
	p = *(*int32)(unsafe.Add(a, uint32(N+j*O)+8))
	ak = base.B2i32(uint32(o) < uint32(p))
	if uint32(o) < uint32(p) {
		goto h
	}
	P = j
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = P
	Q = -4
	if uint32(o) < uint32(p) {
		goto j
	}
	R = 0
k:
	S = w + R
	if uint32(p) <= uint32(o) {
		goto l
	}
	T = 0
m:
	U = v + T
	V = E + -1
	if V != 0 {
		r = f
		s = K
		t = n
		u = u + Q
		v = U
		E = V
		w = S
		goto a
	}
	q = S + 4
	if l1&1 == 0 {
		Y = f
		Z = n
		goto n
	}
	al = base.B2i32(uint32(f) < uint32(q))
	if uint32(f) < uint32(q) {
		goto o
	}
	W = n
p:
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	X = 2
	Y = f + al<<(uint(X)%32)
	Z = n + base.B2i32(uint32(q) <= uint32(f))<<(uint(X)%32)
n:
	if Y != q {
		goto q
	}
	if Z == U+4 {
		return
	}
q:
	ae = m.G1
	Fn217(m, ae+83910, 153, ae+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G1
	aA = m.G0
	ad = 32
	e = aA - ad
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	aB = m.G2
	ai = base.I64_extend_i32_u(aB+ad) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+12)
	aC = m.G1
	Fn217(m, aC+1375, e+16, az+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = m.G1
	aw = m.G0
	ac = 32
	d = aw - ac
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	ax = m.G2
	ah = base.I64_extend_i32_u(ax+ac) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah | base.I64_extend_i32_u(d+12)
	ay = m.G1
	Fn217(m, ay+1375, d+16, av+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = m.G1
	as = m.G0
	ab = 32
	c = as - ab
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	at = m.G2
	ag = base.I64_extend_i32_u(at+ab) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+12)
	au = m.G1
	Fn217(m, au+1375, c+16, ar+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = m.G1
	ao = m.G0
	aa = 32
	b = ao - aa
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	ap = m.G2
	af = base.I64_extend_i32_u(ap+aa) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+12)
	aq = m.G1
	Fn217(m, aq+1375, b+16, an+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = g
	goto e
h:
	P = l
	goto i
j:
	R = Q
	goto k
l:
	T = -4
	goto m
o:
	W = f
	goto p
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, e, F, n, s, t, i, u, G, v, w, x, o, j, p, f int32
	var H, y, z, I, A, B, q, J, K, L, k, C, N, D, E, g int32
	var l, O, r, h, b, c int32
	d = 0
	if l4 != 0 {
		goto d
	}
	b = l1
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(l4) < 4 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = e * 16843009
	s = F ^ n
	t = -2139062144
	if (16843008-s|s)&t == t {
		goto f
	}
	i = l3
	u = l4
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == G {
		h = i
		goto b
	}
	v = i + 1
	w = u + -1
	if w != 0 {
		i = v
		u = w
		goto g
	}
	b = v
	c = d
	goto a
b:
	b = h - l3
	c = 1
	goto a
c:
	if uint32(g) < uint32(p) {
		goto h
	}
	b = g
	c = d
	goto a
i:
	if uint32(o) < uint32(l4) {
		goto j
	}
	b = j
	c = d
	goto a
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if e == J {
		h = l3
		goto b
	}
	if l4 != 1 {
		goto k
	}
	b = l3
	c = d
	goto a
f:
	x = l3 & 3
	o = 4 - x
	j = l3 + o
	if uint32(l4) < 9 {
		goto i
	}
	p = l3 + l4
	if uint32(l4+-8) < uint32(o) {
		g = j
		goto c
	}
	f = j
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	y = H ^ n
	z = -2139062144
	if (16843008-y|y)&z != z {
		g = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = I ^ n
	B = -2139062144
	if (16843008-A|A)&B != B {
		g = f
		goto c
	}
	q = f + 8
	if uint32(q) <= uint32(p+-8) {
		f = q
		goto l
	}
	g = q
	goto c
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if e == K {
		h = l3 + 1
		goto b
	}
	if l4 == 2 {
		b = l3
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	if e != L {
		b = l3
		c = d
		goto a
	}
	h = l3 + 2
	goto b
j:
	k = j
	C = l4 + x + -4
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if e == N {
		h = k
		goto b
	}
	D = k + 1
	E = C + -1
	if E != 0 {
		k = D
		C = E
		goto m
	}
	b = D
	c = d
	goto a
h:
	l = g
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if e == O {
		h = l
		goto b
	}
	r = l + 1
	if r != p {
		l = r
		goto n
	}
	b = r
	c = d
	goto a
}
func Fn2680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, l, n, c, q, t, g, u, v, w, x, y, z, A, B, C int32
	var r, D, E, h, F, G, H, I, J, s, S, o, T, a, U, V int32
	var W, X, Y, Z, aa, i, j, K, L, N, k, O, P, d, e int32
	var p, Q, R int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	f = 0
	if uint32(l5) <= uint32(l4) {
		e = f
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c = l2 + l4
	q = l5 - l4
	if 3 < uint32(q) {
		goto f
	}
	t = q
	g = c
g:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if n == u {
		d = g
		goto a
	}
	if l == u {
		d = g
		goto a
	}
	v = t + -1
	if v != 0 {
		t = v
		g = g + 1
		goto g
	}
	e = f
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d - c + l4
	e = 2
	goto b
e:
	N = q
	k = c
h:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if n == O {
		d = k
		goto a
	}
	if l == O {
		d = k
		goto a
	}
	P = N + -1
	if P != 0 {
		N = P
		k = k + 1
		goto h
	}
	e = f
	goto b
c:
	if uint32(r) <= uint32(i) {
		e = f
		goto b
	}
	j = i
i:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if n == K {
		d = j
		goto a
	}
	if l == K {
		d = j
		goto a
	}
	L = j + 1
	if L != r {
		j = L
		goto i
	}
	e = f
	goto b
d:
	S = m.G1
	o = S + 521236
	T = m.G0
	a = T - 32
	m.G0 = a
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	U = m.G2
	p = base.I64_extend_i32_u(U+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p | base.I64_extend_i32_u(a+8)
	V = m.G1
	Fn217(m, V+1206, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = n * 16843009
	y = w ^ x
	z = -2139062144
	if (16843008-y|y)&z != z {
		goto e
	}
	A = l * 16843009
	B = w ^ A
	C = -2139062144
	if (16843008-B|B)&C != C {
		goto e
	}
	r = l2 + l5
	D = 4 - c&3
	E = c + D
	if l5+-4 < D+l4 {
		i = E
		goto c
	}
	h = E
m:
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	G = F ^ x
	H = -2139062144
	if (16843008-G|G)&H != H {
		i = h
		goto c
	}
	I = F ^ A
	J = -2139062144
	if (16843008-I|I)&J != J {
		i = h
		goto c
	}
	s = h + 4
	if uint32(s) <= uint32(r+-4) {
		h = s
		goto m
	}
	i = s
	goto c
l:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p | base.I64_extend_i32_u(a+8)
	aa = m.G1
	Fn217(m, aa+1881, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	Y = m.G2
	R = base.I64_extend_i32_u(Y+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R | base.I64_extend_i32_u(a+8)
	Z = m.G1
	Fn217(m, Z+1881, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	W = m.G2
	Q = base.I64_extend_i32_u(W+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q | base.I64_extend_i32_u(a+8)
	X = m.G1
	Fn217(m, X+1824, a+16, o)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, e, i, w, j, N, x, O, r, y, z, A, k, P, B int32
	var C, s, t, u, f, Q, D, E, R, F, G, v, S, l, T, b int32
	var U, V, W, X, Y, Z, aa, H, n, ab, I, h, o, ac, J, p int32
	var c int32
	var q, K, L int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	d = 0
	if uint32(l5) <= uint32(l4) {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l2 + l4
	i = l5 - l4
	if 3 < uint32(i) {
		goto e
	}
	w = i
	j = e
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == N {
		p = j
		goto b
	}
	x = w + -1
	if x != 0 {
		w = x
		j = j + 1
		goto f
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p - e + l4
	c = 2
	goto a
c:
	if uint32(u) <= uint32(h) {
		c = d
		goto a
	}
	o = h
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g == ac {
		p = o
		goto b
	}
	J = o + 1
	if J != u {
		o = J
		goto g
	}
	c = d
	goto a
h:
	if uint32(l5) <= uint32(s+l4) {
		c = d
		goto a
	}
	H = l5 + C - l4 + -4
	n = t
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == ab {
		p = n
		goto b
	}
	I = H + -1
	if I != 0 {
		H = I
		n = n + 1
		goto i
	}
	c = d
	goto a
d:
	S = m.G1
	l = S + 521220
	T = m.G0
	b = T - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	U = m.G2
	q = base.I64_extend_i32_u(U+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	V = m.G1
	Fn217(m, V+1206, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	r = g * 16843009
	y = O ^ r
	z = -2139062144
	if (16843008-y|y)&z == z {
		goto m
	}
	A = i
	k = e
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == P {
		p = k
		goto b
	}
	B = A + -1
	if B != 0 {
		A = B
		k = k + 1
		goto n
	}
	c = d
	goto a
m:
	C = e & 3
	s = 4 - C
	t = e + s
	if uint32(i) < 9 {
		goto h
	}
	u = l2 + l5
	if l5+-8 < s+l4 {
		h = t
		goto c
	}
	f = t
o:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	D = Q ^ r
	E = -2139062144
	if (16843008-D|D)&E != E {
		h = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = R ^ r
	G = -2139062144
	if (16843008-F|F)&G != G {
		h = f
		goto c
	}
	v = f + 8
	if uint32(v) <= uint32(u+-8) {
		f = v
		goto o
	}
	h = v
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	aa = m.G1
	Fn217(m, aa+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Y = m.G2
	L = base.I64_extend_i32_u(Y+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	Z = m.G1
	Fn217(m, Z+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	W = m.G2
	K = base.I64_extend_i32_u(W+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K | base.I64_extend_i32_u(b+8)
	X = m.G1
	Fn217(m, X+1824, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, B, Z, C, o, j, D, E, p, q, r, s, t, u, v, b int32
	var w, k, x, F, aa, ab, ac, i, y, G, ad, H, z, ae, af, ag int32
	var ah, ai, l, I, J, A, K, aj, ak, L, c, al, am, an, ao, N int32
	var d, ap, aq, ar, as, O, e, at, au, av, P, aw, ax, Q, f, ay int32
	var az, aA, aB, R, g, aC, aD, aE, aF, S, h, aG, aH int32
	var T, U, V, W, X, Y int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) <= uint32(l3) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B+l3*20)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = Z
e:
	if uint32(o) <= uint32(j) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+j<<3)+4))
	if D != 0 {
		j = D
		goto e
	}
	if uint32(n) <= uint32(l2) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(B+l2*20)+8))
	if E == 0 {
		goto a
	}
	p = l1 + 36
	r = E
	t = o << 3
	v = C
	w = o
	x = j
	q = r
	s = t
	u = v
	b = w
	k = x
h:
	if uint32(b) <= uint32(q) {
		goto i
	}
	F = q << 3
	aa = *(*int32)(unsafe.Add(a, uint32(u+F)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b != ab {
		l = u
		goto b
	}
	ac = m.G0
	i = ac - 16
	m.G0 = i
	y = 4
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = G << 1
	if uint32(y) < uint32(H) {
		goto j
	}
	z = y
k:
	Fn2653(m, i+y, G, ad, z, 4, 8)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ae != 1 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, af, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G1
	aF = m.G0
	S = 32
	h = aF - S
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	aG = m.G2
	Y = base.I64_extend_i32_u(aG+S) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Y | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Y | base.I64_extend_i32_u(h+12)
	aH = m.G1
	Fn217(m, aH+1375, h+16, aE+520456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G1
	aB = m.G0
	R = 32
	g = aB - R
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	aC = m.G2
	X = base.I64_extend_i32_u(aC+R) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = X | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X | base.I64_extend_i32_u(g+12)
	aD = m.G1
	Fn217(m, aD+1375, g+16, aA+520472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G1
	ax = m.G0
	Q = 32
	f = ax - Q
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	ay = m.G2
	W = base.I64_extend_i32_u(ay+Q) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = W | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W | base.I64_extend_i32_u(f+12)
	az = m.G1
	Fn217(m, az+1375, f+16, aw+520488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	P = *(*int32)(unsafe.Add(a, uint32(l+F)+4))
	if P != 0 {
		r = P
		t = s + 8
		v = l
		w = A
		x = b
		q = r
		s = t
		u = v
		b = w
		k = x
		goto h
	}
	goto a
m:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(av+l3*20)+8)) = b
	goto c
n:
	ar = m.G1
	as = m.G0
	O = 32
	e = as - O
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	at = m.G2
	V = base.I64_extend_i32_u(at+O) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = V | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = V | base.I64_extend_i32_u(e+12)
	au = m.G1
	Fn217(m, au+1375, e+16, ar+520520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = m.G1
	ao = m.G0
	N = 32
	d = ao - N
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	ap = m.G2
	U = base.I64_extend_i32_u(ap+N) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U | base.I64_extend_i32_u(d+12)
	aq = m.G1
	Fn217(m, aq+1375, d+16, an+520504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = l + s
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	J = 0
	*(*int32)(unsafe.Add(a, uint32(I+4))) = J
	A = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = A
	if k == J {
		goto o
	}
	if uint32(b) < uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l+k<<3)+4)) = b
	goto c
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	l = ai
	goto b
j:
	z = H
	goto k
l:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ah
	m.G0 = i + 16
	goto p
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l3) < uint32(K) {
		goto m
	}
	aj = m.G1
	ak = m.G0
	L = 32
	c = ak - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	al = m.G2
	T = base.I64_extend_i32_u(al+L) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T | base.I64_extend_i32_u(c+12)
	am = m.G1
	Fn217(m, am+1375, c+16, aj+520536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, j, k, s, b, G, H, n, t, l, I, J, K, L, N, O int32
	var ao, o, u, P, ap, aq, Q, e, ar, as, at, au, R, f, av, aw int32
	var ax, ay, S, g, az, aA, T, aB, aC, U, h, aD, aE, V, W, c int32
	var v, X, aF, Y, w, p, Z, aa, x, y, z, A, B, C, d, D int32
	var q, E, ab, aG, aH, aI, r, ac, ad, F, ae, aJ, aK, aL, aM, af int32
	var aN, aO, aP, aQ, ag, aR, aS, aT, ah, i, aU, aV int32
	var ai, aj, ak, al, aW, aX, aY, am int64
	an = m.G0
	j = an - 32
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(s) <= uint32(k) {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+784))
	if uint32(s) <= uint32(b) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	H = 20
	n = *(*int32)(unsafe.Add(a, uint32(G+b*H)))
	t = *(*int32)(unsafe.Add(a, uint32(G+k*H)))
	if t == 0 {
		V = n
		goto b
	}
	if n == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(l) <= uint32(t) {
		T = t
		goto c
	}
	if uint32(l) <= uint32(n) {
		P = n
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	J = n
	K = t
g:
	L = 9
	N = I + J*L
	O = I + K*L
	ao = *(*int32)(unsafe.Add(a, uint32(O)+1))
	*(*int32)(unsafe.Add(a, uint32(N)+1)) = ao
	o = *(*int32)(unsafe.Add(a, uint32(N)+5))
	u = *(*int32)(unsafe.Add(a, uint32(O)+5))
	if u == 0 {
		V = o
		goto b
	}
	if o == 0 {
		goto a
	}
	if uint32(l) <= uint32(u) {
		T = u
		goto c
	}
	if uint32(o) < uint32(l) {
		J = o
		K = u
		goto g
	}
	P = o
f:
	ap = m.G1
	aq = m.G0
	Q = 32
	e = aq - Q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	ar = m.G2
	ai = base.I64_extend_i32_u(ar+Q) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+12)
	as = m.G1
	Fn217(m, as+1375, e+16, ap+520120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = l1 + 436
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(v) <= uint32(b) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(X+b*20)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = aF
j:
	if uint32(w) <= uint32(p) {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y+p<<3)+4))
	if Z != 0 {
		p = Z
		goto j
	}
	if uint32(v) <= uint32(k) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(X+k*20)+8))
	if aa == 0 {
		goto m
	}
	y = aa
	A = w << 3
	C = Y
	D = w
	E = p
	x = y
	z = A
	B = C
	d = D
	q = E
n:
	if uint32(d) <= uint32(x) {
		goto o
	}
	ab = x << 3
	aG = *(*int32)(unsafe.Add(a, uint32(B+ab)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d != aH {
		r = B
		goto p
	}
	Fn2667(m, l1+472)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = aI
p:
	ac = r + z
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = ad
	F = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	if q == ad {
		goto q
	}
	if uint32(d) < uint32(q) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r+q<<3)+4)) = d
s:
	af = *(*int32)(unsafe.Add(a, uint32(r+ab)+4))
	if af != 0 {
		y = af
		A = z + 8
		C = r
		D = F
		E = d
		x = y
		z = A
		B = C
		d = D
		q = E
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aQ == -1 {
		goto t
	}
	aW = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
u:
	m.G0 = j + 32
	return
a:
	W = m.G1
	Fn217(m, W+211140, 81, W+520136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if V == 0 {
		goto h
	}
	goto a
c:
	aB = m.G1
	aC = m.G0
	U = 32
	h = aC - U
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	aD = m.G2
	al = base.I64_extend_i32_u(aD+U) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = al | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = al | base.I64_extend_i32_u(h+12)
	aE = m.G1
	Fn217(m, aE+1375, h+16, aB+520104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G1
	ay = m.G0
	S = 32
	g = ay - S
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	az = m.G2
	ak = base.I64_extend_i32_u(az+S) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ak | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ak | base.I64_extend_i32_u(g+12)
	aA = m.G1
	Fn217(m, aA+1375, g+16, ax+520776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G1
	au = m.G0
	R = 32
	f = au - R
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	av = m.G2
	aj = base.I64_extend_i32_u(av+R) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj | base.I64_extend_i32_u(f+12)
	aw = m.G1
	Fn217(m, aw+1375, f+16, at+520776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = m.G1
	Fn234(m, b, v, aP+520456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aO = m.G1
	Fn234(m, p, w, aO+520472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = m.G1
	Fn234(m, k, v, aN+520488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aM+b*20)+8)) = d
	goto s
r:
	aL = m.G1
	Fn234(m, q, F, aL+520520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aK = m.G1
	Fn234(m, x, d, aK+520504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b) < uint32(ae) {
		goto v
	}
	aJ = m.G1
	Fn234(m, b, ae, aJ+520536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aS = m.G1
	aT = m.G0
	ah = 32
	i = aT - ah
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	aU = m.G2
	am = base.I64_extend_i32_u(aU+ah) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = am | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = am | base.I64_extend_i32_u(i+12)
	aV = m.G1
	Fn217(m, aV+1375, i+16, aS+520088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(ag) <= uint32(b) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(aR+b*20)+12)) = 0
	goto u
}
func Fn2772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, i, C, Q, D, R, f, E, g, S, T, j, U, V, W int32
	var d, k, F, X, Y, l, n, Z, aa, o, G, ab, ac, ad, p, q int32
	var ae, af, r, H, ag, ah, s, ai, aj, ak, al, am, t, an, I, h int32
	var ao, e, u, J, ap, aq, v, w, ar, as, x, K, at, au, av, y int32
	var z, aw, ax, A, L, ay, az, B, aA, aB, aC, aD, aE, N, O, aF int32
	var aG, aH, aI, aJ, aK, aL, c int32
	var aM int64
	P = m.G0
	b = P - 48
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != i {
		goto d
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	R = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(E)+12))
	S = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, R+473920, D)
	a = m.M
	if S != 0 {
		c = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if T&128 != 0 {
		goto e
	}
	j = 1
	U = m.G1
	V = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, U+75101, j)
	a = m.M
	if V != 0 {
		c = j
		goto a
	}
	W = m.G0
	d = W - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&33554432 != 0 {
		goto f
	}
	if F&67108864 != 0 {
		goto g
	}
	X = Fn521(m, k, l1)
	a = m.M
	s = X
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	N = ak
	O = ai
h:
	aF = m.G1
	aG = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, O, aF+209096, 1)
	a = m.M
	c = aG
a:
	m.G0 = b + 48
	return c
d:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH+473916, 4)
	a = m.M
	c = aL
	goto a
e:
	al = m.G1
	am = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, al+75102, 2)
	a = m.M
	if am != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 521756
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	I = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + I
	h = b + 32
	ao = m.G0
	e = ao - I
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J&33554432 != 0 {
		goto i
	}
	if J&67108864 != 0 {
		goto j
	}
	ap = Fn521(m, u, h)
	a = m.M
	B = ap
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+75099, 2)
	a = m.M
	if aE != 0 {
		c = t
		goto a
	}
	N = g
	O = f
	goto h
g:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = ad
k:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(af)
	r = p + -1
	H = int32(uint32(q) >> 4)
	if H != 0 {
		p = r
		q = H
		goto k
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, d+8+r+-1, 9-r)
	a = m.M
	s = ah
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = Y
l:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+477012+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(aa)
	o = l + -1
	G = int32(uint32(n) >> 4)
	if G != 0 {
		l = o
		n = G
		goto l
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, d+8+o+-1, 9-o)
	a = m.M
	s = ac
	goto b
j:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = av
m:
	aw = m.G1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+85823+z&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(ax)
	A = y + -1
	L = int32(uint32(z) >> 4)
	if L != 0 {
		y = A
		z = L
		goto m
	}
	ay = m.G1
	az = Fn786(m, h, 1, ay+476257, 2, e+8+A+-1, 9-A)
	a = m.M
	B = az
	goto c
i:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = aq
n:
	ar = m.G1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+477012+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(as)
	x = v + -1
	K = int32(uint32(w) >> 4)
	if K != 0 {
		v = x
		w = K
		goto n
	}
	at = m.G1
	au = Fn786(m, h, 1, at+476257, 2, e+8+x+-1, 9-x)
	a = m.M
	B = au
	goto c
}
func Fn2818(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var j, J, c, K, p, q, f, L, r, s, d int32
	var k, g, N, t, u, v, l, w, O, x, y, z, h, n, A, B int64
	var b, C, D, E, o, i, F, G, H, I, e int64
	_ = L
	j = 0
	k = 0
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2047
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	if l1 < -342 {
		e = k
		d = j
		goto a
	}
	if l2 == 0 {
		e = k
		d = j
		goto a
	}
	if 308 < l1 {
		goto b
	}
	g = 0
	K = m.G1
	p = base.I32_wrap_i64(l1)
	q = K + 463400 + p<<4
	N = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	t = base.I64_clz(l2)
	u = l2 << (uint(t) % 64)
	m.Env.X__multi3(m, c+16, N, g, u, g)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+16))
	l = *(*int64)(unsafe.Add(a, uint32(c)+24))
	w = 511
	if l&w != w {
		h = l
		n = v
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	x = 0
	m.Env.X__multi3(m, c, O, x, u, x)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	z = y + v
	h = base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))) + l
	n = z
d:
	if uint64(l1+27) < 83 {
		goto c
	}
	if n != -1 {
		goto c
	}
	e = g
	d = -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
b:
	m.G0 = c + 32
	return
c:
	A = int64(uint64(h) >> 63)
	B = A + 9
	b = int64(uint64(h) >> (uint(B) % 64))
	f = p*217706>>16 - base.I32_wrap_i64(t) + base.I32_wrap_i64(A) + 63
	if f < -1022 {
		goto e
	}
	if b<<(uint(B)%64) == h {
		goto f
	}
	C = b
g:
	if b&3 == 1 {
		goto h
	}
	D = b
i:
	if uint64(n) < 2 {
		goto j
	}
	E = b
k:
	if uint64(l1+4) < 28 {
		goto l
	}
	o = b
m:
	i = o&1 + o
	L = base.B2i32(18014398509481983 < uint64(i))
	if 18014398509481983 < uint64(i) {
		goto n
	}
	r = 1023
o:
	s = r + f
	if 2046 < uint32(s) {
		goto b
	}
	if 18014398509481983 < uint64(i) {
		goto p
	}
	F = int64(uint64(i)>>1) & 9218868437227405311
q:
	e = F
	d = s
	goto a
e:
	if uint32(f) < 4294966211 {
		e = g
		d = j
		goto a
	}
	G = int64(uint64(b) >> (uint(base.I64_extend_i32_u(-1022-f)) % 64))
	H = 1
	I = G&H + G
	e = int64(uint64(I) >> (uint(H) % 64))
	d = base.B2i32(9007199254740991 < uint64(I))
	goto a
f:
	C = b & 72057594037927932
	goto g
h:
	D = C
	goto i
j:
	E = D
	goto k
l:
	o = E
	goto m
n:
	r = 1024
	goto o
p:
	F = 0
	goto q
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, g, d, f, t, h, i, e, u, j, v, k, w, l, x, n int32
	var y, o, z, p, A, r, s, b, c int32
	var B, C, D int64
	_, _ = t, A
	if l5 != 0 {
		goto d
	}
	if l4 != 0 {
		goto e
	}
	q = 13
f:
	b = l3
	c = q
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	g = l3 + 8
	d = l3 + 1
	f = l3 + 7
	t = base.B2i32(uint32(l2) <= uint32(f))
	if uint32(l2) <= uint32(f) {
		goto c
	}
	if uint32(g) < uint32(d) {
		goto c
	}
	h = l1 + d
	B = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	D = int64(*(*uint16)(unsafe.Add(a, uint32(h+4))))
	if B|(C<<48|D<<32) != 34186468354778734 {
		goto c
	}
	if l4 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4503599627370496
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
e:
	q = 11
	goto f
c:
	if uint32(d) < uint32(l2) {
		goto i
	}
	i = d
j:
	if uint32(l2) <= uint32(d) {
		goto b
	}
	e = 10
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	if u == 110 {
		goto k
	}
	b = d
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9218868437227405312
	goto h
i:
	i = l2
	goto j
b:
	b = i
	c = 6
	goto a
k:
	j = l3 + 2
	if uint32(l2) <= uint32(j) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if v != 102 {
		b = j
		c = e
		goto a
	}
	k = l3 + 3
	if uint32(l2) <= uint32(k) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if w != 105 {
		b = k
		c = e
		goto a
	}
	l = l3 + 4
	if uint32(l2) <= uint32(l) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	if x != 110 {
		b = l
		c = e
		goto a
	}
	n = l3 + 5
	if uint32(l2) <= uint32(n) {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if y != 105 {
		b = n
		c = e
		goto a
	}
	o = l3 + 6
	if uint32(l2) <= uint32(o) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if z != 116 {
		b = o
		c = e
		goto a
	}
	if uint32(l2) <= uint32(f) {
		b = i
		c = 6
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	A = base.B2i32(p == 121)
	if p == 121 {
		goto l
	}
	r = 10
m:
	if p == 121 {
		goto n
	}
	s = f
o:
	b = s
	c = r
	goto a
l:
	r = 6
	goto m
n:
	s = g
	goto o
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, f, n, H, o, I, p, J, q, K, r, L, s, N, t, O int32
	var u, P, k, i, Q, R, S, v, c, T, e, h, w, b, U, g int32
	var x, V, y, W, z, X, A, Y, B, Z, C, aa, D, ab, E, ac int32
	var l, j, ad, ae, af, F, d int32
	if !(uint32(l3) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0))) = 6
		return
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	if 9 < uint32((G+-48)&255) {
		goto g
	}
	f = l2 + (l3 ^ -1)
	if f == 0 {
		e = l2
		goto c
	}
	n = l3 + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if 9 < uint32((H+-48)&255) {
		c = n
		goto a
	}
	if f == 1 {
		e = l2
		goto c
	}
	o = l3 + 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if 9 < uint32((I+-48)&255) {
		c = o
		goto a
	}
	if f == 2 {
		e = l2
		goto c
	}
	p = l3 + 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	if 9 < uint32((J+-48)&255) {
		c = p
		goto a
	}
	if f == 3 {
		e = l2
		goto c
	}
	q = l3 + 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	if 9 < uint32((K+-48)&255) {
		c = q
		goto a
	}
	if f == 4 {
		e = l2
		goto c
	}
	r = l3 + 5
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if 9 < uint32((L+-48)&255) {
		c = r
		goto a
	}
	if f == 5 {
		e = l2
		goto c
	}
	s = l3 + 6
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	if 9 < uint32((N+-48)&255) {
		c = s
		goto a
	}
	if f == 6 {
		e = l2
		goto c
	}
	t = l3 + 7
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if 9 < uint32((O+-48)&255) {
		c = t
		goto a
	}
	if f == 7 {
		e = l2
		goto c
	}
	u = l3 + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if 10 <= uint32((P+-48)&255) {
		c = u
		goto a
	}
	k = l3 + 9
	if uint32(l2) <= uint32(k) {
		c = k
		goto a
	}
	i = k
h:
	Q = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q+201186+R))))
	if S != 1 {
		c = i
		goto a
	}
	v = i + 1
	if l2 != v {
		i = v
		goto h
	}
	e = l2
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	return
i:
	h = c + 1
	if uint32(h) < uint32(l2) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
e:
	return
a:
	if uint32(l2) <= uint32(c) {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if T|32 == 101 {
		goto i
	}
k:
	e = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	return
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	switch w + -43 {
	case 0, 2:
		goto l
	default:
	}
	if uint32((w+-48)&255) < 10 {
		b = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto e
f:
	if uint32(b) < uint32(l2) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto e
l:
	b = c + 2
	goto f
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 9 < uint32((U+-48)&255) {
		goto n
	}
	g = l2 + (b ^ -1)
	if g == 0 {
		goto d
	}
	x = b + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if 9 < uint32((V+-48)&255) {
		d = x
		goto b
	}
	if g == 1 {
		goto d
	}
	y = b + 2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if 9 < uint32((W+-48)&255) {
		d = y
		goto b
	}
	if g == 2 {
		goto d
	}
	z = b + 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	if 9 < uint32((X+-48)&255) {
		d = z
		goto b
	}
	if g == 3 {
		goto d
	}
	A = b + 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	if 9 < uint32((Y+-48)&255) {
		d = A
		goto b
	}
	if g == 4 {
		goto d
	}
	B = b + 5
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if 9 < uint32((Z+-48)&255) {
		d = B
		goto b
	}
	if g == 5 {
		goto d
	}
	C = b + 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	if 9 < uint32((aa+-48)&255) {
		d = C
		goto b
	}
	if g == 6 {
		goto d
	}
	D = b + 7
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	if 9 < uint32((ab+-48)&255) {
		d = D
		goto b
	}
	if g == 7 {
		goto d
	}
	E = b + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	if 10 <= uint32((ac+-48)&255) {
		d = E
		goto b
	}
	l = b + 9
	if uint32(l2) <= uint32(l) {
		d = l
		goto b
	}
	j = l
o:
	ad = m.G1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad+201186+ae))))
	if af != 1 {
		d = j
		goto b
	}
	F = j + 1
	if l2 != F {
		j = F
		goto o
	}
d:
	d = l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto e
}
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, d, k, f, r, g, s, l, e, t, n, c, A, b, u, i int32
	var j, B, h, C, v, o, w, D, E, x, p, q, y int32
	var F, G, H, I, J, K, L, N, O, P, Q, R int64
	z = m.G0
	d = z - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(k) {
		y = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = k
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	switch s + -9 {
	case 0, 1, 4, 23:
		goto h
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto i
	case 35:
		goto j
	default:
	}
	if s == 125 {
		goto k
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
a:
	m.G0 = d + 32
	return
c:
	if t == 125 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	goto a
m:
	y = f
	goto b
h:
	q = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	if f != q {
		g = q
		goto g
	}
	goto m
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g + 1
	goto a
j:
	l = g + 1
	if uint32(f) <= uint32(l) {
		p = l
		goto d
	}
	e = l
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	n = t + -9
	if 25 < uint32(n) {
		goto c
	}
	if int32(1)<<(uint(n)%32)&8388627 != 0 {
		goto o
	}
	if n != 25 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	c = d + 12
	A = m.G0
	b = A - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2927(m, b+24, u, i, e, l2, 0)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != 1 {
		goto p
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
e:
	m.G0 = b + 48
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != -1 {
		E = *(*int32)(unsafe.Add(a, uint32(d)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
		O = *(*int64)(unsafe.Add(a, uint32(d)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
		P = *(*int64)(unsafe.Add(a, uint32(d)+12))
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto a
q:
	p = f
	goto d
o:
	x = e + 1
	if uint32(x) < uint32(f) {
		e = x
		goto n
	}
	goto q
p:
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	if uint32(i) <= uint32(j) {
		o = j
		goto f
	}
	h = j
r:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u+h))))
	switch C + -9 {
	case 0, 1, 4, 23:
		goto s
	default:
	case 49:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	w = h
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto e
t:
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h + 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	w = o
	goto u
v:
	o = i
	goto f
s:
	v = h + 1
	if i != v {
		h = v
		goto r
	}
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 19
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto a
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, i, f, b, j, c, k, d, l, p, e, n, g, q, r, h int32
	o = l3 + 5
	i = l3 + 1
	if uint32(o) < uint32(i) {
		goto d
	}
	if uint32(l2) < uint32(o) {
		goto d
	}
	f = l1 + i
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((b+-48)&255) < 10 {
		j = b
		goto e
	}
	if uint32((b+-97)&255) < 6 {
		goto g
	}
	if 6 <= uint32((b+-65)&255) {
		h = i
		goto a
	}
	j = b + -55
e:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((c+-48)&255) < 10 {
		goto h
	}
	if uint32((c+-97)&255) < 6 {
		goto i
	}
	if uint32((c+-65)&255) <= 5 {
		goto j
	}
	h = l3 + 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	return
g:
	j = b + -87
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = base.I64_extend_i32_u(l2) << 32
	return
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((d+-48)&255) < 10 {
		goto k
	}
	if uint32((d+-97)&255) < 6 {
		goto l
	}
	if uint32((d+-65)&255) <= 5 {
		goto m
	}
	h = l3 + 3
	goto a
h:
	k = c & 15
	goto b
i:
	k = c + -87
	goto b
j:
	k = c + -55
	goto b
c:
	p = l3 + 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32((e+-48)&255) < 10 {
		goto n
	}
	if uint32((e+-97)&255) < 6 {
		goto o
	}
	if 5 < uint32((e+-65)&255) {
		h = p
		goto a
	}
	n = e + -55
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	g = 255
	q = 4
	r = (j&g<<8+k&g<<(uint(q)%32)+l&g)<<(uint(q)%32) + n&g
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(r)
	return
k:
	l = d & 15
	goto c
l:
	l = d + -87
	goto c
m:
	l = d + -55
	goto c
n:
	n = e & 15
	goto f
o:
	n = e + -87
	goto f
}
func Fn3018(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, d, v, w, h, x, i, y, j, z, A, b, k, B, l, C int32
	var n, D, o, p, E, c, F, q, G int32
	var r, H, e, g, f, s, t int64
	u = m.G0
	d = u - 16
	m.G0 = d
	if l0 == 0 {
		goto a
	}
	if l0 != 1 {
		goto b
	}
	v = m.G1
	Fn3846(m, d+4, d+15, v+475194, 243)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w != 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.T0[x].(func(*base.Module, int32))(m, h)
	a = m.M
c:
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55]))) = b + 8
	m.G0 = d + 16
	return b
e:
	Fn3873(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2746(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = m.G1
	Fn217(m, q+475559, 111, q+595728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 189
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 475100
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + 595588
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55]))) = 1
	r = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	if base.B2i32(r == 0) == 0 {
		t = r
		goto h
	}
	y = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	e = H
i:
	if e == -1 {
		goto g
	}
	j = m.G1
	g = e + 1
	f = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	z = base.B2i32(f == e)
	if f == e {
		goto j
	}
	s = f
k:
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))) = s
	if z == 0 {
		e = f
		goto i
	}
	A = m.G1
	*(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[56]))) = g
	t = g
h:
	b = m.Env.Malloc(m, int32(40))
	a = m.M
	if b == 0 {
		goto f
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	if l != 0 {
		n = l
		goto l
	}
	C = Fn3872(m)
	a = m.M
	n = C
l:
	D = m.Env.Pthread_setspecific(m, n, int32(1))
	a = m.M
	if D != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	if 0 <= o {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	s = g
	goto k
}
func Fn3054(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var X, bA, G, bB, H, bC, Y, bD, I, bE, bF, Z, aa, ab, bG, ac int64
	var ad, ae, af, ag, ah, bH, bI, bJ, bK, J, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, bL, K, bM, L, bN, ay int64
	var bO, N, bP, O, bQ, az, bR, P, bS, bT, aA, aB, aC, bU, aD, aE int64
	var aF, aG, aH, aI, bV, bW, bX, bY, Q, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, bZ, R, b0, S, b1, aZ, b2 int64
	var a0, b3, b4, b5, b6, a1, a2, q, a3, a4, r, a5, e, a6, a7, s int64
	var a8, a9, ba, bb, t, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var b7, d, b, f, g, b8, u, l, b9, v, h, w, n, bu, x, bv int32
	var T, U, y, bw, i, z, c, ca, A, o, cb, B, j, C, p, bx int32
	var D, by, V, W, E, bz, k, F int32
	_, _ = b9, cb
	X = 0
	b7 = m.G0
	d = b7 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l3
	b = d + 8
	f = d + 76
	g = 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + g
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u != 0 {
		goto a
	}
	n = 0
b:
	bu = g - n
	x = bu & 7
	bv = bu & -8
	if uint32(bv) <= uint32(n) {
		y = n
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	T = n
	J = bI
	ai = bH
	aj = bJ
	ak = bK
d:
	al = *(*int64)(unsafe.Add(a, uint32(f+T)))
	am = al ^ aj
	an = am + ai
	ao = ak + J
	ap = ao ^ base.I64_rotl(J, int64(13))
	aq = an + ap
	ar = aq ^ base.I64_rotl(ap, int64(17))
	as = an ^ base.I64_rotl(am, int64(16))
	at = 32
	au = as + base.I64_rotl(ao, at)
	av = base.I64_rotl(as, int64(21)) ^ au
	aw = base.I64_rotl(aq, at)
	ax = au ^ al
	U = T + 8
	if uint32(U) < uint32(bv) {
		T = U
		J = ar
		ai = aw
		aj = av
		ak = ax
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	y = U
c:
	bw = 4
	if uint32(bw) <= uint32(x) {
		goto e
	}
	i = 0
	K = 0
f:
	if uint32(x) <= uint32(i|1) {
		z = i
		L = K
		goto g
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(f+y+i))))
	z = i | 2
	L = bM<<(uint(base.I64_extend_i32_u(i<<3))%64) | K
g:
	if uint32(x) <= uint32(z) {
		ay = L
		goto h
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(f+(z+y)))))
	ay = bN<<(uint(base.I64_extend_i32_u(z<<3))%64) | L
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
i:
	c = d + 8
	ca = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ca + l3
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if A != 0 {
		goto j
	}
	p = 0
k:
	bx = l3 - p
	D = bx & 7
	by = bx & -8
	if uint32(by) <= uint32(p) {
		E = p
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bY = *(*int64)(unsafe.Add(a, uint32(c)))
	V = p
	Q = bW
	aJ = bV
	aK = bX
	aL = bY
m:
	aM = *(*int64)(unsafe.Add(a, uint32(l2+V)))
	aN = aM ^ aK
	aO = aN + aJ
	aP = aL + Q
	aQ = aP ^ base.I64_rotl(Q, int64(13))
	aR = aO + aQ
	aS = aR ^ base.I64_rotl(aQ, int64(17))
	aT = aO ^ base.I64_rotl(aN, int64(16))
	aU = 32
	aV = aT + base.I64_rotl(aP, aU)
	aW = base.I64_rotl(aT, int64(21)) ^ aV
	aX = base.I64_rotl(aR, aU)
	aY = aV ^ aM
	W = V + 8
	if uint32(W) < uint32(by) {
		V = W
		Q = aS
		aJ = aX
		aK = aW
		aL = aY
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(c))) = aY
	E = W
l:
	bz = 4
	if uint32(bz) <= uint32(D) {
		goto n
	}
	k = 0
	R = 0
o:
	if uint32(D) <= uint32(k|1) {
		F = k
		S = R
		goto p
	}
	b0 = int64(*(*uint16)(unsafe.Add(a, uint32(l2+E+k))))
	F = k | 2
	S = b0<<(uint(base.I64_extend_i32_u(k<<3))%64) | R
p:
	if uint32(D) <= uint32(F) {
		aZ = S
		goto q
	}
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(l2+(F+E)))))
	aZ = b1<<(uint(base.I64_extend_i32_u(F<<3))%64) | S
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
r:
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a1 = b4 | b3<<56
	a2 = b5 ^ a1
	q = 16
	a3 = a2 + b6
	a4 = base.I64_rotl(a2, q) ^ a3
	r = 21
	a5 = a0 + b2
	e = 32
	a6 = a4 + base.I64_rotl(a5, e)
	a7 = base.I64_rotl(a4, r) ^ a6
	s = 13
	a8 = base.I64_rotl(a0, s) ^ a5
	a9 = a3 + a8
	ba = a7 + (base.I64_rotl(a9, e) ^ 255)
	bb = base.I64_rotl(a7, q) ^ ba
	t = 17
	bc = a9 ^ base.I64_rotl(a8, t)
	bd = a6 ^ a1 + bc
	be = bb + base.I64_rotl(bd, e)
	bf = base.I64_rotl(bb, r) ^ be
	bg = bd ^ base.I64_rotl(bc, s)
	bh = bg + ba
	bi = bf + base.I64_rotl(bh, e)
	bj = base.I64_rotl(bf, q) ^ bi
	bk = bh ^ base.I64_rotl(bg, t)
	bl = bk + be
	bm = bj + base.I64_rotl(bl, e)
	bn = base.I64_rotl(bj, r) ^ bm
	bo = base.I64_rotl(bk, s) ^ bl
	bp = bo + bi
	bq = bn + base.I64_rotl(bp, e)
	br = base.I64_rotl(bo, t) ^ bp
	bs = base.I64_rotl(br, s) ^ (br + bm)
	bt = bs + bq
	return base.I64_rotl(base.I64_rotl(bn, q)^bq, r) ^ base.I64_rotl(bs, t) ^ base.I64_rotl(bt, e) ^ bt
a:
	l = 8 - u
	b9 = base.B2i32(uint32(g) < uint32(l))
	if uint32(g) < uint32(l) {
		goto s
	}
	v = l
t:
	if 4 <= uint32(v) {
		goto u
	}
	h = 0
	G = 0
v:
	if uint32(v) <= uint32(h|1) {
		w = h
		H = G
		goto w
	}
	bB = int64(*(*uint16)(unsafe.Add(a, uint32(f+h))))
	w = h | 2
	H = bB<<(uint(base.I64_extend_i32_u(h<<3))%64) | G
w:
	if uint32(v) <= uint32(w) {
		Y = H
		goto x
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	Y = bC<<(uint(base.I64_extend_i32_u(w<<3))%64) | H
x:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	I = bD | Y<<(uint(base.I64_extend_i32_u(u<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	if uint32(g) < uint32(l) {
		goto y
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Z = bF ^ I
	aa = bE + Z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = ab + bG
	ad = base.I64_rotl(ab, int64(13)) ^ ac
	ae = aa + ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ base.I64_rotl(ad, int64(17))
	af = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ae, af)
	ag = aa ^ base.I64_rotl(Z, int64(16))
	ah = ag + base.I64_rotl(ac, af)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ag, int64(21)) ^ ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ah ^ I
	n = l
	goto b
u:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	h = 4
	G = bA
	goto v
s:
	v = g
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + g
	goto i
e:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(f+y))))
	i = bw
	K = bL
	goto f
j:
	o = 8 - A
	cb = base.B2i32(uint32(l3) < uint32(o))
	if uint32(l3) < uint32(o) {
		goto z
	}
	B = o
A:
	if 4 <= uint32(B) {
		goto B
	}
	j = 0
	N = 0
C:
	if uint32(B) <= uint32(j|1) {
		C = j
		O = N
		goto D
	}
	bP = int64(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	C = j | 2
	O = bP<<(uint(base.I64_extend_i32_u(j<<3))%64) | N
D:
	if uint32(B) <= uint32(C) {
		az = O
		goto E
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	az = bQ<<(uint(base.I64_extend_i32_u(C<<3))%64) | O
E:
	bR = *(*int64)(unsafe.Add(a, uint32(c)+48))
	P = bR | az<<(uint(base.I64_extend_i32_u(A<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = P
	if uint32(l3) < uint32(o) {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aA = bT ^ P
	aB = bS + aA
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	aD = aC + bU
	aE = base.I64_rotl(aC, int64(13)) ^ aD
	aF = aB + aE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF ^ base.I64_rotl(aE, int64(17))
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aF, aG)
	aH = aB ^ base.I64_rotl(aA, int64(16))
	aI = aH + base.I64_rotl(aD, aG)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aH, int64(21)) ^ aI
	*(*int64)(unsafe.Add(a, uint32(c))) = aI ^ P
	p = o
	goto k
B:
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	j = 4
	N = bO
	goto C
z:
	B = l3
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A + l3
	goto r
n:
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2+E))))
	k = bz
	R = bZ
	goto o
}
func Fn3136(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var Y, bC, H, bD, I, bE, Z, bF, J, bG, bH, aa, ab, ac, bI, ad int64
	var ae, af, ag, ah, ai, bJ, bK, bL, bM, K, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, bN, L, bO, N, bP, az int64
	var bQ, O, bR, P, bS, aA, bT, Q, bU, bV, aB, aC, aD, bW, aE, aF int64
	var aG, aH, aI, aJ, bX, bY, bZ, b0, R, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, b1, S, b2, T, b3, a0, b4 int64
	var a1, b5, b6, b7, b8, a2, a3, r, a4, a5, s, a6, e, a7, a8, t int64
	var a9, ba, bb, bc, u, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu int64
	var b9, d, bv, b, f, ca, v, n, cb, w, i, x, o, bw, y, bx int32
	var U, V, z, by, j, A, cc, c, g, h, cd, B, p, ce, C, k int32
	var D, q, bz, E, bA, W, X, F, bB, l, G int32
	_, _ = cb, ce
	Y = 0
	b9 = m.G0
	d = b9 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	bv = 8
	b = d + bv
	f = l2 + bv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + l3
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto a
	}
	o = 0
b:
	bw = l3 - o
	y = bw & 7
	bx = bw & -8
	if uint32(bx) <= uint32(o) {
		z = o
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	U = o
	K = bK
	aj = bJ
	ak = bL
	al = bM
d:
	am = *(*int64)(unsafe.Add(a, uint32(f+U)))
	an = ak ^ am
	ao = aj + an
	ap = K + al
	aq = base.I64_rotl(K, int64(13)) ^ ap
	ar = ao + aq
	as = ar ^ base.I64_rotl(aq, int64(17))
	at = ao ^ base.I64_rotl(an, int64(16))
	au = 32
	av = at + base.I64_rotl(ap, au)
	aw = base.I64_rotl(at, int64(21)) ^ av
	ax = base.I64_rotl(ar, au)
	ay = av ^ am
	V = U + 8
	if uint32(V) < uint32(bx) {
		U = V
		K = as
		aj = ax
		ak = aw
		al = ay
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	z = V
c:
	by = 4
	if uint32(by) <= uint32(y) {
		goto e
	}
	j = 0
	L = 0
f:
	if uint32(y) <= uint32(j|1) {
		A = j
		N = L
		goto g
	}
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(f+z+j))))
	A = j | 2
	N = bO<<(uint(base.I64_extend_i32_u(j<<3))%64) | L
g:
	if uint32(y) <= uint32(A) {
		az = N
		goto h
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(f+(A+z)))))
	az = bP<<(uint(base.I64_extend_i32_u(A<<3))%64) | N
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
i:
	cc = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(cc)
	c = d + 8
	g = d + 79
	h = 1
	cd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cd + h
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B != 0 {
		goto j
	}
	q = 0
k:
	bz = h - q
	E = bz & 7
	bA = bz & -8
	if uint32(bA) <= uint32(q) {
		F = q
		goto l
	}
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)))
	W = q
	R = bY
	aK = bX
	aL = bZ
	aM = b0
m:
	aN = *(*int64)(unsafe.Add(a, uint32(g+W)))
	aO = aL ^ aN
	aP = aK + aO
	aQ = R + aM
	aR = base.I64_rotl(R, int64(13)) ^ aQ
	aS = aP + aR
	aT = aS ^ base.I64_rotl(aR, int64(17))
	aU = aP ^ base.I64_rotl(aO, int64(16))
	aV = 32
	aW = aU + base.I64_rotl(aQ, aV)
	aX = base.I64_rotl(aU, int64(21)) ^ aW
	aY = base.I64_rotl(aS, aV)
	aZ = aW ^ aN
	X = W + 8
	if uint32(X) < uint32(bA) {
		W = X
		R = aT
		aK = aY
		aL = aX
		aM = aZ
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	F = X
l:
	bB = 4
	if uint32(bB) <= uint32(E) {
		goto n
	}
	l = 0
	S = 0
o:
	if uint32(E) <= uint32(l|1) {
		G = l
		T = S
		goto p
	}
	b2 = int64(*(*uint16)(unsafe.Add(a, uint32(g+F+l))))
	G = l | 2
	T = b2<<(uint(base.I64_extend_i32_u(l<<3))%64) | S
p:
	if uint32(E) <= uint32(G) {
		a0 = T
		goto q
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(g+(G+F)))))
	a0 = b3<<(uint(base.I64_extend_i32_u(G<<3))%64) | T
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
r:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a2 = b6 | b5<<56
	a3 = b7 ^ a2
	r = 16
	a4 = a3 + b8
	a5 = base.I64_rotl(a3, r) ^ a4
	s = 21
	a6 = a1 + b4
	e = 32
	a7 = a5 + base.I64_rotl(a6, e)
	a8 = base.I64_rotl(a5, s) ^ a7
	t = 13
	a9 = base.I64_rotl(a1, t) ^ a6
	ba = a4 + a9
	bb = a8 + (base.I64_rotl(ba, e) ^ 255)
	bc = base.I64_rotl(a8, r) ^ bb
	u = 17
	bd = ba ^ base.I64_rotl(a9, u)
	be = a7 ^ a2 + bd
	bf = bc + base.I64_rotl(be, e)
	bg = base.I64_rotl(bc, s) ^ bf
	bh = be ^ base.I64_rotl(bd, t)
	bi = bh + bb
	bj = bg + base.I64_rotl(bi, e)
	bk = base.I64_rotl(bg, r) ^ bj
	bl = bi ^ base.I64_rotl(bh, u)
	bm = bl + bf
	bn = bk + base.I64_rotl(bm, e)
	bo = base.I64_rotl(bk, s) ^ bn
	bp = base.I64_rotl(bl, t) ^ bm
	bq = bp + bj
	br = bo + base.I64_rotl(bq, e)
	bs = base.I64_rotl(bp, u) ^ bq
	bt = base.I64_rotl(bs, t) ^ (bs + bn)
	bu = bt + br
	return base.I64_rotl(base.I64_rotl(bo, r)^br, s) ^ base.I64_rotl(bt, u) ^ base.I64_rotl(bu, e) ^ bu
a:
	n = 8 - v
	cb = base.B2i32(uint32(l3) < uint32(n))
	if uint32(l3) < uint32(n) {
		goto s
	}
	w = n
t:
	if 4 <= uint32(w) {
		goto u
	}
	i = 0
	H = 0
v:
	if uint32(w) <= uint32(i|1) {
		x = i
		I = H
		goto w
	}
	bD = int64(*(*uint16)(unsafe.Add(a, uint32(f+i))))
	x = i | 2
	I = bD<<(uint(base.I64_extend_i32_u(i<<3))%64) | H
w:
	if uint32(w) <= uint32(x) {
		Z = I
		goto x
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	Z = bE<<(uint(base.I64_extend_i32_u(x<<3))%64) | I
x:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = bF | Z<<(uint(base.I64_extend_i32_u(v<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	if uint32(l3) < uint32(n) {
		goto y
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aa = bH ^ J
	ab = bG + aa
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac + bI
	ae = base.I64_rotl(ac, int64(13)) ^ ad
	af = ab + ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af ^ base.I64_rotl(ae, int64(17))
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(af, ag)
	ah = ab ^ base.I64_rotl(aa, int64(16))
	ai = ah + base.I64_rotl(ad, ag)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ah, int64(21)) ^ ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai ^ J
	o = n
	goto b
u:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	i = 4
	H = bC
	goto v
s:
	w = l3
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + l3
	goto i
e:
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(f+z))))
	j = by
	L = bN
	goto f
j:
	p = 8 - B
	ce = base.B2i32(uint32(h) < uint32(p))
	if uint32(h) < uint32(p) {
		goto z
	}
	C = p
A:
	if 4 <= uint32(C) {
		goto B
	}
	k = 0
	O = 0
C:
	if uint32(C) <= uint32(k|1) {
		D = k
		P = O
		goto D
	}
	bR = int64(*(*uint16)(unsafe.Add(a, uint32(g+k))))
	D = k | 2
	P = bR<<(uint(base.I64_extend_i32_u(k<<3))%64) | O
D:
	if uint32(C) <= uint32(D) {
		aA = P
		goto E
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(g+D))))
	aA = bS<<(uint(base.I64_extend_i32_u(D<<3))%64) | P
E:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Q = bT | aA<<(uint(base.I64_extend_i32_u(B<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Q
	if uint32(h) < uint32(p) {
		goto F
	}
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = bV ^ Q
	aC = bU + aB
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aE = aD + bW
	aF = base.I64_rotl(aD, int64(13)) ^ aE
	aG = aC + aF
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG ^ base.I64_rotl(aF, int64(17))
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aG, aH)
	aI = aC ^ base.I64_rotl(aB, int64(16))
	aJ = aI + base.I64_rotl(aE, aH)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aI, int64(21)) ^ aJ
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ ^ Q
	q = p
	goto k
B:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	k = 4
	O = bQ
	goto C
z:
	C = h
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B + h
	goto r
n:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(g+F))))
	l = bB
	S = b1
	goto o
}
func Fn3138(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var Y, bC, H, bD, I, bE, Z, bF, J, bG, bH, aa, ab, ac, bI, ad int64
	var ae, af, ag, ah, ai, bJ, bK, bL, bM, K, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, bN, L, bO, N, bP, az int64
	var bQ, O, bR, P, bS, aA, bT, Q, bU, bV, aB, aC, aD, bW, aE, aF int64
	var aG, aH, aI, aJ, bX, bY, bZ, b0, R, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, b1, S, b2, T, b3, a0, b4 int64
	var a1, b5, b6, b7, b8, a2, a3, r, a4, a5, s, a6, e, a7, a8, t int64
	var a9, ba, bb, bc, u, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu int64
	var b9, d, b, f, g, ca, v, n, cb, w, i, x, o, bv, y, bw int32
	var U, V, z, bx, j, A, by, c, h, cc, B, p, cd, C, k, D int32
	var q, bz, E, bA, W, X, F, bB, l, G int32
	_, _ = cb, cd
	Y = 0
	b9 = m.G0
	d = b9 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l3
	b = d + 8
	f = d + 76
	g = 4
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + g
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto a
	}
	o = 0
b:
	bv = g - o
	y = bv & 7
	bw = bv & -8
	if uint32(bw) <= uint32(o) {
		z = o
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	U = o
	K = bK
	aj = bJ
	ak = bL
	al = bM
d:
	am = *(*int64)(unsafe.Add(a, uint32(f+U)))
	an = ak ^ am
	ao = aj + an
	ap = K + al
	aq = base.I64_rotl(K, int64(13)) ^ ap
	ar = ao + aq
	as = ar ^ base.I64_rotl(aq, int64(17))
	at = ao ^ base.I64_rotl(an, int64(16))
	au = 32
	av = at + base.I64_rotl(ap, au)
	aw = base.I64_rotl(at, int64(21)) ^ av
	ax = base.I64_rotl(ar, au)
	ay = av ^ am
	V = U + 8
	if uint32(V) < uint32(bw) {
		U = V
		K = as
		aj = ax
		ak = aw
		al = ay
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	z = V
c:
	bx = 4
	if uint32(bx) <= uint32(y) {
		goto e
	}
	j = 0
	L = 0
f:
	if uint32(y) <= uint32(j|1) {
		A = j
		N = L
		goto g
	}
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(f+z+j))))
	A = j | 2
	N = bO<<(uint(base.I64_extend_i32_u(j<<3))%64) | L
g:
	if uint32(y) <= uint32(A) {
		az = N
		goto h
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(f+(A+z)))))
	az = bP<<(uint(base.I64_extend_i32_u(A<<3))%64) | N
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
i:
	by = 8
	c = d + by
	h = l2 + by
	cc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cc + l3
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B != 0 {
		goto j
	}
	q = 0
k:
	bz = l3 - q
	E = bz & 7
	bA = bz & -8
	if uint32(bA) <= uint32(q) {
		F = q
		goto l
	}
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)))
	W = q
	R = bY
	aK = bX
	aL = bZ
	aM = b0
m:
	aN = *(*int64)(unsafe.Add(a, uint32(h+W)))
	aO = aL ^ aN
	aP = aK + aO
	aQ = R + aM
	aR = base.I64_rotl(R, int64(13)) ^ aQ
	aS = aP + aR
	aT = aS ^ base.I64_rotl(aR, int64(17))
	aU = aP ^ base.I64_rotl(aO, int64(16))
	aV = 32
	aW = aU + base.I64_rotl(aQ, aV)
	aX = base.I64_rotl(aU, int64(21)) ^ aW
	aY = base.I64_rotl(aS, aV)
	aZ = aW ^ aN
	X = W + 8
	if uint32(X) < uint32(bA) {
		W = X
		R = aT
		aK = aY
		aL = aX
		aM = aZ
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	F = X
l:
	bB = 4
	if uint32(bB) <= uint32(E) {
		goto n
	}
	l = 0
	S = 0
o:
	if uint32(E) <= uint32(l|1) {
		G = l
		T = S
		goto p
	}
	b2 = int64(*(*uint16)(unsafe.Add(a, uint32(h+F+l))))
	G = l | 2
	T = b2<<(uint(base.I64_extend_i32_u(l<<3))%64) | S
p:
	if uint32(E) <= uint32(G) {
		a0 = T
		goto q
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(h+(G+F)))))
	a0 = b3<<(uint(base.I64_extend_i32_u(G<<3))%64) | T
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
r:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a2 = b6 | b5<<56
	a3 = b7 ^ a2
	r = 16
	a4 = a3 + b8
	a5 = base.I64_rotl(a3, r) ^ a4
	s = 21
	a6 = a1 + b4
	e = 32
	a7 = a5 + base.I64_rotl(a6, e)
	a8 = base.I64_rotl(a5, s) ^ a7
	t = 13
	a9 = base.I64_rotl(a1, t) ^ a6
	ba = a4 + a9
	bb = a8 + (base.I64_rotl(ba, e) ^ 255)
	bc = base.I64_rotl(a8, r) ^ bb
	u = 17
	bd = ba ^ base.I64_rotl(a9, u)
	be = a7 ^ a2 + bd
	bf = bc + base.I64_rotl(be, e)
	bg = base.I64_rotl(bc, s) ^ bf
	bh = be ^ base.I64_rotl(bd, t)
	bi = bh + bb
	bj = bg + base.I64_rotl(bi, e)
	bk = base.I64_rotl(bg, r) ^ bj
	bl = bi ^ base.I64_rotl(bh, u)
	bm = bl + bf
	bn = bk + base.I64_rotl(bm, e)
	bo = base.I64_rotl(bk, s) ^ bn
	bp = base.I64_rotl(bl, t) ^ bm
	bq = bp + bj
	br = bo + base.I64_rotl(bq, e)
	bs = base.I64_rotl(bp, u) ^ bq
	bt = base.I64_rotl(bs, t) ^ (bs + bn)
	bu = bt + br
	return base.I64_rotl(base.I64_rotl(bo, r)^br, s) ^ base.I64_rotl(bt, u) ^ base.I64_rotl(bu, e) ^ bu
a:
	n = 8 - v
	cb = base.B2i32(uint32(g) < uint32(n))
	if uint32(g) < uint32(n) {
		goto s
	}
	w = n
t:
	if 4 <= uint32(w) {
		goto u
	}
	i = 0
	H = 0
v:
	if uint32(w) <= uint32(i|1) {
		x = i
		I = H
		goto w
	}
	bD = int64(*(*uint16)(unsafe.Add(a, uint32(f+i))))
	x = i | 2
	I = bD<<(uint(base.I64_extend_i32_u(i<<3))%64) | H
w:
	if uint32(w) <= uint32(x) {
		Z = I
		goto x
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	Z = bE<<(uint(base.I64_extend_i32_u(x<<3))%64) | I
x:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = bF | Z<<(uint(base.I64_extend_i32_u(v<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	if uint32(g) < uint32(n) {
		goto y
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aa = bH ^ J
	ab = bG + aa
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac + bI
	ae = base.I64_rotl(ac, int64(13)) ^ ad
	af = ab + ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af ^ base.I64_rotl(ae, int64(17))
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(af, ag)
	ah = ab ^ base.I64_rotl(aa, int64(16))
	ai = ah + base.I64_rotl(ad, ag)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ah, int64(21)) ^ ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai ^ J
	o = n
	goto b
u:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	i = 4
	H = bC
	goto v
s:
	w = g
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + g
	goto i
e:
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(f+z))))
	j = bx
	L = bN
	goto f
j:
	p = 8 - B
	cd = base.B2i32(uint32(l3) < uint32(p))
	if uint32(l3) < uint32(p) {
		goto z
	}
	C = p
A:
	if 4 <= uint32(C) {
		goto B
	}
	k = 0
	O = 0
C:
	if uint32(C) <= uint32(k|1) {
		D = k
		P = O
		goto D
	}
	bR = int64(*(*uint16)(unsafe.Add(a, uint32(h+k))))
	D = k | 2
	P = bR<<(uint(base.I64_extend_i32_u(k<<3))%64) | O
D:
	if uint32(C) <= uint32(D) {
		aA = P
		goto E
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	aA = bS<<(uint(base.I64_extend_i32_u(D<<3))%64) | P
E:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Q = bT | aA<<(uint(base.I64_extend_i32_u(B<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Q
	if uint32(l3) < uint32(p) {
		goto F
	}
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = bV ^ Q
	aC = bU + aB
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aE = aD + bW
	aF = base.I64_rotl(aD, int64(13)) ^ aE
	aG = aC + aF
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG ^ base.I64_rotl(aF, int64(17))
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aG, aH)
	aI = aC ^ base.I64_rotl(aB, int64(16))
	aJ = aI + base.I64_rotl(aE, aH)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aI, int64(21)) ^ aJ
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ ^ Q
	q = p
	goto k
B:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	k = 4
	O = bQ
	goto C
z:
	C = l3
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B + l3
	goto r
n:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(h+F))))
	l = bB
	S = b1
	goto o
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var D, b, o, h, E, p, i, g, F, G, q, r, s, t, H, c int32
	var I, J, K, k, L, j, N, f, l, u, O, v, n, P, Q, R int32
	var S, T, w, U, V, x, d, W, X, Y, Z, y, e, aa, ab int32
	var z, A, B, C int64
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	if uint32(o) <= uint32(l2) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	p = E + l2<<2
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	if uint32(g) <= uint32(i) {
		goto d
	}
	if uint32(h) <= uint32(i) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	G = *(*int32)(unsafe.Add(a, uint32(F+i<<2)))
	if G == l2 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if uint32(g) < uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = m.G2
	z = 32
	r = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(q+359)<<(uint(z)%64) | base.I64_extend_i32_u(b+r)
	A = base.I64_extend_i32_u(q+39) << (uint(z) % 64)
	s = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A | base.I64_extend_i32_u(b+s)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+16)
	t = m.G1
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 1936
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t + 531288
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + r
	Fn2771(m, c+s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	Y = m.G1
	Z = m.G0
	y = 32
	e = Z - y
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aa = m.G2
	C = base.I64_extend_i32_u(aa+y) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = C | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C | base.I64_extend_i32_u(e+12)
	ab = m.G1
	Fn217(m, ab+1375, e+16, Y+531352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G1
	V = m.G0
	x = 32
	d = V - x
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	W = m.G2
	B = base.I64_extend_i32_u(W+x) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+12)
	X = m.G1
	Fn217(m, X+1375, d+16, U+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	*(*int32)(unsafe.Add(a, uint32(K+g<<2))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+388)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+352))
	if k != L {
		goto b
	}
	j = l1 + 352
	N = m.G0
	f = N - 16
	m.G0 = f
	l = 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = u << 1
	if uint32(l) < uint32(v) {
		goto h
	}
	n = l
i:
	Fn3157(m, f+l, u, O, n, 8, 16)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if P != 1 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, Q, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*int32)(unsafe.Add(a, uint32(l0))) = 46
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J + 206578
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+360)) = k + 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+356))
	w = T + k<<4
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(w))) = l2
	goto a
h:
	n = v
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	m.G0 = f + 16
	goto b
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, c, g, s, d, e, f, h, i, j, k, t int32
	var l, n, o, p, u, v, w, x, y, z, A, B, C, D int64
	q = m.G0
	b = q - 528
	m.G0 = b
	if l2 != 1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = l1
	i = r
	j = -2147483648
	k = 0
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+469))
	*(*int64)(unsafe.Add(a, uint32(b)+13)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+477))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+485))
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+493))
	*(*int64)(unsafe.Add(a, uint32(b)+37)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+501))
	*(*int64)(unsafe.Add(a, uint32(b)+45)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+509))
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+517))
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = D
	t = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	Fn3252(m, l0, b+8, l2)
	a = m.M
	m.G0 = b + 528
	return
d:
	Fn2746(m, c, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3291(m, b+8, l1, l2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s&1 == 0 {
		goto e
	}
	e = c
	f = g
a:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	h = e
	i = g
	j = -2147483645
	k = f
	goto c
e:
	if c == 0 {
		e = 0
		f = 1
		goto a
	}
	d = m.Env.Malloc(m, c)
	a = m.M
	if d == 0 {
		goto d
	}
	if c == 0 {
		e = c
		f = d
		goto a
	}
	base.MemoryCopy(m, d, g, c)
	e = c
	f = d
	goto a
}
func Fn3341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, c, ae, af, t, u, ag, ah, e, ai, v, p, w int32
	var k, f, g, aj, x, ak, l, y, z, A, B, C, D, E, F, G int32
	var d, al, H, I, am, an, h, ao, J, q, K, n, i, j, ap, L int32
	var aq, o, N, O, P, Q, R, S, T, U, V, ar, W int32
	var as, at, r, X, au, Y, s, Z, av, aa, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH int64
	ab = m.G0
	b = ab - 96
	m.G0 = b
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if ac == 1 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if as^2|at == 0 {
		goto d
	}
	ad = Fn3342(m, l0, l1+216, l2, l3)
	a = m.M
	if ad == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ae != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	X = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	af = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, b, af)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = ai << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	au = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	Y = au * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(Y)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(Y)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(aj-f) {
		l = f
		goto l
	}
	x = 4
	Fn3153(m, b+28, f, g, x, x)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ak
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Z = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	al = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, d, al)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+324))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	ao = *(*int32)(unsafe.Add(a, uint32(c)+348))
	J = ao << 1
	if uint32(J) < uint32(h) {
		goto q
	}
	q = J
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	av = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	aa = av * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(aa)>>32)) != 0 {
		goto b
	}
	K = base.I32_wrap_i64(aa)
	n = K + q
	if uint32(n) < uint32(K) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		U = n
		goto s
	}
	j = n - i
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(ap-i) {
		o = i
		goto t
	}
	L = 4
	Fn3153(m, b+76, i, j, L, L)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = aq
t:
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	O = 2
	P = N + o<<(uint(O)%32)
	if uint32(j) < uint32(O) {
		S = o
		T = P
		goto u
	}
	Q = j<<2 + -4
	if Q == 0 {
		goto v
	}
	base.MemoryFill(m, P, int32(0), Q)
v:
	R = o + j
	S = R + -1
	T = N + R<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aH
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn3344(m, c, ar, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	W = m.G1
	Fn217(m, W+211140, 81, W+533316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+u<<3+-4)))
	e = ah
	goto h
i:
	p = e
	goto j
a:
	G = m.G1
	Fn191(m, G+208156, 34, G+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(H)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+I<<3+-4)))
	h = an
	goto p
q:
	q = h
	goto r
b:
	V = m.G1
	Fn191(m, V+208156, 34, V+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, c, e, v, w, x, k, l, y, n, o, z, g, d, h, p int32
	var A, B, q, C, r, s, i, D, j, E, b, F, G, H, I, J int32
	var f, t int64
	u = m.G0
	c = u - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+354)))
	if v != 1 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+355)))
	if w != 0 {
		goto d
	}
c:
	Fn3349(m, l0, l1, l2, l3, l4, l5)
	a = m.M
a:
	m.G0 = c + 16
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+324))
	k = *(*int32)(unsafe.Add(a, uint32(x)+16))
	l = k << 1
	if uint32(l) <= uint32(l5) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if y != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	n = 2
	Fn3349(m, c+8, l1, l2, l3, c, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != n {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	goto a
h:
	s = 0
	i = 2
	D = m.G1
	j = D + 528872
	E = m.G0
	b = E - 32
	m.G0 = b
	if uint32(i) < uint32(l5) {
		goto i
	}
	F = m.G2
	f = base.I64_extend_i32_u(F+32) << 32
	if uint32(s) <= uint32(l5) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	G = m.G1
	Fn217(m, G+1206, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3349(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	goto a
b:
	m.Env.Free(m, d)
	a = m.M
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = l5 << 2
	if r == 0 {
		goto m
	}
	base.MemoryCopy(m, l4, d, r)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
g:
	if 3 <= uint32(l5) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = l5 << 2
	if q == 0 {
		goto n
	}
	base.MemoryCopy(m, l4, c, q)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto a
f:
	g = k << 3
	d = m.Env.Malloc(m, g)
	a = m.M
	if d == 0 {
		goto k
	}
	h = g + -4
	if h == 0 {
		goto o
	}
	base.MemoryFill(m, d, int32(0), h)
o:
	*(*int32)(unsafe.Add(a, uint32(h+d))) = 0
	Fn3349(m, c+8, l1, l2, l3, d, l)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 2 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	J = m.G1
	Fn217(m, J+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	H = m.G2
	t = base.I64_extend_i32_u(H+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	I = m.G1
	Fn217(m, I+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, p, i, d, j, e, q, r, f, s, t, u, v int32
	var w, x, y, z, g, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+473920, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	f = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75101, f)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = Fn1498(m, b+12, l1)
	a = m.M
	if u != 0 {
		c = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209096, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 48
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+473916, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75102, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 521756
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	B = Fn1498(m, b+12, b+32)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75099, 2)
	a = m.M
	if G != 0 {
		c = g
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn3375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+473920, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75101, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1498(m, b+12, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209096, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 48
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+473916, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75102, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 521756
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	A = Fn1498(m, b+12, b+32)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+75099, 2)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto d
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+473920, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75101, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn3380(m, b+12, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209096, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 48
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+473916, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75102, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 521756
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	A = Fn3380(m, b+12, b+32)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+75099, 2)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto d
}
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, v, h, d, i, e, w, x, j, y, z, k, l, n int32
	var o, p, A, B, C, q, f, r, s, t, D, E, F, G, H, I int32
	var J, K, L, N, c int32
	u = m.G0
	b = u - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 2 {
		goto c
	}
	v = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+473920, 4)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto d
	}
	j = 1
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75101, j)
	a = m.M
	if z != 0 {
		c = j
		goto a
	}
	k = 1
	l = m.G1
	n = g & k
	if n != 0 {
		goto e
	}
	o = l + 208629
f:
	if n != 0 {
		goto g
	}
	p = 3
h:
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o, p)
	a = m.M
	if A == 0 {
		goto b
	}
	c = k
a:
	m.G0 = b + 16
	return c
c:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+473916, 4)
	a = m.M
	c = N
	goto a
b:
	G = m.G1
	H = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, G+209096, 1)
	a = m.M
	c = H
	goto a
d:
	B = m.G1
	C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, B+75102, 2)
	a = m.M
	if C != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	q = m.G1
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	r = g & f
	if r != 0 {
		goto i
	}
	s = q + 208629
j:
	if r != 0 {
		goto k
	}
	t = 3
l:
	D = Fn838(m, b, s, t)
	a = m.M
	if D != 0 {
		c = f
		goto a
	}
	E = m.G1
	F = Fn838(m, b, E+75099, 2)
	a = m.M
	if F != 0 {
		c = f
		goto a
	}
	goto b
e:
	o = l + 208632
	goto f
g:
	p = 13
	goto h
i:
	s = q + 208632
	goto j
k:
	t = 13
	goto l
}
func Fn3421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+473920, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75101, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn3380(m, b+12, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209096, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 48
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+473916, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75102, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 521756
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	A = Fn3380(m, b+12, b+32)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+75099, 2)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto d
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, k, ak, al, f, K, i, am, an, l, ao, ap, aq, c, n int32
	var L, g, N, ar, O, P, as, o, p, Q, at, au, q, R, av, aw int32
	var r, s, ax, S, ay, t, T, az, aA, aB, u, v, aC, U, aD, w int32
	var V, aE, aF, x, aG, aH, aI, aJ, aK, y, aL, W, j, aM, d, z int32
	var X, h, Y, aN, Z, aa, aO, A, B, ab, aP, aQ, C, ac, aR, aS int32
	var D, E, aT, ad, aU, F, ae, aV, aW, aX, G, H, aY, af, aZ, I int32
	var ag, a0, a1, J, a2, a3, a4, a5, a6, ah, ai, a7, a8, a9, ba, bb int32
	var bc, bd, e int32
	var be int64
	aj = m.G0
	b = aj - 48
	m.G0 = b
	k = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 1
	al = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+12))
	am = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, al+473920, 4)
	a = m.M
	if am != 0 {
		e = k
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if an&128 != 0 {
		goto e
	}
	l = 1
	ao = m.G1
	ap = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, ao+75101, l)
	a = m.M
	if ap != 0 {
		e = l
		goto a
	}
	aq = m.G0
	c = aq - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto f
	}
	if L&67108864 != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(g) < 10 {
		o = 3
		p = g
		goto h
	}
	N = 1
	ar = m.G1
	O = 100
	P = base.I32_div_u_s(g, O)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar+489720+(g-P*O)&255<<(uint(N)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(as)
	o = N
	p = P
h:
	if g == 0 {
		goto i
	}
	if p == 0 {
		q = o
		goto j
	}
i:
	Q = o + -1
	at = m.G1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+489720+p<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+Q))) = uint8(au)
	q = Q
j:
	R = 1
	av = Fn786(m, l1, R, R, 0, c+11+q, q^3)
	a = m.M
	x = av
b:
	m.G0 = c + 16
	if x != 0 {
		e = l
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ah = aI
	ai = aG
k:
	a7 = m.G1
	a8 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, ai, a7+209096, 1)
	a = m.M
	e = a8
a:
	m.G0 = b + 48
	return e
d:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, ba, a9+473916, 4)
	a = m.M
	e = bd
	goto a
e:
	aJ = m.G1
	aK = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, aJ+75102, 2)
	a = m.M
	if aK != 0 {
		e = k
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 521756
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	W = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + W
	j = b + 32
	aM = m.G0
	d = aM - W
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X&33554432 != 0 {
		goto l
	}
	if X&67108864 != 0 {
		goto m
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(h) < 10 {
		A = 3
		B = h
		goto n
	}
	Y = 1
	aN = m.G1
	Z = 100
	aa = base.I32_div_u_s(h, Z)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+489720+(h-aa*Z)&255<<(uint(Y)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aO)
	A = Y
	B = aa
n:
	if h == 0 {
		goto o
	}
	if B == 0 {
		C = A
		goto p
	}
o:
	ab = A + -1
	aP = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+489720+B<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ab))) = uint8(aQ)
	C = ab
p:
	ac = 1
	aR = Fn786(m, j, ac, ac, 0, d+11+C, C^3)
	a = m.M
	J = aR
c:
	m.G0 = d + 16
	if J != 0 {
		e = y
		goto a
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, a2+75099, 2)
	a = m.M
	if a6 != 0 {
		e = y
		goto a
	}
	ah = i
	ai = f
	goto k
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = 3
	v = aB
q:
	aC = m.G1
	U = 15
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+85823+v&U))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+u+-2))) = uint8(aD)
	w = u + -1
	V = int32(uint32(v)>>4) & U
	if V != 0 {
		u = w
		v = V
		goto q
	}
	aE = m.G1
	aF = Fn786(m, l1, 1, aE+476257, 2, c+14+w+-1, 3-w)
	a = m.M
	x = aF
	goto b
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = 3
	s = aw
r:
	ax = m.G1
	S = 15
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+477012+s&S))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+r+-2))) = uint8(ay)
	t = r + -1
	T = int32(uint32(s)>>4) & S
	if T != 0 {
		r = t
		s = T
		goto r
	}
	az = m.G1
	aA = Fn786(m, l1, 1, az+476257, 2, c+9+t+-1, 3-t)
	a = m.M
	x = aA
	goto b
m:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	G = 3
	H = aX
s:
	aY = m.G1
	af = 15
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85823+H&af))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+G+-2))) = uint8(aZ)
	I = G + -1
	ag = int32(uint32(H)>>4) & af
	if ag != 0 {
		G = I
		H = ag
		goto s
	}
	a0 = m.G1
	a1 = Fn786(m, j, 1, a0+476257, 2, d+14+I+-1, 3-I)
	a = m.M
	J = a1
	goto c
l:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	D = 3
	E = aS
t:
	aT = m.G1
	ad = 15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+477012+E&ad))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+D+-2))) = uint8(aU)
	F = D + -1
	ae = int32(uint32(E)>>4) & ad
	if ae != 0 {
		D = F
		E = ae
		goto t
	}
	aV = m.G1
	aW = Fn786(m, j, 1, aV+476257, 2, d+9+F+-1, 3-F)
	a = m.M
	J = aW
	goto c
}
func Fn3428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, i, d, j, f, p, q, g, r, s, k, t, u int32
	var v, w, x, h, l, y, z, A, B, C, D, E, F, G, H, I int32
	var J, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 255 {
		goto c
	}
	o = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, o+473920, 4)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto d
	}
	g = 1
	r = m.G1
	s = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75101, g)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	k = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(k+603332+e<<2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k+491752+e))))
	v = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, t, u)
	a = m.M
	if v == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+473916, 4)
	a = m.M
	c = J
	goto a
b:
	D = m.G1
	E = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, D+209096, 1)
	a = m.M
	c = E
	goto a
d:
	w = m.G1
	x = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75102, 2)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	l = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l+603320+e<<2)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l+491748+e))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	A = Fn838(m, b, y, z)
	a = m.M
	if A != 0 {
		c = h
		goto a
	}
	B = m.G1
	C = Fn838(m, b, B+75099, 2)
	a = m.M
	if C != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn3432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, V, b, W, X, Y, Z, y, z, aa, A, p, ab, ac, q int32
	var B, i, j, g, l, C, ad, f, r, D, s, E, ae, F, t, u int32
	var af, ag, ah, ai, aj, n, G, H, I, J, K, L, N, O, ak, d int32
	var al, e, am, P, Q, an, ao, v, ap, R, aq, S, T, ar, as, w int32
	var at, U, au, av, aw, ax int32
	var h, o, x, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	c = l1 + 616
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	V = m.G0
	b = V - 96
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != -1 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	o = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn3343(m, b, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn3343(m, b+48, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aJ
f:
	Fn3343(m, l1+628, k)
	a = m.M
	Fn3343(m, l1+676, k)
	a = m.M
	m.G0 = b + 96
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if X == 2 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if Y != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if Z == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if y == -1 {
		goto i
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	A = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	p = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if p == z {
		q = z
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p<<3+-4)))
	q = ac
j:
	B = q - p<<1
	if uint32(q) < uint32(B) {
		goto k
	}
	i = B
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(i) <= uint32(j) {
		O = i
		goto b
	}
	g = i - j
	if uint32(g) <= uint32(y-j) {
		n = j
		goto c
	}
	l = l1 + 600
	C = 4
	ad = m.G0
	f = ad - 16
	m.G0 = f
	r = g + j
	if uint32(g) <= uint32(r) {
		goto m
	}
	D = 0
	Fn257(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = m.G1
	ax = m.G1
	Fn296(m, ax+76155, 43, aw+531256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = m.G1
	av = m.G1
	Fn296(m, av+76155, 43, au+530728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aK^2|aL == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if ak == 2 {
		goto n
	}
	d = l1 + 216
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn1414(m, an, ao)
	a = m.M
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	Fn3176(m, e+8)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+336))
	Fn3256(m, l1+264, R)
	a = m.M
	Fn3256(m, l1+292, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 656
	aq = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if aq != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+232))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
	if T != 1 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn1414(m, ar, as)
	a = m.M
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = w
	Fn3176(m, e+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	U = *(*int32)(unsafe.Add(a, uint32(at)+336))
	Fn3256(m, l1+456, U)
	a = m.M
	Fn3256(m, l1+484, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = w
	m.G0 = e + 16
o:
	return
k:
	i = 0
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = O
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	H = 2
	I = G + n<<(uint(H)%32)
	if uint32(g) < uint32(H) {
		L = I
		N = n
		goto p
	}
	J = g<<2 + -4
	if J == 0 {
		goto q
	}
	base.MemoryFill(m, I, int32(0), J)
q:
	K = n + g
	L = G + K<<2 + -4
	N = K + -1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = N + 1
	goto b
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	n = aj
	goto c
m:
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = E << 1
	if uint32(r) < uint32(F) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn3157(m, f+s, E, ae, u, C, C)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = F
	goto t
u:
	u = s
	goto v
w:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	m.G0 = f + 16
	goto r
}
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, c, ae, af, t, u, ag, ah, e, ai, v, p, w int32
	var k, f, g, aj, x, ak, l, y, z, A, B, C, D, E, F, G int32
	var d, al, H, I, am, an, h, ao, J, q, K, n, i, j, ap, L int32
	var aq, o, N, O, P, Q, R, S, T, U, V, ar, W int32
	var as, at, r, X, au, Y, s, Z, av, aa, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH int64
	ab = m.G0
	b = ab - 96
	m.G0 = b
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if ac == 1 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if as^2|at == 0 {
		goto d
	}
	ad = Fn3342(m, l0, l1+216, l2, l3)
	a = m.M
	if ad == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ae != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	X = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	af = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, b, af)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = ai << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	au = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	Y = au * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(Y)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(Y)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(aj-f) {
		l = f
		goto l
	}
	x = 4
	Fn3153(m, b+28, f, g, x, x)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ak
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Z = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	al = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, d, al)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+324))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	ao = *(*int32)(unsafe.Add(a, uint32(c)+348))
	J = ao << 1
	if uint32(J) < uint32(h) {
		goto q
	}
	q = J
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	av = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	aa = av * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(aa)>>32)) != 0 {
		goto b
	}
	K = base.I32_wrap_i64(aa)
	n = K + q
	if uint32(n) < uint32(K) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		U = n
		goto s
	}
	j = n - i
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(ap-i) {
		o = i
		goto t
	}
	L = 4
	Fn3153(m, b+76, i, j, L, L)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = aq
t:
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	O = 2
	P = N + o<<(uint(O)%32)
	if uint32(j) < uint32(O) {
		S = o
		T = P
		goto u
	}
	Q = j<<2 + -4
	if Q == 0 {
		goto v
	}
	base.MemoryFill(m, P, int32(0), Q)
v:
	R = o + j
	S = R + -1
	T = N + R<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aH
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn3344(m, c, ar, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	W = m.G1
	Fn217(m, W+211140, 81, W+533316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+u<<3+-4)))
	e = ah
	goto h
i:
	p = e
	goto j
a:
	G = m.G1
	Fn191(m, G+208156, 34, G+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(H)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+I<<3+-4)))
	h = an
	goto p
q:
	q = h
	goto r
b:
	V = m.G1
	Fn191(m, V+208156, 34, V+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, V, b, W, X, Y, Z, y, z, aa, A, p, ab, ac, q int32
	var B, i, j, g, l, C, ad, f, r, D, s, E, ae, F, t, u int32
	var af, ag, ah, ai, aj, n, G, H, I, J, K, L, N, O, ak, d int32
	var al, e, am, P, Q, an, ao, v, ap, R, aq, S, T, ar, as, w int32
	var at, U, au, av, aw, ax int32
	var h, o, x, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	c = l1 + 616
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	V = m.G0
	b = V - 96
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != -1 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	o = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn3343(m, b, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn3343(m, b+48, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aJ
f:
	Fn3343(m, l1+628, k)
	a = m.M
	Fn3343(m, l1+676, k)
	a = m.M
	m.G0 = b + 96
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if X == 2 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if Y != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if Z == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if y == -1 {
		goto i
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	A = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	p = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if p == z {
		q = z
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p<<3+-4)))
	q = ac
j:
	B = q - p<<1
	if uint32(q) < uint32(B) {
		goto k
	}
	i = B
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(i) <= uint32(j) {
		O = i
		goto b
	}
	g = i - j
	if uint32(g) <= uint32(y-j) {
		n = j
		goto c
	}
	l = l1 + 600
	C = 4
	ad = m.G0
	f = ad - 16
	m.G0 = f
	r = g + j
	if uint32(g) <= uint32(r) {
		goto m
	}
	D = 0
	Fn257(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = m.G1
	ax = m.G1
	Fn296(m, ax+76155, 43, aw+531256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = m.G1
	av = m.G1
	Fn296(m, av+76155, 43, au+530728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aK^2|aL == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if ak == 2 {
		goto n
	}
	d = l1 + 216
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn1414(m, an, ao)
	a = m.M
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	Fn3176(m, e+8)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+336))
	Fn3256(m, l1+264, R)
	a = m.M
	Fn3256(m, l1+292, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 656
	aq = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if aq != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+232))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
	if T != 1 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn1414(m, ar, as)
	a = m.M
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = w
	Fn3176(m, e+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	U = *(*int32)(unsafe.Add(a, uint32(at)+336))
	Fn3256(m, l1+456, U)
	a = m.M
	Fn3256(m, l1+484, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = w
	m.G0 = e + 16
o:
	return
k:
	i = 0
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = O
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	H = 2
	I = G + n<<(uint(H)%32)
	if uint32(g) < uint32(H) {
		L = I
		N = n
		goto p
	}
	J = g<<2 + -4
	if J == 0 {
		goto q
	}
	base.MemoryFill(m, I, int32(0), J)
q:
	K = n + g
	L = G + K<<2 + -4
	N = K + -1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = N + 1
	goto b
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	n = aj
	goto c
m:
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = E << 1
	if uint32(r) < uint32(F) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn3157(m, f+s, E, ae, u, C, C)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = F
	goto t
u:
	u = s
	goto v
w:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	m.G0 = f + 16
	goto r
}
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, c, ae, af, t, u, ag, ah, e, ai, v, p, w int32
	var k, f, g, aj, x, ak, l, y, z, A, B, C, D, E, F, G int32
	var d, al, H, I, am, an, h, ao, J, q, K, n, i, j, ap, L int32
	var aq, o, N, O, P, Q, R, S, T, U, V, ar, W int32
	var as, at, r, X, au, Y, s, Z, av, aa, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH int64
	ab = m.G0
	b = ab - 96
	m.G0 = b
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if ac == 1 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if as^2|at == 0 {
		goto d
	}
	ad = Fn3342(m, l0, l1+216, l2, l3)
	a = m.M
	if ad == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ae != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	X = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	af = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, b, af)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = ai << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	au = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	Y = au * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(Y)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(Y)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(aj-f) {
		l = f
		goto l
	}
	x = 4
	Fn3153(m, b+28, f, g, x, x)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ak
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Z = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	al = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, d, al)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+324))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	ao = *(*int32)(unsafe.Add(a, uint32(c)+348))
	J = ao << 1
	if uint32(J) < uint32(h) {
		goto q
	}
	q = J
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	av = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	aa = av * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(aa)>>32)) != 0 {
		goto b
	}
	K = base.I32_wrap_i64(aa)
	n = K + q
	if uint32(n) < uint32(K) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		U = n
		goto s
	}
	j = n - i
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(ap-i) {
		o = i
		goto t
	}
	L = 4
	Fn3153(m, b+76, i, j, L, L)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = aq
t:
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	O = 2
	P = N + o<<(uint(O)%32)
	if uint32(j) < uint32(O) {
		S = o
		T = P
		goto u
	}
	Q = j<<2 + -4
	if Q == 0 {
		goto v
	}
	base.MemoryFill(m, P, int32(0), Q)
v:
	R = o + j
	S = R + -1
	T = N + R<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aH
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn3344(m, c, ar, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	W = m.G1
	Fn217(m, W+211140, 81, W+533316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+u<<3+-4)))
	e = ah
	goto h
i:
	p = e
	goto j
a:
	G = m.G1
	Fn191(m, G+208156, 34, G+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(H)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+I<<3+-4)))
	h = an
	goto p
q:
	q = h
	goto r
b:
	V = m.G1
	Fn191(m, V+208156, 34, V+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, i, e, j, f, p, q, g, r, s, t, k, u int32
	var v, w, x, y, h, z, l, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, o+208908, 11)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	g = 1
	r = m.G1
	s = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, r+75101, g)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	v = *(*int32)(unsafe.Add(a, uint32(k)+80))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, t+(u+-1)&-8+8, l1)
	a = m.M
	if w == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209096, 1)
	a = m.M
	c = O
	goto a
c:
	x = m.G1
	y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, x+75102, 2)
	a = m.M
	if y != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521756
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	C = *(*int32)(unsafe.Add(a, uint32(l)+80))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, B+(A+-1)&-8+8, b+16)
	a = m.M
	if D != 0 {
		c = h
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75099, 2)
	a = m.M
	if I != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, e, i, w, j, P, x, Q, r, y, z, A, k, R, B int32
	var C, s, t, u, f, S, D, E, T, F, G, v, U, l, V, b int32
	var W, X, Y, Z, aa, ab, ac, H, n, ad, I, h, o, ae, J, p int32
	var K, L, c int32
	var q, N, O int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	d = 0
	if uint32(l5) <= uint32(l4) {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l2 + l4
	i = l5 - l4
	if 3 < uint32(i) {
		goto e
	}
	w = i
	j = e
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == P {
		p = j
		goto b
	}
	x = w + -1
	if x != 0 {
		w = x
		j = j + 1
		goto f
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	K = p - e + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K + L
	c = L
	goto a
c:
	if uint32(u) <= uint32(h) {
		c = d
		goto a
	}
	o = h
g:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g == ae {
		p = o
		goto b
	}
	J = o + 1
	if J != u {
		o = J
		goto g
	}
	c = d
	goto a
h:
	if uint32(l5) <= uint32(s+l4) {
		c = d
		goto a
	}
	H = l5 + C - l4 + -4
	n = t
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == ad {
		p = n
		goto b
	}
	I = H + -1
	if I != 0 {
		H = I
		n = n + 1
		goto i
	}
	c = d
	goto a
d:
	U = m.G1
	l = U + 533500
	V = m.G0
	b = V - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	W = m.G2
	q = base.I64_extend_i32_u(W+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	X = m.G1
	Fn217(m, X+1206, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = g * 16843009
	y = Q ^ r
	z = -2139062144
	if (16843008-y|y)&z == z {
		goto m
	}
	A = i
	k = e
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == R {
		p = k
		goto b
	}
	B = A + -1
	if B != 0 {
		A = B
		k = k + 1
		goto n
	}
	c = d
	goto a
m:
	C = e & 3
	s = 4 - C
	t = e + s
	if uint32(i) < 9 {
		goto h
	}
	u = l2 + l5
	if l5+-8 < s+l4 {
		h = t
		goto c
	}
	f = t
o:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	D = S ^ r
	E = -2139062144
	if (16843008-D|D)&E != E {
		h = f
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = T ^ r
	G = -2139062144
	if (16843008-F|F)&G != G {
		h = f
		goto c
	}
	v = f + 8
	if uint32(v) <= uint32(u+-8) {
		f = v
		goto o
	}
	h = v
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	ac = m.G1
	Fn217(m, ac+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aa = m.G2
	O = base.I64_extend_i32_u(aa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b+8)
	ab = m.G1
	Fn217(m, ab+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Y = m.G2
	N = base.I64_extend_i32_u(Y+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N | base.I64_extend_i32_u(b+8)
	Z = m.G1
	Fn217(m, Z+1824, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, V, b, W, X, Y, Z, y, z, aa, A, p, ab, ac, q int32
	var B, i, j, g, l, C, ad, f, r, D, s, E, ae, F, t, u int32
	var af, ag, ah, ai, aj, n, G, H, I, J, K, L, N, O, ak, d int32
	var al, e, am, P, Q, an, ao, v, ap, R, aq, S, T, ar, as, w int32
	var at, U, au, av, aw, ax int32
	var h, o, x, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	c = l1 + 616
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	V = m.G0
	b = V - 96
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != -1 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	o = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn3343(m, b, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn3343(m, b+48, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aJ
f:
	Fn3343(m, l1+628, k)
	a = m.M
	Fn3343(m, l1+676, k)
	a = m.M
	m.G0 = b + 96
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if X == 2 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if Y != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+744)) = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if Z == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if y == -1 {
		goto i
	}
	z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	A = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	p = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if p == z {
		q = z
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+p<<3+-4)))
	q = ac
j:
	B = q - p<<1
	if uint32(q) < uint32(B) {
		goto k
	}
	i = B
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	if uint32(i) <= uint32(j) {
		O = i
		goto b
	}
	g = i - j
	if uint32(g) <= uint32(y-j) {
		n = j
		goto c
	}
	l = l1 + 600
	C = 4
	ad = m.G0
	f = ad - 16
	m.G0 = f
	r = g + j
	if uint32(g) <= uint32(r) {
		goto m
	}
	D = 0
	Fn257(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = m.G1
	ax = m.G1
	Fn296(m, ax+76155, 43, aw+531256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = m.G1
	av = m.G1
	Fn296(m, av+76155, 43, au+530728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aK^2|aL == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if ak == 2 {
		goto n
	}
	d = l1 + 216
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if am != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn1414(m, an, ao)
	a = m.M
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	Fn3176(m, e+8)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+336))
	Fn3256(m, l1+264, R)
	a = m.M
	Fn3256(m, l1+292, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + 408
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 656
	aq = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if aq != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+232))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
	if T != 1 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = *(*int32)(unsafe.Add(a, uint32(d)+236))
	Fn1414(m, ar, as)
	a = m.M
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = w
	Fn3176(m, e+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	U = *(*int32)(unsafe.Add(a, uint32(at)+336))
	Fn3256(m, l1+456, U)
	a = m.M
	Fn3256(m, l1+484, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = w
	m.G0 = e + 16
o:
	return
k:
	i = 0
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+608)) = O
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	H = 2
	I = G + n<<(uint(H)%32)
	if uint32(g) < uint32(H) {
		L = I
		N = n
		goto p
	}
	J = g<<2 + -4
	if J == 0 {
		goto q
	}
	base.MemoryFill(m, I, int32(0), J)
q:
	K = n + g
	L = G + K<<2 + -4
	N = K + -1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = N + 1
	goto b
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	n = aj
	goto c
m:
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = E << 1
	if uint32(r) < uint32(F) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn3157(m, f+s, E, ae, u, C, C)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = F
	goto t
u:
	u = s
	goto v
w:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	m.G0 = f + 16
	goto r
}
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, c, ae, af, t, u, ag, ah, e, ai, v, p, w int32
	var k, f, g, aj, x, ak, l, y, z, A, B, C, D, E, F, G int32
	var d, al, H, I, am, an, h, ao, J, q, K, n, i, j, ap, L int32
	var aq, o, N, O, P, Q, R, S, T, U, V, ar, W int32
	var as, at, r, X, au, Y, s, Z, av, aa, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH int64
	ab = m.G0
	b = ab - 96
	m.G0 = b
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if ac == 1 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if as^2|at == 0 {
		goto d
	}
	ad = Fn3342(m, l0, l1+216, l2, l3)
	a = m.M
	if ad == 0 {
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if ae != -1 {
		goto f
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	X = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	af = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, b, af)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+324))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(c)+348))
	v = ai << 1
	if uint32(v) < uint32(e) {
		goto i
	}
	p = v
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	au = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	Y = au * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(Y)>>32)) != 0 {
		goto a
	}
	w = base.I32_wrap_i64(Y)
	k = w + p
	if uint32(k) < uint32(w) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(f) {
		F = k
		goto k
	}
	g = k - f
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(g) <= uint32(aj-f) {
		l = f
		goto l
	}
	x = 4
	Fn3153(m, b+28, f, g, x, x)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ak
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 2
	A = y + l<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = l
		E = A
		goto m
	}
	B = g<<2 + -4
	if B == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), B)
n:
	C = l + g
	D = C + -1
	E = y + C<<2 + -4
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Z = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	d = b + 48
	al = *(*int32)(unsafe.Add(a, uint32(c)+336))
	Fn3256(m, d, al)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+324))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto o
	}
	h = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	ao = *(*int32)(unsafe.Add(a, uint32(c)+348))
	J = ao << 1
	if uint32(J) < uint32(h) {
		goto q
	}
	q = J
r:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q
	av = int64(*(*uint32)(unsafe.Add(a, uint32(c)+336)))
	aa = av * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(aa)>>32)) != 0 {
		goto b
	}
	K = base.I32_wrap_i64(aa)
	n = K + q
	if uint32(n) < uint32(K) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(n) <= uint32(i) {
		U = n
		goto s
	}
	j = n - i
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(j) <= uint32(ap-i) {
		o = i
		goto t
	}
	L = 4
	Fn3153(m, b+76, i, j, L, L)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	o = aq
t:
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	O = 2
	P = N + o<<(uint(O)%32)
	if uint32(j) < uint32(O) {
		S = o
		T = P
		goto u
	}
	Q = j<<2 + -4
	if Q == 0 {
		goto v
	}
	base.MemoryFill(m, P, int32(0), Q)
v:
	R = o + j
	S = R + -1
	T = N + R<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = aH
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1348)))
	Fn3344(m, c, ar, l1+616, l2, l3)
	a = m.M
e:
	m.G0 = b + 96
	return
c:
	W = m.G1
	Fn217(m, W+211140, 81, W+533316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+u<<3+-4)))
	e = ah
	goto h
i:
	p = e
	goto j
a:
	G = m.G1
	Fn191(m, G+208156, 34, G+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(H)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+I<<3+-4)))
	h = an
	goto p
q:
	q = h
	goto r
b:
	V = m.G1
	Fn191(m, V+208156, 34, V+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, d, g, e, q, r, s, h, i, t, j, k, f, u int32
	var c, v, l, n int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	o = m.G0
	b = o - 80
	m.G0 = b
	Fn3546(m, b+16, l1, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == -2 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
a:
	m.G0 = b + 80
	return
c:
	n = m.G1
	Fn217(m, n+207743, 115, n+530552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 0
	k = 16
	f = m.G1
	u = m.G0
	c = u - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 461716
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + k
	v = m.G1
	l = v + 521628
	Fn781(m, j, c+8, l, c+12, l, j, f, f+530568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g != 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if q == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn3547(m, b+16, s, d, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != -2 {
		F = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	goto a
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, b, E, e, F, G, H, o, p, f, g, q, h, r, i int32
	var s, t, j, u, v, w, x, I, y, J, K, L, z, N, O, P int32
	var Q, k, A, R, c, S int32
	var T, l, U, B, C, d int64
	_ = I
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	E = m.G1
	e = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+76201, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == n {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	g = f
	q = p
	h = f + 8
	l = (T ^ -1) & -9187201950435737472
d:
	if l != 0 {
		j = g
		u = h
		d = l
		goto e
	}
	r = g
	i = h
f:
	s = i + 8
	t = r + -96
	U = *(*int64)(unsafe.Add(a, uint32(i)))
	B = -9187201950435737472
	C = U & B
	if C == B {
		r = t
		i = s
		goto f
	}
	j = t
	u = s
	d = C ^ -9187201950435737472
e:
	v = 12
	w = j + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + -12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + -4
	x = m.G2
	I = Fn956(m, b, b+8, x+410, b+v, x+411)
	a = m.M
	y = q + -1
	if y != 0 {
		g = j
		q = y
		h = u
		l = (d + -1) & d
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J == 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 16
	return k
g:
	A = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 75105
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A + 521708
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if K == 1 {
		goto g
	}
	L = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	O = *(*int32)(unsafe.Add(a, uint32(z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+208578, 1)
	a = m.M
	k = Q
	goto b
c:
	if o != 0 {
		k = e
		goto b
	}
	goto a
	goto a
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, h, d, e, f, t, G, p, H, I, u, J, i, K, L, k int32
	var N, b, O, P, Q, R, S, T, U, v, q, V, W, X, Y, Z int32
	var w, aa, x, ab, ac, l, ad, c, ae, af, ag, ah, ai, aj, ak, y int32
	var al, j, am, r, s, an, g, z, ao int32
	var n, A, B, o, C, D, E int64
	F = m.G0
	h = F - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(d) < uint32(e) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G == 0 {
		goto c
	}
	if uint32(f) < uint32(d) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(d-e) < uint32(p) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	I = m.Env.Memcmp(m, H, t+e, p)
	a = m.M
	if I != 0 {
		goto a
	}
	if uint32(p) <= uint32(e^-1) {
		goto b
	}
	u = m.G1
	J = m.G0
	i = J - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u + 206488
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u + 527360
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	r = m.G1
	s = 8
	an = m.G0
	g = an - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 208329
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r + 531992
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h + s
	z = m.G2
	E = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(z+28)<<(uint(E)%64) | base.I64_extend_i32_u(g+s)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(z+s)<<(uint(E)%64) | base.I64_extend_i32_u(g)
	ao = m.G1
	Fn217(m, ao+3518, g+16, r+532008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = m.G1
	al = m.G0
	j = al - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y + 206488
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y + 527360
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = m.G1
	l = ac + 533516
	ad = m.G0
	c = ad - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto h
	}
	if uint32(f) < uint32(d) {
		goto i
	}
	ae = m.G2
	o = base.I64_extend_i32_u(ae+32) << 32
	if uint32(e) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o | base.I64_extend_i32_u(c+8)
	af = m.G1
	Fn217(m, af+1206, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	return
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if Z == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aa != 0 {
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ab + x
	goto a
c:
	if uint32(f) < uint32(d) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
	v = d - e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(v) < uint32(q) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, h, l0, h+8, t+e, v, V, q)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&1 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(Y+e^-1) < uint32(q) {
		goto f
	}
	goto b
d:
	L = m.G1
	k = L + 533532
	N = m.G0
	b = N - 32
	m.G0 = b
	if uint32(f) < uint32(e) {
		goto k
	}
	if uint32(f) < uint32(d) {
		goto l
	}
	O = m.G2
	n = base.I64_extend_i32_u(O+32) << 32
	if uint32(e) <= uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	P = m.G1
	Fn217(m, P+1206, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	U = m.G1
	Fn217(m, U+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	S = m.G2
	B = base.I64_extend_i32_u(S+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B | base.I64_extend_i32_u(b+8)
	T = m.G1
	Fn217(m, T+1881, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Q = m.G2
	A = base.I64_extend_i32_u(Q+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	R = m.G1
	Fn217(m, R+1824, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o | base.I64_extend_i32_u(c+8)
	ak = m.G1
	Fn217(m, ak+1881, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ai = m.G2
	D = base.I64_extend_i32_u(ai+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D | base.I64_extend_i32_u(c+8)
	aj = m.G1
	Fn217(m, aj+1881, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ag = m.G2
	C = base.I64_extend_i32_u(ag+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C | base.I64_extend_i32_u(c+8)
	ah = m.G1
	Fn217(m, ah+1824, c+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, l, J, ak, al, g, K, j, am, f, an, n, ao, ap, aq int32
	var c, L, h, N, ar, O, P, as, o, p, Q, at, au, q, R, av int32
	var aw, r, s, ax, S, ay, t, T, az, aA, aB, u, v, aC, U, aD int32
	var w, V, aE, aF, x, aG, aH, aI, aJ, aK, y, aL, W, k, aM, d int32
	var X, i, Y, aN, Z, aa, aO, z, A, ab, aP, aQ, B, ac, aR, aS int32
	var C, D, aT, ad, aU, E, ae, aV, aW, aX, F, G, aY, af, aZ, H int32
	var ag, a0, a1, I, a2, a3, a4, a5, a6, ah, ai, a7, a8, a9, ba, bb int32
	var bc, bd, e int32
	var be int64
	aj = m.G0
	b = aj - 32
	m.G0 = b
	l = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ak != l {
		goto d
	}
	al = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+12))
	am = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, al+473920, 4)
	a = m.M
	if am != 0 {
		e = l
		goto a
	}
	f = J + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if an&128 != 0 {
		goto e
	}
	n = 1
	ao = m.G1
	ap = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, ao+75101, n)
	a = m.M
	if ap != 0 {
		e = n
		goto a
	}
	aq = m.G0
	c = aq - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto f
	}
	if L&67108864 != 0 {
		goto g
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(h) < 10 {
		o = 3
		p = h
		goto h
	}
	N = 1
	ar = m.G1
	O = 100
	P = base.I32_div_u_s(h, O)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar+489720+(h-P*O)&255<<(uint(N)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(as)
	o = N
	p = P
h:
	if h == 0 {
		goto i
	}
	if p == 0 {
		q = o
		goto j
	}
i:
	Q = o + -1
	at = m.G1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+489720+p<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+Q))) = uint8(au)
	q = Q
j:
	R = 1
	av = Fn786(m, l1, R, R, 0, c+11+q, q^3)
	a = m.M
	x = av
b:
	m.G0 = c + 16
	if x != 0 {
		e = n
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ah = aI
	ai = aG
k:
	a7 = m.G1
	a8 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, ai, a7+209096, 1)
	a = m.M
	e = a8
a:
	m.G0 = b + 32
	return e
d:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, ba, a9+473916, 4)
	a = m.M
	e = bd
	goto a
e:
	aJ = m.G1
	aK = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, aJ+75102, 2)
	a = m.M
	if aK != 0 {
		e = l
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 521756
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	W = 16
	k = b + W
	aM = m.G0
	d = aM - W
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if X&33554432 != 0 {
		goto l
	}
	if X&67108864 != 0 {
		goto m
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(i) < 10 {
		z = 3
		A = i
		goto n
	}
	Y = 1
	aN = m.G1
	Z = 100
	aa = base.I32_div_u_s(i, Z)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+489720+(i-aa*Z)&255<<(uint(Y)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aO)
	z = Y
	A = aa
n:
	if i == 0 {
		goto o
	}
	if A == 0 {
		B = z
		goto p
	}
o:
	ab = z + -1
	aP = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+489720+A<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ab))) = uint8(aQ)
	B = ab
p:
	ac = 1
	aR = Fn786(m, k, ac, ac, 0, d+11+B, B^3)
	a = m.M
	I = aR
c:
	m.G0 = d + 16
	if I != 0 {
		e = y
		goto a
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, a2+75099, 2)
	a = m.M
	if a6 != 0 {
		e = y
		goto a
	}
	ah = j
	ai = g
	goto k
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = 3
	v = aB
q:
	aC = m.G1
	U = 15
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+85823+v&U))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+u+-2))) = uint8(aD)
	w = u + -1
	V = int32(uint32(v)>>4) & U
	if V != 0 {
		u = w
		v = V
		goto q
	}
	aE = m.G1
	aF = Fn786(m, l1, 1, aE+476257, 2, c+14+w+-1, 3-w)
	a = m.M
	x = aF
	goto b
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = 3
	s = aw
r:
	ax = m.G1
	S = 15
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+477012+s&S))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+r+-2))) = uint8(ay)
	t = r + -1
	T = int32(uint32(s)>>4) & S
	if T != 0 {
		r = t
		s = T
		goto r
	}
	az = m.G1
	aA = Fn786(m, l1, 1, az+476257, 2, c+9+t+-1, 3-t)
	a = m.M
	x = aA
	goto b
m:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = 3
	G = aX
s:
	aY = m.G1
	af = 15
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85823+G&af))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+F+-2))) = uint8(aZ)
	H = F + -1
	ag = int32(uint32(G)>>4) & af
	if ag != 0 {
		F = H
		G = ag
		goto s
	}
	a0 = m.G1
	a1 = Fn786(m, k, 1, a0+476257, 2, d+14+H+-1, 3-H)
	a = m.M
	I = a1
	goto c
l:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	C = 3
	D = aS
t:
	aT = m.G1
	ad = 15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+477012+D&ad))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+C+-2))) = uint8(aU)
	E = C + -1
	ae = int32(uint32(D)>>4) & ad
	if ae != 0 {
		C = E
		D = ae
		goto t
	}
	aV = m.G1
	aW = Fn786(m, k, 1, aV+476257, 2, d+9+E+-1, 3-E)
	a = m.M
	I = aW
	goto c
}
func Fn3727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, o, c, p, z, q, r, A, d, e, s, B, C, f, t int32
	var D, E, g, h, F, u, G, i, v, H, I, J, j, k, K, w int32
	var L, l, x, N, O, n int32
	y = m.G0
	b = y - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o&33554432 != 0 {
		goto b
	}
	if o&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 10 {
		d = 3
		e = c
		goto d
	}
	p = 1
	z = m.G1
	q = 100
	r = base.I32_div_u_s(c, q)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z+489720+(c-r*q)&255<<(uint(p)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(A)
	d = p
	e = r
d:
	if c == 0 {
		goto e
	}
	if e == 0 {
		f = d
		goto f
	}
e:
	s = d + -1
	B = m.G1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+489720+e<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+11+s))) = uint8(C)
	f = s
f:
	t = 1
	D = Fn786(m, l1, t, t, 0, b+11+f, f^3)
	a = m.M
	n = D
a:
	m.G0 = b + 16
	return n
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = 3
	k = J
g:
	K = m.G1
	w = 15
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+85823+k&w))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+j+-2))) = uint8(L)
	l = j + -1
	x = int32(uint32(k)>>4) & w
	if x != 0 {
		j = l
		k = x
		goto g
	}
	N = m.G1
	O = Fn786(m, l1, 1, N+476257, 2, b+14+l+-1, 3-l)
	a = m.M
	n = O
	goto a
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 3
	h = E
h:
	F = m.G1
	u = 15
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+477012+h&u))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+g+-2))) = uint8(G)
	i = g + -1
	v = int32(uint32(h)>>4) & u
	if v != 0 {
		g = i
		h = v
		goto h
	}
	H = m.G1
	I = Fn786(m, l1, 1, H+476257, 2, b+9+i+-1, 3-i)
	a = m.M
	n = I
	goto a
}
func Fn3778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, am, h, o, C, an, d, ao, w, p, ap, N, D, aq, O int32
	var ar, P, as, q, at, x, c, au, i, r, E, av, y, s, aw, Q int32
	var F, ax, R, ay, S, az, j, aA, T, z, U, V, aB, aC, k, t int32
	var G, aD, e, aE, A, u, aF, W, H, aG, X, aH, Y, aI, v, aJ int32
	var Z, aK, l, aa, n, ab, I, aL, ac, aM, aN, ad, ae, J, af, K int32
	var f, L, aO, aP, aQ, B, aR, ag, aS, ah, ai, aT, aU, aV, aW, aX int32
	var aY, aZ, aj, ak, a0, g, a1 int32
	var a2, a3 int64
	al = m.G0
	b = al - 32
	m.G0 = b
	am = m.G0
	h = am - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(an)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(o) {
		goto l
	}
	if d == o {
		goto b
	}
m:
	at = m.G1
	Fn258(m, C, o, d, o, at+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(x)+80))
	au = m.G0
	i = au - 16
	m.G0 = i
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	if c == 0 {
		goto c
	}
	if uint32(c) < uint32(r) {
		goto o
	}
	if c == r {
		goto c
	}
p:
	aA = m.G1
	Fn258(m, E, r, c, r, aA+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d == o {
		goto q
	}
	w = C + d
	p = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if p <= -1 {
		goto r
	}
	q = p & 255
d:
	m.G0 = h + 16
	goto n
l:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(C+d))))
	if ao < -64 {
		goto m
	}
	goto b
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	q = O<<6 | as&63 | D<<18&1835008
	goto d
q:
	ar = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(ar+32)<<32 | base.I64_extend_i32_u(h+4)
	P = m.G1
	Fn217(m, P+1099, h+8, P+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	N = ap & 63
	D = p & 31
	if !(4294967263 < uint32(p)) {
		q = D<<6 | N
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	O = N<<6 | aq&63
	if 4294967280 <= uint32(p) {
		goto s
	}
	q = O | D<<12
	goto d
e:
	U = z + c
	if uint32(U) < uint32(z) {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if V == -1 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+84))
	aC = m.G0
	k = aC - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(aD)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	if e == 0 {
		goto f
	}
	if uint32(e) < uint32(t) {
		goto v
	}
	if e == t {
		goto f
	}
w:
	aJ = m.G1
	Fn258(m, G, t, e, t, aJ+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 2048 <= uint32(j) {
		goto y
	}
	z = 2
	goto e
z:
	if 128 <= uint32(j) {
		goto x
	}
	z = 1
	goto e
c:
	if c == r {
		goto A
	}
	y = E + c
	s = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if s <= -1 {
		goto B
	}
	j = s & 255
g:
	m.G0 = i + 16
	goto z
o:
	av = int32(*(*int8)(unsafe.Add(a, uint32(E+c))))
	if av < -64 {
		goto p
	}
	goto c
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	j = R<<6 | az&63 | F<<18&1835008
	goto g
A:
	ay = m.G2
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(ay+32)<<32 | base.I64_extend_i32_u(i+4)
	S = m.G1
	Fn217(m, S+1099, i+8, S+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	Q = aw & 63
	F = s & 31
	if !(4294967263 < uint32(s)) {
		j = F<<6 | Q
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	R = Q<<6 | ax&63
	if 4294967280 <= uint32(s) {
		goto C
	}
	j = R | F<<12
	goto g
y:
	if uint32(j) < 65536 {
		goto D
	}
	T = 4
E:
	z = T
	goto e
D:
	T = 3
	goto E
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	aZ = m.G2
	aj = 20
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(aZ+149)<<32 | base.I64_extend_i32_u(b+aj)
	ak = m.G1
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak + 33276
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak + 535724
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = m.G1
	aY = m.G1
	Fn296(m, aY+76155, 43, aX+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = m.G1
	aW = m.G1
	Fn296(m, aW+76155, 43, aV+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Z = x + 80
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	a2 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == n {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+88))
	I = *(*int32)(unsafe.Add(a, uint32(l)+84))
	aL = Fn3196(m, l1)
	a = m.M
	if aL != 10 {
		goto G
	}
	if I == -1 {
		goto H
	}
	ac = 1
	ad = ac
	ae = I + ac
I:
	J = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(J) {
		goto J
	}
	K = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ae
	f = K + aa
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto h
	}
	if uint32(f) < uint32(n) {
		goto K
	}
	if f == n {
		goto h
	}
L:
	aQ = m.G1
	Fn258(m, L, n, f, n, aQ+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e == t {
		goto M
	}
	A = G + e
	u = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if u <= -1 {
		goto N
	}
	v = u & 255
i:
	m.G0 = k + 16
	goto F
v:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(G+e))))
	if aE < -64 {
		goto w
	}
	goto f
O:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	v = X<<6 | aI&63 | H<<18&1835008
	goto i
M:
	aH = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aH+32)<<32 | base.I64_extend_i32_u(k+4)
	Y = m.G1
	Fn217(m, Y+1099, k+8, Y+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	W = aF & 63
	H = u & 31
	if !(4294967263 < uint32(u)) {
		v = H<<6 | W
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	X = W<<6 | aG&63
	if 4294967280 <= uint32(u) {
		goto O
	}
	v = X | H<<12
	goto i
P:
	B = q + -68
	if 52 <= uint32(B) {
		goto j
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(2392541597564929))>>(uint(base.I64_extend_i32_u(B))%64)))&1 == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	ag = 1
	aS = base.B2i32(v == 10)
	if v == 10 {
		goto Q
	}
	ah = V + ag
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB + aS
	ai = m.G1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+491962+B))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ai+492014+B))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aU)
	m.G0 = b + 32
	return
a:
	goto P
H:
	aN = m.G1
	Fn247(m, aN+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if ab != -1 {
		ad = ab + 1
		ae = I
		goto I
	}
	aM = m.G1
	Fn247(m, aM+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if !(2048 <= uint32(J)) {
		K = 2
		goto k
	}
	if uint32(J) < 65536 {
		goto S
	}
	af = 4
T:
	K = af
	goto k
S:
	af = 3
	goto T
h:
	if f == n {
		goto a
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(L+f))))
	if -1 < aP {
		goto a
	}
	goto a
K:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(L+f))))
	if aO < -64 {
		goto L
	}
	goto h
Q:
	ah = ag
	goto R
}
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, l, c, n, f, g, E, d, o, j, p, q, r, s, t, b int32
	var u, k, v, w, h, x, y, z, F, G, A, e, H int32
	var B, C, D, I int64
	if 178956971 <= uint32(l2) {
		goto c
	}
	i = l2 * 12
	if i != 0 {
		goto d
	}
	c = 4
	n = 0
e:
	if uint32(l2) < 2 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto g
	}
	g = f * 24
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c
	o = l2 + -1
h:
	j = m.Env.Malloc(m, g)
	a = m.M
	if j == 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	base.MemoryCopy(m, j, E, g)
j:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	*(*int32)(unsafe.Add(a, uint32(d+4))) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = d + 12
	q = o + -1
	if q != 0 {
		d = p
		o = q
		goto h
	}
	e = p
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = I
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return
i:
	Fn194(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G1
	Fn217(m, A+201954, 35, A+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = m.Env.Malloc(m, i)
	a = m.M
	if l == 0 {
		goto k
	}
	c = l
	n = l2
	goto e
f:
	if l2 != 0 {
		e = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, G)
	a = m.M
	goto b
g:
	r = l2 + -1
	s = 3
	t = r & s
	if uint32(l2+-2) < uint32(s) {
		w = c
		goto l
	}
	b = c
	u = r & -4
m:
	B = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = 4
	*(*int64)(unsafe.Add(a, uint32(b+40))) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = D
	*(*int64)(unsafe.Add(a, uint32(b+24))) = B
	*(*int64)(unsafe.Add(a, uint32(b+16))) = C
	*(*int64)(unsafe.Add(a, uint32(b+8))) = D
	k = b + 48
	v = u + -4
	if v != 0 {
		b = k
		u = v
		goto m
	}
	if t == 0 {
		e = k
		goto a
	}
	w = k
l:
	h = w
	x = t
n:
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	y = h + 12
	z = x + -1
	if z != 0 {
		h = y
		x = z
		goto n
	}
	e = y
	goto a
}
func Fn3828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, b, E, x, aj, j, F, c, aO, G, aP, k, aQ, f, ak, aR int32
	var al, am, H, an, I, aS, aT, aU, aV, ao, J, aW, ap, aX, aY, aq int32
	var l, aZ, a0, a1, a2, a3, a4, ar, a5, n, a6, h, y, z, K, L int32
	var N, a7, o, A, as, a8, at, O, a9, ba, P, au, Q, p, av, R int32
	var S, bb, bc, T, aw, bd, be, bf, d, q, U, ax, ay, V, bg, az int32
	var bh, g, aA, bi, aB, aC, W, aD, X, bj, bk, bl, bm, bn, Y, aE int32
	var bo, r, bp, Z, bq, aF, aG, br, bs, bt, s, bu, i, B, C, aa int32
	var ab, ac, bv, t, D, aH, bw, aI, ad, bx, by, ae, aJ, af, u, aK int32
	var ag, ah, bz, bA, ai, aL, bB, bC, bD, e, bE, aM, v, bF, bG, bH int32
	var bI, bJ, bK, w int32
	_ = aO
	aN = m.G0
	b = aN - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(x) <= uint32(E) {
		goto j
	}
	aj = 1
	j = E + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*int8)(unsafe.Add(a, uint32(F+E))))
	aO = base.B2i32(-1 < c)
	if -1 < c {
		goto k
	}
	G = 2
l:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(G) <= uint32(aP-k) {
		goto e
	}
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = ak << 1
	am = G + k
	if uint32(am) < uint32(al) {
		goto m
	}
	H = am
n:
	an = 8
	if uint32(an) < uint32(H) {
		goto o
	}
	I = an
p:
	Fn3821(m, f+4, ak, aR, I)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aS != 1 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aT, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return w
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	bE = m.G0
	aM = 16
	v = bE - aM
	m.G0 = v
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn3824(m, v+8, bF, bG, bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bK = Fn3822(m, b+4, bI, bJ)
	a = m.M
	m.G0 = v + aM
	w = bK
	goto c
r:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(c)
	ar = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	if c != 48 {
		goto s
	}
	if uint32(x) <= uint32(j) {
		goto t
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+j))))
	if uint32((a5+-48)&255) < 10 {
		goto u
	}
t:
	n = 0
	a6 = m.G0
	h = a6 - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(z) <= uint32(y) {
		d = n
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+y))))
	if L == 101 {
		goto g
	}
	if L == 69 {
		goto g
	}
	if L != 46 {
		d = n
		goto a
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a7 != o {
		goto v
	}
	Fn3820(m, l1, o, 1)
	a = m.M
v:
	A = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = 46
	*(*uint8)(unsafe.Add(a, uint32(as+o))) = uint8(a8)
	if uint32(z) <= uint32(N) {
		goto w
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K+N))))
	if 9 < uint32((at+-48)&255) {
		goto x
	}
	O = y + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 != A {
		P = as
		goto y
	}
	Fn3820(m, l1, A, 1)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = ba
y:
	au = o + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	*(*uint8)(unsafe.Add(a, uint32(P+A))) = uint8(at)
	if O == z {
		d = n
		goto a
	}
	Q = O
	p = au
	av = P
z:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(K+Q))))
	if uint32((R+-48)&255) < 10 {
		goto A
	}
	if R|32 != 101 {
		d = n
		goto a
	}
g:
	bf = Fn3830(m, l0, l1)
	a = m.M
	d = bf
a:
	m.G0 = h + 16
	w = d
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	aY = m.G0
	aq = 16
	l = aY - aq
	m.G0 = l
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn3824(m, l+8, aZ, a0, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = Fn3822(m, b+4, a2, a3)
	a = m.M
	m.G0 = l + aq
	w = a4
	goto c
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = ao + k
	if -1 < c {
		goto r
	}
	aW = c & 191
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k + 2
	ap = 192
	aX = int32(uint32(c&ap)>>6) | ap
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aX)
	goto f
k:
	G = aj
	goto l
m:
	H = al
	goto n
o:
	I = H
	goto p
q:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV
	m.G0 = f + 16
	goto e
d:
	s = 0
	bu = m.G0
	i = bu - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(C) <= uint32(B) {
		e = s
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+B))))
	if ab == 101 {
		goto h
	}
	if ab == 69 {
		goto h
	}
	if ab != 46 {
		e = s
		goto b
	}
	ac = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bv != t {
		goto B
	}
	Fn3820(m, l1, t, 1)
	a = m.M
B:
	D = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = 46
	*(*uint8)(unsafe.Add(a, uint32(aH+t))) = uint8(bw)
	if uint32(C) <= uint32(ac) {
		goto C
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ac))))
	if 9 < uint32((aI+-48)&255) {
		goto D
	}
	ad = B + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx != D {
		ae = aH
		goto E
	}
	Fn3820(m, l1, D, 1)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = by
E:
	aJ = t + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(ae+D))) = uint8(aI)
	if ad == C {
		e = s
		goto b
	}
	af = ad
	u = aJ
	aK = ae
F:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aa+af))))
	if uint32((ag+-48)&255) < 10 {
		goto G
	}
	if ag|32 != 101 {
		e = s
		goto b
	}
h:
	bD = Fn3830(m, l0, l1)
	a = m.M
	e = bD
b:
	m.G0 = i + 16
	w = e
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	bo = m.G0
	r = bo - 16
	m.G0 = r
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = bq + 1
	if uint32(Z) < uint32(aF) {
		goto H
	}
	aG = aF
I:
	Fn3824(m, r+8, bp, Z, aG)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bt = Fn3822(m, b+4, br, bs)
	a = m.M
	m.G0 = r + 16
	w = bt
	goto c
s:
	if 8 < uint32((c+-49)&255) {
		goto f
	}
	if uint32(x) <= uint32(j) {
		goto d
	}
	q = ar
	U = j
	ax = ao
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F+U))))
	if 10 <= uint32((ay+-48)&255) {
		goto d
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != bg {
		Y = ax
		goto i
	}
	az = 1
	bh = m.G0
	g = bh - 16
	m.G0 = g
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = aA << (uint(az) % 32)
	aC = az + q
	if uint32(aC) < uint32(aB) {
		goto K
	}
	W = aC
L:
	aD = 8
	if uint32(aD) < uint32(W) {
		goto M
	}
	X = aD
N:
	Fn3821(m, g+4, aA, bi, X)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bj != 1 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bk, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	be = Fn3823(m, l0, h+4)
	a = m.M
	d = be
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 13
	bd = Fn3823(m, l0, h+4)
	a = m.M
	d = bd
	goto a
A:
	S = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != bb {
		T = av
		goto P
	}
	Fn3820(m, l1, p, 1)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = bc
P:
	aw = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	*(*uint8)(unsafe.Add(a, uint32(T+p))) = uint8(R)
	if z != S {
		Q = S
		p = aw
		av = T
		goto z
	}
	d = n
	goto a
i:
	aE = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aE
	*(*uint8)(unsafe.Add(a, uint32(Y+q))) = uint8(ay)
	if x != V {
		q = aE
		U = V
		ax = Y
		goto J
	}
	goto d
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = bn
	goto i
K:
	W = aB
	goto L
M:
	X = W
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bm
	m.G0 = g + 16
	goto Q
H:
	aG = Z
	goto I
C:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	bC = Fn3823(m, l0, i+4)
	a = m.M
	e = bC
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 13
	bB = Fn3823(m, l0, i+4)
	a = m.M
	e = bB
	goto b
G:
	ah = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != bz {
		ai = aK
		goto R
	}
	Fn3820(m, l1, u, 1)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = bA
R:
	aL = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL
	*(*uint8)(unsafe.Add(a, uint32(ai+u))) = uint8(ag)
	if C != ah {
		af = ah
		u = aL
		aK = ai
		goto F
	}
	e = s
	goto b
}
func Fn3829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ae, f, l, n, o, p, q, af, g, G, ag, c, H, ah, I int32
	var J, r, K, s, ai, aj, ak, al, t, L, am, N, u, an, ao, d int32
	var O, ap, P, Q, v, R, w, aq, ar, as, at, au, x, S, y, i int32
	var T, z, A, av, U, aw, e, V, ax, W, X, B, Y, C, ay, az int32
	var aA, aB, aC, D, Z, aD, j, aE, E, aF, aa, ab, aG, aH, aI, aJ int32
	var k, aK, F, aL, ac, ad, aM, aN, aO, aP, b int32
	h = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(n) <= uint32(l) {
		b = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+l))))
	if p == 101 {
		goto b
	}
	if p == 69 {
		goto b
	}
	if p != 46 {
		b = h
		goto a
	}
	q = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af != g {
		goto c
	}
	G = 1
	ag = m.G0
	c = ag - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = H << (uint(G) % 32)
	J = G + g
	if uint32(J) < uint32(I) {
		goto f
	}
	r = J
g:
	K = 8
	if uint32(K) < uint32(r) {
		goto h
	}
	s = K
i:
	Fn3821(m, c+4, H, ah, s)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai != 1 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	return b
b:
	aP = Fn3830(m, l0, l1)
	a = m.M
	b = aP
	goto a
c:
	t = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = 46
	*(*uint8)(unsafe.Add(a, uint32(L+g))) = uint8(am)
	if uint32(n) <= uint32(q) {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o+q))))
	if 9 < uint32((N+-48)&255) {
		goto l
	}
	u = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an != t {
		x = L
		goto d
	}
	ao = m.G0
	d = ao - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = O << 1
	Q = g + 2
	if uint32(Q) < uint32(P) {
		goto m
	}
	v = Q
n:
	R = 8
	if uint32(R) < uint32(v) {
		goto o
	}
	w = R
p:
	Fn3821(m, d+4, O, ap, w)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq != 1 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto c
f:
	r = I
	goto g
h:
	s = r
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	m.G0 = c + 16
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = aL + 1
	if uint32(F) < uint32(ac) {
		goto s
	}
	ad = ac
t:
	Fn3824(m, k+8, aK, F, ad)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = Fn3822(m, f+4, aM, aN)
	a = m.M
	m.G0 = k + 16
	b = aO
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 13
	aD = m.G0
	j = aD - 16
	m.G0 = j
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = aF + 1
	if uint32(E) < uint32(aa) {
		goto u
	}
	ab = aa
v:
	Fn3824(m, j+8, aE, E, ab)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = Fn3822(m, f+4, aG, aH)
	a = m.M
	m.G0 = j + 16
	b = aI
	goto a
d:
	S = g + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*uint8)(unsafe.Add(a, uint32(x+t))) = uint8(N)
	if u == n {
		b = h
		goto a
	}
	y = u
	i = S
	T = x
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+y))))
	if uint32((z+-48)&255) < 10 {
		goto x
	}
	if z|32 != 101 {
		b = h
		goto a
	}
	goto b
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = au
	goto d
m:
	v = P
	goto n
o:
	w = v
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = at
	m.G0 = d + 16
	goto y
x:
	A = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != av {
		D = T
		goto e
	}
	U = 1
	aw = m.G0
	e = aw - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = V << (uint(U) % 32)
	X = U + i
	if uint32(X) < uint32(W) {
		goto z
	}
	B = X
A:
	Y = 8
	if uint32(Y) < uint32(B) {
		goto B
	}
	C = Y
C:
	Fn3821(m, e+4, V, ax, C)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay != 1 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	*(*uint8)(unsafe.Add(a, uint32(D+i))) = uint8(z)
	if n != A {
		y = A
		i = Z
		T = D
		goto w
	}
	b = h
	goto a
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = aC
	goto e
z:
	B = W
	goto A
B:
	C = B
	goto C
D:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	m.G0 = e + 16
	goto E
u:
	ab = E
	goto v
s:
	ad = F
	goto t
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, r, F, s, j, c, d, G, f, t, H, I, J, u int32
	var h, v, K, e, k, w, x, L, y, l, z, n, N, O, P, Q int32
	var R, S, A, i, g, T, B, U, V, W, o, p, C, q int32
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	s = 512
	j = m.Env.Malloc(m, s)
	a = m.M
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	c = j
	d = s
f:
	G = m.Env.Getcwd(m, c, d)
	a = m.M
	if G == 0 {
		goto g
	}
	f = m.Env.Strlen(m, c)
	a = m.M
	if uint32(d) <= uint32(f) {
		i = c
		g = d
		goto a
	}
	if f != 0 {
		goto h
	}
	m.Env.Free(m, c)
	a = m.M
	i = 1
	g = 0
a:
	T = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(E)+12))
	U = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, r, T+474949, 17)
	a = m.M
	if U != 0 {
		goto b
	}
	if F&1 != 0 {
		goto i
	}
	V = m.G1
	W = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, r, V+474966, 88)
	a = m.M
	if W != 0 {
		goto b
	}
i:
	o = 0
	if o < g {
		C = o
		goto c
	}
	q = o
d:
	m.G0 = b + 16
	return q
e:
	Fn194(m, 1, 512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if d == 0 {
		goto k
	}
	m.Env.Free(m, c)
	a = m.M
k:
	i = c
	g = -1
	goto a
h:
	A = m.Env.Realloc(m, c, f)
	a = m.M
	if A == 0 {
		goto l
	}
	i = A
	g = f
	goto a
g:
	t = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	I = m.G45
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if H == t+595316 {
		goto m
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59]))) = u + 595316
m:
	if J != 68 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = b + 4
	v = 1
	K = m.G0
	e = K - 16
	m.G0 = e
	k = v + d
	if uint32(v) <= uint32(k) {
		goto n
	}
	w = 0
	Fn257(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = R
	d = S
	goto f
n:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = x << 1
	if uint32(k) < uint32(y) {
		goto p
	}
	l = k
q:
	z = 8
	if uint32(z) < uint32(l) {
		goto r
	}
	n = z
s:
	Fn3856(m, e+4, x, L, n)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N != 1 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l = y
	goto q
r:
	n = l
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	m.G0 = e + 16
	goto o
l:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.Env.Free(m, i)
	a = m.M
	q = C
	goto d
b:
	p = 1
	if g < p {
		q = p
		goto d
	}
	C = p
	goto c
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, e, l, g, c, d, n, y, z, o, p, j, A, B, C, D int32
	var E, F, q, k, G, H, I, h, J, b, K, L, N, O, P, Q int32
	var R, r, S, s, T, f int32
	var i, t, u, v, w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	if l2&1 == 0 {
		goto d
	}
	l = int32(uint32(l2) >> 1)
	if l != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = e + 16
	return f
b:
	v = *(*int64)(unsafe.Add(a, uint32(r)))
	w = 255
	if v&w != w {
		goto f
	}
	f = 0
	goto a
g:
	I = m.G1
	h = I + 595816
	J = m.G0
	b = J - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto h
	}
	if uint32(c) < uint32(c) {
		goto i
	}
	K = m.G2
	i = base.I64_extend_i32_u(K+32) << 32
	if uint32(d) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	L = m.G1
	Fn217(m, L+1206, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G1
	H = Fn421(m, l0, G+595160, l1, l2)
	a = m.M
	f = H
	goto a
e:
	g = l1
	c = l
k:
	d = m.Env.Write(m, int32(2), g, c)
	a = m.M
	if d != -1 {
		goto l
	}
	n = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	z = m.G45
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if y == n+595316 {
		goto m
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59]))) = p + 595316
m:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(j)
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if D != 0 {
		q = g
		k = c
		goto c
	}
	r = e + 8
	goto b
n:
	f = 0
	goto a
c:
	if k != 0 {
		g = q
		c = k
		goto k
	}
	goto n
l:
	E = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	F = m.G1
	if d == 0 {
		r = F + 595616
		goto b
	}
	if uint32(c) < uint32(d) {
		goto g
	}
	q = g + d
	k = c - d
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	R = m.G1
	Fn217(m, R+1881, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	P = m.G2
	u = base.I64_extend_i32_u(P+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Q = m.G1
	Fn217(m, Q+1881, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	N = m.G2
	t = base.I64_extend_i32_u(N+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	O = m.G1
	Fn217(m, O+1824, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 3 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[T].(func(*base.Module, int32))(m, s)
	a = m.M
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	f = 1
	goto a
}
func Fn3932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, l, n, c, p, f, q, z, r, o, s, A, t, u int32
	var B, g, h, e, C, v, D, E, F, G, w, x, H, y, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k - b
	if k == b {
		goto e
	}
	l = l1 + 8
	n = k
	c = b
f:
	p = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if -1 < base.I32_extend8_s(f) {
		g = p
		h = f
		goto a
	}
	q = c + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = z & 63
	o = f & 31
	if 223 < uint32(f) {
		goto g
	}
	g = q
	h = o<<6 | r
a:
	switch h {
	case 0:
		goto h
	default:
	case 9, 10, 13:
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F == 0 {
		goto b
	}
	G = m.G2
	Fn3920(m, l, G+435, h, g, n)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != x {
		n = x
		c = w
		goto f
	}
e:
	if d != 0 {
		goto j
	}
	y = 0
k:
	i = y
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	return
l:
	H = m.G1
	Fn2784(m, b, d, 0, e, H+596856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = c + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = r<<6 | A&63
	if !(240 <= uint32(f)) {
		g = s
		h = t | o<<12
		goto a
	}
	u = c + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	g = u
	h = t<<6 | B&63 | o<<18&1835008
	goto a
d:
	goto l
h:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.T0[E].(func(*base.Module, int32, int32))(m, v, 7)
	a = m.M
	goto b
i:
	e = d + (n ^ -1) + g
	if e == 0 {
		i = b
		j = 0
		goto c
	}
	if uint32(e) < uint32(d) {
		goto m
	}
	if e == d {
		i = b
		j = d
		goto c
	}
	goto d
m:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b+e))))
	if C <= -65 {
		goto d
	}
	i = b
	j = e
	goto c
j:
	y = b
	goto k
}
