//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p48"
	"unsafe"
)

func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, H, ay, I, az, J, aA, aB, x, v, w, aC, q, y, K int32
	var L, aD, N, O, z, A, aE, aF, aG, aH, aI, B, aJ, aK, aL, P int32
	var aM, aN, Q, aO, R, aP, C, r, aQ, aR, S, c, k, aS, d, T int32
	var aT, aU, D, s, aV, aW, U, e, l, aX, f, V, aY, aZ, a0, W int32
	var a1, E, t, a2, a3, X, g, n, a4, h, Y, a5, a6, F, u, a7 int32
	var a8, Z, i, o, a9, j, aa, ba, bb, bc, ab, ac, G, bd, p, ad int32
	var ae, be, bf, bg, bh int32
	var bi, bj, bk, bl, af, ag, ah, ai, aj, bm, bn, bo, bp, bq, ak, al int64
	var am, br, bs, an, ao, ap, aq, bt, bu, bv, bw, bx, ar, as, at, by int64
	var bz, au, av int64
	var aw float64
	ax = m.G0
	b = ax - 128
	m.G0 = b
	Fn469(m, b+56, l2)
	a = m.M
	H = 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay != H {
		goto h
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	ac = H
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 128
	return
j:
	bh = m.G1
	Fn167(m, bh+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bg = m.G1
	Fn167(m, bg+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bf = m.G1
	Fn167(m, bf+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = m.G1
	bd = m.G0
	p = bd - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 461777
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G + 495332
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	ad = m.G2
	av = 32
	ae = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(ad+28)<<(uint(av)%64) | base.I64_extend_i32_u(p+ae)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(ad+ae)<<(uint(av)%64) | base.I64_extend_i32_u(p)
	be = m.G1
	Fn217(m, be+3518, p+16, G+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	af = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	switch l1 & 255 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 4294967296
	az = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(az+48)<<32 | base.I64_extend_i32_u(b+24)
	J = m.G1
	aA = Fn421(m, b+100, J+517956, J+3861, b+112)
	a = m.M
	if aA != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != x {
		B = x
		goto g
	}
	v = b + 100
	w = 1
	aC = m.G0
	q = aC - 16
	m.G0 = q
	y = w + x
	if uint32(w) <= uint32(y) {
		goto o
	}
	K = 0
	Fn257(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = 0
	goto i
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1 != 1 {
		goto p
	}
	E = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a2 = base.I32_rem_u_s(t, int32(100))
	if a2 == 0 {
		goto q
	}
	X = t & 3
r:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	n = base.B2i32(X == 0)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	switch a4 + -1 {
	case 0:
		h = g
		goto a
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	default:
	}
	h = n + g + 334
a:
	ao = base.I64_extend_i32_u(t)
	if t != 0 {
		goto C
	}
	aq = 0
D:
	bt = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	au = (ao*365+base.I64_extend_i32_u(h+-1)&65535+aq)*86400 + -62167219200 - bt + bu*3600 + bv*60 + bw
E:
	aw = float64(1000)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = m.Env.PyFloat_FromDouble(m, base.F64_add(base.F64_mul(base.F64_convert_i64_s(au), aw), base.F64_div(base.F64_convert_i32_u(bc), aw)))
	a = m.M
	if ab == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto e
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP != 1 {
		goto F
	}
	C = b + 48
	r = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aQ = base.I32_rem_u_s(r, int32(100))
	if aQ == 0 {
		goto G
	}
	S = r & 3
H:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	k = base.B2i32(S == 0)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	switch aS + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8:
		goto P
	case 9:
		goto Q
	case 10:
		goto R
	default:
	}
	d = k + c + 334
b:
	ah = base.I64_extend_i32_u(r)
	if r != 0 {
		goto S
	}
	aj = 0
T:
	bm = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	an = (ah*365+base.I64_extend_i32_u(d+-1)&65535+aj)*86400 + -62167219200 - bm + bn*3600 + bo*60 + bp
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = m.Env.PyFloat_FromDouble(m, base.F64_add(base.F64_div(base.F64_convert_i32_u(a0), float64(1e+06)), base.F64_convert_i64_s(an)))
	a = m.M
	if W == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	goto e
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aK = 84
	*(*uint8)(unsafe.Add(a, uint32(aJ+B))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B + 1
	aL = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(aL+49)<<32 | base.I64_extend_i32_u(b+8)
	P = m.G1
	aM = Fn421(m, b+100, P+517956, P+3861, b+112)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = m.Env.PyUnicode_FromStringAndSize(m, Q, aO)
	a = m.M
	if R == 0 {
		goto l
	}
	if aN == 0 {
		goto V
	}
	m.Env.Free(m, Q)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	goto e
W:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	B = aI
	goto g
o:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = 8
	O = L << 1
	if uint32(y) < uint32(O) {
		goto X
	}
	z = y
Y:
	if uint32(z) < uint32(N) {
		goto Z
	}
	A = z
aa:
	Fn259(m, q+4, L, aD, A, w, w)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aE != 1 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, aF, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	z = O
	goto Y
Z:
	A = N
	goto aa
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aH
	m.G0 = q + 16
	goto W
F:
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	D = b + 48
	s = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	aV = base.I32_rem_u_s(s, int32(100))
	if aV == 0 {
		goto ac
	}
	U = s & 3
ad:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	l = base.B2i32(U == 0)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	switch aX + -1 {
	case 0:
		f = e
		goto c
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	case 9:
		goto am
	case 10:
		goto an
	default:
	}
	f = l + e + 334
c:
	ak = base.I64_extend_i32_u(s)
	if s != 0 {
		goto ao
	}
	am = 0
ap:
	br = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	an = bq*3600 + ((ak*365+base.I64_extend_i32_u(f+-1)&65535+am)*86400 + -62167219200) + br*60 + bs
	goto U
G:
	aR = base.I32_rem_u_s(r, int32(400))
	S = aR
	goto H
R:
	d = k + c + 304
	goto b
Q:
	d = k + c + 273
	goto b
P:
	d = k + c + 243
	goto b
O:
	d = k + c + 212
	goto b
N:
	d = k + c + 181
	goto b
M:
	d = k + c + 151
	goto b
L:
	d = k + c + 120
	goto b
K:
	d = k + c + 90
	goto b
J:
	d = k + c + 59
	goto b
I:
	d = c + 31
	goto b
S:
	ai = ah + -1
	T = base.I32_wrap_i64(ai) & 65535
	aT = base.I32_div_u_s(T, int32(100))
	aU = base.I32_div_u_s(T, int32(400))
	aj = int64(uint64(ai)>>2) - base.I64_extend_i32_u(aT) + base.I64_extend_i32_u(aU) + 1
	goto T
ac:
	aW = base.I32_rem_u_s(s, int32(400))
	U = aW
	goto ad
an:
	f = l + e + 304
	goto c
am:
	f = l + e + 273
	goto c
al:
	f = l + e + 243
	goto c
ak:
	f = l + e + 212
	goto c
aj:
	f = l + e + 181
	goto c
ai:
	f = l + e + 151
	goto c
ah:
	f = l + e + 120
	goto c
ag:
	f = l + e + 90
	goto c
af:
	f = l + e + 59
	goto c
ae:
	f = e + 31
	goto c
ao:
	al = ak + -1
	V = base.I32_wrap_i64(al) & 65535
	aY = base.I32_div_u_s(V, int32(100))
	aZ = base.I32_div_u_s(V, int32(400))
	am = int64(uint64(al)>>2) - base.I64_extend_i32_u(aY) + base.I64_extend_i32_u(aZ) + 1
	goto ap
p:
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	F = b + 48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	a7 = base.I32_rem_u_s(u, int32(100))
	if a7 == 0 {
		goto aq
	}
	Z = u & 3
ar:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	o = base.B2i32(Z == 0)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	switch a9 + -1 {
	case 0:
		j = i
		goto d
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	case 4:
		goto av
	case 5:
		goto aw
	case 6:
		goto ax
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		goto aA
	case 10:
		goto aB
	default:
	}
	j = o + i + 334
d:
	ar = base.I64_extend_i32_u(u)
	if u != 0 {
		goto aC
	}
	at = 0
aD:
	by = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	au = bx*3600 + ((ar*365+base.I64_extend_i32_u(j+-1)&65535+at)*86400 + -62167219200) + by*60 + bz
	goto E
q:
	a3 = base.I32_rem_u_s(t, int32(400))
	X = a3
	goto r
B:
	h = n + g + 304
	goto a
A:
	h = n + g + 273
	goto a
z:
	h = n + g + 243
	goto a
y:
	h = n + g + 212
	goto a
x:
	h = n + g + 181
	goto a
w:
	h = n + g + 151
	goto a
v:
	h = n + g + 120
	goto a
u:
	h = n + g + 90
	goto a
t:
	h = n + g + 59
	goto a
s:
	h = g + 31
	goto a
C:
	ap = ao + -1
	Y = base.I32_wrap_i64(ap) & 65535
	a5 = base.I32_div_u_s(Y, int32(100))
	a6 = base.I32_div_u_s(Y, int32(400))
	aq = int64(uint64(ap)>>2) - base.I64_extend_i32_u(a5) + base.I64_extend_i32_u(a6) + 1
	goto D
aq:
	a8 = base.I32_rem_u_s(u, int32(400))
	Z = a8
	goto ar
aB:
	j = o + i + 304
	goto d
aA:
	j = o + i + 273
	goto d
az:
	j = o + i + 243
	goto d
ay:
	j = o + i + 212
	goto d
ax:
	j = o + i + 181
	goto d
aw:
	j = o + i + 151
	goto d
av:
	j = o + i + 120
	goto d
au:
	j = o + i + 90
	goto d
at:
	j = o + i + 59
	goto d
as:
	j = i + 31
	goto d
aC:
	as = ar + -1
	aa = base.I32_wrap_i64(as) & 65535
	ba = base.I32_div_u_s(aa, int32(100))
	bb = base.I32_div_u_s(aa, int32(400))
	at = int64(uint64(as)>>2) - base.I64_extend_i32_u(ba) + base.I64_extend_i32_u(bb) + 1
	goto aD
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, d, y, z, A, k, l, B, C, D, E, j, n int32
	var F, f, G, e, o, g, H, I, J, K, L, h, p, N, q, c int32
	var O, r, s, t, u, i, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	v = m.G0
	b = v - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l6)+168))
	if w == -2147483647 {
		goto f
	}
	Fn449(m, b+8, l3, l2, l6)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 96
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
f:
	Fn769(m, b+8, l3, l2, l6)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn449(m, b+8, l5, l4, l6)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 1 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	if 4294967293 < uint32(n+-1) {
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn449(m, b+8, l5, l4, l6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 1 {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	if 0 < A {
		goto k
	}
	Fn224(m, d)
	a = m.M
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn544(m, b+8, B, d, C)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if Y != 1 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.Env.PyUnicode_FromStringAndSize(m, j, E)
	a = m.M
	if e == 0 {
		goto l
	}
	if n < 1 {
		goto m
	}
	m.Env.Free(m, j)
	a = m.M
m:
	o = m.Env.PyDict_SetItem(m, G, e, f)
	a = m.M
	if -1 < o {
		goto c
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto n
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	if J == 2 {
		goto o
	}
	Fn187(m, b+95)
	a = m.M
o:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	if I == L {
		goto p
	}
	h = b + 56
	p = 0
	N = m.G0
	q = 48
	c = N - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(O)
	Fn3039(m, c+36, c+47)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ak
	m.G0 = c + q
c:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if -1 < o {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 56
	al = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	goto a
p:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = m.G1
	Fn167(m, P+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn189(m, b+56)
	a = m.M
	goto c
}
func Fn478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, i, q, j, P, Q, R, r, S, e, s, d, f, T, U int32
	var V, W, X, g, t, Y, u, c, Z, k, l, v, w, x, h, y int32
	var z, A, B int32
	var aa, ab, ac, ad, ae, C, D, E, F, n, G, H, o, af, I, ag int64
	var ah, p, J, ai, K, aj, ak, al, am, an, ao, ap, aq int64
	var L, N float64
	O = m.G0
	b = O - 144
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 1 < uint32(i) {
		goto e
	}
	q = 0
f:
	switch q {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	k = i & 1
	if k != 0 {
		goto i
	}
	D = 0 - C
j:
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if k != 0 {
		goto k
	}
	F = 0 - E
l:
	n = D*86400 + F
	G = 0
	m.Env.X__multi3(m, b, n, n>>63, int64(1000000), G)
	a = m.M
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if k != 0 {
		goto m
	}
	o = G - H
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	if af != I>>63 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(I+o), float64(1000))
a:
	m.G0 = b + 144
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if d != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 104
	aj = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	goto a
q:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn189(m, b+104)
	a = m.M
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	ah = int64(*(*int32)(unsafe.Add(a, uint32(l)+16)))
	p = ag*86400 + ah
	J = 63
	m.Env.X__multi3(m, b+16, p, p>>(uint(J)%64), int64(1000000), int64(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ai != K>>(uint(J)%64) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(K+base.I64_extend_i32_s(v)), float64(1000))
	goto a
h:
	j = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if P != 2 {
		goto t
	}
	r = j + 501972
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	d = m.Env.PyObject_VectorcallMethod(m, e, b+84, int32(-2147483647), int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto r
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	if V == 2 {
		goto w
	}
	Fn187(m, b+143)
	a = m.M
w:
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	if U == X {
		goto q
	}
	g = b + 104
	t = 0
	Y = m.G0
	u = 48
	c = Y - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Z)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	m.G0 = c + u
	goto b
e:
	q = i + -1
	goto f
t:
	Q = m.G1
	R = Fn272(m, Q+501968, b+84)
	a = m.M
	r = R
	goto u
i:
	D = C
	goto j
k:
	F = E
	goto l
m:
	o = H
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i64_s(o), float64(1000)), base.F64_convert_i64_s(n))
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	L = float64(1000)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i32_s(v), L), base.F64_mul(base.F64_convert_i64_s(p), L))
	goto a
p:
	Fn349(m, b+40, d)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+48))
	an = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if an != 1 {
		goto x
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = N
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
x:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(N, float64(1000))
	goto a
}
func Fn520(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, Q, l, s, R, S, f, g, T, t, U, u, h, V, W int32
	var X, Y, Z, i, v, aa, w, c, ab, x, ac, ad, j, ae, af, y int32
	var z, ag, n, A, B, ah, C, ai, D, aj, ak, al, am, an, o, k int32
	var E, ao, e, ap, F, aq, ar, as, G, H, at, au, p, av, I, q int32
	var J, r, aw, d, K, L, ax, ay int32
	var az, aA, aB, aC, aD, aE, N, O int64
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if l <= -1 {
		goto b
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = l + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))))
	if R == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	f = S
d:
	if f == -1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	T = base.B2i32(g == f)
	if g == f {
		goto f
	}
	t = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = t
	if T == 0 {
		f = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	u = m.Env.PyObject_Repr(m, U)
	a = m.M
	if u != 0 {
		goto h
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto i
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	if X == 2 {
		goto j
	}
	Fn187(m, b+79)
	a = m.M
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	if W == Z {
		goto k
	}
	i = b + 40
	v = 0
	aa = m.G0
	w = 48
	c = aa - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ab)
	Fn3039(m, c+36, c+47)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	m.G0 = c + w
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = an + -1
	if am != 1 {
		goto m
	}
	o = al
	k = ak
n:
	if o != 0 {
		goto o
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
p:
	G = 0
q:
	H = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0]))) = at + -1
	m.G0 = b + 80
	return G
r:
	ay = m.G1
	Fn167(m, ay+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	r = m.G1
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	K = m.G2
	O = 32
	L = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(K+28)<<(uint(O)%64) | base.I64_extend_i32_u(d+L)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(K+L)<<(uint(O)%64) | base.I64_extend_i32_u(d)
	ax = m.G1
	Fn217(m, ax+3518, d+16, r+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	au = m.G0
	p = au - 16
	m.G0 = p
	if l != -1 {
		goto u
	}
	av = m.G2
	I = 8
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(av+I)<<32 | base.I64_extend_i32_u(q+525684)
	Fn217(m, q+3861, p+I, q+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = *(*int32)(unsafe.Add(a, uint32(k+4)))
	as = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn190(m, o, ar, as)
	a = m.M
	goto p
m:
	E = m.G1
	ao = m.G0
	e = ao - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 205095
	ap = m.G2
	F = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(ap+F)<<32 | base.I64_extend_i32_u(e)
	aq = m.G1
	Fn217(m, aq+3861, e+F, E+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn189(m, b+40)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	y = m.G2
	N = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(y+44)<<(uint(N)%64) | base.I64_extend_i32_u(b+8)
	z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(y+z)<<(uint(N)%64) | base.I64_extend_i32_u(l0+240)
	ag = m.G1
	Fn214(m, b+20, ag+32383, b+z)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = m.Env.PyUnicode_FromStringAndSize(m, C, ai)
	a = m.M
	if D == 0 {
		goto r
	}
	if ah == 0 {
		goto v
	}
	m.Env.Free(m, C)
	a = m.M
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aj + -1
	G = D
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	ac = Fn436(m, b+32, x+206318, 24)
	a = m.M
	if ac != 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	aD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aE
	af = m.G1
	o = j
	k = af + 526028
	goto n
f:
	t = f + 1
	goto g
u:
	J = m.G1
	Fn217(m, J+205296, 125, J+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn522(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, Q, l, s, R, S, f, g, T, t, U, u, h, V, W int32
	var X, Y, Z, i, v, aa, w, c, ab, x, ac, ad, j, ae, af, y int32
	var z, ag, n, A, B, ah, C, ai, D, aj, ak, al, am, an, o, k int32
	var E, ao, e, ap, F, aq, ar, as, G, H, at, au, p, av, I, q int32
	var J, r, aw, d, K, L, ax, ay int32
	var az, aA, aB, aC, aD, aE, N, O int64
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if l <= -1 {
		goto b
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = l + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))))
	if R == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	f = S
d:
	if f == -1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	T = base.B2i32(g == f)
	if g == f {
		goto f
	}
	t = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = t
	if T == 0 {
		f = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	u = m.Env.PyObject_Repr(m, U)
	a = m.M
	if u != 0 {
		goto h
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto i
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	if X == 2 {
		goto j
	}
	Fn187(m, b+79)
	a = m.M
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	if W == Z {
		goto k
	}
	i = b + 40
	v = 0
	aa = m.G0
	w = 48
	c = aa - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ab)
	Fn3039(m, c+36, c+47)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	m.G0 = c + w
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = an + -1
	if am != 1 {
		goto m
	}
	o = al
	k = ak
n:
	if o != 0 {
		goto o
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
p:
	G = 0
q:
	H = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0]))) = at + -1
	m.G0 = b + 80
	return G
r:
	ay = m.G1
	Fn167(m, ay+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	r = m.G1
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	K = m.G2
	O = 32
	L = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(K+28)<<(uint(O)%64) | base.I64_extend_i32_u(d+L)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(K+L)<<(uint(O)%64) | base.I64_extend_i32_u(d)
	ax = m.G1
	Fn217(m, ax+3518, d+16, r+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	au = m.G0
	p = au - 16
	m.G0 = p
	if l != -1 {
		goto u
	}
	av = m.G2
	I = 8
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(av+I)<<32 | base.I64_extend_i32_u(q+525684)
	Fn217(m, q+3861, p+I, q+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = *(*int32)(unsafe.Add(a, uint32(k+4)))
	as = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn190(m, o, ar, as)
	a = m.M
	goto p
m:
	E = m.G1
	ao = m.G0
	e = ao - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 205095
	ap = m.G2
	F = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(ap+F)<<32 | base.I64_extend_i32_u(e)
	aq = m.G1
	Fn217(m, aq+3861, e+F, E+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn189(m, b+40)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	y = m.G2
	N = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(y+44)<<(uint(N)%64) | base.I64_extend_i32_u(b+8)
	z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(y+z)<<(uint(N)%64) | base.I64_extend_i32_u(l0+240)
	ag = m.G1
	Fn214(m, b+20, ag+32383, b+z)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = m.Env.PyUnicode_FromStringAndSize(m, C, ai)
	a = m.M
	if D == 0 {
		goto r
	}
	if ah == 0 {
		goto v
	}
	m.Env.Free(m, C)
	a = m.M
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aj + -1
	G = D
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	ac = Fn436(m, b+32, x+206318, 24)
	a = m.M
	if ac != 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	aD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aE
	af = m.G1
	o = j
	k = af + 526028
	goto n
f:
	t = f + 1
	goto g
u:
	J = m.G1
	Fn217(m, J+205296, 125, J+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn553(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, d, b, A, q, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, h, i, P, Q, R, S, j, k, T, U, V, W, X, l int32
	var r, Y, Z, aa, ab, n, s, ac, o, t, u, e, ad, ae, f, g int32
	var v, af, ag, ah, w, ai, aj, ak, al, x, am, an, p, c, y int32
	z = m.G0
	d = z - 32
	m.G0 = d
	b = l0
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch A {
	default:
	case 1:
		goto h
	case 2, 5, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 20, 21, 22, 23, 24, 25, 26, 29, 30, 31, 32, 33, 34, 36, 37, 40, 42, 46, 47:
		c = 0
		goto a
	case 3:
		goto i
	case 4:
		goto j
	case 6:
		goto k
	case 7, 27, 28, 45, 48:
		goto c
	case 18, 19:
		goto l
	case 35:
		goto m
	case 38:
		goto n
	case 39:
		goto o
	case 41:
		goto p
	case 43:
		goto q
	case 44:
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto s
	}
	B = Fn553(m, q+8)
	a = m.M
	if B != 0 {
		goto c
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = C
t:
	b = y + 8
	goto b
a:
	m.G0 = d + 32
	return c & 1
e:
	if p != 0 {
		y = p
		goto t
	}
	c = 0
	goto a
c:
	c = 1
	goto a
r:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if X == 3 {
		goto u
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if l != 0 {
		goto v
	}
	r = 1
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(r)
	Y = m.G1
	if l == 0 {
		goto x
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))))
	c = Z
	goto a
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = W
	goto e
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = V
	goto e
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = S
	k = R << 2
y:
	if k != 0 {
		goto z
	}
	c = 0
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = O
	i = N << 2
A:
	if i != 0 {
		goto B
	}
	c = 0
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b = L + 8
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b = K + 8
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b = J + 8
	goto b
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b = I + 8
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	b = H + 8
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = Fn553(m, D+8)
	a = m.M
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b = F + 8
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = Fn553(m, P+8)
	a = m.M
	if Q == 0 {
		h = h + 4
		i = i + -4
		goto A
	}
	c = 1
	goto a
z:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = Fn553(m, T+8)
	a = m.M
	if U == 0 {
		j = j + 4
		k = k + -4
		goto y
	}
	c = 1
	goto a
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ab == 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 17
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 31
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 12
	n = b + 16
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(s) < 2 {
		goto C
	}
	switch s + -2 {
	default:
	case 1:
		goto g
	}
	x = m.G1
	Fn217(m, x+204326, 113, x+525852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	c = aa
	goto a
v:
	r = l
	goto w
f:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	c = an
	goto a
d:
	al = m.G1
	Fn247(m, al+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ak = m.G1
	Fn549(m, ak+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aj = m.G1
	Fn247(m, aj+525460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto f
C:
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ac)
	o = *(*int32)(unsafe.Add(a, uint32(d+24)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	if t == u {
		goto E
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if e == -1 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	f = ae
F:
	if f == 0 {
		goto d
	}
	if f <= -1 {
		goto D
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == f {
		goto G
	}
	v = g
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if g != f {
		f = g
		goto F
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if af != 3 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = Fn553(m, ag+8)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + -1
	if w != 1 {
		goto I
	}
	Fn548(m, e)
	a = m.M
I:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ah)
	ai = 3
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ai)
	goto g
G:
	v = f + 1
	goto H
}
func Fn611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, f, h, i, b, o, p, d, e, j, q, r, s, k, t int32
	var u, v, w, x, y, z, l, A, c, B int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(g) < 2 {
		goto c
	}
	switch g + -2 {
	default:
	case 1:
		goto b
	}
	l = m.G1
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 204326
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l + 525852
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G1
	z = m.G1
	Fn296(m, z+76155, 43, y+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = m.G1
	x = m.G1
	Fn217(m, x+69174, 41, w+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = m.G1
	v = m.G1
	Fn296(m, v+76155, 43, u+525460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if h == i {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = p
f:
	if d == 0 {
		goto a
	}
	if d <= -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto g
	}
	j = e
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if e != d {
		d = e
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if q != 3 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = Fn553(m, r+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + -1
	if k != 1 {
		goto i
	}
	Fn548(m, b)
	a = m.M
i:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(s)
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	goto b
g:
	j = d + 1
	goto h
}
func Fn616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, o, z, g, c, e, p, A, i, B, q, C, f, j int32
	var k, h, r, D, l, s, n, E, d, t, u, F, G, H, I, J int32
	var v, K, L, N, O, P, Q, R, S, T, U, V, w int64
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	y = m.G2
	v = base.I64_extend_i32_u(y+33) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v | base.I64_extend_i32_u(l1)
	o = m.G1
	z = Fn421(m, b+24, o+517956, o+3861, b+8)
	a = m.M
	if z != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g) < 40 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	N = *(*int64)(unsafe.Add(a, uint32(c+8)))
	O = *(*int64)(unsafe.Add(a, uint32(c+16)))
	P = *(*int64)(unsafe.Add(a, uint32(c+24)))
	Q = *(*int64)(unsafe.Add(a, uint32(c+32)))
	if base.B2i32(L^8389750239997747039|(N^7809639168884302697)|(O^6155980239376841321|(P^7310577382458942830))|(Q^6872323111394563684) == 0) == 0 {
		goto b
	}
	e = g + -40
	if e != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	p = b + 24
	Fn545(m, l0, p)
	a = m.M
	Fn418(m, p)
	a = m.M
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, J)
	a = m.M
i:
	m.G0 = b + 80
	return
j:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = m.G1
	E = m.G0
	d = E - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	t = m.G2
	w = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(t+28)<<(uint(w)%64) | base.I64_extend_i32_u(d+u)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(t+u)<<(uint(w)%64) | base.I64_extend_i32_u(d)
	F = m.G1
	Fn217(m, F+3518, d+16, n+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = m.Env.Malloc(m, e)
	a = m.M
	if l == 0 {
		goto j
	}
	if e == 0 {
		goto n
	}
	base.MemoryCopy(m, l, c+40, e)
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	s = b + 24
	Fn545(m, l0, s)
	a = m.M
	Fn418(m, s)
	a = m.M
	goto a
o:
	f = g + -30
	if f != 0 {
		goto p
	}
	k = 1
c:
	h = m.Env.Malloc(m, int32(12))
	a = m.M
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D + 493232
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+8)
	A = m.G1
	Fn214(m, b+64, A+3445, b+24)
	a = m.M
	i = m.Env.Malloc(m, int32(12))
	a = m.M
	if i == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	V = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C + 493232
	goto a
b:
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	S = *(*int64)(unsafe.Add(a, uint32(c+8)))
	T = *(*int64)(unsafe.Add(a, uint32(c+16)))
	U = *(*int64)(unsafe.Add(a, uint32(c+22)))
	if R^8389750239997747039|(S^7809639168884302697)|(T^5003058734769994345|(U^6872337379377694062)) == 0 {
		goto o
	}
	goto d
f:
	if uint32(g) < 30 {
		goto d
	}
	goto b
p:
	j = m.Env.Malloc(m, f)
	a = m.M
	if j == 0 {
		goto l
	}
	if f == 0 {
		k = j
		goto c
	}
	base.MemoryCopy(m, j, c+30, f)
	k = j
	goto c
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, j, D, E, F, l, G, H, I, J, e, k, K, L, N int32
	var n, f, o, d, g, O, P, Q, R, S, h, p, T, q, c, U int32
	var r, s, i, t, u, v, w, x, y, z, A int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am int64
	var B, an float64
	C = m.G0
	b = C - 112
	m.G0 = b
	j = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if D != 2 {
		goto g
	}
	l = j + 503996
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn813(m, b+8, G, H, l2)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 1 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
g:
	E = m.G1
	F = Fn272(m, E+503992, b+52)
	a = m.M
	l = F
	goto h
i:
	J = m.G15
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J == e {
		goto j
	}
	k = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if K != 2 {
		goto k
	}
	n = k + 504012
l:
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	d = m.Env.PyObject_VectorcallMethod(m, f, b+52, int32(-2147483647), int32(0))
	a = m.M
	if d != 0 {
		goto c
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto n
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	if Q == 2 {
		goto o
	}
	Fn187(m, b+111)
	a = m.M
o:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	if P == S {
		goto p
	}
	h = b + 72
	p = 0
	T = m.G0
	q = 48
	c = T - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(U)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ae
	m.G0 = c + q
c:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if d != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 72
	af = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
b:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
e:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
p:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn189(m, b+72)
	a = m.M
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
k:
	L = m.G1
	N = Fn272(m, L+504008, b+52)
	a = m.M
	n = N
	goto l
q:
	Fn349(m, b+8, d)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aj != 1 {
		goto r
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = B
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
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	an = m.Env.Round(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_trunc_sat_f64_s(an)
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1017(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn1018(m, l0)
	return 1
}
func Fn1051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, f, h, H, I, J, K, L, i, t, N, u, c, O, j int32
	var q, P, Q, R, v, S, T, k, U, V, W, X, Y, l, w, Z int32
	var x, d, aa, n, y, z, r, ab, ac, ad, A, ae, af, o, ag, ah int32
	var ai, aj, ak, p, B, al, C, e, am, an, g, s, D, ao, ap, aq int32
	var E, F int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM int64
	G = m.G0
	b = G - 144
	m.G0 = b
	f = m.Env.PyDict_Copy(m, l1)
	a = m.M
	if f != 0 {
		goto c
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto d
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	if J == 2 {
		goto e
	}
	Fn187(m, b+143)
	a = m.M
e:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	if I == L {
		goto f
	}
	i = b + 104
	t = 0
	N = m.G0
	u = 48
	c = N - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(O)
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
	m.G0 = c + u
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 104
	av = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
b:
	m.G0 = b + 144
	return
h:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	P = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 143
	if P != 2 {
		goto j
	}
	v = q + 504172
k:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = m.Env.PyDict_DelItem(m, f, S)
	a = m.M
	if -1 < T {
		goto l
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto m
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	if W == 2 {
		goto n
	}
	Fn187(m, b+143)
	a = m.M
n:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	if V == Y {
		goto i
	}
	l = b + 8
	w = 0
	Z = m.G0
	x = 48
	d = Z - x
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(w)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aa)
	Fn3039(m, d+36, d+47)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aD
	m.G0 = d + x
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 8
	aE = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	Fn189(m, b+104)
	a = m.M
	goto g
j:
	Q = m.G1
	R = Fn272(m, Q+504168, b+44)
	a = m.M
	v = R
	goto k
l:
	r = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	ab = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 143
	if ab != 2 {
		goto p
	}
	A = r + 504188
q:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = m.Env.PyDict_DelItem(m, f, ae)
	a = m.M
	if -1 < af {
		goto a
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto r
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	if ai == 2 {
		goto s
	}
	Fn187(m, b+143)
	a = m.M
s:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	if ah == ak {
		goto h
	}
	p = b + 64
	B = 0
	al = m.G0
	C = 48
	e = al - C
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(B)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(am)
	Fn3039(m, e+36, e+47)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aM
	m.G0 = e + C
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		goto v
	}
	m.T0[D].(func(*base.Module, int32))(m, s)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ao == 0 {
		goto a
	}
	m.Env.Free(m, s)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
m:
	Fn189(m, b+8)
	a = m.M
	goto o
p:
	ac = m.G1
	ad = Fn272(m, ac+504184, b+44)
	a = m.M
	A = ad
	goto q
r:
	Fn189(m, b+64)
	a = m.M
	goto t
u:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	if !(0 < aq) {
		Fn224(m, g)
		a = m.M
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, f, y, z, A, i, B, C, D, d, E, j, k, F, G int32
	var H, l, n, I, J, g, o, p, e, h, K, q, r, s, t, L int32
	var N, O, P, u, v, Q, R, c, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, w, ad, ae, af int64
	x = m.G0
	b = x - 80
	m.G0 = b
	f = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = T
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if y != 2 {
		goto c
	}
	i = f + 507460
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn960(m, b+24, B, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != 1 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
c:
	z = m.G1
	A = Fn272(m, z+507456, b+64)
	a = m.M
	i = A
	goto d
f:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn848(m, b+24, b+64, l2, l3)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	h = 8
	Fn1053(m, b+h, e+h)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	K = m.G2
	w = base.I64_extend_i32_u(K+h) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w | base.I64_extend_i32_u(b+16)
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(q+515036)
	r = b + 24
	Fn214(m, b+64, q+30406, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn1102(m, r, l1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = af
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + -1
	if v != u {
		goto j
	}
	Fn486(m, b+64)
	a = m.M
j:
	if s == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		e = g
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
	goto b
g:
	F = m.G1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))))
	if G == 3 {
		goto l
	}
	Fn402(m)
	a = m.M
l:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n <= -1 {
		goto k
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	e = J
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	S = 18
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, f, y, z, A, i, B, C, D, d, E, j, k, F, G int32
	var H, l, n, I, J, g, o, p, e, h, K, q, r, s, t, L int32
	var N, O, P, u, v, Q, R, c, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, w, ad, ae, af int64
	x = m.G0
	b = x - 80
	m.G0 = b
	f = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = T
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if y != 2 {
		goto c
	}
	i = f + 507476
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn960(m, b+24, B, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != 1 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
c:
	z = m.G1
	A = Fn272(m, z+507472, b+64)
	a = m.M
	i = A
	goto d
f:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn848(m, b+24, b+64, l2, l3)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	h = 8
	Fn1053(m, b+h, e+h)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	K = m.G2
	w = base.I64_extend_i32_u(K+h) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w | base.I64_extend_i32_u(b+16)
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(q+515044)
	r = b + 24
	Fn214(m, b+64, q+30406, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn1102(m, r, l1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = af
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + -1
	if v != u {
		goto j
	}
	Fn486(m, b+64)
	a = m.M
j:
	if s == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		e = g
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
	goto b
g:
	F = m.G1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))))
	if G == 3 {
		goto l
	}
	Fn402(m)
	a = m.M
l:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n <= -1 {
		goto k
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	e = J
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	S = 19
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn1111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, k, e, E, F, i, G, g, H, l, I, J, K, c, L int32
	var N, O, n, P, o, h, Q, p, q, R, r, s, S, T, U, t int32
	var u, v, w, x, y, V, d, W, f, j, z, X, Y, Z, A, B int32
	var aa, C int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj int64
	D = m.G0
	b = D - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	i = F & 67108864
	if i != 0 {
		goto h
	}
	G = m.G16
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g < 1073741824 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
j:
	c = l1
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if N&32 != 0 {
		goto k
	}
	O = m.G14
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n {
		goto l
	}
	P = m.G14
	*(*int32)(unsafe.Add(a, uint32(P))) = n + 1
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
m:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto n
	}
	Q = m.G14
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R + 526372
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if i != 0 {
		goto e
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != 1 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	if af == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if j == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z == 0 {
		goto q
	}
	m.T0[z].(func(*base.Module, int32))(m, j)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X == 0 {
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
	C = 0
r:
	m.G0 = b + 96
	return C
f:
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto b
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto b
	}
	goto f
i:
	I = m.G16
	*(*int32)(unsafe.Add(a, uint32(I))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	if g == 1073741823 {
		c = l1
		goto c
	}
	J = m.G16
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	if g != 0 {
		c = l1
		goto c
	}
	K = m.G16
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto j
h:
	Fn1152(m, b+56, l1, 0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 1 {
		ab = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(e))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto c
n:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn848(m, b+8, b+52, T, U)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if w != 0 {
		goto b
	}
	goto f
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = aa
	goto r
p:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	if !(0 < Z) {
		Fn224(m, f)
		a = m.M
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
}
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, J, b, l, K, L, N, q, O, f, r, n, g, P, Q, R int32
	var S, T, h, s, U, t, c, V, W, X, Y, Z, aa, i, u, v int32
	var w, ab, e, o, x, ac, ad, ae, y, z, af, A, B, d, j, C int32
	var D, E, F, ag, ah, ai, G, H, I, p int32
	var aj, ak, al, am, an int64
	k = 0
	J = m.G0
	b = J - 96
	m.G0 = b
	if l2 != 1 {
		goto e
	}
	l = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 95
	if K != 2 {
		goto f
	}
	q = l + 503548
g:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	f = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l3))
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = 0
	n = m.Env.PyObject_VectorcallMethod(m, O, b+8, int32(-2147483646), r)
	a = m.M
	if n == r {
		goto i
	}
	B = k
	d = k
	j = k
j:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if n != 0 {
		I = n
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
l:
	if B&1 != 0 {
		goto b
	}
	if j == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 0 {
		goto n
	}
	m.T0[F].(func(*base.Module, int32))(m, j)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag == 0 {
		goto b
	}
	m.Env.Free(m, j)
	a = m.M
b:
	I = l1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 96
	return
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	p = 0
	goto d
p:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = m.G1
	Fn167(m, af+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1244(m, b+8, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z != 0 {
		goto r
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aa == 0 {
		goto a
	}
	i = m.Env.Malloc(m, int32(8))
	a = m.M
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 69
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 54837
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w + 493488
	p = v
	goto d
f:
	L = m.G1
	N = Fn272(m, L+503544, b+8)
	a = m.M
	q = N
	goto g
i:
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto s
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	if R == 2 {
		goto t
	}
	Fn187(m, b+95)
	a = m.M
t:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	if Q == T {
		goto p
	}
	h = b + 56
	s = 0
	U = m.G0
	t = 48
	c = U - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(V)
	Fn3039(m, c+36, c+47)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = an
	m.G0 = c + t
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = base.B2i32(W == 0)
	d = X
	j = Y
	goto j
s:
	Fn189(m, b+56)
	a = m.M
	goto u
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ab == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		goto w
	}
	m.T0[x].(func(*base.Module, int32))(m, o)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	goto a
v:
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
	if !(0 < ae) {
		Fn224(m, e)
		a = m.M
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
m:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	if !(0 < ai) {
		Fn224(m, d)
		a = m.M
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn1300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, A, g, p, B, C, D, E, F, q, G, H, h, r, I int32
	var J, K, i, s, L, N, O, j, k, P, Q, R, d, S, T, U int32
	var V, W, X, l, e, f, t, Y, c, Z, u, aa, ab, ac, v, w int32
	var ad, ae, n, af, x, o, y int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	z = m.G0
	b = z - 256
	m.G0 = b
	A = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if g <= -1 {
		goto c
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0]))) = g + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))))
	if B == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	C = m.G1
	Fn249(m, b+184, C+496868, l1, l2, l3, b+8, 3)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if ag != 1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	F = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = F
	e = D
	f = E
b:
	if l != 1 {
		goto f
	}
	if f != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
h:
	v = 0
i:
	w = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0]))) = ad + -1
	m.G0 = b + 256
	return v
c:
	ae = m.G0
	n = ae - 16
	m.G0 = n
	if g != -1 {
		goto j
	}
	af = m.G2
	x = 8
	o = m.G1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(af+x)<<32 | base.I64_extend_i32_u(o+525684)
	Fn217(m, o+3861, n+x, o+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto k
	}
	Fn310(m, b+184, q)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if G != 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	h = H
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(h)
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto n
	}
	Fn310(m, b+184, r)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if I != 0 {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	i = J
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(i)
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto q
	}
	Fn310(m, b+184, s)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if L != 0 {
		goto r
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	j = N
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+145)) = uint8(j)
	k = 1
	Fn1027(m, b+24, l0+36, h&k, i&k, j&k)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
		v = Q
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = X
	e = V
	f = W
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(d)+32))
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = U
	e = S
	f = T
	goto b
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	R = m.G1
	Fn265(m, b+72, R+53064, 11, b+224)
	a = m.M
	d = b + 64
	goto a
k:
	h = 1
	goto m
n:
	i = 1
	goto p
o:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	K = m.G1
	Fn265(m, b+112, K+53075, 15, b+224)
	a = m.M
	d = b + 104
	goto a
q:
	j = 1
	goto s
r:
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	O = m.G1
	Fn265(m, b+152, O+53090, 13, b+224)
	a = m.M
	d = b + 144
	goto a
g:
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, f, ab, ac)
	a = m.M
	goto h
f:
	t = m.G1
	Y = m.G0
	c = Y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 205095
	Z = m.G2
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(Z+u)<<32 | base.I64_extend_i32_u(c)
	aa = m.G1
	Fn217(m, aa+3861, c+u, t+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	y = m.G1
	Fn217(m, y+205296, 125, y+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, L, l, s, N, O, P, Q, R, g, S, T, U, t, V int32
	var u, i, W, v, w, X, Y, Z, x, aa, d, ab, y, ac, ad, ae int32
	var z, e, j, af, ag, ah, A, ai, aj, ak, al, am, an, ao, ap, n int32
	var k, h, aq, ar, B, as, f, at, C, au, D, o, E, av, aw, p int32
	var ax, F, q, G, ay, r, az, c, H, I, aA int32
	var aB, aC, aD, aE, aF, J int64
	K = m.G0
	b = K - 160
	m.G0 = b
	L = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if l <= -1 {
		goto c
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = l + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))))
	if N == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	O = m.G1
	Fn249(m, b+88, O+497720, l1, l2, l3, b+4, 1)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aB != 1 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n = R
	k = Q
	h = P
a:
	if n != 1 {
		goto f
	}
	if k != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
	o = 0
b:
	E = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0]))) = av + -1
	m.G0 = b + 160
	return o
h:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	r = m.G1
	az = m.G0
	c = az - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 205864
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 128
	H = m.G2
	J = 32
	I = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(H+28)<<(uint(J)%64) | base.I64_extend_i32_u(c+I)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(H+I)<<(uint(J)%64) | base.I64_extend_i32_u(c)
	aA = m.G1
	Fn217(m, aA+3518, c+16, r+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ay = m.G1
	Fn225(m, b+96, ay+40786, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G0
	p = aw - 16
	m.G0 = p
	if l != -1 {
		goto k
	}
	ax = m.G2
	F = 8
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(ax+F)<<32 | base.I64_extend_i32_u(q+525684)
	Fn217(m, q+3861, p+F, q+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ac
	o = D
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&32 != 0 {
		goto n
	}
	U = m.G14
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < t {
		goto o
	}
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(V))) = t + 1
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
p:
	i = m.Env.Malloc(m, int32(8))
	a = m.M
	if i == 0 {
		goto h
	}
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(v)
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w + 526372
	Fn265(m, b+16, w+53228, 5, b+88)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = Z
	k = Y
	h = X
	goto a
n:
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))))
	if ad != 3 {
		goto q
	}
	A = y + 512680
r:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn447(m, b+88)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	Fn222(m, b+48, al, ai)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am != 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = ap
	k = ao
	h = an
	goto a
m:
	x = m.G1
	aa = m.G0
	d = aa - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x + 202213
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x + 523636
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ae = m.G0
	z = 16
	e = ae - z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j + 513328
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j + 67804
	af = m.G2
	Fn196(m, b+88, j+512640, af+26, j+40786, 6, e+4)
	a = m.M
	m.G0 = e + z
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	A = ah
	goto r
f:
	B = m.G1
	as = m.G0
	f = as - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 205095
	at = m.G2
	C = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(at+C)<<32 | base.I64_extend_i32_u(f)
	au = m.G1
	Fn217(m, au+3861, f+C, B+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, k, aq, ar)
	a = m.M
	o = 0
	goto b
k:
	G = m.G1
	Fn217(m, G+205296, 125, G+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, g, r, e, s, t, u, h, v, w, d, x, i, j, f int32
	var k, y, l, c, z, A, n, o, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, p, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	q = m.G0
	b = q - 176
	m.G0 = b
	Fn1691(m, b+120, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch g + 3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = K
	r = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	e = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = L
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 175
	if s != 2 {
		goto e
	}
	h = e + 510588
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1112(m, b+72, v, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	Fn1406(m, b+16)
	a = m.M
a:
	m.G0 = b + 176
	return
h:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G1
	C = m.G1
	Fn296(m, C+76155, 43, B+517980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e:
	t = m.G1
	u = Fn272(m, t+510584, b+160)
	a = m.M
	h = u
	goto f
i:
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1427(m, b+f, k+f)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	y = m.G2
	p = base.I64_extend_i32_u(y+f) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p | base.I64_extend_i32_u(b+64)
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p | base.I64_extend_i32_u(l+517996)
	Fn214(m, b+160, l+30406, b+72)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aa
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 59
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	ab = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = af
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ag
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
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
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Fn1426(m, b+72, b+60, l2, l3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x != 1 {
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn1671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, l, G, H, I, n, J, K, o, p, d, f, L, q, r int32
	var i, N, O, P, Q, R, j, s, S, t, c, T, k, U, g, V int32
	var u, v, h, w, x, W, y, z, X, Y, A, B, C, Z, D, e int32
	var aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, E, ao int64
	F = m.G0
	b = F - 128
	m.G0 = b
	l = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ab
	G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 127
	if G != 2 {
		goto g
	}
	n = l + 505612
h:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = m.Env.PyDict_GetItemRef(m, K, J, b+16)
	a = m.M
	if p < o {
		goto i
	}
	if p == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	if f == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Fn1426(m, b+16, b+60, l2, l3)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == 0 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 128
	return
g:
	H = m.G1
	I = Fn272(m, H+505608, b+16)
	a = m.M
	n = I
	goto h
l:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	Z = m.G2
	E = base.I64_extend_i32_u(Z+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+60)
	D = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(D+514940)
	Fn214(m, b+68, D+30406, b+16)
	a = m.M
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 60
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	ao = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ao
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
m:
	z = 8
	Fn1427(m, b+z, h+z)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = h
	B = Y
	C = X
	goto d
e:
	A = 0
	B = y
	C = 3
	goto d
c:
	W = m.G1
	if h != 0 {
		goto m
	}
	y = W + 225400
	goto e
n:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V != 42 {
		h = g
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + -1
	v = 0
	if u != 1 {
		h = v
		goto f
	}
	Fn1372(m, b+68)
	a = m.M
	h = v
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
j:
	U = m.G1
	y = U + 225400
	goto e
i:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto o
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	if P == 2 {
		goto p
	}
	Fn187(m, b+127)
	a = m.M
p:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if O == R {
		goto n
	}
	j = b + 88
	s = 0
	S = m.G0
	t = 48
	c = S - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(T)
	Fn3039(m, c+36, c+47)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aj
	m.G0 = c + t
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = b + 88
	ak = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	goto a
o:
	Fn189(m, b+88)
	a = m.M
	goto q
}
func Fn1700(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var O, j, b, c, d, e, f, g, h, n, i, k, o, x, y, u int64
	var z, p, P, v, Q int64
	var R, S, q, l, A, r, B, C, w, D, t, E, F, T, G, s int32
	var H, U, I, V, J, K, L, N int32
	_ = S
	O = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	j = O ^ l1
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	n = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * -6364136223846793006
	i = n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64)))) ^ j*3278503208170049880
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	x = base.I64_rotl(o<<(uint(b)%64)|o&c<<(uint(d)%64)|(o&e<<(uint(f)%64)|o&g<<(uint(h)%64))|(int64(uint64(o)>>(uint(h)%64))&g|int64(uint64(o)>>(uint(f)%64))&e|(int64(uint64(o)>>(uint(d)%64))&c|int64(uint64(o)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R != 0 {
		goto b
	}
	S = Fn1801(m, l0, l0+16)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int64(uint64(x) >> 25)
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 0
	r = q & base.I32_wrap_i64(x)
	B = A
	C = A
	w = 0
c:
	u = *(*int64)(unsafe.Add(a, uint32(l+r)))
	z = u ^ y&127*72340172838076673
	p = (z ^ -1) & (z + -72340172838076673) & -9187201950435737472
d:
	if p == 0 {
		goto e
	}
	D = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(p)))>>3) + r) & q
	P = *(*int64)(unsafe.Add(a, uint32(l-D<<4+-16)))
	if l1 != P {
		p = (p + -1) & p
		goto d
	}
	J = 0 - D
f:
	*(*int32)(unsafe.Add(a, uint32(l+J<<4+-8))) = l2
	return
a:
	N = C + 8
	r = (N + r) & q
	B = K
	C = N
	w = L
	goto c
g:
	K = 0
	L = w
	goto a
e:
	v = u & -9187201950435737472
	if B == 1 {
		t = w
		goto h
	}
	if v == 0 {
		goto g
	}
	t = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(v)))>>3) + r) & q
h:
	if v&(u<<1) == 0 {
		K = 1
		L = t
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(l+t))))
	if E < 0 {
		G = E
		s = t
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l)))
	F = int32(uint32(base.I32_wrap_i64(base.I64_ctz(Q&-9187201950435737472))) >> 3)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l+F))))
	G = T
	s = F
i:
	H = base.I32_wrap_i64(y) & 127
	*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(l+(s+-8)&q+8))) = uint8(H)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U - G&I
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + I
	*(*int64)(unsafe.Add(a, uint32(l-s<<4+-16))) = l1
	J = 0 - s
	goto f
}
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, C, b, D, n, d, o, E, F, G, e, f, H, I, J, K int32
	var L, g, p, N, q, c, O, h, P, Q, i, r, s, t, u, j int32
	var R, S, k, v, w, T, x, U, y, z, A int32
	var V, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, ag, ah, ai, aj int64
	var ak, al, am int64
	l = 0
	C = m.G0
	b = C - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	n = m.Env.PyDict_GetItemRef(m, l1, D, b+16)
	a = m.M
	if n < l {
		goto e
	}
	if n == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	o = 0
	Fn1775(m, b+16, b+12, o, o, 2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == -1 {
		goto g
	}
	F = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(F+123)<<32 | base.I64_extend_i32_u(b+8)
	G = m.G1
	Fn214(m, b+56, G+29220, b+80)
	a = m.M
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e != 0 {
		goto h
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 176
	return
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	goto c
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	Fn1259(m, b+16)
	a = m.M
	goto b
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	ad = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	if base.I32_wrap_i64(B) != 2 {
		goto j
	}
	Fn469(m, b+88, b+56|4)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 1 {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		goto c
	}
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto a
e:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto l
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	if J == 2 {
		goto m
	}
	Fn187(m, b+175)
	a = m.M
m:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	if I == L {
		goto i
	}
	g = b + 136
	p = 0
	N = m.G0
	q = 48
	c = N - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(O)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	m.G0 = c + q
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 136
	Z = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	goto a
l:
	Fn189(m, b+136)
	a = m.M
	goto n
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	j = b + 16 | 4
	R = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	ai = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aj
	goto b
}
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, E, b, F, l, e, G, H, I, f, g, J, K, L, N, O int32
	var h, n, P, o, c, Q, i, R, d, p, j, S, q, r, s, t int32
	var u, v, w, x, T, y, U, z, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	k = 0
	E = m.G0
	b = E - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, F, b+8)
	a = m.M
	if l < k {
		goto g
	}
	if l == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1770(m, b+8, e, 0, 1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == -1 {
		goto i
	}
	H = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(H+123)<<32 | base.I64_extend_i32_u(b+4)
	I = m.G1
	Fn214(m, b+100, I+29310, b+48)
	a = m.M
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f != 0 {
		goto j
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	return
d:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
a:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	goto d
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
k:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	aj = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(y)
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	Fn1259(m, b+8)
	a = m.M
	goto a
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Fn475(m, b+56, b+8|4)
	a = m.M
	if 1 < uint32(p) {
		goto l
	}
	j = 0
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S != 1 {
		goto n
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	switch j {
	case 0:
		goto c
	case 1:
		goto o
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(R)
	goto b
g:
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto p
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	if L == 2 {
		goto q
	}
	Fn187(m, b+159)
	a = m.M
q:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if K == O {
		goto k
	}
	h = b + 120
	n = 0
	P = m.G0
	o = 48
	c = P - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Q)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	m.G0 = c + o
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 120
	Z = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	goto b
p:
	Fn189(m, b+120)
	a = m.M
	goto r
l:
	j = p + -1
	goto m
n:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch j {
	case 0:
		goto a
	case 1:
		goto s
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	goto f
o:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto e
	}
	goto c
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, d, v, N, p, e, O, P, Q, R, S, f, w, T int32
	var x, c, U, g, y, h, V, W, z, q, A, i, r, B, s, t int32
	var C, X, Y, Z, u, j, D, aa, k, E, ab, ac, F, G, l, H int32
	var n, o, ad, I, J int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au int64
	K = m.G0
	b = K - 160
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if L != 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = m.Env.PyObject_CallOneArg(m, N, d)
	a = m.M
	if p != 0 {
		goto d
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto k
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	if Q == 2 {
		goto l
	}
	Fn187(m, b+159)
	a = m.M
l:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	if P == S {
		goto m
	}
	f = b + 120
	w = 0
	T = m.G0
	x = 48
	c = T - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(U)
	Fn3039(m, c+36, c+47)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	m.G0 = c + x
d:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if p != 0 {
		goto n
	}
	l = b + 120
	ai = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	H = d
o:
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn2039(m, b+72, b+40, H)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	n = b + 80
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
a:
	m.G0 = b + 160
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn1889(m, l0, ad+8, b+40, l4)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto f
b:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if j == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b, ab, b+40)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == 0 {
		goto f
	}
	H = k
	goto o
m:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	u = Z
	goto b
r:
	X = m.G1
	Y = m.G1
	Fn217(m, Y+206009, 145, X+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+120)
	a = m.M
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if g == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y < 1073741824 {
		q = g
		A = y
		goto h
	}
	i = g
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
t:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if s != 0 {
		goto u
	}
	u = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	i = q
	goto c
s:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h == 0 {
		i = 0
		goto c
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	if W <= 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		i = h
		goto c
	}
	q = h
	A = z
	goto h
u:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if C < 1073741824 {
		goto q
	}
	u = t
	goto b
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, o, c, g, h, p, A, q, k, B, C, D, E, i, r int32
	var l, s, t, u, f, F, j, n, d, v, w, x, G, e, H, I int32
	var y, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	z = m.G0
	b = z - 112
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	if g != o {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	m.G0 = b + 112
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if q == 2 {
		goto g
	}
	k = q
h:
	if k&1 == 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if B&255 == 0 {
		goto j
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((C+-1)&255) {
		goto k
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(D)
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2048(m, b+72, E, l2, k&1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r != -1 {
		goto l
	}
	if i == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= s {
		u = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto c
	}
	u = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto a
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
o:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
q:
	Fn400(m, b, c, o)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 1 {
		goto n
	}
	e = b + 8
	H = Fn2049(m, e)
	a = m.M
	if H != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = U
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	goto a
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto s
	}
	n = 1
d:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
t:
	w = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	k = A
	goto h
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = m.Env.Malloc(m, f)
	a = m.M
	if j == 0 {
		goto p
	}
	if f == 0 {
		n = j
		goto d
	}
	base.MemoryCopy(m, j, F, f)
	n = j
	goto d
r:
	V = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	y = b + 72
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1289(m, y|4, J, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn1265(m, l0, y, c)
	a = m.M
	Fn656(m, b+40)
	a = m.M
	goto a
}
func Fn1926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, o, c, g, h, p, A, q, k, B, C, D, E, i, r int32
	var l, s, t, u, f, F, j, n, d, v, w, x, G, e, H, I int32
	var y, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	z = m.G0
	b = z - 112
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	if g != o {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	m.G0 = b + 112
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if q == 2 {
		goto g
	}
	k = q
h:
	if k&1 == 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if B&255 == 0 {
		goto j
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((C+-1)&255) {
		goto k
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(D)
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2050(m, b+72, E, l2, k&1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r != -1 {
		goto l
	}
	if i == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= s {
		u = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto c
	}
	u = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto a
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
o:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
q:
	Fn400(m, b, c, o)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 1 {
		goto n
	}
	e = b + 8
	H = Fn2049(m, e)
	a = m.M
	if H != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = U
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	goto a
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto s
	}
	n = 1
d:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
t:
	w = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	k = A
	goto h
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = m.Env.Malloc(m, f)
	a = m.M
	if j == 0 {
		goto p
	}
	if f == 0 {
		n = j
		goto d
	}
	base.MemoryCopy(m, j, F, f)
	n = j
	goto d
r:
	V = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	y = b + 72
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1289(m, y|4, J, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn1265(m, l0, y, c)
	a = m.M
	Fn656(m, b+40)
	a = m.M
	goto a
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, f, E, k, g, l, n, o, p, q, h, c, r, F, G int32
	var H, s, I, t, d, J, u, K, v, i, w, j, x, e, y, L int32
	var N, O, P, Q, z, A, B, C int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	D = m.G0
	b = D - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != 8 {
		goto c
	}
	Fn1985(m, b, f+16, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
a:
	m.G0 = b + 80
	return
c:
	Fn1889(m, b, f+8, l2, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
d:
	if g != 0 {
		h = g
		goto b
	}
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		h = o
		goto b
	}
	q = m.G15
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	h = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if G&4 != 0 {
		goto f
	}
	H = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < s {
		goto g
	}
	I = m.G16
	*(*int32)(unsafe.Add(a, uint32(I))) = s + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
h:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto i
	}
	J = m.G16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(u)
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K + 526372
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ag
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if 0 < Q {
		goto k
	}
	Fn224(m, c)
	a = m.M
	goto a
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != 3 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if 0 < N {
		goto l
	}
	Fn224(m, c)
	a = m.M
	goto a
m:
	Fn586(m, b+48, v, 3)
	a = m.M
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, c, e, n, o, K, g, L, N, O, v, P, f, p, Q, h int32
	var R, S, T, U, i, V, W, X, Y, j, Z, aa, ab, w, ac, ad int32
	var ae, af, k, ag, ah, ai, q, aj, ak, al, am, an, ao, ap, b, x int32
	var aq, r, ar, as, at, au, av, y, s, z, t, aw, u, A, B, ax int32
	var ay, d, C, D, l int32
	var az, aA, aB, aC, aD, E, F, G, H, I int64
	J = m.G0
	c = J - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if o&33554432 != 0 {
		goto j
	}
	K = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g {
		f = n
		p = o
		goto c
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = g + 1
	if g == 1073741823 {
		f = n
		p = o
		goto c
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	if g != 0 {
		f = n
		p = o
		goto c
	}
	O = m.G5
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(v)+84))
	f = v
	p = P
c:
	if p&67108864 != 0 {
		goto k
	}
	Q = m.G16
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= h {
		i = f
		goto d
	}
	R = m.G16
	*(*int32)(unsafe.Add(a, uint32(R))) = h + 1
	if h == 1073741823 {
		i = f
		goto d
	}
	S = m.G16
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	if h != 0 {
		i = f
		goto d
	}
	T = m.G16
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = U
d:
	V = m.G22
	if i == V {
		goto g
	}
	W = m.G22
	X = m.Env.PyType_IsSubtype(m, i, W)
	a = m.M
	if X != 0 {
		goto g
	}
	Y = m.G22
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= j {
		goto e
	}
	Z = m.G22
	*(*int32)(unsafe.Add(a, uint32(Z))) = j + 1
	if j == 1073741823 {
		goto e
	}
	aa = m.G22
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	if j != 0 {
		goto e
	}
	ab = m.G22
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = m.G23
	if w == ac {
		goto h
	}
	ad = m.G23
	ae = m.Env.PyType_IsSubtype(m, w, ad)
	a = m.M
	if ae != 0 {
		goto h
	}
	af = m.G23
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= k {
		goto f
	}
	ag = m.G23
	*(*int32)(unsafe.Add(a, uint32(ag))) = k + 1
	if k == 1073741823 {
		goto f
	}
	ah = m.G23
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	if k != 0 {
		goto f
	}
	ai = m.G23
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+84))
	ak = m.G21
	if q == ak {
		goto a
	}
	if aj&402653184 != 0 {
		goto a
	}
	al = m.G21
	am = m.Env.PyType_IsSubtype(m, q, al)
	a = m.M
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao&32 != 0 {
		goto a
	}
	ap = m.G0
	b = ap - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = Fn445(m, x)
	a = m.M
	if aq != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r + 59405
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if ar != 2 {
		goto m
	}
	as = m.G1
	y = as + 604712
n:
	s = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = x
p:
	m.G0 = b + 96
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	Fn406(m, c, e)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = 25769803775
b:
	m.G0 = c + 48
	return
a:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	D = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
	l = m.G1
	E = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
q:
	Fn437(m, c)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869183
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
t:
	az = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	t = m.G1
	Fn223(m, t+475794, 43, b, t+492608, t+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	goto p
m:
	at = m.G1
	Fn446(m, b+48, at+604708, b)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au != 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = av
	goto n
r:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, s, H, w, I, J, t, r, x, y, u, z, K, A, L int32
	var N, B, n, O, P int32
	var Q, R, S, T, U, C, k, c, d, e, f, g, h, i, o, j int64
	var l, p, D, v, E, q, V, F int64
	G = m.G0
	b = G - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s == 0 {
		goto a
	}
	Fn1812(m, b+40, l2, l3)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != -1 {
		goto c
	}
	Fn2218(m, b, b+48)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == -1 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
b:
	m.G0 = b + 80
	return
e:
	L = m.G1
	N = m.G0
	B = 32
	n = N - B
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	O = m.G2
	F = base.I64_extend_i32_u(O+B) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = F | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = F | base.I64_extend_i32_u(n+12)
	P = m.G1
	Fn217(m, P+1375, n+16, L+492688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
c:
	Fn1259(m, b+40)
	a = m.M
	goto a
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if J == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = U ^ C
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	o = (k<<(uint(c)%64) | k&d<<(uint(e)%64) | (k&f<<(uint(g)%64) | k&h<<(uint(i)%64)) | (int64(uint64(k)>>(uint(i)%64))&h | int64(uint64(k)>>(uint(g)%64))&f | (int64(uint64(k)>>(uint(e)%64))&d | int64(uint64(k)>>(uint(c)%64))))) * -6364136223846793006
	j = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64)))) ^ k*3278503208170049880
	l = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	p = (j<<(uint(c)%64) | j&d<<(uint(e)%64) | (j&f<<(uint(g)%64) | j&h<<(uint(i)%64)) | (int64(uint64(j)>>(uint(i)%64))&h | int64(uint64(j)>>(uint(g)%64))&f | (int64(uint64(j)>>(uint(e)%64))&d | int64(uint64(j)>>(uint(c)%64))))) * (l ^ -1)
	D = base.I64_rotl(p<<(uint(c)%64)|p&d<<(uint(e)%64)|(p&f<<(uint(g)%64)|p&h<<(uint(i)%64))|(int64(uint64(p)>>(uint(i)%64))&h|int64(uint64(p)>>(uint(g)%64))&f|(int64(uint64(p)>>(uint(e)%64))&d|int64(uint64(p)>>(uint(c)%64))))^j*(l<<(uint(c)%64)|l&d<<(uint(e)%64)|(l&f<<(uint(g)%64)|l&h<<(uint(i)%64))|(int64(uint64(l)>>(uint(i)%64))&h|int64(uint64(l)>>(uint(g)%64))&f|(int64(uint64(l)>>(uint(e)%64))&d|int64(uint64(l)>>(uint(c)%64))))), j)
	r = t & base.I32_wrap_i64(D)
	x = 0
f:
	v = *(*int64)(unsafe.Add(a, uint32(s+r)))
	E = v ^ int64(uint64(D)>>25)&127*72340172838076673
	q = (E ^ -1) & (E + -72340172838076673) & -9187201950435737472
g:
	if q == 0 {
		goto h
	}
	y = s - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(q)))>>3)+r)&t<<4
	V = *(*int64)(unsafe.Add(a, uint32(y+-16)))
	if C != V {
		q = (q + -1) & q
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(y+-8)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(z) <= uint32(u) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K + u<<2
	goto b
h:
	if v&(v<<1)&-9187201950435737472 != 0 {
		goto a
	}
	A = x + 8
	r = (r + A) & t
	x = A
	goto f
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, p, I, J, h, q, K, r, L, s, t, N, O, u, g int32
	var i, P, Q, R, v, S, T, U, V, W, e, X, Y, Z, l, w int32
	var x, j, y, k, aa, z, A, ab, n, ac, c, B, C, ad, o, ae int32
	var d, D, E, af, f int32
	var ag, ah, ai, aj, ak, al, am, an, ao, F, ap, aq, ar, as, G int64
	H = m.G0
	b = H - 112
	m.G0 = b
	if l1 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	p = l2 >> 31
	if l2^p-p < 86400 {
		goto c
	}
	I = m.G2
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(I+65)<<32 | base.I64_extend_i32_u(b+40)
	J = m.G1
	Fn214(m, b+72, J+846, b)
	a = m.M
	h = m.Env.Malloc(m, int32(12))
	a = m.M
	if h != 0 {
		goto d
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 112
	return
c:
	t = m.G1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[23]))))
	if N != 3 {
		goto e
	}
	v = t + 512680
f:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn447(m, b+72)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 1 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	Fn222(m, b, V, S)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W != 1 {
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	f = 1
	goto a
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	ag = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(h))) = ag
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	f = s
	goto a
b:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	f = q
	goto a
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	f = 0
	goto a
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	o = m.G1
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 205864
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	D = m.G2
	G = 32
	E = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(D+28)<<(uint(G)%64) | base.I64_extend_i32_u(d+E)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(D+E)<<(uint(G)%64) | base.I64_extend_i32_u(d)
	af = m.G1
	Fn217(m, af+3518, d+16, o+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	n = m.G1
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 205864
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 40
	B = m.G2
	F = 32
	C = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(B+28)<<(uint(F)%64) | base.I64_extend_i32_u(c+C)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(B+C)<<(uint(F)%64) | base.I64_extend_i32_u(c)
	ad = m.G1
	Fn217(m, ad+3518, c+16, n+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ab = m.G1
	Fn225(m, b+80, ab+40786, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G0
	u = 16
	g = O - u
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i + 513328
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i + 67804
	P = m.G2
	Fn196(m, b+72, i+512640, P+26, i+40786, 6, g+4)
	a = m.M
	m.G0 = g + u
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = R
	goto f
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	X = Fn1342(m, e)
	a = m.M
	if X != 0 {
		goto j
	}
	Fn447(m, b+72)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 1 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
n:
	j = m.Env.Malloc(m, int32(8))
	a = m.M
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(y)
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa + 526372
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		f = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = k
	goto a
}
func Fn2113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, d, C, i, q, j, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, e, R, k, l, h, n, u, S, g, T, v, r, b int32
	var o, w, f, U, p, s, V, W, X, Y, Z, aa, c, ab, ac, x int32
	var y, z, ad int32
	var ae, af, ag, ah, A, B, ai, aj int64
	t = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if d != 0 {
		goto d
	}
	q = 1
b:
	j = 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if Q == j {
		goto e
	}
	l = 0
	h = t
	n = t
a:
	u = -1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if S != u {
		goto f
	}
	z = u
	B = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aj
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	return
h:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	i = m.Env.Malloc(m, d)
	a = m.M
	if i == 0 {
		goto k
	}
	if d == 0 {
		q = i
		goto b
	}
	base.MemoryCopy(m, i, C, d)
	q = i
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	if e == 0 {
		l = j
		h = 0
		n = 1
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	k = m.Env.Malloc(m, e)
	a = m.M
	if k == 0 {
		goto j
	}
	if e == 0 {
		l = j
		h = e
		n = k
		goto a
	}
	base.MemoryCopy(m, k, R, e)
	l = j
	h = e
	n = k
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if g != 0 {
		goto l
	}
	A = 4
m:
	z = g
	B = base.I64_extend_i32_u(g)<<32 | A
	goto g
l:
	T = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	v = g * 72
	r = m.Env.Malloc(m, v)
	a = m.M
	if r == 0 {
		goto i
	}
	b = T
	o = 0
	w = g
n:
	if g*72 == o {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if f != 0 {
		goto p
	}
	s = 1
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	af = *(*int64)(unsafe.Add(a, uint32(b)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = r + o
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Y
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+20))) = s
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	*(*uint16)(unsafe.Add(a, uint32(c+28))) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(c+30))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c+48))) = V
	*(*int64)(unsafe.Add(a, uint32(c+40))) = af
	*(*int64)(unsafe.Add(a, uint32(c+32))) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(c+52))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c+60))) = ah
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	*(*uint8)(unsafe.Add(a, uint32(c+68))) = uint8(ac)
	x = 72
	y = w + -1
	if y != 0 {
		b = b + x
		o = o + x
		w = y
		goto n
	}
o:
	A = base.I64_extend_i32_u(r)
	goto m
p:
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	p = m.Env.Malloc(m, f)
	a = m.M
	if p == 0 {
		goto h
	}
	if f == 0 {
		s = p
		goto c
	}
	base.MemoryCopy(m, p, U, f)
	s = p
	goto c
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, i, j, d, e, q, G, r, s, f, H, I, J, K int32
	var L, g, t, N, u, c, O, h, P, k, Q, v, R, w, l, x int32
	var y, n, o, p, z, A, S, B, C, D int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	E = m.G0
	b = E - 144
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	Fn2220(m, b+8, l2, F)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
a:
	m.G0 = b + 144
	return
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch G {
	default:
	case 1:
		goto h
	case 2:
		r = i
		goto b
	}
c:
	if e != -2 {
		k = j
		goto d
	}
	s = m.Env.PyObject_Size(m, d)
	a = m.M
	if -1 < s {
		k = s
		goto d
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto i
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	if J == 2 {
		goto j
	}
	Fn187(m, b+143)
	a = m.M
j:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	if I == L {
		goto k
	}
	g = b + 88
	t = 0
	N = m.G0
	u = 48
	c = N - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(O)
	Fn3039(m, c+36, c+47)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Z
	m.G0 = c + u
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 88
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ah
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
m:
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
b:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(r)
	goto c
h:
	if i&255 != 0 {
		goto c
	}
	r = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if e == -2 {
		goto m
	}
	if e < 1 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	goto a
n:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	S = m.G1
	Fn167(m, S+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 1 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(k) < uint32(v) {
		goto r
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(w) < uint32(k) {
		goto t
	}
s:
	if e != -2 {
		goto u
	}
	o = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
i:
	Fn189(m, b+88)
	a = m.M
	goto l
t:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto n
	}
	z = b + 120
	Fn2181(m, z, l2)
	a = m.M
	A = b + 8
	Fn2182(m, A, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2147483704
	base.MemoryCopy(m, p, A, int32(72))
	B = p
	goto e
u:
	n = m.Env.PyBytes_FromStringAndSize(m, d, j)
	a = m.M
	if n == 0 {
		goto o
	}
	if e < 1 {
		o = n
		goto f
	}
	m.Env.Free(m, d)
	a = m.M
	o = n
	goto f
r:
	l = m.Env.Malloc(m, int32(72))
	a = m.M
	if l == 0 {
		goto p
	}
	x = b + 120
	Fn2181(m, x, l2)
	a = m.M
	y = b + 8
	Fn2182(m, y, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2147483703
	base.MemoryCopy(m, l, y, int32(72))
	B = l
	goto e
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, f, E, k, g, l, n, o, p, q, h, c, r, F, G int32
	var H, s, I, t, d, J, u, K, v, i, w, j, x, e, y, L int32
	var N, O, P, Q, z, A, B, C int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	D = m.G0
	b = D - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != 8 {
		goto c
	}
	Fn2196(m, b, f+16, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
a:
	m.G0 = b + 80
	return
c:
	Fn1871(m, b, f+8, l2, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
d:
	if g != 0 {
		h = g
		goto b
	}
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		h = o
		goto b
	}
	q = m.G15
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	h = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if G&4 != 0 {
		goto f
	}
	H = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < s {
		goto g
	}
	I = m.G16
	*(*int32)(unsafe.Add(a, uint32(I))) = s + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
h:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto i
	}
	J = m.G16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(u)
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K + 526372
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ag
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if 0 < Q {
		goto k
	}
	Fn224(m, c)
	a = m.M
	goto a
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != 3 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if 0 < N {
		goto l
	}
	Fn224(m, c)
	a = m.M
	goto a
m:
	Fn586(m, b+48, v, 3)
	a = m.M
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, X, b, Y, x, Z, aa, ab, y, ac, ad, ae, af, d, o, z int32
	var A, p, e, j, B, C, D, ag, ah, ai, aj, ak, al, am, an, k int32
	var E, F, ao, c, q, G, r, H, ap, I, s, t, aq, ar, as, at int32
	var au, u, v, J, av, aw, K, L, N, O, P, ax, w, ay, l, az int32
	var Q, R, S, T, U, V, W, f, g, h, i int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX int64
	n = 0
	X = m.G0
	b = X - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aC
	if l2 != 0 {
		goto e
	}
	f = 0
	g = n
	h = 4
	i = -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 112
	return
e:
	Fn2371(m, b+72, b+4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == -1 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = Z
	U = ab
	V = aa
	W = x
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	f = T
	g = U
	h = V
	i = W
	goto a
f:
	Fn2185(m, b+72, l1)
	a = m.M
	y = 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == y {
		aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
		ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
		ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
		T = ad
		U = n
		V = ae
		W = y
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = m.Env.Malloc(m, int32(16))
	a = m.M
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	z = 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if l2 != o {
		goto i
	}
	f = o
	g = z
	h = d
	i = -1
	goto a
c:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = 0
j:
	ay = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(P+w)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	if 0 < az {
		goto k
	}
	Fn224(m, l)
	a = m.M
b:
	S = w + 4
	if e<<2 != S {
		w = S
		goto j
	}
	if ax == 0 {
		goto l
	}
	m.Env.Free(m, P)
	a = m.M
l:
	f = O
	g = K
	h = L
	i = N
	goto a
h:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = 4
	p = A
	e = 1
	j = l1 + 16
	B = l2<<(uint(A)%32) + -16
	C = d
m:
	Fn2371(m, b+72, b+4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == -1 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = ai
	L = ah
	N = D
	O = ag
	goto c
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = v
	g = aw
	h = av
	i = -1
	goto a
n:
	Fn2185(m, b+72, j)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 1 {
		aM = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
		ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
		al = *(*int32)(unsafe.Add(a, uint32(b)+80))
		K = j
		L = al
		N = 1
		O = ak
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e != an {
		u = C
		goto d
	}
	k = b + 36
	E = 1
	F = 4
	ao = m.G0
	c = ao - 16
	m.G0 = c
	q = E + e
	if uint32(E) <= uint32(q) {
		goto p
	}
	G = 0
	Fn257(m, G, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(u+p))) = am
	v = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	J = B + -16
	if J != 0 {
		p = p + 4
		e = v
		j = j + 16
		B = J
		C = u
		goto m
	}
	goto o
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = au
	goto d
p:
	r = 4
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = H << 1
	if uint32(q) < uint32(I) {
		goto r
	}
	s = q
s:
	if uint32(s) < uint32(r) {
		goto t
	}
	t = s
u:
	Fn259(m, c+r, H, ap, t, F, F)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq != 1 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	s = I
	goto s
t:
	t = r
	goto u
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = at
	m.G0 = c + 16
	goto q
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
}
func Fn2267(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, P, n, u, Q, R, S, o, v, f, T, U, w, x, p int32
	var g, V, W, y, z, h, X, Y, Z, aa, ab, A, ac, ad, i, ae int32
	var af, j, B, ag, C, c, ah, k, ai, aj, ak, q, l, D, al, e int32
	var am, E, an, ao, ap, aq, r, ar, F, s, G, t, as, d, H, I int32
	var at, J, K, L, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, N int64
	O = m.G0
	b = O - 112
	m.G0 = b
	P = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if n <= -1 {
		goto f
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0]))) = n + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[5]))))
	if Q == 0 {
		goto g
	}
	Fn186(m)
	a = m.M
g:
	R = m.G2
	S = Fn512(m, l0, R+311)
	a = m.M
	if S != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto i
	}
	v = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	if o != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	if 0 < U {
		goto l
	}
	Fn224(m, f)
	a = m.M
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == p {
		goto b
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	if 0 < W {
		goto m
	}
	Fn224(m, g)
	a = m.M
b:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	K = p
n:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0]))) = au + -1
	m.G0 = b + 112
	return K
o:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	t = m.G1
	as = m.G0
	d = as - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	H = m.G2
	N = 32
	I = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(H+28)<<(uint(N)%64) | base.I64_extend_i32_u(d+I)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(H+I)<<(uint(N)%64) | base.I64_extend_i32_u(d)
	at = m.G1
	Fn217(m, at+3518, d+16, t+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G0
	r = aq - 16
	m.G0 = r
	if n != -1 {
		goto q
	}
	ar = m.G2
	F = 8
	s = m.G1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(ar+F)<<32 | base.I64_extend_i32_u(s+525684)
	Fn217(m, s+3861, r+F, s+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = -1
	goto n
r:
	ao = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn190(m, q, ao, ap)
	a = m.M
	goto c
s:
	D = m.G1
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 205095
	am = m.G2
	E = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(am+E)<<32 | base.I64_extend_i32_u(e)
	an = m.G1
	Fn217(m, an+3861, e+E, D+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if q != 0 {
		goto r
	}
	m.Env.PyErr_SetRaisedException(m, l)
	a = m.M
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai != 1 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q = ak
	l = aj
	goto d
t:
	j = b + 8
	B = 0
	ag = m.G0
	C = 48
	c = ag - C
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(B)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ah)
	Fn3039(m, c+36, c+47)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	m.G0 = c + C
	k = b + 48
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aE
	goto e
u:
	Fn189(m, b+48)
	a = m.M
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	ac = Fn436(m, b, A+206342, 16)
	a = m.M
	if ac != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	av = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	i = m.Env.Malloc(m, int32(12))
	a = m.M
	if i == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ae
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(i))) = aw
	af = m.G1
	q = i
	l = af + 526028
	goto d
h:
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto u
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	if Z == 2 {
		goto v
	}
	Fn187(m, b+111)
	a = m.M
v:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	if Y != ab {
		goto t
	}
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = o
	goto j
l:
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
m:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
q:
	G = m.G1
	Fn217(m, G+205296, 125, G+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, e, u, d, J, o, f, K, L, N, O, P, g, v int32
	var Q, w, c, R, h, S, T, x, p, y, i, q, z, r, s, A int32
	var U, V, W, X, t, j, B, Y, C, Z, aa, ab, D, E, k, l int32
	var n, ac, F, G int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at int64
	H = m.G0
	b = H - 160
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if I != 1 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if e == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 1073741824 {
		p = e
		y = u
		goto d
	}
	i = e
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
k:
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if r != 0 {
		goto l
	}
	t = 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if j == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+13)))
	C = m.Env.PyUnicode_FromStringAndSize(m, l3, l4)
	a = m.M
	if C == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b, Z, b+40)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa == 0 {
		goto g
	}
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn2349(m, b+72, b+40, l3, l4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	l = b + 80
	aq = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
b:
	m.G0 = b + 160
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn1889(m, l0, ac+8, b+40, l5)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto g
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o != 0 {
		goto o
	}
	k = b + 120
	ah = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	goto n
p:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X
	goto e
r:
	V = m.G1
	W = m.G1
	Fn217(m, W+206009, 145, V+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn189(m, b+120)
	a = m.M
	goto c
t:
	U = m.G1
	Fn167(m, U+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	i = p
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto u
	}
	i = 0
	goto a
i:
	d = m.Env.PyUnicode_FromStringAndSize(m, l3, l4)
	a = m.M
	if d == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = m.Env.PyObject_CallOneArg(m, J, d)
	a = m.M
	if o != 0 {
		goto c
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto s
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	if N == 2 {
		goto v
	}
	Fn187(m, b+159)
	a = m.M
v:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if L == P {
		goto p
	}
	g = b + 120
	v = 0
	Q = m.G0
	w = 48
	c = Q - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(R)
	Fn3039(m, c+36, c+47)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	m.G0 = c + w
	goto c
u:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	if T <= 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		i = h
		goto a
	}
	p = h
	y = x
	goto d
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A < 1073741824 {
		goto q
	}
	t = s
	goto e
m:
	ab = m.G1
	Fn167(m, ab+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, o, p, e, f, A, L, B, C, g, N, O, P, Q int32
	var R, h, D, S, E, c, T, i, U, q, V, r, W, s, t, F int32
	var u, v, w, G, X, x, y, j, z, d, k, l, n, H, I int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	J = m.G0
	b = J - 96
	m.G0 = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	Fn2351(m, b+8, l2, l3, K)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == -1 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
a:
	m.G0 = b + 96
	return
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch L {
	default:
	case 1:
		goto i
	case 2:
		B = o
		goto c
	}
d:
	if f != -2 {
		q = p
		goto e
	}
	C = m.Env.PyObject_Size(m, e)
	a = m.M
	if -1 < C {
		q = C
		goto e
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto j
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	if P == 2 {
		goto k
	}
	Fn187(m, b+95)
	a = m.M
k:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if O == R {
		goto l
	}
	h = b + 56
	D = 0
	S = m.G0
	E = 48
	c = S - E
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(D)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(T)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ae
	m.G0 = c + E
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 56
	af = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = am
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
n:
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
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(B)
	goto d
i:
	if o&255 != 0 {
		goto d
	}
	B = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if f == -2 {
		goto n
	}
	if f < 1 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
f:
	if l3 == 0 {
		d = x
		k = y
		l = j
		n = z
		goto b
	}
	base.MemoryCopy(m, j, l2, l3)
	d = x
	k = y
	l = j
	n = z
	goto b
o:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = m.G1
	Fn167(m, X+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) < uint32(r) {
		goto t
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(s) < uint32(q) {
		goto v
	}
u:
	if f != -2 {
		goto w
	}
	v = e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto a
j:
	Fn189(m, b+56)
	a = m.M
	goto m
v:
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto o
	}
	if l3 != 0 {
		goto x
	}
	d = w
	k = -2147483592
	l = 1
	n = s
	goto b
w:
	u = m.Env.PyBytes_FromStringAndSize(m, e, p)
	a = m.M
	if u == 0 {
		goto p
	}
	if f < 1 {
		v = u
		goto g
	}
	m.Env.Free(m, e)
	a = m.M
	v = u
	goto g
t:
	t = m.Env.Malloc(m, int32(72))
	a = m.M
	if t == 0 {
		goto r
	}
	if l3 == 0 {
		d = t
		k = -2147483593
		l = 1
		n = r
		goto b
	}
	F = m.Env.Malloc(m, l3)
	a = m.M
	if F == 0 {
		goto q
	}
	x = t
	y = -2147483593
	j = F
	z = r
	goto f
x:
	G = m.Env.Malloc(m, l3)
	a = m.M
	if G != 0 {
		x = w
		y = -2147483592
		j = G
		z = s
		goto f
	}
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, f, E, k, g, l, n, o, p, q, h, c, r, F, G int32
	var H, s, I, t, d, J, u, K, v, i, w, j, x, e, y, L int32
	var N, O, P, Q, z, A, B, C int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	D = m.G0
	b = D - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != 8 {
		goto c
	}
	Fn2343(m, b, f+16, l2, l3, l4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
a:
	m.G0 = b + 80
	return
c:
	Fn2214(m, b, f+8, l2, l3, l4)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
d:
	if g != 0 {
		h = g
		goto b
	}
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		h = o
		goto b
	}
	q = m.G15
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	h = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if G&4 != 0 {
		goto f
	}
	H = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < s {
		goto g
	}
	I = m.G16
	*(*int32)(unsafe.Add(a, uint32(I))) = s + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
h:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto i
	}
	J = m.G16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(u)
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K + 526372
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ag
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if 0 < Q {
		goto k
	}
	Fn224(m, c)
	a = m.M
	goto a
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != 3 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if 0 < N {
		goto l
	}
	Fn224(m, c)
	a = m.M
	goto a
m:
	Fn586(m, b+48, v, 3)
	a = m.M
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2401(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, b, p, n, N, O, P, q, Q, e, j, R, S, T, U, V int32
	var k, r, W, s, c, X, Y, Z, aa, t, ab, u, v, ac, w, ad int32
	var x, ae, y, z, A, h, af, f, ag, g, o, B, ah, ai, aj, C int32
	var D, d, E, F, l, G, H, I, J, K, i int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	L = m.G0
	b = L - 112
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
f:
	n = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if N != 2 {
		goto g
	}
	q = n + 503756
h:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	e = m.Env.PyObject_GetAttr(m, l0, Q)
	a = m.M
	if e != 0 {
		goto i
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto j
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	if T == 2 {
		goto k
	}
	Fn187(m, b+111)
	a = m.M
k:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	if S == V {
		goto l
	}
	k = b + 72
	r = 0
	W = m.G0
	s = 48
	c = W - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ao
	m.G0 = c + s
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = b + 72
	at = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn437(m, b+8)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < G {
		i = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = 0
	if H != 0 {
		i = I
		goto b
	}
	J = l0
	K = I
n:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	i = K
b:
	m.G0 = b + 112
	return i
g:
	O = m.G1
	P = Fn272(m, O+503752, b+52)
	a = m.M
	q = P
	goto h
l:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+72)
	a = m.M
	goto m
i:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if Z&16 != 0 {
		goto o
	}
	aa = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < t {
		goto p
	}
	ab = m.G6
	*(*int32)(unsafe.Add(a, uint32(ab))) = t + 1
p:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	ac = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < w {
		goto c
	}
	ad = m.G6
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	if x != 0 {
		goto c
	}
	ae = m.G6
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
e:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	h = m.Env.PyUnicode_AsUTF8AndSize(m, e, b+52)
	a = m.M
	if h == A {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch af + -8 {
	case 0:
		goto r
	default:
		d = 1
	case 3:
		goto s
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		i = d
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		i = d
		goto b
	}
	J = e
	K = d
	goto n
q:
	Fn239(m, b+16)
	a = m.M
	f = 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 0 {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 0 {
		goto u
	}
	m.T0[B].(func(*base.Module, int32))(m, o)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah == 0 {
		d = f
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	d = f
	goto a
s:
	ar = *(*int64)(unsafe.Add(a, uint32(h)))
	as = *(*int64)(unsafe.Add(a, uint32(h+3)))
	d = base.B2i32(ar^7598807758542761827|(as^8317708060514805100) != 0)
	goto a
r:
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	if ap == 8317701510555858274 {
		d = 0
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(h)))
	d = base.B2i32(aq != 7308613718931431780)
	goto a
t:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[0])))
	if !(0 < aj) {
		Fn224(m, g)
		a = m.M
		d = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		d = f
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = f
	goto a
}
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, t, K, n, d, L, N, O, P, Q, e, u, R int32
	var v, c, S, f, w, g, T, U, x, o, y, h, p, z, q, r int32
	var A, V, W, X, s, i, B, Y, C, Z, aa, D, E, j, k, l int32
	var F, G int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar int64
	H = m.G0
	b = H - 160
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if J != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = m.Env.PyObject_CallOneArg(m, K, l2)
	a = m.M
	if n != 0 {
		goto d
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto k
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	if O == 2 {
		goto l
	}
	Fn187(m, b+159)
	a = m.M
l:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	if N == Q {
		goto m
	}
	e = b + 120
	u = 0
	R = m.G0
	v = 48
	c = R - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(u)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(S)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
	m.G0 = c + v
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
e:
	if n != 0 {
		goto n
	}
	j = b + 120
	af = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn2039(m, b+72, b+40, l2)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	k = b + 80
	ao = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
a:
	m.G0 = b + 160
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1889(m, l0, I+8, b+40, l3)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto f
b:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if i == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
g:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b, Z, b+40)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa == 0 {
		goto f
	}
	goto o
m:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	s = X
	goto b
r:
	V = m.G1
	W = m.G1
	Fn217(m, W+206009, 145, V+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+120)
	a = m.M
	goto d
i:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if f == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w < 1073741824 {
		o = f
		y = w
		goto h
	}
	h = f
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
t:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q != 0 {
		goto u
	}
	s = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	h = o
	goto c
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		h = 0
		goto c
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	if U <= 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		h = g
		goto c
	}
	o = g
	y = x
	goto h
u:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A < 1073741824 {
		goto q
	}
	s = r
	goto b
}
func Fn2523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, f, E, k, g, l, n, o, p, q, h, c, r, F, G int32
	var H, s, I, t, d, J, u, K, v, i, w, j, x, e, y, L int32
	var N, O, P, Q, z, A, B, C int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	D = m.G0
	b = D - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != 8 {
		goto c
	}
	Fn2524(m, b, f+16, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
a:
	m.G0 = b + 80
	return
c:
	Fn1874(m, b, f+8, l2, l3)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
d:
	if g != 0 {
		h = g
		goto b
	}
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		h = o
		goto b
	}
	q = m.G15
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	h = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if G&4 != 0 {
		goto f
	}
	H = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < s {
		goto g
	}
	I = m.G16
	*(*int32)(unsafe.Add(a, uint32(I))) = s + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
h:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto i
	}
	J = m.G16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(u)
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K + 526372
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ag
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if 0 < Q {
		goto k
	}
	Fn224(m, c)
	a = m.M
	goto a
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != 3 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
o:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if 0 < N {
		goto l
	}
	Fn224(m, c)
	a = m.M
	goto a
m:
	Fn586(m, b+48, v, 3)
	a = m.M
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, Q, q, x, R, S, T, f, y, c, r, j, s, t, k int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, e, ah, l int32
	var i, g, n, o, ai, z, aj, ak, al, am, A, B, C, D, E, F int32
	var an, ao, ap, G, u, p, H, aq, h, ar, I, as, at, au, J, K int32
	var av, aw, v, ax, L, w, N, O, ay, d, az int32
	var aA, aB int64
	P = m.G0
	b = P - 144
	m.G0 = b
	Q = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if q <= -1 {
		goto e
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[5]))))
	if R == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	S = m.G1
	Fn249(m, b+8, S+497224, l1, l2, l3, b+4, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if c != 0 {
		goto j
	}
	s = l3
	t = 1
b:
	k = 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+38)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if ag == k {
		goto k
	}
	i = 0
	g = s
	n = 0
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*uint16)(unsafe.Add(a, uint32(b)+38)) = uint16(af)
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	o = l0 + 60
	aA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aB
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(i)
	Fn2088(m, b+104, b+8)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z != 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	A = o
	B = al
	C = ak
	D = aj
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if z != 0 {
		G = B
		u = C
		p = D
		goto d
	}
	J = A
n:
	K = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0]))) = av + -1
	m.G0 = b + 144
	return J
o:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	O = m.G1
	ay = m.G0
	d = ay - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O + 202213
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O + 523636
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G0
	v = aw - 16
	m.G0 = v
	if q != -1 {
		goto q
	}
	ax = m.G2
	L = 8
	w = m.G1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(ax+L)<<32 | base.I64_extend_i32_u(w+525684)
	Fn217(m, w+3861, v+L, w+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if G != 1 {
		goto r
	}
	if u != 0 {
		goto s
	}
	m.Env.PyErr_SetRaisedException(m, p)
	a = m.M
t:
	J = 0
	goto n
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = ap
	u = ao
	p = an
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j = m.Env.Malloc(m, c)
	a = m.M
	if j == 0 {
		goto p
	}
	if c == 0 {
		s = r
		t = j
		goto b
	}
	base.MemoryCopy(m, j, r, c)
	s = r
	t = j
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if e == 0 {
		i = k
		g = 0
		n = 1
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	l = m.Env.Malloc(m, e)
	a = m.M
	if l == 0 {
		goto o
	}
	if e == 0 {
		i = k
		g = e
		n = l
		goto a
	}
	base.MemoryCopy(m, l, ah, e)
	i = k
	g = e
	n = l
	goto a
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	A = am
	B = i
	C = g
	D = c
	goto m
s:
	at = *(*int32)(unsafe.Add(a, uint32(p+4)))
	au = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Fn190(m, u, at, au)
	a = m.M
	goto t
r:
	H = m.G1
	aq = m.G0
	h = aq - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 205095
	ar = m.G2
	I = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(ar+I)<<32 | base.I64_extend_i32_u(h)
	as = m.G1
	Fn217(m, as+3861, h+I, H+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = m.G1
	Fn217(m, N+205296, 125, N+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, b, aH, i, Q, o, aI, f, R, p, q, aJ, aK, aL, d, j int32
	var r, k, S, T, aM, U, V, s, W, X, Y, Z, aa, aN, aO, ab int32
	var t, g, ac, aP, ad, ae, af, aQ, u, v, ag, aR, aS, w, ah, aT int32
	var x, y, aU, aV, z, ai, aj, aW, aX, A, B, aY, aZ, C, ak, al int32
	var a0, a1, a2, a3, a4, a5, am, a6, e, l, D, n, an, ao, a7, ap int32
	var aq, E, ar, as, at, au, av, a8, a9, aw, F, h, ax, ba, ay, az int32
	var aA, bb, G, H, aB, bc, bd, I, aC, be, J, K, bf, bg, L, aD int32
	var bh, bi, N, O, bj, bk, P, aE, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, c int32
	var aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aI = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aH+208620, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aI != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aJ = m.G1
	aK = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aJ+75101, q)
	a = m.M
	if aK != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aL = m.G0
	d = aL - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	aM = m.G1
	U = aM + 489720
	V = 10000
	s = base.I32_div_u_s(k, V)
	W = k - s*V
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	aa = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(U+Z<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(U+(W-Z*Y)&X<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aO)
	ab = r + T
	if 9999999 < uint32(k) {
		r = ab
		k = s
		goto i
	}
	t = ab
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	ag = v + -1
	aR = m.G1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+489720+u<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ag))) = uint8(aS)
	w = ag
m:
	ah = 1
	aT = Fn786(m, l1, ah, ah, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aT == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, bs+209096, 1)
	a = m.M
	c = bw
	goto a
e:
	a2 = m.G1
	a3 = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, a2+75102, 2)
	a = m.M
	if a3 != 0 {
		c = R
		goto a
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + 521756
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	am = base.I32_wrap_i64(aF)
	if am&33554432 != 0 {
		goto n
	}
	if am&67108864 != 0 {
		goto o
	}
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	an = e + 6 + D
	ao = -4
	a7 = m.G1
	ap = a7 + 489720
	aq = 10000
	E = base.I32_div_u_s(n, aq)
	ar = n - E*aq
	as = 65535
	at = 100
	au = base.I32_div_u_s(ar&as, at)
	av = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+au<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+ao))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+(ar-au*at)&as<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+-2))) = uint16(a9)
	aw = D + ao
	if 9999999 < uint32(n) {
		D = aw
		n = E
		goto q
	}
	F = aw
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	aB = H + -1
	bc = m.G1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+489720+G<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aB))) = uint8(bd)
	I = aB
u:
	aC = 1
	be = Fn786(m, b+24, aC, aC, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if be == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aY = m.G1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85823+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aZ)
	C = B + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		A = ak
		B = C
		goto v
	}
	al = 1
	a0 = m.G1
	a1 = Fn786(m, l1, al, a0+476257, 2, b+24+C+-1, 9-C)
	a = m.M
	if a1 == 0 {
		goto b
	}
	c = al
	goto a
f:
	x = f
	y = 9
w:
	aU = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+477012+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aV)
	z = y + -1
	ai = int32(uint32(x) >> 4)
	if ai != 0 {
		x = ai
		y = z
		goto w
	}
	aj = 1
	aW = m.G1
	aX = Fn786(m, l1, aj, aW+476257, 2, b+24+z+-1, 9-z)
	a = m.M
	if aX == 0 {
		goto b
	}
	c = aj
	goto a
j:
	ac = t + -2
	aP = m.G1
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(g&ad, ae)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+489720+(g-af*ae)&ad<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ac))) = uint16(aQ)
	u = af
	v = ac
	goto k
c:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn+75099, 2)
	a = m.M
	if br != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	bj = m.G1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+85823+N&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(bk)
	P = O + -1
	aE = int32(uint32(N) >> 4)
	if aE != 0 {
		N = aE
		O = P
		goto x
	}
	bl = m.G1
	bm = Fn786(m, b+24, 1, bl+476257, 2, b+40+P+-1, 9-P)
	a = m.M
	if bm == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	bf = m.G1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+477012+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(bg)
	L = K + -1
	aD = int32(uint32(J) >> 4)
	if aD != 0 {
		J = aD
		K = L
		goto y
	}
	bh = m.G1
	bi = Fn786(m, b+24, 1, bh+476257, 2, b+40+L+-1, 9-L)
	a = m.M
	if bi != 0 {
		goto d
	}
	goto c
r:
	ax = F + -2
	ba = m.G1
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(h&ay, az)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+489720+(h-aA*az)&ay<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+ax))) = uint16(bb)
	G = aA
	H = ax
	goto s
}
func Fn2723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, j, d, k, g, x, y, l, z, A, n, B, C, h int32
	var D, E, o, p, F, G, i, q, r, H, I, J, K, s, t, e int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var f, ac, ad, ae, af, ag, ah, ai, u, aj, ak, al, am, an, ao, ap int32
	var aq, ar, c int32
	var as int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = m.G1
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, w+68892, 12)
	a = m.M
	if x != 0 {
		c = j
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if y&128 != 0 {
		goto f
	}
	l = 1
	z = m.G1
	A = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, z+75101, l)
	a = m.M
	if A != 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = m.G1
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, n+209604, 15)
	a = m.M
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = 1
	D = m.G2
	E = Fn302(m, b+20, n+209619, 9, b+4, D+258)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if p != h {
		goto g
	}
	if o&1 == 0 {
		goto h
	}
g:
	if p != 0 {
		c = h
		goto a
	}
	if o&1 == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
b:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+209096, 1)
	a = m.M
	c = ar
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if ac&128 != 0 {
		goto i
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, ad+75274, 2)
	a = m.M
	if ah == 0 {
		goto b
	}
	c = 1
	goto a
f:
	F = m.G1
	G = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, F+75102, 2)
	a = m.M
	if G != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	i = m.G1
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 521756
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	r = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	H = Fn838(m, r, i+209604, 15)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(H)
	J = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	K = Fn302(m, b+40, i+209619, 9, b+36, J+258)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if t != q {
		goto d
	}
	if s&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if L&128 != 0 {
		goto j
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+75274, 2)
	a = m.M
	if R != 0 {
		goto c
	}
e:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+75099, 2)
	a = m.M
	if ab == 0 {
		goto b
	}
	c = 1
	goto a
j:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+208578, 1)
	a = m.M
	if W != 0 {
		goto c
	}
	goto e
d:
	if t != 0 {
		goto c
	}
	if s&1 == 0 {
		goto e
	}
	goto c
i:
	ai = m.G1
	u = 1
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+208578, u)
	a = m.M
	if am != 0 {
		c = u
		goto a
	}
	goto b
	goto b
}
func Fn2825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, B, C, D, E, e, F, l, G, H, j, I, J int32
	var K, k, n, o, L, N, O, p, c, P, g, q, Q, r, s, t int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var u, ah, ai, aj, ak, al, h, am, an, ao, ap, aq, ar, as, at, d int32
	var au, v, w, x, f, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var i int32
	var aG int64
	_, _ = H, K
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+476576, 5)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 2147483649 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0 - e
	F = m.G2
	l = 8
	G = m.G1
	H = Fn302(m, b+l, G+86615, l, b+16, F+256)
	a = m.M
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	x = v | w
	if v != 1 {
		i = x
		goto b
	}
	if w&1 != 0 {
		i = x
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if av&128 != 0 {
		goto e
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+75274, 2)
	a = m.M
	i = aA
b:
	m.G0 = b + 32
	return i & 1
d:
	j = e + -65536
	if !(uint32(j) < 3) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		I = m.G2
		J = m.G1
		K = Fn302(m, b+8, J+86647, 12, b+16, I+256)
		a = m.M
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	k = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(k+603116+j<<2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k+491540+j))))
	L = m.G2
	N = Fn302(m, b+8, k+86623, 13, b+16, L+256)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if O != 0 {
		d = 1
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if P&128 != 0 {
		goto f
	}
	g = 1
	q = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = p & g
	if r != 0 {
		goto g
	}
	s = q + 75093
h:
	if r != 0 {
		goto i
	}
	t = 3
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, s, t)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+86636, 11)
	a = m.M
	if Y != 0 {
		d = g
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, Z+209296, 2)
	a = m.M
	if ad != 0 {
		d = g
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = Fn783(m, n, o, ae, af)
	a = m.M
	d = ag
a:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	goto c
f:
	u = 1
	if p&u != 0 {
		goto k
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+75096, 3)
	a = m.M
	if al != 0 {
		d = u
		goto a
	}
k:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(h)
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	an = Fn838(m, b+16, am+86636, 11)
	a = m.M
	if an != 0 {
		d = h
		goto a
	}
	ao = m.G1
	ap = Fn838(m, b+16, ao+209296, 2)
	a = m.M
	if ap != 0 {
		d = h
		goto a
	}
	aq = m.G1
	ar = Fn783(m, n, o, b+16, aq+521756)
	a = m.M
	if ar != 0 {
		d = h
		goto a
	}
	as = m.G1
	at = Fn838(m, b+16, as+75099, 2)
	a = m.M
	d = at
	goto a
g:
	s = q + 208540
	goto h
i:
	t = 2
	goto j
e:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+208578, 1)
	a = m.M
	i = aF
	goto b
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, E, bp, aa, F, bq, ab, ac, br, ad, h, ae, G, d, b, af int32
	var e, bs, ag, i, j, bt, k, H, ah, l, I, n, bu, ai, bv, aj int32
	var bw, ak, al, J, o, K, L, bx, am, N, by, an, ao, bz, ap, p int32
	var aq, O, f, c, ar, g, bA, as, q, r, bB, s, P, at, t, Q int32
	var au, u, bC, av, bD, aw, bE, ax, ay, R, az, S, T, bF, aA, aB int32
	var v, w, bG, aC, aD, aE, aF, aG, aH, aI, U, V, bH, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, x, y, bI, aR, aS, aT, aU, aV, aW, aX, W int32
	var X, bJ, aY, aZ, a0, a1, a2, a3, a4, a5, z, A, bK, a6, a7, a8 int32
	var a9, ba, bb, bc, Y, Z, bL, bd, be, bf, bg, bh, bi, bj, bk, B int32
	var C, bM, bl, bm, bn, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _ = bp, bs, bt, bu, bx, bA, bB, bC, bG, bI, bK, bM
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	bp = base.B2i32(uint32(D) < uint32(E))
	if uint32(D) < uint32(E) {
		goto a
	}
	aa = 12
b:
	F = l0 + aa
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = 24
	ac = int32(uint32(bq) >> (uint(ab) % 32))
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = int32(uint32(br) >> (uint(ab) % 32))
	h = l0 + base.B2i32(uint32(ad) <= uint32(ac))<<2
	if uint32(D) < uint32(E) {
		goto c
	}
	ae = 8
d:
	G = l0 + ae
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	b = 24
	af = l0 + base.B2i32(uint32(ac) < uint32(ad))<<2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	bs = base.B2i32(uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))))
	if uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))) {
		goto e
	}
	ag = G
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	bt = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto g
	}
	k = ag
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if uint32(i) < uint32(j) {
		goto i
	}
	ah = h
j:
	if uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))) {
		goto k
	}
	l = ah
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if uint32(int32(uint32(d)>>(uint(b)%32))) < uint32(int32(uint32(e)>>(uint(b)%32))) {
		goto m
	}
	n = e
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	bu = base.B2i32(uint32(H) < uint32(I))
	if uint32(H) < uint32(I) {
		goto o
	}
	ai = l
p:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bv
	if uint32(H) < uint32(I) {
		goto q
	}
	aj = k
r:
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bw
	ak = l2 + 12
	if uint32(i) < uint32(j) {
		goto s
	}
	al = F
t:
	J = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	o = l0 + 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bx = base.B2i32(uint32(K) < uint32(L))
	if uint32(K) < uint32(L) {
		goto u
	}
	am = 12
v:
	N = o + am
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = 24
	ao = int32(uint32(by) >> (uint(an) % 32))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(uint32(bz) >> (uint(an) % 32))
	p = o + base.B2i32(uint32(ap) <= uint32(ao))<<2
	if uint32(K) < uint32(L) {
		goto w
	}
	aq = 8
x:
	O = o + aq
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	c = 24
	ar = o + base.B2i32(uint32(ao) < uint32(ap))<<2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	bA = base.B2i32(uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))))
	if uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))) {
		goto y
	}
	as = O
z:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	bB = base.B2i32(uint32(q) < uint32(r))
	if uint32(q) < uint32(r) {
		goto A
	}
	s = as
B:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if uint32(q) < uint32(r) {
		goto C
	}
	at = p
D:
	if uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))) {
		goto E
	}
	t = at
F:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	au = l2 + 16
	if uint32(int32(uint32(f)>>(uint(c)%32))) < uint32(int32(uint32(g)>>(uint(c)%32))) {
		goto G
	}
	u = g
H:
	*(*int32)(unsafe.Add(a, uint32(au))) = u
	bC = base.B2i32(uint32(P) < uint32(Q))
	if uint32(P) < uint32(Q) {
		goto I
	}
	av = t
J:
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = bD
	if uint32(P) < uint32(Q) {
		goto K
	}
	aw = s
L:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = bE
	ax = l2 + 28
	if uint32(q) < uint32(r) {
		goto M
	}
	ay = N
N:
	R = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	az = 24
	S = int32(uint32(u) >> (uint(az) % 32))
	T = int32(uint32(n) >> (uint(az) % 32))
	bF = base.B2i32(uint32(S) < uint32(T))
	if uint32(S) < uint32(T) {
		goto O
	}
	aA = n
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	aB = 24
	v = int32(uint32(R) >> (uint(aB) % 32))
	w = int32(uint32(J) >> (uint(aB) % 32))
	bG = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto Q
	}
	aC = R
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aC
	aD = 2
	aE = au + bF<<(uint(aD)%32)
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = l2 + base.B2i32(uint32(T) <= uint32(S))<<(uint(aD)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = 24
	U = int32(uint32(aF) >> (uint(aI) % 32))
	V = int32(uint32(aH) >> (uint(aI) % 32))
	bH = base.B2i32(uint32(U) < uint32(V))
	if uint32(U) < uint32(V) {
		goto S
	}
	aJ = aH
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aJ
	if uint32(v) < uint32(w) {
		goto U
	}
	aK = 0
V:
	aL = ak + aK
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(w) <= uint32(v) {
		goto W
	}
	aN = 0
X:
	aO = ax + aN
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = 24
	x = int32(uint32(aP) >> (uint(aQ) % 32))
	y = int32(uint32(aM) >> (uint(aQ) % 32))
	bI = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto Y
	}
	aR = aP
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aR
	aS = 2
	aT = aE + bH<<(uint(aS)%32)
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aG + base.B2i32(uint32(V) <= uint32(U))<<(uint(aS)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 24
	W = int32(uint32(aU) >> (uint(aX) % 32))
	X = int32(uint32(aW) >> (uint(aX) % 32))
	bJ = base.B2i32(uint32(W) < uint32(X))
	if uint32(W) < uint32(X) {
		goto aa
	}
	aY = aW
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	if uint32(x) < uint32(y) {
		goto ac
	}
	aZ = 0
ad:
	a0 = aL + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(y) <= uint32(x) {
		goto ae
	}
	a2 = 0
af:
	a3 = aO + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = 24
	z = int32(uint32(a4) >> (uint(a5) % 32))
	A = int32(uint32(a1) >> (uint(a5) % 32))
	bK = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto ag
	}
	a6 = a4
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	a7 = 2
	a8 = aT + bJ<<(uint(a7)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = aV + base.B2i32(uint32(X) <= uint32(W))<<(uint(a7)%32)
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = 24
	Y = int32(uint32(a9) >> (uint(bc) % 32))
	Z = int32(uint32(bb) >> (uint(bc) % 32))
	bL = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto ai
	}
	bd = bb
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bd
	if uint32(z) < uint32(A) {
		goto ak
	}
	be = 0
al:
	bf = a0 + be
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(A) <= uint32(z) {
		goto am
	}
	bh = 0
an:
	bi = a3 + bh
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = 24
	B = int32(uint32(bj) >> (uint(bk) % 32))
	C = int32(uint32(bg) >> (uint(bk) % 32))
	bM = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto ao
	}
	bl = bj
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bl
	if uint32(B) < uint32(C) {
		goto aq
	}
	bm = 0
ar:
	if ba+base.B2i32(uint32(Z) <= uint32(Y))<<2 != bf+bm+4 {
		goto as
	}
	if uint32(C) <= uint32(B) {
		goto at
	}
	bn = 0
au:
	if a8+bL<<2 == bi+bn+4 {
		goto av
	}
as:
	bo = m.G1
	Fn217(m, bo+83910, 153, bo+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = 8
	goto b
c:
	ae = 12
	goto d
e:
	ag = h
	goto f
g:
	k = F
	goto h
i:
	ah = G
	goto j
k:
	l = af
	goto l
m:
	n = d
	goto n
o:
	ai = k
	goto p
q:
	aj = l
	goto r
s:
	al = h
	goto t
u:
	am = 8
	goto v
w:
	aq = 12
	goto x
y:
	as = p
	goto z
A:
	s = N
	goto B
C:
	at = O
	goto D
E:
	t = ar
	goto F
G:
	u = f
	goto H
I:
	av = s
	goto J
K:
	aw = t
	goto L
M:
	ay = p
	goto N
O:
	aA = u
	goto P
Q:
	aC = J
	goto R
S:
	aJ = aF
	goto T
U:
	aK = -4
	goto V
W:
	aN = -4
	goto X
Y:
	aR = aM
	goto Z
aa:
	aY = aU
	goto ab
ac:
	aZ = -4
	goto ad
ae:
	a2 = -4
	goto af
ag:
	a6 = a1
	goto ah
ai:
	bd = a9
	goto aj
ak:
	be = -4
	goto al
am:
	bh = -4
	goto an
ao:
	bl = bg
	goto ap
av:
	return
aq:
	bm = -4
	goto ar
at:
	bn = -4
	goto au
}
func Fn2937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, h, af, w, x, c, d, y, z, g, A, ag, l, B int32
	var C, ah, i, ai, aj, n, ak, D, al, E, F, G, f, H, am, j int32
	var an, ao, o, ap, aq, I, ar, as, J, at, p, K, k, L, au, av int32
	var N, O, P, q, r, Q, s, R, S, T, aw, t, ax, e, U, V int32
	var ay, az, W, X, u, Y, v, Z, aa, ab int32
	var aA, aB, aC, aD, aE, ac int64
	_ = af
	ad = m.G0
	b = ad - 64
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	af = base.B2i32(8 < uint32(h))
	if 8 < uint32(h) {
		goto e
	}
	w = 36
f:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1+w))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if 8 < uint32(h) {
		goto g
	}
	c = h
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	if c < 0 {
		goto i
	}
	d = m.Env.PyList_New(m, c)
	a = m.M
	if d == 0 {
		goto j
	}
	if c == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 8 < uint32(y) {
		goto l
	}
	if c == 1 {
		n = 0
		goto m
	}
	z = 0
	g = z
	A = z
n:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = 8
	B = b + l + g
	C = 4
	ah = *(*int32)(unsafe.Add(a, uint32(B+C)))
	*(*int32)(unsafe.Add(a, uint32(ag+g))) = ah
	i = A + 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(B+l)))
	*(*int32)(unsafe.Add(a, uint32(ai+g+C))) = aj
	if c&2147483646 != i {
		g = g + l
		A = i
		goto n
	}
	if c&1 == 0 {
		goto o
	}
	n = i
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = n << 2
	al = *(*int32)(unsafe.Add(a, uint32(b+8|4+D)))
	*(*int32)(unsafe.Add(a, uint32(ak+D))) = al
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	P = b + 8 | 4
	q = y
p:
	if q == 0 {
		goto a
	}
	r = P
	Q = q
q:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	T = Q + -1
	if T != 0 {
		r = r + 4
		Q = T
		goto q
	}
a:
	m.G0 = b + 64
	return
e:
	w = 4
	goto f
g:
	c = ae
	goto h
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == 0 {
		goto r
	}
	u = W
	Y = X
s:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	ab = Y + -1
	if ab != 0 {
		u = u + 4
		Y = ab
		goto s
	}
r:
	m.Env.Free(m, W)
	a = m.M
	goto a
j:
	az = m.G1
	Fn167(m, az+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aw = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(aw)
	t = m.G1
	ax = m.G0
	e = ax - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 67
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 202073
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t + 523572
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 62
	U = m.G2
	ac = 32
	V = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(U+28)<<(uint(ac)%64) | base.I64_extend_i32_u(e+V)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(U+V)<<(uint(ac)%64) | base.I64_extend_i32_u(e)
	ay = m.G1
	Fn217(m, ay+3518, e+16, t+523780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 8 < uint32(O) {
		goto c
	}
	P = b + 8 | 4
	q = O
	goto p
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = c & 3
	if uint32(c) < 4 {
		K = 0
		goto t
	}
	G = 0
	f = G
	H = G
u:
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = E + f
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(am+f))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = 4
	ap = *(*int32)(unsafe.Add(a, uint32(j+o)))
	*(*int32)(unsafe.Add(a, uint32(ao+f+o))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = 8
	ar = *(*int32)(unsafe.Add(a, uint32(j+I)))
	*(*int32)(unsafe.Add(a, uint32(aq+f+I))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 12
	at = *(*int32)(unsafe.Add(a, uint32(j+J)))
	*(*int32)(unsafe.Add(a, uint32(as+f+J))) = at
	p = H + o
	if c&2147483644 != p {
		f = f + 16
		H = p
		goto u
	}
	if F == 0 {
		goto v
	}
	K = p
t:
	k = K << 2
	L = F
w:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(E+k)))
	*(*int32)(unsafe.Add(a, uint32(au+k))) = av
	N = L + -1
	if N != 0 {
		k = k + 4
		L = N
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	goto c
}
func Fn2998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, e, f, h, T, i, j, s, t, u, c, d, H, g, v int32
	var w, I, k, l, x, J, K, L, n, o, y, z, A, B, N, O int32
	var P, C, D, E, F, U, V, W, X, Q, R, p, Y, q, r, G int32
	var Z, aa, ab, ac int64
	S = m.G0
	b = S - 32
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if f != 1 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto j
	}
	s = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
a:
	m.G0 = b + 32
	return
i:
	switch e {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	if f != 0 {
		goto c
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn3013(m, b+8, U, V, W, X)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	if Q != 0 {
		goto n
	}
	R = 1
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(R)
	goto a
p:
	Fn194(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = h << 2
	j = m.Env.Malloc(m, i)
	a = m.M
	if j == 0 {
		goto p
	}
	if i == 0 {
		s = j
		goto b
	}
	base.MemoryCopy(m, j, T, i)
	s = j
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto q
	}
	G = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	goto a
r:
	Fn194(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c == d {
		goto t
	}
	I = base.B2i32(uint32(d) < uint32(c)) - base.B2i32(uint32(c) < uint32(d))
u:
	switch I & 255 {
	case 0:
		goto e
	case 1:
		goto v
	default:
	}
	if d != 0 {
		goto w
	}
	x = 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3007(m, b+20, u, c)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	if J != 0 {
		goto x
	}
	K = 1
y:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(K)
	goto a
l:
	if f != 0 {
		goto m
	}
	goto c
v:
	if c != 0 {
		goto z
	}
	y = 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3007(m, b+20, t, d)
	a = m.M
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == z {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto B
	}
	O = 1
C:
	C = B
	D = O
	E = N
	F = A
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(D)
	goto a
e:
	L = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto a
t:
	H = -4
	g = c << 2
D:
	if g == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+H+g)))
	w = *(*int32)(unsafe.Add(a, uint32(t+H+g)))
	if v == w {
		g = g + -4
		goto D
	}
	I = base.B2i32(uint32(w) < uint32(v)) - base.B2i32(uint32(v) < uint32(w))
	goto u
w:
	k = d << 2
	l = m.Env.Malloc(m, k)
	a = m.M
	if l == 0 {
		goto s
	}
	if k == 0 {
		x = l
		goto f
	}
	base.MemoryCopy(m, l, t, k)
	x = l
	goto f
x:
	K = f
	goto y
z:
	n = c << 2
	o = m.Env.Malloc(m, n)
	a = m.M
	if o == 0 {
		goto r
	}
	if n == 0 {
		y = o
		goto g
	}
	base.MemoryCopy(m, o, u, n)
	y = o
	goto g
A:
	if uint32(B) < 4 {
		C = B
		D = z
		E = 0
		F = A
		goto h
	}
	m.Env.Free(m, A)
	a = m.M
	P = 0
	C = P
	D = z
	E = P
	F = 4
	goto h
B:
	O = e
	goto C
n:
	R = e
	goto o
E:
	Fn194(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = p << 2
	r = m.Env.Malloc(m, q)
	a = m.M
	if r == 0 {
		goto E
	}
	if q == 0 {
		G = r
		goto d
	}
	base.MemoryCopy(m, r, Y, q)
	G = r
	goto d
}
func Fn3000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, f, K, L, c, v, w, N, x, O, P, y, Q, z, i int32
	var R, A, g, j, d, h, B, e, k, l, C, S, D, T, U, V int32
	var E, F, W, X, G, n, o, Y, p, H, I, q, r, s, t, Z int32
	var aa, u, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	J = m.G0
	b = J - 32
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if f != 1 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.Env.Free(m, L)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch c {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	if f == 0 {
		goto d
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == h {
		goto m
	}
	C = base.B2i32(uint32(h) < uint32(d)) - base.B2i32(uint32(d) < uint32(h))
n:
	switch C & 255 {
	case 0:
		goto e
	case 1:
		goto o
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn3007(m, b+16, j, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		goto p
	}
	m.Env.Free(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	if D != 0 {
		goto q
	}
	E = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(E)
	goto a
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, ad)
	a = m.M
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(Z) < 4 {
		u = i
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, aa)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	u = i
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(w) <= uint32(v) {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3006(m, b+4, b+16, x, O)
	a = m.M
	if v != 0 {
		z = x
		goto f
	}
g:
	i = 1
	if c == i {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto u
	}
	A = 1
v:
	u = A
	goto c
k:
	if f == 0 {
		goto l
	}
	goto d
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto b
f:
	m.Env.Free(m, z)
	a = m.M
	goto g
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn3006(m, b+4, b+16, y, Q)
	a = m.M
	if w == 0 {
		goto g
	}
	z = y
	goto f
u:
	A = c
	goto v
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	Fn3007(m, b+16, g, h)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y == 0 {
		goto w
	}
	m.Env.Free(m, g)
	a = m.M
w:
	p = 1
	if c == p {
		goto x
	}
	if G != 0 {
		goto y
	}
	H = 1
z:
	q = o
	r = H
	s = n
	t = G
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(r)
	goto a
e:
	F = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == 0 {
		goto b
	}
	m.Env.Free(m, g)
	a = m.M
	goto b
m:
	B = -4
	e = d << 2
A:
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+B+e)))
	l = *(*int32)(unsafe.Add(a, uint32(g+B+e)))
	if k == l {
		e = e + -4
		goto A
	}
	C = base.B2i32(uint32(l) < uint32(k)) - base.B2i32(uint32(k) < uint32(l))
	goto n
q:
	E = f
	goto r
x:
	if uint32(o) < 4 {
		q = o
		r = p
		s = n
		t = 0
		goto h
	}
	m.Env.Free(m, n)
	a = m.M
	I = 0
	q = I
	r = p
	s = 4
	t = I
	goto h
y:
	H = c
	goto z
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, O, P, Q, R, o, j, S, aW, v, T, U, V, W, aX int32
	var w, X, Y, Z, aa, ab, x, ac, ad, ae, af, ag, aY, y, ah, ai int32
	var z, aj, aZ, ak, al, A, am, an, ao, ap, p, k, aq, a0, B, ar int32
	var as, at, au, a1, C, av, aw, D, ax, E, ay, az, aA, aB, aC, a2 int32
	var F, aD, G, l, aE, a3, a4, f, H, aF, aG, a5, aH, I, aI, J int32
	var a6, a7, a8, a9, ba, bb, n, q, aJ, d, K, aK, aL, r, aM, bc int32
	var aN, aO, bd, s, be, b, bf, bg, bh, bi, bj, bk, bl, aP, bm, e int32
	var bn, h, t, bo, bp, g, L, aQ, bq, aR, N, br, bs, bt, bu, bv int32
	var aS, aT, bw int32
	var u, aU, aV, bx int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(l3) {
		goto g
	}
	if l3 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = 0
	if l3 == 1 {
		ac = O
		ad = O
		goto h
	}
	P = 0
	Q = P
	R = P
	o = l2
	j = i
i:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	v = S + aW
	T = v + Q
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	U = 4
	V = j + U
	W = *(*int32)(unsafe.Add(a, uint32(o+U)))
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	w = W + aX
	X = 1
	Y = w + (base.B2i32(uint32(v) < uint32(S))|base.B2i32(uint32(T) < uint32(v)))&X
	*(*int32)(unsafe.Add(a, uint32(V))) = Y
	Z = base.B2i32(uint32(w) < uint32(W)) | base.B2i32(uint32(Y) < uint32(w))
	aa = Z & X
	ab = 8
	x = R + 2
	if l3&536870910 != x {
		Q = aa
		R = x
		o = o + ab
		j = j + ab
		goto i
	}
	if l3&1 == 0 {
		goto j
	}
	ac = aa
	ad = x
h:
	ae = ad << 2
	af = i + ae
	ag = *(*int32)(unsafe.Add(a, uint32(l2+ae)))
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	y = ag + aY
	ah = y + ac
	*(*int32)(unsafe.Add(a, uint32(af))) = ah
	if uint32(y) < uint32(ag) {
		goto c
	}
	if uint32(ah) < uint32(y) {
		goto c
	}
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	return
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != bo {
		aS = t
		goto d
	}
	bp = m.G0
	g = bp - 16
	m.G0 = g
	L = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = aQ << 1
	if uint32(L) < uint32(aR) {
		goto k
	}
	N = L
l:
	Fn2992(m, g+L, aQ, bq, N)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if br != 1 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bs, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto n
	}
	G = 0
e:
	l = l3 - c
	aE = l << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(a3-c) {
		n = A
		q = c
		goto f
	}
	a4 = m.G0
	f = a4 - 16
	m.G0 = f
	H = l + c
	if uint32(l) <= uint32(H) {
		goto o
	}
	aF = 0
	Fn257(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 == c {
		h = l3
		t = i
		goto b
	}
	ai = 2
	z = l3 << (uint(ai) % 32)
p:
	aj = i + z
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto a
	}
	al = z + 4
	if c<<(uint(ai)%32) != al {
		z = al
		goto p
	}
	h = c
	t = i
	goto b
j:
	if Z == 0 {
		goto a
	}
	goto c
n:
	am = 0
	if c == 1 {
		ay = am
		az = am
		goto q
	}
	an = 0
	ao = an
	ap = an
	p = l2
	k = A
r:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	B = aq + a0
	ar = B + ao
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	as = 4
	at = k + as
	au = *(*int32)(unsafe.Add(a, uint32(p+as)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	C = au + a1
	av = 1
	aw = C + (base.B2i32(uint32(B) < uint32(aq))|base.B2i32(uint32(ar) < uint32(B)))&av
	*(*int32)(unsafe.Add(a, uint32(at))) = aw
	D = (base.B2i32(uint32(C) < uint32(au)) | base.B2i32(uint32(aw) < uint32(C))) & av
	ax = 8
	E = ap + 2
	if c&536870910 != E {
		ao = D
		ap = E
		p = p + ax
		k = k + ax
		goto r
	}
	if c&1 == 0 {
		G = D
		goto e
	}
	ay = D
	az = E
q:
	aA = az << 2
	aB = A + aA
	aC = *(*int32)(unsafe.Add(a, uint32(l2+aA)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	F = aC + a2
	aD = F + ay
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	G = (base.B2i32(uint32(F) < uint32(aC)) | base.B2i32(uint32(aD) < uint32(F))) & 1
	goto e
f:
	if aE == 0 {
		goto s
	}
	aJ = 2
	base.MemoryCopy(m, n+q<<(uint(aJ)%32), l2+c<<(uint(aJ)%32), aE)
s:
	d = q + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	if uint32(d) < uint32(c) {
		goto t
	}
	if d == c {
		goto u
	}
	K = n + c<<2
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = aK + G
	*(*int32)(unsafe.Add(a, uint32(K))) = aL
	if uint32(aK) <= uint32(aL) {
		goto a
	}
	if d-c != 1 {
		goto v
	}
	h = d
	t = n
	goto b
w:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ba
	q = bb
	goto f
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = aG << 1
	if uint32(H) < uint32(aH) {
		goto x
	}
	I = H
y:
	aI = 4
	if uint32(aI) < uint32(I) {
		goto z
	}
	J = aI
A:
	Fn2992(m, f+4, aG, a5, J)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a6 != 1 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	I = aH
	goto y
z:
	J = I
	goto A
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a9
	m.G0 = f + 16
	goto w
u:
	aP = m.G1
	bm = m.G0
	e = bm - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aP + 210882
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aP + 524972
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bd = m.G1
	s = bd + 525116
	be = m.G0
	b = be - 32
	m.G0 = b
	if uint32(d) < uint32(c) {
		goto C
	}
	if uint32(d) < uint32(d) {
		goto D
	}
	bf = m.G2
	u = base.I64_extend_i32_u(bf+32) << 32
	if uint32(c) <= uint32(d) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	bg = m.G1
	Fn217(m, bg+1206, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	r = K + 4
	aM = (q+l3)<<2 - c<<3 + -4
F:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = bc + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto a
	}
	aO = aM + -4
	if aO != 0 {
		r = r + 4
		aM = aO
		goto F
	}
	h = d
	t = n
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	bl = m.G1
	Fn217(m, bl+1881, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	bj = m.G2
	aV = base.I64_extend_i32_u(bj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV | base.I64_extend_i32_u(b+8)
	bk = m.G1
	Fn217(m, bk+1881, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	bh = m.G2
	aU = base.I64_extend_i32_u(bh+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU | base.I64_extend_i32_u(b+8)
	bi = m.G1
	Fn217(m, bi+1824, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h + aT
	*(*int32)(unsafe.Add(a, uint32(aS+h<<2))) = aT
	goto a
G:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = bv
	goto d
k:
	N = aR
	goto l
m:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bu
	m.G0 = g + 16
	goto G
}
func Fn3140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, b, aH, aI, i, Q, o, aJ, f, R, p, q, aK, aL, aM, d int32
	var j, r, k, S, T, aN, U, V, s, W, X, Y, Z, aa, aO, aP int32
	var ab, t, g, ac, aQ, ad, ae, af, aR, u, v, ag, aS, aT, w, ah int32
	var aU, x, y, aV, aW, z, ai, aj, aX, aY, A, B, aZ, a0, C, ak int32
	var al, a1, a2, a3, a4, a5, a6, am, a7, e, l, D, n, an, ao, a8 int32
	var ap, aq, E, ar, as, at, au, av, a9, ba, aw, F, h, ax, bb, ay int32
	var az, aA, bc, G, H, aB, bd, be, I, aC, bf, J, K, bg, bh, L int32
	var aD, bi, bj, N, O, bk, bl, P, aE, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, c int32
	var aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aJ = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aH+209046, 7)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aJ != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aK = m.G1
	aL = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aK+75101, q)
	a = m.M
	if aL != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aM = m.G0
	d = aM - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	aN = m.G1
	U = aN + 489720
	V = 10000
	s = base.I32_div_u_s(k, V)
	W = k - s*V
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	aa = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(U+Z<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(U+(W-Z*Y)&X<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aP)
	ab = r + T
	if 9999999 < uint32(k) {
		r = ab
		k = s
		goto i
	}
	t = ab
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	ag = v + -1
	aS = m.G1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+489720+u<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ag))) = uint8(aT)
	w = ag
m:
	ah = 1
	aU = Fn786(m, l1, ah, ah, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aU == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, bu, bt+209096, 1)
	a = m.M
	c = bx
	goto a
e:
	a3 = m.G1
	a4 = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, a3+75102, 2)
	a = m.M
	if a4 != 0 {
		c = R
		goto a
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6 + 521756
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	am = base.I32_wrap_i64(aF)
	if am&33554432 != 0 {
		goto n
	}
	if am&67108864 != 0 {
		goto o
	}
	a7 = m.G0
	e = a7 - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	an = e + 6 + D
	ao = -4
	a8 = m.G1
	ap = a8 + 489720
	aq = 10000
	E = base.I32_div_u_s(n, aq)
	ar = n - E*aq
	as = 65535
	at = 100
	au = base.I32_div_u_s(ar&as, at)
	av = 1
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+au<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+ao))) = uint16(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ap+(ar-au*at)&as<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+-2))) = uint16(ba)
	aw = D + ao
	if 9999999 < uint32(n) {
		D = aw
		n = E
		goto q
	}
	F = aw
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	aB = H + -1
	bd = m.G1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+489720+G<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aB))) = uint8(be)
	I = aB
u:
	aC = 1
	bf = Fn786(m, b+24, aC, aC, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if bf == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aZ = m.G1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85823+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(a0)
	C = B + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		A = ak
		B = C
		goto v
	}
	al = 1
	a1 = m.G1
	a2 = Fn786(m, l1, al, a1+476257, 2, b+24+C+-1, 9-C)
	a = m.M
	if a2 == 0 {
		goto b
	}
	c = al
	goto a
f:
	x = f
	y = 9
w:
	aV = m.G1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+477012+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aW)
	z = y + -1
	ai = int32(uint32(x) >> 4)
	if ai != 0 {
		x = ai
		y = z
		goto w
	}
	aj = 1
	aX = m.G1
	aY = Fn786(m, l1, aj, aX+476257, 2, b+24+z+-1, 9-z)
	a = m.M
	if aY == 0 {
		goto b
	}
	c = aj
	goto a
j:
	ac = t + -2
	aQ = m.G1
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(g&ad, ae)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+489720+(g-af*ae)&ad<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ac))) = uint16(aR)
	u = af
	v = ac
	goto k
c:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, bp, bo+75099, 2)
	a = m.M
	if bs != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	bk = m.G1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+85823+N&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(bl)
	P = O + -1
	aE = int32(uint32(N) >> 4)
	if aE != 0 {
		N = aE
		O = P
		goto x
	}
	bm = m.G1
	bn = Fn786(m, b+24, 1, bm+476257, 2, b+40+P+-1, 9-P)
	a = m.M
	if bn == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	bg = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+477012+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(bh)
	L = K + -1
	aD = int32(uint32(J) >> 4)
	if aD != 0 {
		J = aD
		K = L
		goto y
	}
	bi = m.G1
	bj = Fn786(m, b+24, 1, bi+476257, 2, b+40+L+-1, 9-L)
	a = m.M
	if bj != 0 {
		goto d
	}
	goto c
r:
	ax = F + -2
	bb = m.G1
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(h&ay, az)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+489720+(h-aA*az)&ay<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+ax))) = uint16(bc)
	G = aA
	H = ax
	goto s
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bI, q, u, aS, N, ah, aT, x, bJ, t, z, l, A, aU, ai, aV int32
	var h, C, aW, aj, i, O, P, Q, aX, bK, bL, ak, bM, bN, al, aY int32
	var aZ, bO, R, am, a0, bP, an, bQ, ao, bR, ap, D, S, bS, a1, E int32
	var bT, bU, T, F, bV, a2, aq, bW, a3, bX, bY, bZ, b0, U, b1, b int32
	var b2, b3, b4, b5, b6, b7, b8, V, b9, W, ca, c, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, a4, v, ck, cl, d, X, cm, r, ar, a5, cn int32
	var as, a6, co, at, a7, cp, au, a8, cq, av, a9, cr, aw, ba, cs, ax int32
	var bb, bc, ct, ay, bd, cu, az, be, cv, bf, bg, cw, cx, G, w, n int32
	var B, bh, aA, bi, j, H, bj, aB, k, Y, Z, aa, bk, cy, cz, aC int32
	var cA, cB, aD, bl, bm, cC, ab, aE, bn, cD, aF, cE, aG, cF, aH, I int32
	var ac, cG, bo, J, cH, cI, ad, K, cJ, bp, aI, cK, bq, cL, cM, cN int32
	var e, ae, cO, s, aJ, br, cP, aK, bs, cQ, aL, bt, cR, aM, bu, cS int32
	var aN, bv, cT, aO, bw, cU, aP, bx, by, cV, aQ, bz, cW, aR, bA, cX int32
	var bB, bC, cY, cZ, L, y int32
	var o, f, af, bD, bE, ag, bF, bG, bH, p, g int64
	bI = m.G0
	q = bI - 16
	m.G0 = q
	if uint32(l1) < uint32(l2) {
		goto u
	}
	u = 0
	if l2 == u {
		w = u
		goto c
	}
	aS = l2 + -4
	if uint32(l2) < uint32(aS) {
		goto v
	}
	N = aS
w:
	ah = l2 + -1
	if uint32(N) < uint32(ah) {
		goto x
	}
	aT = ah
y:
	x = ah
z:
	if uint32(x) <= uint32(N) {
		t = aT
		goto A
	}
	if uint32(l2) <= uint32(x) {
		goto B
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+x))))
	if bJ < -64 {
		x = x + -1
		goto z
	}
	t = x + 0
A:
	if uint32(l2) < uint32(t) {
		goto C
	}
	z = 0
	if l2 == t {
		w = z
		goto c
	}
	l = l0 + t
	A = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if A <= -1 {
		goto D
	}
	d = A & 255
e:
	if 255 < uint32(d) {
		goto E
	}
	X = 1
	if uint32((d+-97)&255) < 26 {
		G = X
		goto f
	}
	if d == 95 {
		G = X
		goto f
	}
	if uint32((d+-48)&255) < 10 {
		G = X
		goto f
	}
	if uint32(d+-65) < 26 {
		G = X
		goto f
	}
E:
	cm = m.G1
	r = cm + 341732
	if uint32(d) < 63744 {
		goto F
	}
	ar = 398
G:
	a5 = ar + 199
	cn = *(*int32)(unsafe.Add(a, uint32(r+a5<<3)))
	if uint32(d) < uint32(cn) {
		goto H
	}
	as = a5
I:
	a6 = as + 99
	co = *(*int32)(unsafe.Add(a, uint32(r+a6<<3)))
	if uint32(d) < uint32(co) {
		goto J
	}
	at = a6
K:
	a7 = at + 50
	cp = *(*int32)(unsafe.Add(a, uint32(r+a7<<3)))
	if uint32(d) < uint32(cp) {
		goto L
	}
	au = a7
M:
	a8 = au + 25
	cq = *(*int32)(unsafe.Add(a, uint32(r+a8<<3)))
	if uint32(d) < uint32(cq) {
		goto N
	}
	av = a8
O:
	a9 = av + 12
	cr = *(*int32)(unsafe.Add(a, uint32(r+a9<<3)))
	if uint32(d) < uint32(cr) {
		goto P
	}
	aw = a9
Q:
	ba = aw + 6
	cs = *(*int32)(unsafe.Add(a, uint32(r+ba<<3)))
	if uint32(d) < uint32(cs) {
		goto R
	}
	ax = ba
S:
	bb = 3
	bc = ax + bb
	ct = *(*int32)(unsafe.Add(a, uint32(r+bc<<(uint(bb)%32))))
	if uint32(d) < uint32(ct) {
		goto T
	}
	ay = bc
U:
	bd = ay + 2
	cu = *(*int32)(unsafe.Add(a, uint32(r+bd<<3)))
	if uint32(d) < uint32(cu) {
		goto V
	}
	az = bd
W:
	be = az + 1
	cv = *(*int32)(unsafe.Add(a, uint32(r+be<<3)))
	if uint32(d) < uint32(cv) {
		goto X
	}
	bf = be
Y:
	bg = r + bf<<3
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	cx = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	G = base.B2i32(uint32(cw) <= uint32(d)) & base.B2i32(uint32(d) <= uint32(cx))
f:
	w = G & 255
c:
	if l1 == l2 {
		y = u
		goto d
	}
	n = l0 + l2
	B = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if B <= -1 {
		goto Z
	}
	e = B & 255
g:
	if 255 < uint32(e) {
		goto aa
	}
	ae = 1
	if uint32((e+-97)&255) < 26 {
		L = ae
		goto h
	}
	if e == 95 {
		L = ae
		goto h
	}
	if uint32((e+-48)&255) < 10 {
		L = ae
		goto h
	}
	if uint32(e+-65) < 26 {
		L = ae
		goto h
	}
aa:
	cO = m.G1
	s = cO + 341732
	if uint32(e) < 63744 {
		goto ab
	}
	aJ = 398
ac:
	br = aJ + 199
	cP = *(*int32)(unsafe.Add(a, uint32(s+br<<3)))
	if uint32(e) < uint32(cP) {
		goto ad
	}
	aK = br
ae:
	bs = aK + 99
	cQ = *(*int32)(unsafe.Add(a, uint32(s+bs<<3)))
	if uint32(e) < uint32(cQ) {
		goto af
	}
	aL = bs
ag:
	bt = aL + 50
	cR = *(*int32)(unsafe.Add(a, uint32(s+bt<<3)))
	if uint32(e) < uint32(cR) {
		goto ah
	}
	aM = bt
ai:
	bu = aM + 25
	cS = *(*int32)(unsafe.Add(a, uint32(s+bu<<3)))
	if uint32(e) < uint32(cS) {
		goto aj
	}
	aN = bu
ak:
	bv = aN + 12
	cT = *(*int32)(unsafe.Add(a, uint32(s+bv<<3)))
	if uint32(e) < uint32(cT) {
		goto al
	}
	aO = bv
am:
	bw = aO + 6
	cU = *(*int32)(unsafe.Add(a, uint32(s+bw<<3)))
	if uint32(e) < uint32(cU) {
		goto an
	}
	aP = bw
ao:
	bx = 3
	by = aP + bx
	cV = *(*int32)(unsafe.Add(a, uint32(s+by<<(uint(bx)%32))))
	if uint32(e) < uint32(cV) {
		goto ap
	}
	aQ = by
aq:
	bz = aQ + 2
	cW = *(*int32)(unsafe.Add(a, uint32(s+bz<<3)))
	if uint32(e) < uint32(cW) {
		goto ar
	}
	aR = bz
as:
	bA = aR + 1
	cX = *(*int32)(unsafe.Add(a, uint32(s+bA<<3)))
	if uint32(e) < uint32(cX) {
		goto at
	}
	bB = bA
au:
	bC = s + bB<<3
	cY = *(*int32)(unsafe.Add(a, uint32(bC)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	L = base.B2i32(uint32(cY) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(cZ))
h:
	y = L & 255
d:
	m.G0 = q + 16
	return base.B2i32(w != y)
B:
	ci = m.G1
	cj = m.G0
	a4 = 32
	v = cj - a4
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	ck = m.G2
	bH = base.I64_extend_i32_u(ck+a4) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bH | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bH | base.I64_extend_i32_u(v+12)
	cl = m.G1
	Fn217(m, cl+1375, v+16, ci+532528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = 0
	b9 = m.G1
	W = b9 + 532784
	ca = m.G0
	c = ca - 32
	m.G0 = c
	if uint32(l1) < uint32(V) {
		goto av
	}
	if uint32(l1) < uint32(l2) {
		goto aw
	}
	cb = m.G2
	ag = base.I64_extend_i32_u(cb+32) << 32
	if uint32(V) <= uint32(l2) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+8)
	cc = m.G1
	Fn217(m, cc+1206, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = 0
	goto w
x:
	aT = N
	goto y
C:
	b0 = m.G1
	U = b0 + 532544
	b1 = m.G0
	b = b1 - 32
	m.G0 = b
	if uint32(l2) < uint32(t) {
		goto ay
	}
	if uint32(l2) < uint32(l2) {
		goto az
	}
	b2 = m.G2
	af = base.I64_extend_i32_u(b2+32) << 32
	if uint32(t) <= uint32(l2) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+8)
	b3 = m.G1
	Fn217(m, b3+1206, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(A) < 4294967232 {
		w = z
		goto c
	}
	aU = l2 - t
	if 4294967264 <= uint32(A) {
		goto aB
	}
	ai = 2
aC:
	if uint32(aU) < uint32(ai) {
		w = z
		goto c
	}
	h = ai
aD:
	C = q + 4
	if h == 0 {
		goto q
	}
	aW = h + -7
	if uint32(h) < uint32(aW) {
		goto aE
	}
	aj = aW
aF:
	i = 0
aG:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	P = base.I32_extend8_s(O)
	if P < 0 {
		goto aH
	}
	if ((l+3)&-4-l-i)&3 != 0 {
		goto aI
	}
	if uint32(aj) <= uint32(i) {
		D = i
		goto r
	}
	Q = i
aJ:
	aX = l + Q
	bK = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if (bK|bL)&-2139062144 != 0 {
		D = Q
		goto r
	}
	ak = Q + 8
	if uint32(ak) < uint32(aj) {
		Q = ak
		goto aJ
	}
	D = ak
r:
	if uint32(h) <= uint32(D) {
		E = D
		goto i
	}
	S = D
aK:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(l+S))))
	if bS < 0 {
		E = S
		goto i
	}
	a1 = S + 1
	if h != a1 {
		S = a1
		goto aK
	}
q:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bT == 1 {
		w = z
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bU == 0 {
		goto aM
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	F = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if F <= -1 {
		goto aN
	}
	d = F & 255
	goto e
aO:
	aV = 4
	if uint32(aU) < uint32(aV) {
		w = z
		goto c
	}
	if 4294967287 < uint32(A) {
		w = z
		goto c
	}
	h = aV
	goto aD
aB:
	if 4294967280 <= uint32(A) {
		goto aO
	}
	ai = 3
	goto aC
aE:
	aj = 0
	goto aF
i:
	if uint32(E) < uint32(h) {
		i = E
		goto aG
	}
	goto q
aI:
	E = i + 1
	goto i
aH:
	o = 1103806595072
	bM = m.G1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+76202+O))))
	switch bN + -2 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	default:
		f = o
	}
a:
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = f | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto aL
m:
	E = ap + 1
	goto i
j:
	ao = i + 2
	if uint32(h) <= uint32(ao) {
		f = 0
		goto a
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(l+ao))))
	if bR <= -65 {
		ap = ao
		goto m
	}
	f = 2203318222848
	goto a
aS:
	am = int32(*(*int8)(unsafe.Add(a, uint32(l+aZ))))
	switch O + -240 {
	case 0:
		goto aT
	default:
	case 4:
		goto aU
	}
	if 2 < uint32((P+15)&255) {
		f = o
		goto a
	}
	if am < -64 {
		goto n
	}
	f = o
	goto a
aV:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l+aY))))
	switch O + -224 {
	case 0:
		goto aW
	default:
	case 13:
		goto aX
	}
	if uint32((P+31)&255) < 12 {
		goto aY
	}
	if P&-2 != -18 {
		f = o
		goto a
	}
	if R < -64 {
		goto j
	}
	f = o
	goto a
aZ:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(l+al))))
	if -65 < bO {
		f = o
		goto a
	}
	ap = al
	goto m
aR:
	aZ = i + 1
	if uint32(aZ) < uint32(h) {
		goto aS
	}
	f = 0
	goto a
aQ:
	aY = i + 1
	if uint32(aY) < uint32(h) {
		goto aV
	}
	f = 0
	goto a
aP:
	al = i + 1
	if uint32(al) < uint32(h) {
		goto aZ
	}
	f = 0
	goto a
aX:
	if -97 < R {
		f = o
		goto a
	}
	goto j
aW:
	if R&-32 == -96 {
		goto j
	}
	f = o
	goto a
aY:
	if R < -64 {
		goto j
	}
	f = o
	goto a
n:
	a0 = i + 2
	if uint32(a0) < uint32(h) {
		goto a0
	}
	f = 0
	goto a
aU:
	if -113 < am {
		f = o
		goto a
	}
	goto n
aT:
	if uint32((am+112)&255) < 48 {
		goto n
	}
	f = o
	goto a
a0:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(l+a0))))
	if !(bP <= -65) {
		f = 2203318222848
		goto a
	}
	an = i + 3
	if uint32(h) <= uint32(an) {
		f = 0
		goto a
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(l+an))))
	if bQ < -64 {
		ap = an
		goto m
	}
	f = 3302829850624
	goto a
a1:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	d = a3<<6 | bZ&63 | aq<<18&1835008
	goto e
aM:
	bX = m.G1
	bY = m.G1
	Fn296(m, bY+76155, 43, bX+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	a2 = bV & 63
	aq = F & 31
	if !(4294967263 < uint32(F)) {
		d = aq<<6 | a2
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	a3 = a2<<6 | bW&63
	if 4294967280 <= uint32(F) {
		goto a1
	}
	d = a3 | aq<<12
	goto e
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+8)
	b8 = m.G1
	Fn217(m, b8+1881, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b6 = m.G2
	bE = base.I64_extend_i32_u(b6+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE | base.I64_extend_i32_u(b+8)
	b7 = m.G1
	Fn217(m, b7+1881, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b4 = m.G2
	bD = base.I64_extend_i32_u(b4+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD | base.I64_extend_i32_u(b+8)
	b5 = m.G1
	Fn217(m, b5+1824, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+8)
	ch = m.G1
	Fn217(m, ch+1881, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	cf = m.G2
	bG = base.I64_extend_i32_u(cf+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bG | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG | base.I64_extend_i32_u(c+8)
	cg = m.G1
	Fn217(m, cg+1881, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	cd = m.G2
	bF = base.I64_extend_i32_u(cd+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bF | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bF | base.I64_extend_i32_u(c+8)
	ce = m.G1
	Fn217(m, ce+1824, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ar = 0
	goto G
H:
	as = ar
	goto I
J:
	at = as
	goto K
L:
	au = at
	goto M
N:
	av = au
	goto O
P:
	aw = av
	goto Q
R:
	ax = aw
	goto S
T:
	ay = ax
	goto U
V:
	az = ay
	goto W
X:
	bf = az
	goto Y
Z:
	if uint32(B) < 4294967232 {
		y = u
		goto d
	}
	bh = l1 - l2
	if 4294967264 <= uint32(B) {
		goto a2
	}
	aA = 2
a3:
	if uint32(bh) < uint32(aA) {
		y = u
		goto d
	}
	j = aA
a4:
	H = q + 4
	if j == 0 {
		goto s
	}
	bj = j + -7
	if uint32(j) < uint32(bj) {
		goto a5
	}
	aB = bj
a6:
	k = 0
a7:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	Z = base.I32_extend8_s(Y)
	if Z < 0 {
		goto a8
	}
	if ((n+3)&-4-n-k)&3 != 0 {
		goto a9
	}
	if uint32(aB) <= uint32(k) {
		I = k
		goto t
	}
	aa = k
ba:
	bk = n + aa
	cy = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if (cy|cz)&-2139062144 != 0 {
		I = aa
		goto t
	}
	aC = aa + 8
	if uint32(aC) < uint32(aB) {
		aa = aC
		goto ba
	}
	I = aC
t:
	if uint32(j) <= uint32(I) {
		J = I
		goto k
	}
	ac = I
bb:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(n+ac))))
	if cG < 0 {
		J = ac
		goto k
	}
	bo = ac + 1
	if j != bo {
		ac = bo
		goto bb
	}
s:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cH != 0 {
		y = u
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cI == 0 {
		goto bd
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	K = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if K <= -1 {
		goto be
	}
	e = K & 255
	goto g
bf:
	bi = 4
	if uint32(bh) < uint32(bi) {
		y = u
		goto d
	}
	if 4294967287 < uint32(B) {
		y = u
		goto d
	}
	j = bi
	goto a4
a2:
	if 4294967280 <= uint32(B) {
		goto bf
	}
	aA = 3
	goto a3
a5:
	aB = 0
	goto a6
k:
	if uint32(J) < uint32(j) {
		k = J
		goto a7
	}
	goto s
a9:
	J = k + 1
	goto k
a8:
	p = 1103806595072
	cA = m.G1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+76202+Y))))
	switch cB + -2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	default:
		g = p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = g | base.I64_extend_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto bc
o:
	J = aH + 1
	goto k
l:
	aG = k + 2
	if uint32(j) <= uint32(aG) {
		g = 0
		goto b
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(n+aG))))
	if cF <= -65 {
		aH = aG
		goto o
	}
	g = 2203318222848
	goto b
bj:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(n+bm))))
	switch Y + -240 {
	case 0:
		goto bk
	default:
	case 4:
		goto bl
	}
	if 2 < uint32((Z+15)&255) {
		g = p
		goto b
	}
	if aE < -64 {
		goto p
	}
	g = p
	goto b
bm:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n+bl))))
	switch Y + -224 {
	case 0:
		goto bn
	default:
	case 13:
		goto bo
	}
	if uint32((Z+31)&255) < 12 {
		goto bp
	}
	if Z&-2 != -18 {
		g = p
		goto b
	}
	if ab < -64 {
		goto l
	}
	g = p
	goto b
bq:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(n+aD))))
	if -65 < cC {
		g = p
		goto b
	}
	aH = aD
	goto o
bi:
	bm = k + 1
	if uint32(bm) < uint32(j) {
		goto bj
	}
	g = 0
	goto b
bh:
	bl = k + 1
	if uint32(bl) < uint32(j) {
		goto bm
	}
	g = 0
	goto b
bg:
	aD = k + 1
	if uint32(aD) < uint32(j) {
		goto bq
	}
	g = 0
	goto b
bo:
	if -97 < ab {
		g = p
		goto b
	}
	goto l
bn:
	if ab&-32 == -96 {
		goto l
	}
	g = p
	goto b
bp:
	if ab < -64 {
		goto l
	}
	g = p
	goto b
p:
	bn = k + 2
	if uint32(bn) < uint32(j) {
		goto br
	}
	g = 0
	goto b
bl:
	if -113 < aE {
		g = p
		goto b
	}
	goto p
bk:
	if uint32((aE+112)&255) < 48 {
		goto p
	}
	g = p
	goto b
br:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(n+bn))))
	if !(cD <= -65) {
		g = 2203318222848
		goto b
	}
	aF = k + 3
	if uint32(j) <= uint32(aF) {
		g = 0
		goto b
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(n+aF))))
	if cE < -64 {
		aH = aF
		goto o
	}
	g = 3302829850624
	goto b
bd:
	cM = m.G1
	cN = m.G1
	Fn296(m, cN+76155, 43, cM+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	bp = cJ & 63
	aI = K & 31
	if !(4294967263 < uint32(K)) {
		e = aI<<6 | bp
		goto g
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	bq = bp<<6 | cK&63
	if !(4294967280 <= uint32(K)) {
		e = bq | aI<<12
		goto g
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	e = bq<<6 | cL&63 | aI<<18&1835008
	goto g
ab:
	aJ = 0
	goto ac
ad:
	aK = aJ
	goto ae
af:
	aL = aK
	goto ag
ah:
	aM = aL
	goto ai
aj:
	aN = aM
	goto ak
al:
	aO = aN
	goto am
an:
	aP = aO
	goto ao
ap:
	aQ = aP
	goto aq
ar:
	aR = aQ
	goto as
at:
	bB = aR
	goto au
}
func Fn3149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, q, u, aS, N, ah, aT, x, bK, t, z, l, A, aU, ai, aV int32
	var h, C, aW, aj, i, O, P, Q, aX, bL, bM, ak, bN, bO, al, aY int32
	var aZ, bP, R, am, a0, bQ, an, bR, ao, bS, ap, D, S, bT, a1, E int32
	var bU, bV, T, F, bW, a2, aq, bX, a3, bY, bZ, b0, b1, U, b2, b int32
	var b3, b4, b5, b6, b7, b8, b9, V, ca, W, cb, c, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, a4, v, cl, cm, d, X, cn, r, ar, a5, co int32
	var as, a6, cp, at, a7, cq, au, a8, cr, av, a9, cs, aw, ba, ct, ax int32
	var bb, bc, cu, ay, bd, cv, az, be, cw, bf, bg, cx, cy, G, w, n int32
	var B, bh, aA, bi, j, H, bj, aB, k, Y, Z, aa, bk, cz, cA, aC int32
	var cB, cC, aD, bl, bm, cD, ab, aE, bn, cE, aF, cF, aG, cG, aH, I int32
	var ac, cH, bo, J, cI, cJ, ad, K, cK, bp, aI, cL, bq, cM, cN, cO int32
	var e, ae, cP, s, aJ, br, cQ, aK, bs, cR, aL, bt, cS, aM, bu, cT int32
	var aN, bv, cU, aO, bw, cV, aP, bx, by, cW, aQ, bz, cX, aR, bA, cY int32
	var bB, bC, cZ, c0, L, y, bD int32
	var o, f, af, bE, bF, ag, bG, bH, bI, p, g int64
	bJ = m.G0
	q = bJ - 16
	m.G0 = q
	if uint32(l1) < uint32(l2) {
		goto u
	}
	u = 0
	if l2 == u {
		w = u
		goto c
	}
	aS = l2 + -4
	if uint32(l2) < uint32(aS) {
		goto v
	}
	N = aS
w:
	ah = l2 + -1
	if uint32(N) < uint32(ah) {
		goto x
	}
	aT = ah
y:
	x = ah
z:
	if uint32(x) <= uint32(N) {
		t = aT
		goto A
	}
	if uint32(l2) <= uint32(x) {
		goto B
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(l0+x))))
	if bK < -64 {
		x = x + -1
		goto z
	}
	t = x + 0
A:
	if uint32(l2) < uint32(t) {
		goto C
	}
	z = 0
	if l2 == t {
		w = z
		goto c
	}
	l = l0 + t
	A = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if A <= -1 {
		goto D
	}
	d = A & 255
e:
	if 255 < uint32(d) {
		goto E
	}
	X = 1
	if uint32((d+-97)&255) < 26 {
		G = X
		goto f
	}
	if d == 95 {
		G = X
		goto f
	}
	if uint32((d+-48)&255) < 10 {
		G = X
		goto f
	}
	if uint32(d+-65) < 26 {
		G = X
		goto f
	}
E:
	cn = m.G1
	r = cn + 341732
	if uint32(d) < 63744 {
		goto F
	}
	ar = 398
G:
	a5 = ar + 199
	co = *(*int32)(unsafe.Add(a, uint32(r+a5<<3)))
	if uint32(d) < uint32(co) {
		goto H
	}
	as = a5
I:
	a6 = as + 99
	cp = *(*int32)(unsafe.Add(a, uint32(r+a6<<3)))
	if uint32(d) < uint32(cp) {
		goto J
	}
	at = a6
K:
	a7 = at + 50
	cq = *(*int32)(unsafe.Add(a, uint32(r+a7<<3)))
	if uint32(d) < uint32(cq) {
		goto L
	}
	au = a7
M:
	a8 = au + 25
	cr = *(*int32)(unsafe.Add(a, uint32(r+a8<<3)))
	if uint32(d) < uint32(cr) {
		goto N
	}
	av = a8
O:
	a9 = av + 12
	cs = *(*int32)(unsafe.Add(a, uint32(r+a9<<3)))
	if uint32(d) < uint32(cs) {
		goto P
	}
	aw = a9
Q:
	ba = aw + 6
	ct = *(*int32)(unsafe.Add(a, uint32(r+ba<<3)))
	if uint32(d) < uint32(ct) {
		goto R
	}
	ax = ba
S:
	bb = 3
	bc = ax + bb
	cu = *(*int32)(unsafe.Add(a, uint32(r+bc<<(uint(bb)%32))))
	if uint32(d) < uint32(cu) {
		goto T
	}
	ay = bc
U:
	bd = ay + 2
	cv = *(*int32)(unsafe.Add(a, uint32(r+bd<<3)))
	if uint32(d) < uint32(cv) {
		goto V
	}
	az = bd
W:
	be = az + 1
	cw = *(*int32)(unsafe.Add(a, uint32(r+be<<3)))
	if uint32(d) < uint32(cw) {
		goto X
	}
	bf = be
Y:
	bg = r + bf<<3
	cx = *(*int32)(unsafe.Add(a, uint32(bg)))
	cy = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	G = base.B2i32(uint32(cx) <= uint32(d)) & base.B2i32(uint32(d) <= uint32(cy))
f:
	w = G & 255
c:
	if l1 == l2 {
		y = u
		goto d
	}
	n = l0 + l2
	B = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if B <= -1 {
		goto Z
	}
	e = B & 255
g:
	if 255 < uint32(e) {
		goto aa
	}
	ae = 1
	if uint32((e+-97)&255) < 26 {
		L = ae
		goto h
	}
	if e == 95 {
		L = ae
		goto h
	}
	if uint32((e+-48)&255) < 10 {
		L = ae
		goto h
	}
	if uint32(e+-65) < 26 {
		L = ae
		goto h
	}
aa:
	cP = m.G1
	s = cP + 341732
	if uint32(e) < 63744 {
		goto ab
	}
	aJ = 398
ac:
	br = aJ + 199
	cQ = *(*int32)(unsafe.Add(a, uint32(s+br<<3)))
	if uint32(e) < uint32(cQ) {
		goto ad
	}
	aK = br
ae:
	bs = aK + 99
	cR = *(*int32)(unsafe.Add(a, uint32(s+bs<<3)))
	if uint32(e) < uint32(cR) {
		goto af
	}
	aL = bs
ag:
	bt = aL + 50
	cS = *(*int32)(unsafe.Add(a, uint32(s+bt<<3)))
	if uint32(e) < uint32(cS) {
		goto ah
	}
	aM = bt
ai:
	bu = aM + 25
	cT = *(*int32)(unsafe.Add(a, uint32(s+bu<<3)))
	if uint32(e) < uint32(cT) {
		goto aj
	}
	aN = bu
ak:
	bv = aN + 12
	cU = *(*int32)(unsafe.Add(a, uint32(s+bv<<3)))
	if uint32(e) < uint32(cU) {
		goto al
	}
	aO = bv
am:
	bw = aO + 6
	cV = *(*int32)(unsafe.Add(a, uint32(s+bw<<3)))
	if uint32(e) < uint32(cV) {
		goto an
	}
	aP = bw
ao:
	bx = 3
	by = aP + bx
	cW = *(*int32)(unsafe.Add(a, uint32(s+by<<(uint(bx)%32))))
	if uint32(e) < uint32(cW) {
		goto ap
	}
	aQ = by
aq:
	bz = aQ + 2
	cX = *(*int32)(unsafe.Add(a, uint32(s+bz<<3)))
	if uint32(e) < uint32(cX) {
		goto ar
	}
	aR = bz
as:
	bA = aR + 1
	cY = *(*int32)(unsafe.Add(a, uint32(s+bA<<3)))
	if uint32(e) < uint32(cY) {
		goto at
	}
	bB = bA
au:
	bC = s + bB<<3
	cZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	L = base.B2i32(uint32(cZ) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(c0))
h:
	y = L & 255
d:
	m.G0 = q + 16
	if w != 0 {
		goto av
	}
	bD = y
aw:
	return bD
B:
	cj = m.G1
	ck = m.G0
	a4 = 32
	v = ck - a4
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	cl = m.G2
	bI = base.I64_extend_i32_u(cl+a4) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bI | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bI | base.I64_extend_i32_u(v+12)
	cm = m.G1
	Fn217(m, cm+1375, v+16, cj+532528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = 0
	ca = m.G1
	W = ca + 532784
	cb = m.G0
	c = cb - 32
	m.G0 = c
	if uint32(l1) < uint32(V) {
		goto ax
	}
	if uint32(l1) < uint32(l2) {
		goto ay
	}
	cc = m.G2
	ag = base.I64_extend_i32_u(cc+32) << 32
	if uint32(V) <= uint32(l2) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+8)
	cd = m.G1
	Fn217(m, cd+1206, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = 0
	goto w
x:
	aT = N
	goto y
C:
	b1 = m.G1
	U = b1 + 532544
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	if uint32(l2) < uint32(t) {
		goto aA
	}
	if uint32(l2) < uint32(l2) {
		goto aB
	}
	b3 = m.G2
	af = base.I64_extend_i32_u(b3+32) << 32
	if uint32(t) <= uint32(l2) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+8)
	b4 = m.G1
	Fn217(m, b4+1206, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(A) < 4294967232 {
		w = z
		goto c
	}
	aU = l2 - t
	if 4294967264 <= uint32(A) {
		goto aD
	}
	ai = 2
aE:
	if uint32(aU) < uint32(ai) {
		w = z
		goto c
	}
	h = ai
aF:
	C = q + 4
	if h == 0 {
		goto q
	}
	aW = h + -7
	if uint32(h) < uint32(aW) {
		goto aG
	}
	aj = aW
aH:
	i = 0
aI:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	P = base.I32_extend8_s(O)
	if P < 0 {
		goto aJ
	}
	if ((l+3)&-4-l-i)&3 != 0 {
		goto aK
	}
	if uint32(aj) <= uint32(i) {
		D = i
		goto r
	}
	Q = i
aL:
	aX = l + Q
	bL = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if (bL|bM)&-2139062144 != 0 {
		D = Q
		goto r
	}
	ak = Q + 8
	if uint32(ak) < uint32(aj) {
		Q = ak
		goto aL
	}
	D = ak
r:
	if uint32(h) <= uint32(D) {
		E = D
		goto i
	}
	S = D
aM:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(l+S))))
	if bT < 0 {
		E = S
		goto i
	}
	a1 = S + 1
	if h != a1 {
		S = a1
		goto aM
	}
q:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bU == 1 {
		w = z
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bV == 0 {
		goto aO
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	F = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if F <= -1 {
		goto aP
	}
	d = F & 255
	goto e
aQ:
	aV = 4
	if uint32(aU) < uint32(aV) {
		w = z
		goto c
	}
	if 4294967287 < uint32(A) {
		w = z
		goto c
	}
	h = aV
	goto aF
aD:
	if 4294967280 <= uint32(A) {
		goto aQ
	}
	ai = 3
	goto aE
aG:
	aj = 0
	goto aH
i:
	if uint32(E) < uint32(h) {
		i = E
		goto aI
	}
	goto q
aK:
	E = i + 1
	goto i
aJ:
	o = 1103806595072
	bN = m.G1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+76202+O))))
	switch bO + -2 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
		f = o
	}
a:
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = f | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto aN
m:
	E = ap + 1
	goto i
j:
	ao = i + 2
	if uint32(h) <= uint32(ao) {
		f = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(l+ao))))
	if bS <= -65 {
		ap = ao
		goto m
	}
	f = 2203318222848
	goto a
aU:
	am = int32(*(*int8)(unsafe.Add(a, uint32(l+aZ))))
	switch O + -240 {
	case 0:
		goto aV
	default:
	case 4:
		goto aW
	}
	if 2 < uint32((P+15)&255) {
		f = o
		goto a
	}
	if am < -64 {
		goto n
	}
	f = o
	goto a
aX:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l+aY))))
	switch O + -224 {
	case 0:
		goto aY
	default:
	case 13:
		goto aZ
	}
	if uint32((P+31)&255) < 12 {
		goto a0
	}
	if P&-2 != -18 {
		f = o
		goto a
	}
	if R < -64 {
		goto j
	}
	f = o
	goto a
a1:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(l+al))))
	if -65 < bP {
		f = o
		goto a
	}
	ap = al
	goto m
aT:
	aZ = i + 1
	if uint32(aZ) < uint32(h) {
		goto aU
	}
	f = 0
	goto a
aS:
	aY = i + 1
	if uint32(aY) < uint32(h) {
		goto aX
	}
	f = 0
	goto a
aR:
	al = i + 1
	if uint32(al) < uint32(h) {
		goto a1
	}
	f = 0
	goto a
aZ:
	if -97 < R {
		f = o
		goto a
	}
	goto j
aY:
	if R&-32 == -96 {
		goto j
	}
	f = o
	goto a
a0:
	if R < -64 {
		goto j
	}
	f = o
	goto a
n:
	a0 = i + 2
	if uint32(a0) < uint32(h) {
		goto a2
	}
	f = 0
	goto a
aW:
	if -113 < am {
		f = o
		goto a
	}
	goto n
aV:
	if uint32((am+112)&255) < 48 {
		goto n
	}
	f = o
	goto a
a2:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(l+a0))))
	if !(bQ <= -65) {
		f = 2203318222848
		goto a
	}
	an = i + 3
	if uint32(h) <= uint32(an) {
		f = 0
		goto a
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(l+an))))
	if bR < -64 {
		ap = an
		goto m
	}
	f = 3302829850624
	goto a
a3:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	d = a3<<6 | b0&63 | aq<<18&1835008
	goto e
aO:
	bY = m.G1
	bZ = m.G1
	Fn296(m, bZ+76155, 43, bY+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	a2 = bW & 63
	aq = F & 31
	if !(4294967263 < uint32(F)) {
		d = aq<<6 | a2
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	a3 = a2<<6 | bX&63
	if 4294967280 <= uint32(F) {
		goto a3
	}
	d = a3 | aq<<12
	goto e
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af | base.I64_extend_i32_u(b+8)
	b9 = m.G1
	Fn217(m, b9+1881, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b7 = m.G2
	bF = base.I64_extend_i32_u(b7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF | base.I64_extend_i32_u(b+8)
	b8 = m.G1
	Fn217(m, b8+1881, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b5 = m.G2
	bE = base.I64_extend_i32_u(b5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE | base.I64_extend_i32_u(b+8)
	b6 = m.G1
	Fn217(m, b6+1824, b+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+8)
	ci = m.G1
	Fn217(m, ci+1881, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	cg = m.G2
	bH = base.I64_extend_i32_u(cg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH | base.I64_extend_i32_u(c+8)
	ch = m.G1
	Fn217(m, ch+1881, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	ce = m.G2
	bG = base.I64_extend_i32_u(ce+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bG | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG | base.I64_extend_i32_u(c+8)
	cf = m.G1
	Fn217(m, cf+1824, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ar = 0
	goto G
H:
	as = ar
	goto I
J:
	at = as
	goto K
L:
	au = at
	goto M
N:
	av = au
	goto O
P:
	aw = av
	goto Q
R:
	ax = aw
	goto S
T:
	ay = ax
	goto U
V:
	az = ay
	goto W
X:
	bf = az
	goto Y
Z:
	if uint32(B) < 4294967232 {
		y = u
		goto d
	}
	bh = l1 - l2
	if 4294967264 <= uint32(B) {
		goto a4
	}
	aA = 2
a5:
	if uint32(bh) < uint32(aA) {
		y = u
		goto d
	}
	j = aA
a6:
	H = q + 4
	if j == 0 {
		goto s
	}
	bj = j + -7
	if uint32(j) < uint32(bj) {
		goto a7
	}
	aB = bj
a8:
	k = 0
a9:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	Z = base.I32_extend8_s(Y)
	if Z < 0 {
		goto ba
	}
	if ((n+3)&-4-n-k)&3 != 0 {
		goto bb
	}
	if uint32(aB) <= uint32(k) {
		I = k
		goto t
	}
	aa = k
bc:
	bk = n + aa
	cz = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if (cz|cA)&-2139062144 != 0 {
		I = aa
		goto t
	}
	aC = aa + 8
	if uint32(aC) < uint32(aB) {
		aa = aC
		goto bc
	}
	I = aC
t:
	if uint32(j) <= uint32(I) {
		J = I
		goto k
	}
	ac = I
bd:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(n+ac))))
	if cH < 0 {
		J = ac
		goto k
	}
	bo = ac + 1
	if j != bo {
		ac = bo
		goto bd
	}
s:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
be:
	cI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cI != 0 {
		y = u
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cJ == 0 {
		goto bf
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	K = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if K <= -1 {
		goto bg
	}
	e = K & 255
	goto g
bh:
	bi = 4
	if uint32(bh) < uint32(bi) {
		y = u
		goto d
	}
	if 4294967287 < uint32(B) {
		y = u
		goto d
	}
	j = bi
	goto a6
a4:
	if 4294967280 <= uint32(B) {
		goto bh
	}
	aA = 3
	goto a5
a7:
	aB = 0
	goto a8
k:
	if uint32(J) < uint32(j) {
		k = J
		goto a9
	}
	goto s
bb:
	J = k + 1
	goto k
ba:
	p = 1103806595072
	cB = m.G1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+76202+Y))))
	switch cC + -2 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	default:
		g = p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = g | base.I64_extend_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto be
o:
	J = aH + 1
	goto k
l:
	aG = k + 2
	if uint32(j) <= uint32(aG) {
		g = 0
		goto b
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(n+aG))))
	if cG <= -65 {
		aH = aG
		goto o
	}
	g = 2203318222848
	goto b
bl:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(n+bm))))
	switch Y + -240 {
	case 0:
		goto bm
	default:
	case 4:
		goto bn
	}
	if 2 < uint32((Z+15)&255) {
		g = p
		goto b
	}
	if aE < -64 {
		goto p
	}
	g = p
	goto b
bo:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n+bl))))
	switch Y + -224 {
	case 0:
		goto bp
	default:
	case 13:
		goto bq
	}
	if uint32((Z+31)&255) < 12 {
		goto br
	}
	if Z&-2 != -18 {
		g = p
		goto b
	}
	if ab < -64 {
		goto l
	}
	g = p
	goto b
bs:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(n+aD))))
	if -65 < cD {
		g = p
		goto b
	}
	aH = aD
	goto o
bk:
	bm = k + 1
	if uint32(bm) < uint32(j) {
		goto bl
	}
	g = 0
	goto b
bj:
	bl = k + 1
	if uint32(bl) < uint32(j) {
		goto bo
	}
	g = 0
	goto b
bi:
	aD = k + 1
	if uint32(aD) < uint32(j) {
		goto bs
	}
	g = 0
	goto b
bq:
	if -97 < ab {
		g = p
		goto b
	}
	goto l
bp:
	if ab&-32 == -96 {
		goto l
	}
	g = p
	goto b
br:
	if ab < -64 {
		goto l
	}
	g = p
	goto b
p:
	bn = k + 2
	if uint32(bn) < uint32(j) {
		goto bt
	}
	g = 0
	goto b
bn:
	if -113 < aE {
		g = p
		goto b
	}
	goto p
bm:
	if uint32((aE+112)&255) < 48 {
		goto p
	}
	g = p
	goto b
bt:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(n+bn))))
	if !(cE <= -65) {
		g = 2203318222848
		goto b
	}
	aF = k + 3
	if uint32(j) <= uint32(aF) {
		g = 0
		goto b
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(n+aF))))
	if cF < -64 {
		aH = aF
		goto o
	}
	g = 3302829850624
	goto b
bf:
	cN = m.G1
	cO = m.G1
	Fn296(m, cO+76155, 43, cN+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	bp = cK & 63
	aI = K & 31
	if !(4294967263 < uint32(K)) {
		e = aI<<6 | bp
		goto g
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	bq = bp<<6 | cL&63
	if !(4294967280 <= uint32(K)) {
		e = bq | aI<<12
		goto g
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	e = bq<<6 | cM&63 | aI<<18&1835008
	goto g
ab:
	aJ = 0
	goto ac
ad:
	aK = aJ
	goto ae
af:
	aL = aK
	goto ag
ah:
	aM = aL
	goto ai
aj:
	aN = aM
	goto ak
al:
	aO = aN
	goto am
an:
	aP = aO
	goto ao
ap:
	aQ = aP
	goto aq
ar:
	aR = aQ
	goto as
at:
	bB = aR
	goto au
av:
	bD = 0
	goto aw
}
func Fn3150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bH, r, aR, L, ag, aS, w, bI, u, y, n, z, aT, ah, aU, h int32
	var B, aV, ai, i, N, O, P, aW, bJ, bK, aj, bL, bM, ak, aX, aY int32
	var bN, Q, al, aZ, bO, am, bP, an, bQ, ao, C, R, bR, a0, D, bS int32
	var bT, S, E, bU, a1, ap, bV, a2, bW, bX, bY, bZ, T, b0, b, b1 int32
	var b2, b3, b4, b5, b6, b7, U, b8, V, b9, c, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, a3, v, cj, ck, d, W, cl, s, aq, a4, cm, ar int32
	var a5, cn, as, a6, co, at, a7, cp, au, a8, cq, av, a9, cr, aw, ba int32
	var bb, cs, ax, bc, ct, ay, bd, cu, be, bf, cv, cw, F, j, o, A int32
	var bg, az, bh, k, G, bi, aA, l, X, Y, Z, bj, cx, cy, aB, cz int32
	var cA, aC, bk, bl, cB, aa, aD, bm, cC, aE, cD, aF, cE, aG, H, ab int32
	var cF, bn, I, cG, cH, ac, J, cI, bo, aH, cJ, bp, cK, cL, cM, e int32
	var ad, cN, t, aI, bq, cO, aJ, br, cP, aK, bs, cQ, aL, bt, cR, aM int32
	var bu, cS, aN, bv, cT, aO, bw, bx, cU, aP, by, cV, aQ, bz, cW, bA int32
	var bB, cX, cY, K, x int32
	var p, f, ae, bC, bD, af, bE, bF, bG, q, g int64
	bH = m.G0
	r = bH - 16
	m.G0 = r
	if uint32(l1) < uint32(l2) {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	j = 0
c:
	if l1 == l2 {
		x = j
		goto d
	}
	o = l0 + l2
	A = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if A <= -1 {
		goto w
	}
	e = A & 255
f:
	if 255 < uint32(e) {
		goto x
	}
	ad = 1
	if uint32((e+-97)&255) < 26 {
		K = ad
		goto g
	}
	if e == 95 {
		K = ad
		goto g
	}
	if uint32((e+-48)&255) < 10 {
		K = ad
		goto g
	}
	if uint32(e+-65) < 26 {
		K = ad
		goto g
	}
x:
	cN = m.G1
	t = cN + 341732
	if uint32(e) < 63744 {
		goto y
	}
	aI = 398
z:
	bq = aI + 199
	cO = *(*int32)(unsafe.Add(a, uint32(t+bq<<3)))
	if uint32(e) < uint32(cO) {
		goto A
	}
	aJ = bq
B:
	br = aJ + 99
	cP = *(*int32)(unsafe.Add(a, uint32(t+br<<3)))
	if uint32(e) < uint32(cP) {
		goto C
	}
	aK = br
D:
	bs = aK + 50
	cQ = *(*int32)(unsafe.Add(a, uint32(t+bs<<3)))
	if uint32(e) < uint32(cQ) {
		goto E
	}
	aL = bs
F:
	bt = aL + 25
	cR = *(*int32)(unsafe.Add(a, uint32(t+bt<<3)))
	if uint32(e) < uint32(cR) {
		goto G
	}
	aM = bt
H:
	bu = aM + 12
	cS = *(*int32)(unsafe.Add(a, uint32(t+bu<<3)))
	if uint32(e) < uint32(cS) {
		goto I
	}
	aN = bu
J:
	bv = aN + 6
	cT = *(*int32)(unsafe.Add(a, uint32(t+bv<<3)))
	if uint32(e) < uint32(cT) {
		goto K
	}
	aO = bv
L:
	bw = 3
	bx = aO + bw
	cU = *(*int32)(unsafe.Add(a, uint32(t+bx<<(uint(bw)%32))))
	if uint32(e) < uint32(cU) {
		goto M
	}
	aP = bx
N:
	by = aP + 2
	cV = *(*int32)(unsafe.Add(a, uint32(t+by<<3)))
	if uint32(e) < uint32(cV) {
		goto O
	}
	aQ = by
P:
	bz = aQ + 1
	cW = *(*int32)(unsafe.Add(a, uint32(t+bz<<3)))
	if uint32(e) < uint32(cW) {
		goto Q
	}
	bA = bz
R:
	bB = t + bA<<3
	cX = *(*int32)(unsafe.Add(a, uint32(bB)))
	cY = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	K = base.B2i32(uint32(cX) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(cY))
g:
	x = j & (K&255 ^ -1)
d:
	m.G0 = r + 16
	return x
e:
	if 255 < uint32(d) {
		goto S
	}
	W = 1
	if uint32((d+-97)&255) < 26 {
		F = W
		goto h
	}
	if d == 95 {
		F = W
		goto h
	}
	if uint32((d+-48)&255) < 10 {
		F = W
		goto h
	}
	if uint32(d+-65) < 26 {
		F = W
		goto h
	}
S:
	cl = m.G1
	s = cl + 341732
	if uint32(d) < 63744 {
		goto T
	}
	aq = 398
U:
	a4 = aq + 199
	cm = *(*int32)(unsafe.Add(a, uint32(s+a4<<3)))
	if uint32(d) < uint32(cm) {
		goto V
	}
	ar = a4
W:
	a5 = ar + 99
	cn = *(*int32)(unsafe.Add(a, uint32(s+a5<<3)))
	if uint32(d) < uint32(cn) {
		goto X
	}
	as = a5
Y:
	a6 = as + 50
	co = *(*int32)(unsafe.Add(a, uint32(s+a6<<3)))
	if uint32(d) < uint32(co) {
		goto Z
	}
	at = a6
aa:
	a7 = at + 25
	cp = *(*int32)(unsafe.Add(a, uint32(s+a7<<3)))
	if uint32(d) < uint32(cp) {
		goto ab
	}
	au = a7
ac:
	a8 = au + 12
	cq = *(*int32)(unsafe.Add(a, uint32(s+a8<<3)))
	if uint32(d) < uint32(cq) {
		goto ad
	}
	av = a8
ae:
	a9 = av + 6
	cr = *(*int32)(unsafe.Add(a, uint32(s+a9<<3)))
	if uint32(d) < uint32(cr) {
		goto af
	}
	aw = a9
ag:
	ba = 3
	bb = aw + ba
	cs = *(*int32)(unsafe.Add(a, uint32(s+bb<<(uint(ba)%32))))
	if uint32(d) < uint32(cs) {
		goto ah
	}
	ax = bb
ai:
	bc = ax + 2
	ct = *(*int32)(unsafe.Add(a, uint32(s+bc<<3)))
	if uint32(d) < uint32(ct) {
		goto aj
	}
	ay = bc
ak:
	bd = ay + 1
	cu = *(*int32)(unsafe.Add(a, uint32(s+bd<<3)))
	if uint32(d) < uint32(cu) {
		goto al
	}
	be = bd
am:
	bf = s + be<<3
	cv = *(*int32)(unsafe.Add(a, uint32(bf)))
	cw = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	F = base.B2i32(uint32(cv) <= uint32(d)) & base.B2i32(uint32(d) <= uint32(cw))
h:
	j = F & 255
	goto c
an:
	ch = m.G1
	ci = m.G0
	a3 = 32
	v = ci - a3
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	cj = m.G2
	bG = base.I64_extend_i32_u(cj+a3) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bG | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bG | base.I64_extend_i32_u(v+12)
	ck = m.G1
	Fn217(m, ck+1375, v+16, ch+532528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	U = 0
	b8 = m.G1
	V = b8 + 532784
	b9 = m.G0
	c = b9 - 32
	m.G0 = c
	if uint32(l1) < uint32(U) {
		goto ao
	}
	if uint32(l1) < uint32(l2) {
		goto ap
	}
	ca = m.G2
	af = base.I64_extend_i32_u(ca+32) << 32
	if uint32(U) <= uint32(l2) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af | base.I64_extend_i32_u(c+8)
	cb = m.G1
	Fn217(m, cb+1206, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aR = l2 + -4
	if uint32(l2) < uint32(aR) {
		goto ar
	}
	L = aR
as:
	ag = l2 + -1
	if uint32(L) < uint32(ag) {
		goto at
	}
	aS = ag
au:
	w = ag
av:
	if uint32(w) <= uint32(L) {
		u = aS
		goto aw
	}
	if uint32(l2) <= uint32(w) {
		goto an
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(l0+w))))
	if bI < -64 {
		w = w + -1
		goto av
	}
	u = w + 0
aw:
	if uint32(l2) < uint32(u) {
		goto ax
	}
	y = 0
	if l2 == u {
		j = y
		goto c
	}
	n = l0 + u
	z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if z <= -1 {
		goto ay
	}
	d = z & 255
	goto e
ar:
	L = 0
	goto as
at:
	aS = L
	goto au
ax:
	bZ = m.G1
	T = bZ + 532544
	b0 = m.G0
	b = b0 - 32
	m.G0 = b
	if uint32(l2) < uint32(u) {
		goto az
	}
	if uint32(l2) < uint32(l2) {
		goto aA
	}
	b1 = m.G2
	ae = base.I64_extend_i32_u(b1+32) << 32
	if uint32(u) <= uint32(l2) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae | base.I64_extend_i32_u(b+8)
	b2 = m.G1
	Fn217(m, b2+1206, b+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if uint32(z) < 4294967232 {
		j = y
		goto c
	}
	aT = l2 - u
	if 4294967264 <= uint32(z) {
		goto aC
	}
	ah = 2
aD:
	if uint32(aT) < uint32(ah) {
		j = y
		goto c
	}
	h = ah
aE:
	B = r + 4
	if h == 0 {
		goto q
	}
	aV = h + -7
	if uint32(h) < uint32(aV) {
		goto aF
	}
	ai = aV
aG:
	i = 0
aH:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n+i))))
	O = base.I32_extend8_s(N)
	if O < 0 {
		goto aI
	}
	if ((n+3)&-4-n-i)&3 != 0 {
		goto aJ
	}
	if uint32(ai) <= uint32(i) {
		C = i
		goto r
	}
	P = i
aK:
	aW = n + P
	bJ = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if (bJ|bK)&-2139062144 != 0 {
		C = P
		goto r
	}
	aj = P + 8
	if uint32(aj) < uint32(ai) {
		P = aj
		goto aK
	}
	C = aj
r:
	if uint32(h) <= uint32(C) {
		D = C
		goto i
	}
	R = C
aL:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(n+R))))
	if bR < 0 {
		D = R
		goto i
	}
	a0 = R + 1
	if h != a0 {
		R = a0
		goto aL
	}
q:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bS == 1 {
		j = y
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bT == 0 {
		goto aN
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if E <= -1 {
		goto aO
	}
	d = E & 255
	goto e
aP:
	aU = 4
	if uint32(aT) < uint32(aU) {
		j = y
		goto c
	}
	if 4294967287 < uint32(z) {
		j = y
		goto c
	}
	h = aU
	goto aE
aC:
	if 4294967280 <= uint32(z) {
		goto aP
	}
	ah = 3
	goto aD
aF:
	ai = 0
	goto aG
i:
	if uint32(D) < uint32(h) {
		i = D
		goto aH
	}
	goto q
aJ:
	D = i + 1
	goto i
aI:
	p = 1103806595072
	bL = m.G1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+76202+N))))
	switch bM + -2 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
		f = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = f | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto aM
m:
	D = ao + 1
	goto i
j:
	an = i + 2
	if uint32(h) <= uint32(an) {
		f = 0
		goto a
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(n+an))))
	if bQ <= -65 {
		ao = an
		goto m
	}
	f = 2203318222848
	goto a
aT:
	al = int32(*(*int8)(unsafe.Add(a, uint32(n+aY))))
	switch N + -240 {
	case 0:
		goto aU
	default:
	case 4:
		goto aV
	}
	if 2 < uint32((O+15)&255) {
		f = p
		goto a
	}
	if al < -64 {
		goto n
	}
	f = p
	goto a
aW:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(n+aX))))
	switch N + -224 {
	case 0:
		goto aX
	default:
	case 13:
		goto aY
	}
	if uint32((O+31)&255) < 12 {
		goto aZ
	}
	if O&-2 != -18 {
		f = p
		goto a
	}
	if Q < -64 {
		goto j
	}
	f = p
	goto a
a0:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(n+ak))))
	if -65 < bN {
		f = p
		goto a
	}
	ao = ak
	goto m
aS:
	aY = i + 1
	if uint32(aY) < uint32(h) {
		goto aT
	}
	f = 0
	goto a
aR:
	aX = i + 1
	if uint32(aX) < uint32(h) {
		goto aW
	}
	f = 0
	goto a
aQ:
	ak = i + 1
	if uint32(ak) < uint32(h) {
		goto a0
	}
	f = 0
	goto a
aY:
	if -97 < Q {
		f = p
		goto a
	}
	goto j
aX:
	if Q&-32 == -96 {
		goto j
	}
	f = p
	goto a
aZ:
	if Q < -64 {
		goto j
	}
	f = p
	goto a
n:
	aZ = i + 2
	if uint32(aZ) < uint32(h) {
		goto a1
	}
	f = 0
	goto a
aV:
	if -113 < al {
		f = p
		goto a
	}
	goto n
aU:
	if uint32((al+112)&255) < 48 {
		goto n
	}
	f = p
	goto a
a1:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(n+aZ))))
	if !(bO <= -65) {
		f = 2203318222848
		goto a
	}
	am = i + 3
	if uint32(h) <= uint32(am) {
		f = 0
		goto a
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(n+am))))
	if bP < -64 {
		ao = am
		goto m
	}
	f = 3302829850624
	goto a
a2:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	d = a2<<6 | bY&63 | ap<<18&1835008
	goto e
aN:
	bW = m.G1
	bX = m.G1
	Fn296(m, bX+76155, 43, bW+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	a1 = bU & 63
	ap = E & 31
	if !(4294967263 < uint32(E)) {
		d = ap<<6 | a1
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	a2 = a1<<6 | bV&63
	if 4294967280 <= uint32(E) {
		goto a2
	}
	d = a2 | ap<<12
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae | base.I64_extend_i32_u(b+8)
	b7 = m.G1
	Fn217(m, b7+1881, b+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b5 = m.G2
	bD = base.I64_extend_i32_u(b5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD | base.I64_extend_i32_u(b+8)
	b6 = m.G1
	Fn217(m, b6+1881, b+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b3 = m.G2
	bC = base.I64_extend_i32_u(b3+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC | base.I64_extend_i32_u(b+8)
	b4 = m.G1
	Fn217(m, b4+1824, b+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af | base.I64_extend_i32_u(c+8)
	cg = m.G1
	Fn217(m, cg+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	ce = m.G2
	bF = base.I64_extend_i32_u(ce+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bF | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bF | base.I64_extend_i32_u(c+8)
	cf = m.G1
	Fn217(m, cf+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	cc = m.G2
	bE = base.I64_extend_i32_u(cc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE | base.I64_extend_i32_u(c+8)
	cd = m.G1
	Fn217(m, cd+1824, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aq = 0
	goto U
V:
	ar = aq
	goto W
X:
	as = ar
	goto Y
Z:
	at = as
	goto aa
ab:
	au = at
	goto ac
ad:
	av = au
	goto ae
af:
	aw = av
	goto ag
ah:
	ax = aw
	goto ai
aj:
	ay = ax
	goto ak
al:
	be = ay
	goto am
w:
	if uint32(A) < 4294967232 {
		x = j
		goto d
	}
	bg = l1 - l2
	if 4294967264 <= uint32(A) {
		goto a3
	}
	az = 2
a4:
	if uint32(bg) < uint32(az) {
		x = j
		goto d
	}
	k = az
a5:
	G = r + 4
	if k == 0 {
		goto s
	}
	bi = k + -7
	if uint32(k) < uint32(bi) {
		goto a6
	}
	aA = bi
a7:
	l = 0
a8:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o+l))))
	Y = base.I32_extend8_s(X)
	if Y < 0 {
		goto a9
	}
	if ((o+3)&-4-o-l)&3 != 0 {
		goto ba
	}
	if uint32(aA) <= uint32(l) {
		H = l
		goto t
	}
	Z = l
bb:
	bj = o + Z
	cx = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if (cx|cy)&-2139062144 != 0 {
		H = Z
		goto t
	}
	aB = Z + 8
	if uint32(aB) < uint32(aA) {
		Z = aB
		goto bb
	}
	H = aB
t:
	if uint32(k) <= uint32(H) {
		I = H
		goto k
	}
	ab = H
bc:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(o+ab))))
	if cF < 0 {
		I = ab
		goto k
	}
	bn = ab + 1
	if k != bn {
		ab = bn
		goto bc
	}
s:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
bd:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cG != 0 {
		x = j
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cH == 0 {
		goto be
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	J = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if J <= -1 {
		goto bf
	}
	e = J & 255
	goto f
bg:
	bh = 4
	if uint32(bg) < uint32(bh) {
		x = j
		goto d
	}
	if 4294967287 < uint32(A) {
		x = j
		goto d
	}
	k = bh
	goto a5
a3:
	if 4294967280 <= uint32(A) {
		goto bg
	}
	az = 3
	goto a4
a6:
	aA = 0
	goto a7
k:
	if uint32(I) < uint32(k) {
		l = I
		goto a8
	}
	goto s
ba:
	I = l + 1
	goto k
a9:
	q = 1103806595072
	cz = m.G1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+76202+X))))
	switch cA + -2 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
		g = q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = g | base.I64_extend_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto bd
o:
	I = aG + 1
	goto k
l:
	aF = l + 2
	if uint32(k) <= uint32(aF) {
		g = 0
		goto b
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(o+aF))))
	if cE <= -65 {
		aG = aF
		goto o
	}
	g = 2203318222848
	goto b
bk:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(o+bl))))
	switch X + -240 {
	case 0:
		goto bl
	default:
	case 4:
		goto bm
	}
	if 2 < uint32((Y+15)&255) {
		g = q
		goto b
	}
	if aD < -64 {
		goto p
	}
	g = q
	goto b
bn:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o+bk))))
	switch X + -224 {
	case 0:
		goto bo
	default:
	case 13:
		goto bp
	}
	if uint32((Y+31)&255) < 12 {
		goto bq
	}
	if Y&-2 != -18 {
		g = q
		goto b
	}
	if aa < -64 {
		goto l
	}
	g = q
	goto b
br:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(o+aC))))
	if -65 < cB {
		g = q
		goto b
	}
	aG = aC
	goto o
bj:
	bl = l + 1
	if uint32(bl) < uint32(k) {
		goto bk
	}
	g = 0
	goto b
bi:
	bk = l + 1
	if uint32(bk) < uint32(k) {
		goto bn
	}
	g = 0
	goto b
bh:
	aC = l + 1
	if uint32(aC) < uint32(k) {
		goto br
	}
	g = 0
	goto b
bp:
	if -97 < aa {
		g = q
		goto b
	}
	goto l
bo:
	if aa&-32 == -96 {
		goto l
	}
	g = q
	goto b
bq:
	if aa < -64 {
		goto l
	}
	g = q
	goto b
p:
	bm = l + 2
	if uint32(bm) < uint32(k) {
		goto bs
	}
	g = 0
	goto b
bm:
	if -113 < aD {
		g = q
		goto b
	}
	goto p
bl:
	if uint32((aD+112)&255) < 48 {
		goto p
	}
	g = q
	goto b
bs:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(o+bm))))
	if !(cC <= -65) {
		g = 2203318222848
		goto b
	}
	aE = l + 3
	if uint32(k) <= uint32(aE) {
		g = 0
		goto b
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(o+aE))))
	if cD < -64 {
		aG = aE
		goto o
	}
	g = 3302829850624
	goto b
be:
	cL = m.G1
	cM = m.G1
	Fn296(m, cM+76155, 43, cL+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	bo = cI & 63
	aH = J & 31
	if !(4294967263 < uint32(J)) {
		e = aH<<6 | bo
		goto f
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	bp = bo<<6 | cJ&63
	if !(4294967280 <= uint32(J)) {
		e = bp | aH<<12
		goto f
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	e = bp<<6 | cK&63 | aH<<18&1835008
	goto f
y:
	aI = 0
	goto z
A:
	aJ = aI
	goto B
C:
	aK = aJ
	goto D
E:
	aL = aK
	goto F
G:
	aM = aL
	goto H
I:
	aN = aM
	goto J
K:
	aO = aN
	goto L
M:
	aP = aO
	goto N
O:
	aQ = aP
	goto P
Q:
	bA = aQ
	goto R
}
func Fn3154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, b, aH, i, Q, o, aI, f, R, p, q, aJ, aK, aL, d, j int32
	var r, k, S, T, aM, U, V, s, W, X, Y, Z, aa, aN, aO, ab int32
	var t, g, ac, aP, ad, ae, af, aQ, u, v, ag, aR, aS, w, ah, aT int32
	var x, y, aU, aV, z, ai, aj, aW, aX, A, B, aY, aZ, C, ak, al int32
	var a0, a1, a2, a3, a4, a5, am, a6, e, l, D, n, an, ao, a7, ap int32
	var aq, E, ar, as, at, au, av, a8, a9, aw, F, h, ax, ba, ay, az int32
	var aA, bb, G, H, aB, bc, bd, I, aC, be, J, K, bf, bg, L, aD int32
	var bh, bi, N, O, bj, bk, P, aE, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, c int32
	var aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aI = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aH+209046, 7)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aI != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aJ = m.G1
	aK = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aJ+75101, q)
	a = m.M
	if aK != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aL = m.G0
	d = aL - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	aM = m.G1
	U = aM + 489720
	V = 10000
	s = base.I32_div_u_s(k, V)
	W = k - s*V
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	aa = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(U+Z<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(U+(W-Z*Y)&X<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aO)
	ab = r + T
	if 9999999 < uint32(k) {
		r = ab
		k = s
		goto i
	}
	t = ab
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	ag = v + -1
	aR = m.G1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+489720+u<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ag))) = uint8(aS)
	w = ag
m:
	ah = 1
	aT = Fn786(m, l1, ah, ah, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aT == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, bs+209096, 1)
	a = m.M
	c = bw
	goto a
e:
	a2 = m.G1
	a3 = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, a2+75102, 2)
	a = m.M
	if a3 != 0 {
		c = R
		goto a
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + 521756
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	am = base.I32_wrap_i64(aF)
	if am&33554432 != 0 {
		goto n
	}
	if am&67108864 != 0 {
		goto o
	}
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	an = e + 6 + D
	ao = -4
	a7 = m.G1
	ap = a7 + 489720
	aq = 10000
	E = base.I32_div_u_s(n, aq)
	ar = n - E*aq
	as = 65535
	at = 100
	au = base.I32_div_u_s(ar&as, at)
	av = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+au<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+ao))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+(ar-au*at)&as<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+-2))) = uint16(a9)
	aw = D + ao
	if 9999999 < uint32(n) {
		D = aw
		n = E
		goto q
	}
	F = aw
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	aB = H + -1
	bc = m.G1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+489720+G<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aB))) = uint8(bd)
	I = aB
u:
	aC = 1
	be = Fn786(m, b+24, aC, aC, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if be == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aY = m.G1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85823+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aZ)
	C = B + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		A = ak
		B = C
		goto v
	}
	al = 1
	a0 = m.G1
	a1 = Fn786(m, l1, al, a0+476257, 2, b+24+C+-1, 9-C)
	a = m.M
	if a1 == 0 {
		goto b
	}
	c = al
	goto a
f:
	x = f
	y = 9
w:
	aU = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+477012+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aV)
	z = y + -1
	ai = int32(uint32(x) >> 4)
	if ai != 0 {
		x = ai
		y = z
		goto w
	}
	aj = 1
	aW = m.G1
	aX = Fn786(m, l1, aj, aW+476257, 2, b+24+z+-1, 9-z)
	a = m.M
	if aX == 0 {
		goto b
	}
	c = aj
	goto a
j:
	ac = t + -2
	aP = m.G1
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(g&ad, ae)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+489720+(g-af*ae)&ad<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ac))) = uint16(aQ)
	u = af
	v = ac
	goto k
c:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn+75099, 2)
	a = m.M
	if br != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	bj = m.G1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+85823+N&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(bk)
	P = O + -1
	aE = int32(uint32(N) >> 4)
	if aE != 0 {
		N = aE
		O = P
		goto x
	}
	bl = m.G1
	bm = Fn786(m, b+24, 1, bl+476257, 2, b+40+P+-1, 9-P)
	a = m.M
	if bm == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	bf = m.G1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+477012+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(bg)
	L = K + -1
	aD = int32(uint32(J) >> 4)
	if aD != 0 {
		J = aD
		K = L
		goto y
	}
	bh = m.G1
	bi = Fn786(m, b+24, 1, bh+476257, 2, b+40+L+-1, 9-L)
	a = m.M
	if bi != 0 {
		goto d
	}
	goto c
r:
	ax = F + -2
	ba = m.G1
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(h&ay, az)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+489720+(h-aA*az)&ay<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+ax))) = uint16(bb)
	G = aA
	H = ax
	goto s
}
func Fn3195(m *base.Module, l0 int32) {
	a := m.M
	var a9, b, d, ba, bb, I, n, R, as, J, bc, q, A, S, bd, g int32
	var be, K, B, bf, at, T, bg, au, bh, av, bi, e, bj, aw, bk, bl int32
	var bm, bn, r, ax, s, ay, U, bo, az, bp, bq, aA, aB, V, aC, W int32
	var h, X, br, bs, bt, bu, t, C, Y, bv, i, bw, L, D, bx, aD int32
	var Z, by, aE, bz, aF, bA, N, bB, bC, u, aG, v, aH, aa, bD, aI int32
	var bE, bF, aJ, aK, ab, aL, ac, j, ad, bG, bH, bI, bJ, E, aM, bK int32
	var w, F, ae, bL, k, bM, O, G, bN, aN, af, bO, aO, bP, aP, bQ int32
	var c, bR, x, aQ, y, aR, ag, bS, aS, bT, bU, aT, aU, ah, aV, ai int32
	var l, aj, bV, bW, bX, bY, aW, z, bZ, P, aX, b0, o, ak, aY, aZ int32
	var b1, a0, a1, al, am, b2, b3, b4, b5, b6, an, f, ao, a2, b7, a3 int32
	var a4, b8, b9, ca, a5, cb, cc, cd, ce, cf, ap, cg, ch, p, aq, a6 int32
	var ci, a7, ar, cj, ck, cl, cm, cn, H, co, a8, cp, cq, cr, Q, cs int32
	var ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if ba != 1 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+80))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bb == I {
		goto c
	}
	n = d + 80
	R = b + 44
	as = b + 84
	J = d + 4
y:
	bc = m.G0
	q = bc - 16
	m.G0 = q
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(bd)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	if g == 0 {
		goto g
	}
	if uint32(g) < uint32(A) {
		goto z
	}
	if g == A {
		goto g
	}
A:
	bj = m.G1
	Fn258(m, S, A, g, A, bj+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 96
	return
r:
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if cu != I {
		goto y
	}
	goto c
a:
	bu = m.G0
	t = bu - 16
	m.G0 = t
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(bv)+80))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	if i == 0 {
		goto h
	}
	if uint32(i) < uint32(C) {
		goto B
	}
	if i == C {
		goto h
	}
C:
	bB = m.G1
	Fn258(m, Y, C, i, C, bB+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ax == s {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+88))
	U = *(*int32)(unsafe.Add(a, uint32(r)+84))
	bo = Fn3196(m, l0)
	a = m.M
	if bo != 10 {
		goto D
	}
	if U == -1 {
		goto E
	}
	az = 1
	aA = az
	aB = U + az
F:
	V = Fn3196(m, l0)
	a = m.M
	if 128 <= uint32(V) {
		goto G
	}
	W = 1
s:
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = aB
	h = W + ax
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto i
	}
	if uint32(h) < uint32(s) {
		goto H
	}
	if h == s {
		goto i
	}
I:
	bt = m.G1
	Fn258(m, X, s, h, s, bt+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if uint32(e+-9) < 5 {
		goto b
	}
	if e == 32 {
		goto b
	}
	if uint32(e) < 133 {
		goto a
	}
	aw = int32(uint32(e) >> 8)
	switch aw + -22 {
	case 0:
		goto K
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto a
	case 10:
		goto L
	case 26:
		goto M
	default:
	}
	if aw != 0 {
		goto a
	}
	bm = m.G1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+462138+e&255))))
	if bn&1 != 0 {
		goto b
	}
	goto a
g:
	if g == A {
		goto N
	}
	K = S + g
	B = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if B <= -1 {
		goto O
	}
	e = B & 255
j:
	m.G0 = q + 16
	goto J
z:
	be = int32(*(*int8)(unsafe.Add(a, uint32(S+g))))
	if be < -64 {
		goto A
	}
	goto g
P:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	e = au<<6 | bi&63 | T<<18&1835008
	goto j
N:
	bh = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(bh+32)<<32 | base.I64_extend_i32_u(q+4)
	av = m.G1
	Fn217(m, av+1099, q+8, av+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	at = bf & 63
	T = B & 31
	if !(4294967263 < uint32(B)) {
		e = T<<6 | at
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	au = at<<6 | bg&63
	if 4294967280 <= uint32(B) {
		goto P
	}
	e = au | T<<12
	goto j
K:
	if e != 5760 {
		goto a
	}
	goto b
L:
	bk = m.G1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+462138+e&255))))
	if bl&2 == 0 {
		goto a
	}
	goto b
M:
	if e != 12288 {
		goto a
	}
	goto b
d:
	goto r
E:
	bq = m.G1
	Fn247(m, bq+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if ay != -1 {
		aA = ay + 1
		aB = U
		goto F
	}
	bp = m.G1
	Fn247(m, bp+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if !(2048 <= uint32(V)) {
		W = 2
		goto s
	}
	if uint32(V) < 65536 {
		goto Q
	}
	aC = 4
R:
	W = aC
	goto s
Q:
	aC = 3
	goto R
i:
	if h == s {
		goto d
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(X+h))))
	if -1 < bs {
		goto d
	}
	goto d
H:
	br = int32(*(*int8)(unsafe.Add(a, uint32(X+h))))
	if br < -64 {
		goto I
	}
	goto i
S:
	if N != 35 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	cv = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG == v {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+84))
	bD = Fn3196(m, l0)
	a = m.M
	if bD != 10 {
		goto T
	}
	if aa == -1 {
		goto U
	}
	aI = 1
	aJ = aI
	aK = aa + aI
V:
	ab = Fn3196(m, l0)
	a = m.M
	if 128 <= uint32(ab) {
		goto W
	}
	ac = 1
t:
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = aK
	j = ac + aG
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = j
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto k
	}
	if uint32(j) < uint32(v) {
		goto X
	}
	if j == v {
		goto k
	}
Y:
	bI = m.G1
	Fn258(m, ad, v, j, v, bI+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if i == C {
		goto Z
	}
	L = Y + i
	D = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if D <= -1 {
		goto aa
	}
	N = D & 255
l:
	m.G0 = t + 16
	goto S
B:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(Y+i))))
	if bw < -64 {
		goto C
	}
	goto h
ab:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	N = aE<<6 | bA&63 | Z<<18&1835008
	goto l
Z:
	bz = m.G2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(bz+32)<<32 | base.I64_extend_i32_u(t+4)
	aF = m.G1
	Fn217(m, aF+1099, t+8, aF+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	aD = bx & 63
	Z = D & 31
	if !(4294967263 < uint32(D)) {
		N = Z<<6 | aD
		goto l
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	aE = aD<<6 | by&63
	if 4294967280 <= uint32(D) {
		goto ab
	}
	N = aE | Z<<12
	goto l
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bJ == I {
		goto m
	}
	E = 0
	aM = 1
ad:
	bK = m.G0
	w = bK - 16
	m.G0 = w
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(bL)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	if k == 0 {
		goto n
	}
	if uint32(k) < uint32(F) {
		goto ae
	}
	if k == F {
		goto n
	}
af:
	bR = m.G1
	Fn258(m, ae, F, k, F, bR+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ac
U:
	bF = m.G1
	Fn247(m, bF+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if aH != -1 {
		aJ = aH + 1
		aK = aa
		goto V
	}
	bE = m.G1
	Fn247(m, bE+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if !(2048 <= uint32(ab)) {
		ac = 2
		goto t
	}
	if uint32(ab) < 65536 {
		goto ag
	}
	aL = 4
ah:
	ac = aL
	goto t
ag:
	aL = 3
	goto ah
k:
	if j == v {
		goto e
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ad+j))))
	if -1 < bH {
		goto e
	}
	goto e
X:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(ad+j))))
	if bG < -64 {
		goto Y
	}
	goto k
m:
	cw = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(as))) = cw
	cc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cc
	cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = cx
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	cy = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if cf != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != cg {
		goto u
	}
	ch = m.G0
	p = ch - 16
	m.G0 = p
	aq = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	ci = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a7 = a6 << 1
	if uint32(aq) < uint32(a7) {
		goto aj
	}
	ar = aq
ak:
	Fn3691(m, p+aq, a6, ci, ar, 4, 36)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cj != 1 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	goto m
an:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+80))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == y {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+84))
	bS = Fn3196(m, l0)
	a = m.M
	if bS != 10 {
		goto ao
	}
	if ag == -1 {
		goto ap
	}
	aS = 1
	aT = aS
	aU = ag + aS
aq:
	ah = Fn3196(m, l0)
	a = m.M
	if 128 <= uint32(ah) {
		goto ar
	}
	ai = 1
v:
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = aU
	l = ai + aQ
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = l
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto o
	}
	if uint32(l) < uint32(y) {
		goto as
	}
	if l == y {
		goto o
	}
at:
	bX = m.G1
	Fn258(m, aj, y, l, y, bX+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if k == F {
		goto au
	}
	O = ae + k
	G = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if G <= -1 {
		goto av
	}
	c = G & 255
p:
	m.G0 = w + 16
	goto an
ae:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(ae+k))))
	if bM < -64 {
		goto af
	}
	goto n
aw:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	c = aO<<6 | bQ&63 | af<<18&1835008
	goto p
au:
	bP = m.G2
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(bP+32)<<32 | base.I64_extend_i32_u(w+4)
	aP = m.G1
	Fn217(m, aP+1099, w+8, aP+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	aN = bN & 63
	af = G & 31
	if !(4294967263 < uint32(G)) {
		c = af<<6 | aN
		goto p
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	aO = aN<<6 | bO&63
	if 4294967280 <= uint32(G) {
		goto aw
	}
	c = aO | af<<12
	goto p
ax:
	if c == 10 {
		goto m
	}
	bY = base.B2i32(uint32(c) < 128)
	if bY == 0 {
		goto ay
	}
	z = 1
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(z) <= uint32(bZ-E) {
		an = aM
		goto x
	}
	P = b + 20
	aX = 1
	b0 = m.G0
	o = b0 - 16
	m.G0 = o
	ak = z + E
	if uint32(z) <= uint32(ak) {
		goto az
	}
	aY = 0
	Fn257(m, aY, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto ax
ap:
	bU = m.G1
	Fn247(m, bU+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if aR != -1 {
		aT = aR + 1
		aU = ag
		goto aq
	}
	bT = m.G1
	Fn247(m, bT+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if !(2048 <= uint32(ah)) {
		ai = 2
		goto v
	}
	if uint32(ah) < 65536 {
		goto aA
	}
	aV = 4
aB:
	ai = aV
	goto v
aA:
	aV = 3
	goto aB
o:
	if l == y {
		goto f
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(aj+l))))
	if -1 < bW {
		goto f
	}
	goto f
as:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aj+l))))
	if bV < -64 {
		goto at
	}
	goto o
ay:
	if !(2048 <= uint32(c)) {
		z = 2
		goto w
	}
	if uint32(c) < 65536 {
		goto aC
	}
	aW = 4
aD:
	z = aW
	goto w
aC:
	aW = 3
	goto aD
x:
	f = an + E
	if uint32(c) < 128 {
		goto aE
	}
	ao = c&63 | -128
	a2 = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ao)
	b7 = a2 | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b7)
q:
	a5 = z + E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if cb != I {
		E = a5
		aM = an
		goto ad
	}
	goto am
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = b6
	goto x
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a0 = 8
	a1 = aZ << 1
	if uint32(ak) < uint32(a1) {
		goto aH
	}
	al = ak
aI:
	if uint32(al) < uint32(a0) {
		goto aJ
	}
	am = al
aK:
	Fn3691(m, o+4, aZ, b1, am, aX, aX)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b2 != 1 {
		goto aL
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, b3, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	al = a1
	goto aI
aJ:
	am = a0
	goto aK
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b5
	m.G0 = o + 16
	goto aG
aE:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c)
	goto q
aF:
	a3 = int32(uint32(c) >> 12)
	a4 = a2&63 | -128
	if !(65535 < uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a4)
		b8 = a3 | 224
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b8)
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a4)
	b9 = a3&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(b9)
	ca = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ca)
	goto q
ai:
	cq = m.G1
	cr = m.G0
	Q = cr - 16
	m.G0 = Q
	cs = m.G2
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(cs+68)<<32 | base.I64_extend_i32_u(Q+15)
	ct = m.G1
	Fn217(m, ct+3861, Q, cq+534780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = cn + ap*36
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = co
	cB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(H))) = cE
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + a8
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp + a8
	goto r
aj:
	ar = a7
	goto ak
al:
	cm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cm
	m.G0 = p + 16
	goto u
}
func Fn3276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, A, B, C, D, ab, ac, E, ad, c, ae, j, af int32
	var k, ag, l, F, ah, q, r, ai, G, H, aj, ak, I, n, J, al int32
	var am, s, K, an, ao, ap, t, L, h, u, aq, ar, as, v, N, O int32
	var w, P, at, o, Q, R, S, au, av, aw, ax, T int32
	var U, p, x, V, ay, az, f, y, z, g, W, X, i, d, e int64
	Y = m.G0
	b = Y - 1392
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+77)))
	if Z != 0 {
		goto e
	}
	d = 0
	e = 2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	base.MemoryCopy(m, l0+16, b, int32(640))
	m.G0 = b + 1392
	return
e:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+728)) = uint16(aa)
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+700)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+731)) = uint16(C)
	if B == A {
		goto f
	}
	D = B
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+730)) = uint8(D)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 1 {
		E = 2097152
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = ac
h:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+733)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 42949672961
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 12884901889
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p
	x = 4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	V = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	c = b + 736
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(j) <= uint32(af-k) {
		goto i
	}
	Fn3153(m, b+748, k, j, 4, 12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = ag
j:
	F = j * 12
	if F == 0 {
		q = l
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, ah+l*12, ae, F)
	q = l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	r = q + j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto l
	}
	Fn3146(m, c)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(G))) = 17179869184
	n = G
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J != 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al != 1 {
		s = n
		goto o
	}
	Fn3146(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = am
o:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 17179869184
	L = s
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 33686018
	u = 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aq = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aq)
	ar = 514
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	y = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 10000
	z = 4
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	as = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 250
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 721141097979576833
	*(*int32)(unsafe.Add(a, uint32(b)+106)) = -16645630
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	base.MemoryCopy(m, b+232, b+736, int32(80))
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1000
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	v = Fn3264(m, b, b+640)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	if N < h {
		goto q
	}
	Fn3265(m, b+736, v, l2)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if O == 255 {
		goto b
	}
	if O == 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P + -1
	if P != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+52))
	Fn3133(m, w, at)
	a = m.M
b:
	Fn3255(m, b+96)
	a = m.M
	g = 2
	W = *(*int64)(unsafe.Add(a, uint32(b)+736))
	X = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if base.B2i32(W^g|X == 0) == 0 {
		goto r
	}
	i = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if 40 < o {
		d = i
		e = g
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+760))
	R = 33
	if R < o {
		goto s
	}
	S = R
t:
	switch S + -33 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		d = i
		e = g
		goto a
	}
f:
	D = C
	goto g
i:
	if j == 0 {
		q = k
		goto c
	}
	l = k
	goto j
k:
	H = r + -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int64)(unsafe.Add(a, uint32(aj+H*12)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto w
	}
	Fn3146(m, c)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(I))) = ay
	n = I
	goto m
n:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int64)(unsafe.Add(a, uint32(an+K*12)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao != 1 {
		t = n
		goto x
	}
	Fn3146(m, c)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = ap
x:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = az
	L = t
	goto p
d:
	m.Env.Free(m, T)
	a = m.M
	d = i
	e = g
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.MemoryCopy(m, b, b+752, int32(640))
	d = X
	e = W
	goto a
v:
	if Q <= 0 {
		d = i
		e = g
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+764))
	m.Env.Free(m, ax)
	a = m.M
	d = i
	e = g
	goto a
u:
	if o == -1 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if au == 0 {
		d = i
		e = g
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+784))
	T = av
	goto d
s:
	S = o
	goto t
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if aw != 0 {
		T = Q
		goto d
	}
	d = i
	e = g
	goto a
}
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aD, b, aE, aF, z, aG, aH, aI, A, B, aJ, aK, aL, s, C, D int32
	var aM, E, F, aN, G, H, I, aO, J, aP, t, K, aQ, c, L, N int32
	var aR, O, aS, e, f, aT, P, Q, aU, aV, h, aW, R, u, S, o int32
	var i, j, aX, T, aY, p, U, V, W, X, Y, Z, aa, ab, ac, g int32
	var aZ, ad, ae, a0, a1, k, a2, af, v, ag, q, l, n, a3, ah, a4 int32
	var r, ai, aj, ak, al, am, an, ao, ap, aq, a5, a6, a7, a8, a9, w int32
	var ar, ba, d, as, at, bb, bc, bd, au, be, av, aw int32
	var ax, x, ay, bf, az, y, aA, bg, aB, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, aC int64
	aD = m.G0
	b = aD - 112
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if aE == -1 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+304))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+308))
	if aG != aH {
		goto b
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+600))
	if aI == -1 {
		goto f
	}
	Fn3346(m, b+64, l1+1380, l2+600, l3, l4, l5)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 2 {
		goto g
	}
	au = A
h:
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	av = be
	aw = au
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	m.G0 = b + 112
	return
j:
	bc = m.G1
	bd = m.G1
	Fn217(m, bd+203491, 51, bc+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	w = m.G1
	ar = 16
	ba = m.G0
	d = ba - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 475794
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w + 528952
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + ar
	as = m.G2
	aC = 32
	at = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(as+28)<<(uint(aC)%64) | base.I64_extend_i32_u(d+at)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(as+at)<<(uint(aC)%64) | base.I64_extend_i32_u(d)
	bb = m.G1
	Fn217(m, bb+3518, d+ar, w+530696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a7 = m.G1
	a8 = m.G1
	Fn296(m, a8+76155, 43, a7+530680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+1352))
	if B == 2 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if aJ != 1 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if 128 < uint32(aK) {
		goto a
	}
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+1356))
	if B&1 != 0 {
		goto l
	}
	s = 2097152
m:
	C = int32(uint32(s)>>5) + base.B2i32(s&24 != 0)
	if 134217728 <= uint32(C) {
		goto n
	}
	D = C << 5
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+1376))
	E = *(*int32)(unsafe.Add(a, uint32(aM)+336))
	if E == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	G = F - aN
	if uint32(F) < uint32(G) {
		goto p
	}
	H = G
q:
	I = base.I32_div_u_s(D, E)
	if uint32(I-base.B2i32(I != 0)) < uint32(H) {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+724))
	if aO != -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+748)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l2)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+724)) = 17179869184
r:
	Fn3347(m, b+64, l1+1352, l2+724, l3, l4, l5)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J != 2 {
		au = J
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	t = m.G1
	K = 16
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 528952
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + K
	L = m.G2
	ax = 32
	N = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(L+28)<<(uint(ax)%64) | base.I64_extend_i32_u(c+N)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(L+N)<<(uint(ax)%64) | base.I64_extend_i32_u(c)
	aR = m.G1
	Fn217(m, aR+3518, c+K, t+528968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = l1 + 1328
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+616))
	if aS != -1 {
		goto s
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	ay = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869184
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+336))
	Fn3256(m, e, aT)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)+324))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if Q != 0 {
		goto t
	}
	h = 0
u:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	aW = *(*int32)(unsafe.Add(a, uint32(f)+348))
	R = aW << 1
	if uint32(R) < uint32(h) {
		goto v
	}
	u = R
w:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(f)+336)))
	az = bf * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(az)>>32)) != 0 {
		goto c
	}
	S = base.I32_wrap_i64(az)
	o = S + u
	if uint32(o) < uint32(S) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(o) <= uint32(i) {
		ab = o
		goto x
	}
	j = o - i
	aX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(j) <= uint32(aX-i) {
		p = i
		goto y
	}
	T = 4
	Fn3153(m, b+44, i, j, T, T)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	p = aY
y:
	U = *(*int32)(unsafe.Add(a, uint32(e)+32))
	V = 2
	W = U + p<<(uint(V)%32)
	if uint32(j) < uint32(V) {
		Z = p
		aa = W
		goto z
	}
	X = j<<2 + -4
	if X == 0 {
		goto A
	}
	base.MemoryFill(m, W, int32(0), X)
A:
	Y = p + j
	Z = Y + -1
	aa = U + Y<<2 + -4
z:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = Z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ab
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aA = 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
	g = b + 64
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+336))
	Fn3256(m, g, aZ)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(f)+324))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if ae != 0 {
		goto B
	}
	k = 0
C:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = k
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+348))
	af = a2 << 1
	if uint32(af) < uint32(k) {
		goto D
	}
	v = af
E:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+336)))
	aB = bg * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(aB)>>32)) != 0 {
		goto d
	}
	ag = base.I32_wrap_i64(aB)
	q = ag + v
	if uint32(q) < uint32(ag) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if uint32(q) <= uint32(l) {
		ap = q
		goto F
	}
	n = q - l
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(n) <= uint32(a3-l) {
		r = l
		goto G
	}
	ah = 4
	Fn3153(m, b+92, l, n, ah, ah)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	r = a4
G:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aj = 2
	ak = ai + r<<(uint(aj)%32)
	if uint32(n) < uint32(aj) {
		an = r
		ao = ak
		goto H
	}
	al = n<<2 + -4
	if al == 0 {
		goto I
	}
	base.MemoryFill(m, ak, int32(0), al)
I:
	am = r + n
	an = am + -1
	ao = ai + am<<2 + -4
H:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = an + 1
F:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(l2)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+616)) = 17179869184
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+628)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+636)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+644)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+652)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+660)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+668)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+676)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+684)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+692)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+700)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l2)+708)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l2)+716)) = bs
s:
	Fn3348(m, b+8, O, l2+616, l3, l4, l5)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = a5
	aw = a6
	goto i
n:
	D = -1
	goto o
l:
	s = aL << 3
	goto m
p:
	H = 0
	goto q
t:
	aU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+Q<<3+-4)))
	h = aV
	goto u
v:
	u = h
	goto w
c:
	ac = m.G1
	Fn191(m, ac+208156, 34, ac+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+ae<<3+-4)))
	k = a1
	goto C
D:
	v = k
	goto E
d:
	aq = m.G1
	Fn191(m, aq+208156, 34, aq+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, b, aH, aI, i, Q, o, aJ, f, R, p, q, aK, aL, aM, d int32
	var j, r, k, S, T, aN, U, V, s, W, X, Y, Z, aa, aO, aP int32
	var ab, t, g, ac, aQ, ad, ae, af, aR, u, v, ag, aS, aT, w, ah int32
	var aU, x, y, aV, aW, z, ai, aj, aX, aY, A, B, aZ, a0, C, ak int32
	var al, a1, a2, a3, a4, a5, a6, am, a7, e, l, D, n, an, ao, a8 int32
	var ap, aq, E, ar, as, at, au, av, a9, ba, aw, F, h, ax, bb, ay int32
	var az, aA, bc, G, H, aB, bd, be, I, aC, bf, J, K, bg, bh, L int32
	var aD, bi, bj, N, O, bk, bl, P, aE, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, c int32
	var aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aJ = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aH+208620, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aJ != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aK = m.G1
	aL = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aK+75101, q)
	a = m.M
	if aL != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aM = m.G0
	d = aM - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	aN = m.G1
	U = aN + 489720
	V = 10000
	s = base.I32_div_u_s(k, V)
	W = k - s*V
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	aa = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(U+Z<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(U+(W-Z*Y)&X<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aP)
	ab = r + T
	if 9999999 < uint32(k) {
		r = ab
		k = s
		goto i
	}
	t = ab
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	ag = v + -1
	aS = m.G1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+489720+u<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ag))) = uint8(aT)
	w = ag
m:
	ah = 1
	aU = Fn786(m, l1, ah, ah, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aU == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, bu, bt+209096, 1)
	a = m.M
	c = bx
	goto a
e:
	a3 = m.G1
	a4 = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, a3+75102, 2)
	a = m.M
	if a4 != 0 {
		c = R
		goto a
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6 + 521756
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	am = base.I32_wrap_i64(aF)
	if am&33554432 != 0 {
		goto n
	}
	if am&67108864 != 0 {
		goto o
	}
	a7 = m.G0
	e = a7 - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	an = e + 6 + D
	ao = -4
	a8 = m.G1
	ap = a8 + 489720
	aq = 10000
	E = base.I32_div_u_s(n, aq)
	ar = n - E*aq
	as = 65535
	at = 100
	au = base.I32_div_u_s(ar&as, at)
	av = 1
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+au<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+ao))) = uint16(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ap+(ar-au*at)&as<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+-2))) = uint16(ba)
	aw = D + ao
	if 9999999 < uint32(n) {
		D = aw
		n = E
		goto q
	}
	F = aw
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	aB = H + -1
	bd = m.G1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+489720+G<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aB))) = uint8(be)
	I = aB
u:
	aC = 1
	bf = Fn786(m, b+24, aC, aC, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if bf == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aZ = m.G1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85823+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(a0)
	C = B + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		A = ak
		B = C
		goto v
	}
	al = 1
	a1 = m.G1
	a2 = Fn786(m, l1, al, a1+476257, 2, b+24+C+-1, 9-C)
	a = m.M
	if a2 == 0 {
		goto b
	}
	c = al
	goto a
f:
	x = f
	y = 9
w:
	aV = m.G1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+477012+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aW)
	z = y + -1
	ai = int32(uint32(x) >> 4)
	if ai != 0 {
		x = ai
		y = z
		goto w
	}
	aj = 1
	aX = m.G1
	aY = Fn786(m, l1, aj, aX+476257, 2, b+24+z+-1, 9-z)
	a = m.M
	if aY == 0 {
		goto b
	}
	c = aj
	goto a
j:
	ac = t + -2
	aQ = m.G1
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(g&ad, ae)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+489720+(g-af*ae)&ad<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ac))) = uint16(aR)
	u = af
	v = ac
	goto k
c:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, bp, bo+75099, 2)
	a = m.M
	if bs != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	bk = m.G1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+85823+N&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(bl)
	P = O + -1
	aE = int32(uint32(N) >> 4)
	if aE != 0 {
		N = aE
		O = P
		goto x
	}
	bm = m.G1
	bn = Fn786(m, b+24, 1, bm+476257, 2, b+40+P+-1, 9-P)
	a = m.M
	if bn == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	bg = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+477012+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(bh)
	L = K + -1
	aD = int32(uint32(J) >> 4)
	if aD != 0 {
		J = aD
		K = L
		goto y
	}
	bi = m.G1
	bj = Fn786(m, b+24, 1, bi+476257, 2, b+40+L+-1, 9-L)
	a = m.M
	if bj != 0 {
		goto d
	}
	goto c
r:
	ax = F + -2
	bb = m.G1
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(h&ay, az)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+489720+(h-aA*az)&ay<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+ax))) = uint16(bc)
	G = aA
	H = ax
	goto s
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, d, r, k, t, Z, aa, ab, ac, l, C, D, n, o, ad int32
	var u, ae, af, ag, ah, E, F, v, ai, aj, p, g, G, w, h, H int32
	var I, s, ak, J, K, L, N, O, x, y, i, P, Q, al, am, R int32
	var an, ao, ap, aq, e int32
	var S, T, U, V, f, c, z, W, A, X, q, j, B int64
	_ = ad
	Y = m.G0
	b = Y - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+255)))
	if t == 255 {
		goto i
	}
	Z = m.G1
	aa = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, Z+209084, 12)
	a = m.M
	if aa == 0 {
		goto j
	}
	e = 1
a:
	m.G0 = b + 32
	return e
j:
	l = t + 2
	C = 8
	D = m.G2
	S = 32
	T = base.I64_extend_i32_u(D+373) << (uint(S) % 64)
	U = base.I64_extend_i32_u(b + 12)
	V = T | base.I64_extend_i32_u(b+C)
	n = 0
k:
	o = n + 1
	ad = base.B2i32(o == l)
	if o == l {
		u = t<<(uint(C)%32) + 256
		goto l
	}
	if uint32(l) <= uint32(n) {
		goto m
	}
	u = n
l:
	if n == 0 {
		goto c
	}
	ae = m.G1
	af = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, ae+208540, 2)
	a = m.M
	if af == 0 {
		goto c
	}
	e = 1
	goto a
i:
	ab = m.G1
	ac = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, ab+209097, 25)
	a = m.M
	e = ac
	goto a
n:
	e = v
	goto a
c:
	E = u & 255
	if o == l {
		goto o
	}
	F = E
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(D+39)<<(uint(S)%64) | U
	v = 1
	ai = m.G1
	aj = Fn421(m, d, r, ai+30722, b+16)
	a = m.M
	if aj != 0 {
		e = v
		goto a
	}
	f = 2
	p = 0
d:
	if o == l {
		goto q
	}
	c = f
	g = p
e:
	G = 256
	if uint32(G) < uint32(g) {
		goto r
	}
	w = G
s:
	h = g
t:
	if w != h {
		goto u
	}
	H = 257
	if uint32(g) < uint32(H) {
		goto v
	}
	I = w
w:
	q = c
	x = I
f:
	j = q
	B = q&-256 | 2
	y = x
	i = base.I32_wrap_i64(int64(uint64(q) >> 32))
x:
	if j&255 == 2 {
		goto y
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	P = 255
	if base.I32_wrap_i64(j)&P != i&P {
		goto g
	}
	if i&1 == 0 {
		goto z
	}
	if base.I32_wrap_i64(int64(uint64(j)>>16))&65535 == int32(uint32(i)>>16) {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T | U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	ap = m.G1
	aq = Fn421(m, d, r, ap+485, b+16)
	a = m.M
	if aq == 0 {
		f = B
		p = y
		goto d
	}
	goto n
m:
	ag = m.G1
	ah = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, ag+209096, 1)
	a = m.M
	e = ah
	goto a
o:
	F = int32(uint32(u) >> 8)
	goto p
h:
	j = W
	B = X | A<<40 + A<<8
	y = N
	i = O
	goto x
q:
	if uint32(p) <= 256 {
		goto A
	}
	q = f
	x = p
	goto f
r:
	w = g
	goto s
B:
	z = base.I64_extend_i32_u(h)
	if c&255 == 2 {
		goto C
	}
	J = base.I32_wrap_i64(int64(uint64(c) >> 32))
	if J&1 != 0 {
		goto D
	}
	K = base.I32_wrap_i64(int64(uint64(c)>>40)) & 255
E:
	if K+1 == h&255 {
		goto F
	}
	W = c
	N = s
	O = J
	A = z
	X = 0
	goto h
u:
	s = h + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if ak != E {
		h = s
		goto t
	}
	goto B
v:
	I = H
	goto w
F:
	c = z<<40 | c&4294967295
	g = s
	goto e
C:
	c = z * 1099511628032
	g = s
	goto e
D:
	K = base.I32_wrap_i64(int64(uint64(c) >> 48))
	goto E
A:
	L = 257
	if f&255 == 2 {
		q = 72057598349672449
		x = L
		goto f
	}
	W = f
	N = L
	O = base.I32_wrap_i64(int64(uint64(f) >> 32))
	A = 65536
	X = 4294967297
	goto h
y:
	R = 1
	an = m.G1
	ao = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, an+476293, R)
	a = m.M
	if ao == 0 {
		n = o
		goto k
	}
	e = R
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	al = m.G1
	am = Fn421(m, d, r, al+3861, b+16)
	a = m.M
	if am == 0 {
		f = B
		p = y
		goto d
	}
	e = v
	goto a
z:
	Q = 255
	if base.I32_wrap_i64(int64(uint64(j)>>8))&Q != int32(uint32(i)>>8)&Q {
		goto g
	}
	goto b
	goto b
}
func Fn3376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, h, z, A, d, k, g, B, l, C, n, D, E, o, F int32
	var G, i, p, H, I, q, r, J, K, j, s, t, u, L, N, O int32
	var P, v, w, e, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, x, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, c int32
	var aB int64
	y = m.G0
	b = y - 48
	m.G0 = b
	h = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z&h == 0 {
		goto f
	}
	A = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, A+473920, 4)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	l = l0 + 16
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C&128 != 0 {
		goto g
	}
	n = 1
	D = m.G1
	E = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, D+75101, n)
	a = m.M
	if E != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	o = m.G1
	F = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, o+208964, 7)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = 1
	p = 4
	H = m.G2
	I = Fn302(m, b+20, o+209654, p, b+p, H+372)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if r != i {
		goto h
	}
	if q&1 == 0 {
		goto i
	}
h:
	if r != 0 {
		c = i
		goto a
	}
	if q&1 == 0 {
		goto b
	}
	c = i
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
f:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+473916, 4)
	a = m.M
	c = aA
	goto a
b:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+209096, 1)
	a = m.M
	c = av
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if ag&128 != 0 {
		goto j
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+75274, 2)
	a = m.M
	if al == 0 {
		goto b
	}
	c = 1
	goto a
g:
	J = m.G1
	K = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, J+75102, 2)
	a = m.M
	if K != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = m.G1
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 521756
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	t = 4
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	L = Fn838(m, u, j+208964, 7)
	a = m.M
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(L)
	O = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	P = Fn302(m, b+40, j+209654, t, b+36, O+372)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if w != s {
		goto d
	}
	if v&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if Q&128 != 0 {
		goto k
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75274, 2)
	a = m.M
	if V != 0 {
		goto c
	}
e:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75099, 2)
	a = m.M
	if af == 0 {
		goto b
	}
	c = 1
	goto a
k:
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+208578, 1)
	a = m.M
	if aa != 0 {
		goto c
	}
	goto e
d:
	if w != 0 {
		goto c
	}
	if v&1 == 0 {
		goto e
	}
	goto c
j:
	am = m.G1
	x = 1
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+208578, x)
	a = m.M
	if aq != 0 {
		c = x
		goto a
	}
	goto b
	goto b
}
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, b, aH, i, Q, o, aI, f, R, p, q, aJ, aK, aL, d, j int32
	var r, k, S, T, aM, U, V, s, W, X, Y, Z, aa, aN, aO, ab int32
	var t, g, ac, aP, ad, ae, af, aQ, u, v, ag, aR, aS, w, ah, aT int32
	var x, y, aU, aV, z, ai, aj, aW, aX, A, B, aY, aZ, C, ak, al int32
	var a0, a1, a2, a3, a4, a5, am, a6, e, l, D, n, an, ao, a7, ap int32
	var aq, E, ar, as, at, au, av, a8, a9, aw, F, h, ax, ba, ay, az int32
	var aA, bb, G, H, aB, bc, bd, I, aC, be, J, K, bf, bg, L, aD int32
	var bh, bi, N, O, bj, bk, P, aE, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, c int32
	var aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aI = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aH+208620, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aI != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aJ = m.G1
	aK = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aJ+75101, q)
	a = m.M
	if aK != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aL = m.G0
	d = aL - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	aM = m.G1
	U = aM + 489720
	V = 10000
	s = base.I32_div_u_s(k, V)
	W = k - s*V
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	aa = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(U+Z<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(U+(W-Z*Y)&X<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aO)
	ab = r + T
	if 9999999 < uint32(k) {
		r = ab
		k = s
		goto i
	}
	t = ab
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	ag = v + -1
	aR = m.G1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+489720+u<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ag))) = uint8(aS)
	w = ag
m:
	ah = 1
	aT = Fn786(m, l1, ah, ah, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aT == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, bs+209096, 1)
	a = m.M
	c = bw
	goto a
e:
	a2 = m.G1
	a3 = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, a2+75102, 2)
	a = m.M
	if a3 != 0 {
		c = R
		goto a
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + 521756
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	am = base.I32_wrap_i64(aF)
	if am&33554432 != 0 {
		goto n
	}
	if am&67108864 != 0 {
		goto o
	}
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	an = e + 6 + D
	ao = -4
	a7 = m.G1
	ap = a7 + 489720
	aq = 10000
	E = base.I32_div_u_s(n, aq)
	ar = n - E*aq
	as = 65535
	at = 100
	au = base.I32_div_u_s(ar&as, at)
	av = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+au<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+ao))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+(ar-au*at)&as<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+-2))) = uint16(a9)
	aw = D + ao
	if 9999999 < uint32(n) {
		D = aw
		n = E
		goto q
	}
	F = aw
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	aB = H + -1
	bc = m.G1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+489720+G<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aB))) = uint8(bd)
	I = aB
u:
	aC = 1
	be = Fn786(m, b+24, aC, aC, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if be == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aY = m.G1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85823+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aZ)
	C = B + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		A = ak
		B = C
		goto v
	}
	al = 1
	a0 = m.G1
	a1 = Fn786(m, l1, al, a0+476257, 2, b+24+C+-1, 9-C)
	a = m.M
	if a1 == 0 {
		goto b
	}
	c = al
	goto a
f:
	x = f
	y = 9
w:
	aU = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+477012+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aV)
	z = y + -1
	ai = int32(uint32(x) >> 4)
	if ai != 0 {
		x = ai
		y = z
		goto w
	}
	aj = 1
	aW = m.G1
	aX = Fn786(m, l1, aj, aW+476257, 2, b+24+z+-1, 9-z)
	a = m.M
	if aX == 0 {
		goto b
	}
	c = aj
	goto a
j:
	ac = t + -2
	aP = m.G1
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(g&ad, ae)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+489720+(g-af*ae)&ad<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ac))) = uint16(aQ)
	u = af
	v = ac
	goto k
c:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn+75099, 2)
	a = m.M
	if br != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	bj = m.G1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+85823+N&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(bk)
	P = O + -1
	aE = int32(uint32(N) >> 4)
	if aE != 0 {
		N = aE
		O = P
		goto x
	}
	bl = m.G1
	bm = Fn786(m, b+24, 1, bl+476257, 2, b+40+P+-1, 9-P)
	a = m.M
	if bm == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	bf = m.G1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+477012+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(bg)
	L = K + -1
	aD = int32(uint32(J) >> 4)
	if aD != 0 {
		J = aD
		K = L
		goto y
	}
	bh = m.G1
	bi = Fn786(m, b+24, 1, bh+476257, 2, b+40+L+-1, 9-L)
	a = m.M
	if bi != 0 {
		goto d
	}
	goto c
r:
	ax = F + -2
	ba = m.G1
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(h&ay, az)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+489720+(h-aA*az)&ay<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+ax))) = uint16(bb)
	G = aA
	H = ax
	goto s
}
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bV, b, bW, r, aL, v, bX, bY, w, bZ, b0, b1, d, aM, k, aN int32
	var b2, aO, aP, b3, x, y, aQ, b4, b5, z, aR, b6, b7, A, B, b8 int32
	var aS, b9, C, aT, ca, cb, cc, D, E, cd, aU, ce, F, aV, cf, cg int32
	var G, ch, ci, cj, H, ck, aW, s, cl, e, aX, l, aY, cm, aZ, a0 int32
	var cn, I, J, a1, co, cp, K, a2, cq, cr, L, N, cs, a3, ct, O int32
	var a4, cu, cv, cw, P, Q, cx, a5, cy, R, a6, cz, cA, S, cB, cC int32
	var cD, cE, cF, a7, j, cG, cH, cI, cJ, cK, T, cL, a8, t, cM, f int32
	var a9, n, ba, cN, bb, bc, cO, U, V, bd, cP, cQ, W, be, cR, cS int32
	var X, Y, cT, bf, cU, Z, bg, cV, cW, cX, aa, ab, cY, bh, cZ, ac int32
	var bi, c0, c1, ad, c2, c3, c4, c5, c6, c7, g, bj, o, bk, c8, bl int32
	var bm, c9, ae, af, bn, da, db, ag, bo, dc, dd, ah, ai, de, bp, df int32
	var aj, bq, dg, dh, di, ak, al, dj, br, dk, am, bs, dl, dm, an, dn int32
	var bt, do, dp, dq, dr, ds, ao, dt, bu, bv, bw, u, du, h, ap, bx int32
	var p, by, dv, bz, bA, dw, aq, ar, bB, dx, dy, as, bC, dz, dA, at int32
	var au, dB, bD, dC, av, bE, dD, dE, dF, aw, ax, dG, bF, dH, ay, bG int32
	var dI, dJ, az, dK, dL, dM, dN, dO, dP, i, aA, bH, q, bI, dQ, bJ int32
	var bK, dR, aB, aC, bL, dS, dT, aD, bM, dU, dV, aE, aF, dW, bN, dX int32
	var aG, bO, dY, dZ, d0, aH, aI, d1, bP, d2, aJ, bQ, d3, d4, aK, d5 int32
	var d6, bR, bS, d7, d8, d9, c int32
	var bT, ea, bU, eb int64
	bV = m.G0
	b = bV - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 2
	bW = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bX = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, r, bW+209578, 7)
	a = m.M
	if bX == 0 {
		goto j
	}
	c = 1
a:
	m.G0 = b + 48
	return c
j:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bY&128 != 0 {
		goto k
	}
	w = 1
	bZ = m.G1
	b0 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, r, bZ+75101, w)
	a = m.M
	if b0 != 0 {
		c = w
		goto a
	}
	b1 = m.G0
	d = b1 - 16
	m.G0 = d
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM&33554432 != 0 {
		goto l
	}
	if aM&67108864 != 0 {
		goto m
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(k) < 10 {
		x = 3
		y = k
		goto n
	}
	aN = 1
	b2 = m.G1
	aO = 100
	aP = base.I32_div_u_s(k, aO)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+489720+(k-aP*aO)&255<<(uint(aN)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(b3)
	x = aN
	y = aP
n:
	if k == 0 {
		goto o
	}
	if y == 0 {
		z = x
		goto p
	}
o:
	aQ = x + -1
	b4 = m.G1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+489720+y<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aQ))) = uint8(b5)
	z = aQ
p:
	aR = 1
	b6 = Fn786(m, l1, aR, aR, 0, d+11+z, z^3)
	a = m.M
	G = b6
b:
	m.G0 = d + 16
	if G != 0 {
		c = w
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = ch
q:
	j = l0 + 1
	if a7&8388608 != 0 {
		goto r
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, cH, cG+208540, 2)
	a = m.M
	if cK == 0 {
		goto s
	}
	c = 1
	goto a
k:
	ci = m.G1
	cj = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, r, ci+75102, 2)
	a = m.M
	if cj == 0 {
		goto t
	}
	c = 1
	goto a
m:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	D = 3
	E = cc
u:
	cd = m.G1
	aU = 15
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+85823+E&aU))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+D+-2))) = uint8(ce)
	F = D + -1
	aV = int32(uint32(E)>>4) & aU
	if aV != 0 {
		D = F
		E = aV
		goto u
	}
	cf = m.G1
	cg = Fn786(m, l1, 1, cf+476257, 2, d+14+F+-1, 3-F)
	a = m.M
	G = cg
	goto b
l:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	A = 3
	B = b7
v:
	b8 = m.G1
	aS = 15
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+477012+B&aS))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+A+-2))) = uint8(b9)
	C = A + -1
	aT = int32(uint32(B)>>4) & aS
	if aT != 0 {
		A = C
		B = aT
		goto v
	}
	ca = m.G1
	cb = Fn786(m, l1, 1, ca+476257, 2, d+9+C+-1, 3-C)
	a = m.M
	G = cb
	goto b
t:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck + 521756
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aW = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aW
	s = b + 32
	cl = m.G0
	e = cl - aW
	m.G0 = e
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aX&33554432 != 0 {
		goto w
	}
	if aX&67108864 != 0 {
		goto x
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(l) < 10 {
		I = 3
		J = l
		goto y
	}
	aY = 1
	cm = m.G1
	aZ = 100
	a0 = base.I32_div_u_s(l, aZ)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm+489720+(l-a0*aZ)&255<<(uint(aY)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cn)
	I = aY
	J = a0
y:
	if l == 0 {
		goto z
	}
	if J == 0 {
		K = I
		goto A
	}
z:
	a1 = I + -1
	co = m.G1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+489720+J<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+11+a1))) = uint8(cp)
	K = a1
A:
	a2 = 1
	cq = Fn786(m, s, a2, a2, 0, e+11+K, K^3)
	a = m.M
	S = cq
c:
	m.G0 = e + 16
	if S != 0 {
		c = H
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, cC, cB+75099, 2)
	a = m.M
	if cF != 0 {
		c = H
		goto a
	}
	a7 = base.I32_wrap_i64(bT)
	goto q
x:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	P = 3
	Q = cw
B:
	cx = m.G1
	a5 = 15
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+85823+Q&a5))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+P+-2))) = uint8(cy)
	R = P + -1
	a6 = int32(uint32(Q)>>4) & a5
	if a6 != 0 {
		P = R
		Q = a6
		goto B
	}
	cz = m.G1
	cA = Fn786(m, s, 1, cz+476257, 2, e+14+R+-1, 3-R)
	a = m.M
	S = cA
	goto c
w:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = 3
	N = cr
C:
	cs = m.G1
	a3 = 15
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+477012+N&a3))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+L+-2))) = uint8(ct)
	O = L + -1
	a4 = int32(uint32(N)>>4) & a3
	if a4 != 0 {
		L = O
		N = a4
		goto C
	}
	cu = m.G1
	cv = Fn786(m, s, 1, cu+476257, 2, e+9+O+-1, 3-O)
	a = m.M
	S = cv
	goto c
d:
	if bt&8388608 != 0 {
		goto D
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	ds = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, dp, do+208540, 2)
	a = m.M
	if ds == 0 {
		goto E
	}
	c = 1
	goto a
s:
	c7 = m.G0
	g = c7 - 16
	m.G0 = g
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj&33554432 != 0 {
		goto F
	}
	if bj&67108864 != 0 {
		goto G
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(o) < 10 {
		ae = 3
		af = o
		goto H
	}
	bk = 1
	c8 = m.G1
	bl = 100
	bm = base.I32_div_u_s(o, bl)
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c8+489720+(o-bm*bl)&255<<(uint(bk)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(c9)
	ae = bk
	af = bm
H:
	if o == 0 {
		goto I
	}
	if af == 0 {
		ag = ae
		goto J
	}
I:
	bn = ae + -1
	da = m.G1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+489720+af<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g+11+bn))) = uint8(db)
	ag = bn
J:
	bo = 1
	dc = Fn786(m, l1, bo, bo, 0, g+11+ag, ag^3)
	a = m.M
	an = dc
e:
	m.G0 = g + 16
	if an == 0 {
		goto K
	}
	c = 1
	goto a
r:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(T)
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL + 521756
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	a8 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + a8
	t = b + 32
	cM = m.G0
	f = cM - a8
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a9&33554432 != 0 {
		goto L
	}
	if a9&67108864 != 0 {
		goto M
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(n) < 10 {
		U = 3
		V = n
		goto N
	}
	ba = 1
	cN = m.G1
	bb = 100
	bc = base.I32_div_u_s(n, bb)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cN+489720+(n-bc*bb)&255<<(uint(ba)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cO)
	U = ba
	V = bc
N:
	if n == 0 {
		goto O
	}
	if V == 0 {
		W = U
		goto P
	}
O:
	bd = U + -1
	cP = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+489720+V<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+11+bd))) = uint8(cQ)
	W = bd
P:
	be = 1
	cR = Fn786(m, t, be, be, 0, f+11+W, W^3)
	a = m.M
	ad = cR
f:
	m.G0 = f + 16
	if ad != 0 {
		c = T
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, c3, c2+75099, 2)
	a = m.M
	if c6 != 0 {
		c = T
		goto a
	}
	bt = base.I32_wrap_i64(bU)
	goto d
M:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = 3
	ab = cX
Q:
	cY = m.G1
	bh = 15
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+85823+ab&bh))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+aa+-2))) = uint8(cZ)
	ac = aa + -1
	bi = int32(uint32(ab)>>4) & bh
	if bi != 0 {
		aa = ac
		ab = bi
		goto Q
	}
	c0 = m.G1
	c1 = Fn786(m, t, 1, c0+476257, 2, f+14+ac+-1, 3-ac)
	a = m.M
	ad = c1
	goto f
L:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = 3
	Y = cS
R:
	cT = m.G1
	bf = 15
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+477012+Y&bf))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+X+-2))) = uint8(cU)
	Z = X + -1
	bg = int32(uint32(Y)>>4) & bf
	if bg != 0 {
		X = Z
		Y = bg
		goto R
	}
	cV = m.G1
	cW = Fn786(m, t, 1, cV+476257, 2, f+9+Z+-1, 3-Z)
	a = m.M
	ad = cW
	goto f
K:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = dn
	goto d
G:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ak = 3
	al = di
S:
	dj = m.G1
	br = 15
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj+85823+al&br))))
	*(*uint8)(unsafe.Add(a, uint32(g+14+ak+-2))) = uint8(dk)
	am = ak + -1
	bs = int32(uint32(al)>>4) & br
	if bs != 0 {
		ak = am
		al = bs
		goto S
	}
	dl = m.G1
	dm = Fn786(m, l1, 1, dl+476257, 2, g+14+am+-1, 3-am)
	a = m.M
	an = dm
	goto e
F:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ah = 3
	ai = dd
T:
	de = m.G1
	bp = 15
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de+477012+ai&bp))))
	*(*uint8)(unsafe.Add(a, uint32(g+9+ah+-2))) = uint8(df)
	aj = ah + -1
	bq = int32(uint32(ai)>>4) & bp
	if bq != 0 {
		ah = aj
		ai = bq
		goto T
	}
	dg = m.G1
	dh = Fn786(m, l1, 1, dg+476257, 2, g+9+aj+-1, 3-aj)
	a = m.M
	an = dh
	goto e
g:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, bS, d7+209096, 1)
	a = m.M
	c = d9
	goto a
E:
	dP = m.G0
	i = dP - 16
	m.G0 = i
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bH&33554432 != 0 {
		goto U
	}
	if bH&67108864 != 0 {
		goto V
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32(q) < 10 {
		aB = 3
		aC = q
		goto W
	}
	bI = 1
	dQ = m.G1
	bJ = 100
	bK = base.I32_div_u_s(q, bJ)
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(dQ+489720+(q-bK*bJ)&255<<(uint(bI)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(dR)
	aB = bI
	aC = bK
W:
	if q == 0 {
		goto X
	}
	if aC == 0 {
		aD = aB
		goto Y
	}
X:
	bL = aB + -1
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+489720+aC<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(i+11+bL))) = uint8(dT)
	aD = bL
Y:
	bM = 1
	dU = Fn786(m, l1, bM, bM, 0, i+11+aD, aD^3)
	a = m.M
	aK = dU
h:
	m.G0 = i + 16
	if aK != 0 {
		c = 1
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = d5
	bS = d6
	goto g
D:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ao)
	dt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt + 521756
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + bw
	u = b + 32
	du = m.G0
	h = du - bw
	m.G0 = h
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bx&33554432 != 0 {
		goto Z
	}
	if bx&67108864 != 0 {
		goto aa
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32(p) < 10 {
		aq = 3
		ar = p
		goto ab
	}
	by = 1
	dv = m.G1
	bz = 100
	bA = base.I32_div_u_s(p, bz)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv+489720+(p-bA*bz)&255<<(uint(by)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(dw)
	aq = by
	ar = bA
ab:
	if p == 0 {
		goto ac
	}
	if ar == 0 {
		as = aq
		goto ad
	}
ac:
	bB = aq + -1
	dx = m.G1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+489720+ar<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(h+11+bB))) = uint8(dy)
	as = bB
ad:
	bC = 1
	dz = Fn786(m, u, bC, bC, 0, h+11+as, as^3)
	a = m.M
	az = dz
i:
	m.G0 = h + 16
	if az != 0 {
		c = ao
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	dO = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, dL, dK+75099, 2)
	a = m.M
	if dO == 0 {
		bR = bu
		bS = bv
		goto g
	}
	c = ao
	goto a
aa:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aw = 3
	ax = dF
ae:
	dG = m.G1
	bF = 15
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG+85823+ax&bF))))
	*(*uint8)(unsafe.Add(a, uint32(h+14+aw+-2))) = uint8(dH)
	ay = aw + -1
	bG = int32(uint32(ax)>>4) & bF
	if bG != 0 {
		aw = ay
		ax = bG
		goto ae
	}
	dI = m.G1
	dJ = Fn786(m, u, 1, dI+476257, 2, h+14+ay+-1, 3-ay)
	a = m.M
	az = dJ
	goto i
Z:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	at = 3
	au = dA
af:
	dB = m.G1
	bD = 15
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+477012+au&bD))))
	*(*uint8)(unsafe.Add(a, uint32(h+9+at+-2))) = uint8(dC)
	av = at + -1
	bE = int32(uint32(au)>>4) & bD
	if bE != 0 {
		at = av
		au = bE
		goto af
	}
	dD = m.G1
	dE = Fn786(m, u, 1, dD+476257, 2, h+9+av+-1, 3-av)
	a = m.M
	az = dE
	goto i
V:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aH = 3
	aI = d0
ag:
	d1 = m.G1
	bP = 15
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+85823+aI&bP))))
	*(*uint8)(unsafe.Add(a, uint32(i+14+aH+-2))) = uint8(d2)
	aJ = aH + -1
	bQ = int32(uint32(aI)>>4) & bP
	if bQ != 0 {
		aH = aJ
		aI = bQ
		goto ag
	}
	d3 = m.G1
	d4 = Fn786(m, l1, 1, d3+476257, 2, i+14+aJ+-1, 3-aJ)
	a = m.M
	aK = d4
	goto h
U:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aE = 3
	aF = dV
ah:
	dW = m.G1
	bN = 15
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+477012+aF&bN))))
	*(*uint8)(unsafe.Add(a, uint32(i+9+aE+-2))) = uint8(dX)
	aG = aE + -1
	bO = int32(uint32(aF)>>4) & bN
	if bO != 0 {
		aE = aG
		aF = bO
		goto ah
	}
	dY = m.G1
	dZ = Fn786(m, l1, 1, dY+476257, 2, i+9+aG+-1, 3-aG)
	a = m.M
	aK = dZ
	goto h
}
func Fn3517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, n, h, G, H, I, i, J, o, K, L, p int32
	var q, r, N, O, s, j, t, k, u, P, g, Q, R, S, v, l int32
	var w, T, U, x, y, V, c, W, X, Y, Z, z, aa, d, ab, A int32
	var ac, e, ad, ae, B, af, f, ag int32
	var ah, ai, aj, ak, al, am int64
	C = m.G0
	b = C - 64
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if E == 1 {
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah^2|ai == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if F == 2 {
		goto g
	}
	Fn3332(m, b+8, l1, l2+216, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 2 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 2 <= uint32(G) {
		goto i
	}
	m.Env.Free(m, h)
	a = m.M
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
a:
	m.G0 = b + 64
	return
i:
	ae = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(ae+369)<<32 | base.I64_extend_i32_u(b+36)
	B = m.G1
	af = m.G0
	f = af - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B + 3000
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B + 533916
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = m.G1
	ac = m.G0
	e = ac - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A + 206488
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A + 527360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(Z+369)<<32 | base.I64_extend_i32_u(b+60)
	z = m.G1
	aa = m.G0
	d = aa - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + 3000
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z + 533916
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = m.G1
	Y = m.G1
	Fn296(m, Y+76155, 43, X+531112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	y = m.G1
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 207268
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y + 529912
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = m.G1
	Fn217(m, x+211140, 81, x+529928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = m.G1
	U = m.G1
	Fn296(m, U+76155, 43, T+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = m.G1
	Fn217(m, w+211140, 81, w+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	if uint32(i) < uint32(l) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
o:
	if u == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = S
	l = R
	goto d
b:
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
e:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(I)
	i = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	J = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if K == o {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al^2|am == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if L == 2 {
		goto l
	}
	p = l2 + 408
	q = l1 + 656
	r = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+354)))
	if N != 1 {
		s = 0
		goto p
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+355)))
	s = O
p:
	Fn3186(m, b+48, q, p, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 2 {
		g = j
		goto q
	}
	if t != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s&1 == 0 {
		v = j
		l = k
		goto d
	}
	Fn3185(m, b+36, b+8, j, k, k, q, p)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 2 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(Q) {
		goto k
	}
	m.Env.Free(m, g)
	a = m.M
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto a
}
func Fn3523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, k, Y, Z, aa, ab, ac, N, ad, O, ae, r, P, af, s, l int32
	var Q, ag, ah, t, aR, ai, aj, ak, al, x, y, i, z, am, R, an int32
	var u, S, ao, v, n, T, ap, aq, w, aS, ar, as, at, au, A, B int32
	var j, C, av, aT, d, e, o, D, c, E, aw, aU, aV, U, V, F int32
	var G, H, ax, aW, aX, ay, az, aA, aB, I, aY, J, aZ, b, a0, a1 int32
	var a2, a3, a4, a5, a6, aC, aD, a7, aE, p, q, a8, a9, aF, f, ba int32
	var bb, bc, bd, aG, g, be, bf, aH, bg, h, bh int32
	var aI, K, bi, bj, bk, bl, W, aJ, aK, bm, aL, aM, L, aN, aO, aP int64
	var aQ int64
	_, _, _ = aR, aS, aT
	X = l2 & 3
	if uint32(l2) < 4 {
		aJ = 0
		ab = l1
		goto e
	}
	aI = 0
	k = l1
	Y = l2 & 2147483644
f:
	K = 1
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	W = K<<(uint(bi)%64) | (K<<(uint(bj)%64) | (K<<(uint(bk)%64) | (K<<(uint(bl)%64) | aI)))
	Z = k + 4
	aa = Y + -4
	if aa != 0 {
		aI = W
		k = Z
		Y = aa
		goto f
	}
	if X == 0 {
		aM = W
		goto g
	}
	aJ = W
	ab = Z
e:
	ac = X
	aK = aJ
	N = ab
h:
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
	aL = int64(1)<<(uint(bm)%64) | aK
	ad = ac + -1
	if ad != 0 {
		ac = ad
		aK = aL
		N = N + 1
		goto h
	}
	aM = aL
g:
	O = 1
	ae = 0
	r = O
	P = ae
	af = O
	s = ae
	l = O
i:
	Q = P + s
	if uint32(l2) <= uint32(Q) {
		goto j
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+af))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	if uint32(ag) < uint32(ah) {
		goto k
	}
	t = P + 1
	if uint32(ah) < uint32(ag) {
		goto l
	}
	aR = base.B2i32(t == l)
	if t == l {
		goto m
	}
	ai = t
n:
	if t == l {
		goto o
	}
	aj = 0
p:
	x = aj + r
	y = ai
	i = s
	z = l
b:
	am = x + y
	if uint32(am) < uint32(l2) {
		r = x
		P = y
		af = am
		s = i
		l = z
		goto i
	}
	R = 1
	an = 0
	u = R
	S = an
	ao = R
	v = an
	n = R
q:
	T = S + v
	if uint32(l2) <= uint32(T) {
		goto r
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ao))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	if uint32(aq) < uint32(ap) {
		goto s
	}
	w = S + 1
	if uint32(ap) < uint32(aq) {
		goto t
	}
	aS = base.B2i32(w == n)
	if w == n {
		goto u
	}
	ar = w
v:
	if w == n {
		goto w
	}
	as = 0
x:
	A = as + u
	B = ar
	j = v
	C = n
c:
	av = A + B
	if uint32(av) < uint32(l2) {
		u = A
		S = B
		ao = av
		v = j
		n = C
		goto q
	}
	aT = base.B2i32(uint32(j) < uint32(i))
	if uint32(j) < uint32(i) {
		goto y
	}
	d = j
z:
	e = l2 - d
	if uint32(e) < uint32(d) {
		goto A
	}
	o = e
B:
	D = 1
	if uint32(d<<(uint(D)%32)) < uint32(l2) {
		goto C
	}
	p = o
	q = D
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	return
D:
	aH = m.G1
	bg = m.G0
	h = bg - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH + 210882
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aH + 524588
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bc = m.G1
	bd = m.G0
	aG = 32
	g = bd - aG
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	be = m.G2
	aQ = base.I64_extend_i32_u(be+aG) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aQ | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aQ | base.I64_extend_i32_u(g+12)
	bf = m.G1
	Fn217(m, bf+1375, g+16, bc+528840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = m.G1
	a9 = m.G0
	aF = 32
	f = a9 - aF
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	ba = m.G2
	aP = base.I64_extend_i32_u(ba+aF) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aP | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aP | base.I64_extend_i32_u(f+12)
	bb = m.G1
	Fn217(m, bb+1375, f+16, a8+528840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = 1
	x = r + al
	y = 0
	i = r
	z = al
	goto b
l:
	ak = t + r
	x = ak
	y = 0
	i = s
	z = ak - s
	goto b
m:
	ai = 0
	goto n
o:
	aj = l
	goto p
s:
	au = 1
	A = u + au
	B = 0
	j = u
	C = au
	goto c
t:
	at = w + u
	A = at
	B = 0
	j = v
	C = at - v
	goto c
u:
	ar = 0
	goto v
w:
	as = n
	goto x
y:
	d = i
	goto z
A:
	o = d
	goto B
C:
	if uint32(l2) < uint32(d) {
		goto D
	}
	if uint32(j) < uint32(i) {
		goto E
	}
	c = C
F:
	if uint32(e) < uint32(c) {
		goto G
	}
	if uint32(d) <= uint32(c) {
		goto H
	}
	p = o
	q = D
	goto a
I:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	a7 = base.B2i32(aC != aD)
	if aC != aD {
		goto J
	}
	aE = c
K:
	p = aE
	q = a7
	goto a
G:
	I = 0
	aY = m.G1
	J = aY + 524604
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	if uint32(e) < uint32(I) {
		goto L
	}
	if uint32(e) < uint32(c) {
		goto M
	}
	a0 = m.G2
	L = base.I64_extend_i32_u(a0+32) << 32
	if uint32(I) <= uint32(c) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	a1 = m.G1
	Fn217(m, a1+1206, b+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = z
	goto F
H:
	if 4 <= uint32(d) {
		goto O
	}
	F = l1
	G = d
	H = l1 + c
P:
	ax = 1
	if uint32(G) <= uint32(ax) {
		az = F
		aA = G
		aB = H
		goto d
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if aW == aX {
		goto Q
	}
	p = o
	q = ax
	goto a
d:
	if aA != 0 {
		goto I
	}
	p = c
	q = 0
	goto a
Q:
	ay = 2
	az = F + ay
	aA = G + -2
	aB = H + ay
	goto d
R:
	p = o
	q = D
	goto a
O:
	E = l1
	aw = d
S:
	aU = *(*int32)(unsafe.Add(a, uint32(E+c)))
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aU != aV {
		goto R
	}
	U = E + 4
	V = aw + -4
	if 3 < uint32(V) {
		E = U
		aw = V
		goto S
	}
	F = U
	G = V
	H = U + c
	goto P
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	a6 = m.G1
	Fn217(m, a6+1881, b+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	a4 = m.G2
	aO = base.I64_extend_i32_u(a4+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO | base.I64_extend_i32_u(b+8)
	a5 = m.G1
	Fn217(m, a5+1881, b+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	a2 = m.G2
	aN = base.I64_extend_i32_u(a2+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN | base.I64_extend_i32_u(b+8)
	a3 = m.G1
	Fn217(m, a3+1824, b+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aE = o
	goto K
}
func Fn3554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, j, k, d, l, g, y, z, n, A, B, o, C, D int32
	var h, E, F, p, q, G, H, i, r, s, I, J, K, L, t, u int32
	var e, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, f, ad, ae, af, ag, ah, ai, aj, v, ak, al, am, an, ao, ap int32
	var aq, ar, as, c int32
	var at int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, x+209032, 14)
	a = m.M
	if y != 0 {
		c = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto f
	}
	n = 1
	A = m.G1
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75101, n)
	a = m.M
	if B != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	o = m.G1
	C = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, o+209604, 15)
	a = m.M
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = 1
	E = m.G2
	F = Fn302(m, b+20, o+209619, 9, b+4, E+258)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if q != h {
		goto g
	}
	if p&1 == 0 {
		goto h
	}
g:
	if q != 0 {
		c = h
		goto a
	}
	if p&1 == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
b:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+209096, 1)
	a = m.M
	c = as
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if ad&128 != 0 {
		goto i
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+75274, 2)
	a = m.M
	if ai == 0 {
		goto b
	}
	c = 1
	goto a
f:
	G = m.G1
	H = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, G+75102, 2)
	a = m.M
	if H != 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	i = m.G1
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 521756
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	s = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	I = Fn838(m, s, i+209604, 15)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(I)
	K = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	L = Fn302(m, b+40, i+209619, 9, b+36, K+258)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if u != r {
		goto d
	}
	if t&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if N&128 != 0 {
		goto j
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, O+75274, 2)
	a = m.M
	if S != 0 {
		goto c
	}
e:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, Y+75099, 2)
	a = m.M
	if ac == 0 {
		goto b
	}
	c = 1
	goto a
j:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+208578, 1)
	a = m.M
	if X != 0 {
		goto c
	}
	goto e
d:
	if u != 0 {
		goto c
	}
	if t&1 == 0 {
		goto e
	}
	goto c
i:
	aj = m.G1
	v = 1
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+208578, v)
	a = m.M
	if an != 0 {
		c = v
		goto a
	}
	goto b
	goto b
}
func Fn3555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, b, aH, i, Q, o, aI, f, R, p, q, aJ, aK, aL, d, j int32
	var r, k, S, T, aM, U, V, s, W, X, Y, Z, aa, aN, aO, ab int32
	var t, g, ac, aP, ad, ae, af, aQ, u, v, ag, aR, aS, w, ah, aT int32
	var x, y, aU, aV, z, ai, aj, aW, aX, A, B, aY, aZ, C, ak, al int32
	var a0, a1, a2, a3, a4, a5, am, a6, e, l, D, n, an, ao, a7, ap int32
	var aq, E, ar, as, at, au, av, a8, a9, aw, F, h, ax, ba, ay, az int32
	var aA, bb, G, H, aB, bc, bd, I, aC, be, J, K, bf, bg, L, aD int32
	var bh, bi, N, O, bj, bk, P, aE, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, c int32
	var aF int64
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aI = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aH+208620, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aI != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aJ = m.G1
	aK = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, aJ+75101, q)
	a = m.M
	if aK != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aL = m.G0
	d = aL - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	aM = m.G1
	U = aM + 489720
	V = 10000
	s = base.I32_div_u_s(k, V)
	W = k - s*V
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	aa = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(U+Z<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(U+(W-Z*Y)&X<<(uint(aa)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aO)
	ab = r + T
	if 9999999 < uint32(k) {
		r = ab
		k = s
		goto i
	}
	t = ab
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	ag = v + -1
	aR = m.G1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+489720+u<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+6+ag))) = uint8(aS)
	w = ag
m:
	ah = 1
	aT = Fn786(m, l1, ah, ah, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aT == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, bt, bs+209096, 1)
	a = m.M
	c = bw
	goto a
e:
	a2 = m.G1
	a3 = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, a2+75102, 2)
	a = m.M
	if a3 != 0 {
		c = R
		goto a
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + 521756
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	am = base.I32_wrap_i64(aF)
	if am&33554432 != 0 {
		goto n
	}
	if am&67108864 != 0 {
		goto o
	}
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	an = e + 6 + D
	ao = -4
	a7 = m.G1
	ap = a7 + 489720
	aq = 10000
	E = base.I32_div_u_s(n, aq)
	ar = n - E*aq
	as = 65535
	at = 100
	au = base.I32_div_u_s(ar&as, at)
	av = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+au<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+ao))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+(ar-au*at)&as<<(uint(av)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(an+-2))) = uint16(a9)
	aw = D + ao
	if 9999999 < uint32(n) {
		D = aw
		n = E
		goto q
	}
	F = aw
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	aB = H + -1
	bc = m.G1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+489720+G<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e+6+aB))) = uint8(bd)
	I = aB
u:
	aC = 1
	be = Fn786(m, b+24, aC, aC, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if be == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aY = m.G1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85823+A&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aZ)
	C = B + -1
	ak = int32(uint32(A) >> 4)
	if ak != 0 {
		A = ak
		B = C
		goto v
	}
	al = 1
	a0 = m.G1
	a1 = Fn786(m, l1, al, a0+476257, 2, b+24+C+-1, 9-C)
	a = m.M
	if a1 == 0 {
		goto b
	}
	c = al
	goto a
f:
	x = f
	y = 9
w:
	aU = m.G1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+477012+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aV)
	z = y + -1
	ai = int32(uint32(x) >> 4)
	if ai != 0 {
		x = ai
		y = z
		goto w
	}
	aj = 1
	aW = m.G1
	aX = Fn786(m, l1, aj, aW+476257, 2, b+24+z+-1, 9-z)
	a = m.M
	if aX == 0 {
		goto b
	}
	c = aj
	goto a
j:
	ac = t + -2
	aP = m.G1
	ad = 65535
	ae = 100
	af = base.I32_div_u_s(g&ad, ae)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+489720+(g-af*ae)&ad<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ac))) = uint16(aQ)
	u = af
	v = ac
	goto k
c:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn+75099, 2)
	a = m.M
	if br != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	bj = m.G1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+85823+N&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(bk)
	P = O + -1
	aE = int32(uint32(N) >> 4)
	if aE != 0 {
		N = aE
		O = P
		goto x
	}
	bl = m.G1
	bm = Fn786(m, b+24, 1, bl+476257, 2, b+40+P+-1, 9-P)
	a = m.M
	if bm == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	bf = m.G1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+477012+J&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(bg)
	L = K + -1
	aD = int32(uint32(J) >> 4)
	if aD != 0 {
		J = aD
		K = L
		goto y
	}
	bh = m.G1
	bi = Fn786(m, b+24, 1, bh+476257, 2, b+40+L+-1, 9-L)
	a = m.M
	if bi != 0 {
		goto d
	}
	goto c
r:
	ax = F + -2
	ba = m.G1
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(h&ay, az)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+489720+(h-aA*az)&ay<<1))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+ax))) = uint16(bb)
	G = aA
	H = ax
	goto s
}
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, v, s, d, e, w, Q, x, f, g, y, z int32
	var A, R, B, h, i, C, D, c, t, j, k, S, l, n, o, E int32
	var F, p, q, G, H, I, r, u, T, J, U, V, K, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	L = m.G0
	b = L - 96
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+20)))
	if O == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	switch P {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	s = m.Env.Malloc(m, int32(568))
	a = m.M
	if s == 0 {
		goto f
	}
	d = -560
g:
	e = s + d
	w = 564
	Q = m.G1
	x = Q + 225552 + d
	f = *(*int32)(unsafe.Add(a, uint32(x+560)))
	g = *(*int32)(unsafe.Add(a, uint32(x+w)))
	if uint32(g) < uint32(f) {
		goto h
	}
	y = g
i:
	*(*int32)(unsafe.Add(a, uint32(e+w))) = y
	if uint32(f) < uint32(g) {
		goto j
	}
	z = g
k:
	*(*int32)(unsafe.Add(a, uint32(e+560))) = z
	if d != 0 {
		goto l
	}
	r = 71
	u = s
b:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	J = b + 80
	Fn3211(m, J)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3758(m, b+24, U, V, l2, J)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K == -1 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	aa = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
n:
	m.G0 = b + 96
	return
a:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto n
o:
	Fn3710(m, b+64)
	a = m.M
	goto a
p:
	Fn194(m, 4, 6368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn194(m, 4, 80)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn194(m, 4, 568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = m.Env.Malloc(m, int32(6368))
	a = m.M
	if t == 0 {
		goto p
	}
	j = -6368
r:
	k = t + j
	S = m.G1
	l = S + 341732 + j
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	if uint32(o) < uint32(n) {
		goto s
	}
	E = o
t:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = E
	if uint32(n) < uint32(o) {
		goto u
	}
	F = o
v:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = F
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	if uint32(q) < uint32(p) {
		goto w
	}
	G = q
x:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = G
	if uint32(p) < uint32(q) {
		goto y
	}
	H = q
z:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = H
	I = j + 16
	if I != 0 {
		j = I
		goto r
	}
	r = 796
	u = t
	goto b
d:
	c = m.Env.Malloc(m, int32(80))
	a = m.M
	if c == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 52776558145536
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 35592393990239
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 35386235559983
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 35360465756200
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 35227321769984
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 24739011630720
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 687194767520
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 571230650501
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953504
	*(*int64)(unsafe.Add(a, uint32(c))) = 55834574857
	r = 10
	u = c
	goto b
c:
	v = m.G1
	Fn217(m, v+225300, 81, v+571492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = f
	goto i
j:
	z = f
	goto k
l:
	A = 572
	R = m.G1
	B = R + 225552 + d
	h = *(*int32)(unsafe.Add(a, uint32(B+568)))
	i = *(*int32)(unsafe.Add(a, uint32(B+A)))
	if uint32(i) < uint32(h) {
		goto A
	}
	C = i
B:
	*(*int32)(unsafe.Add(a, uint32(e+A))) = C
	if uint32(h) < uint32(i) {
		goto C
	}
	D = i
D:
	*(*int32)(unsafe.Add(a, uint32(e+568))) = D
	d = d + 16
	goto g
A:
	C = h
	goto B
C:
	D = h
	goto D
s:
	E = n
	goto t
u:
	F = n
	goto v
w:
	G = p
	goto x
y:
	H = p
	goto z
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if X != 0 {
		goto o
	}
	goto a
	goto a
}
func Fn3710(m *base.Module, l0 int32) {
	a := m.M
	var ay, n, b, az, aA, f, w, Q, aB, R, x, aC, aD, aE, aF, S int32
	var aG, y, z, T, aH, aI, U, aJ, aK, g, A, V, aL, W, B, aM int32
	var aN, aO, aP, aQ, C, X, Y, D, o, Z, E, t, p, k, aa, ab int32
	var ac, aR, aS, aT, aU, ad, c, aV, aW, q, r, aX, aY, ae, d, aZ int32
	var a0, F, af, s, ag, ah, a1, a2, h, G, ai, a3, aj, H, a4, a5 int32
	var a6, a7, a8, u, ak, a9, ba, bb, bc, v, i, I, J, al, am, bd int32
	var be, j, K, an, bf, ao, L, bg, bh, bi, bj, bk, N, ap, bl, bm int32
	var aq, e, bn, bo, bp, bq, O, l, ar, as, P, br, at, au, bs, bt int32
	var av, aw, ax int64
	ay = m.G0
	n = ay - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		goto b
	}
	aA = m.G0
	f = aA - 16
	m.G0 = f
	w = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Q << 1
	if uint32(w) < uint32(R) {
		goto k
	}
	x = w
l:
	Fn3691(m, f+w, Q, aB, x, 4, 8)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != 1 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = n + 16
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto n
	}
	D = y
	o = b
o:
	if b == 1 {
		v = D
		i = o
		goto c
	}
	Z = 0
	E = D
	t = Z
	p = Z
p:
	k = o + p
	if uint32(k) <= uint32(p) {
		goto q
	}
	aa = E + t
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if ab == 55295 {
		q = 57344
		goto d
	}
	ac = ab + 1
	if 4293855231 < uint32(ac^55296+-1114112) {
		q = ac
		goto d
	}
	aR = m.G1
	aS = m.G1
	Fn296(m, aS+76155, 43, aR+594404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(aG))) = 4785070309113856
	goto a
k:
	x = R
	goto l
m:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	m.G0 = f + 16
	goto b
n:
	if z == 57344 {
		U = 55295
		goto e
	}
	T = z + -1
	if 4293855231 < uint32(T^55296+-1114112) {
		U = T
		goto e
	}
	aH = m.G1
	aI = m.G1
	Fn296(m, aI+76155, 43, aH+594372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != aJ {
		C = y
		goto f
	}
	aK = m.G0
	g = aK - 16
	m.G0 = g
	A = 4
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = V << 1
	if uint32(A) < uint32(W) {
		goto r
	}
	B = A
s:
	Fn3691(m, g+A, V, aL, B, 4, 8)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aM != 1 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = C + b<<3
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	D = C
	o = X
	goto o
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = aQ
	goto f
r:
	B = W
	goto s
t:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	m.G0 = g + 16
	goto u
c:
	I = b + -1
	if uint32(i) <= uint32(I) {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(v+I<<3+4)))
	if 1114111 <= uint32(J) {
		O = v
		l = i
		goto g
	}
	if J == 55295 {
		am = 57344
		goto w
	}
	al = J + 1
	if uint32(al^55296+-1114112) <= 4293855231 {
		goto x
	}
	am = al
w:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != bd {
		N = v
		goto h
	}
	be = m.G0
	j = be - 16
	m.G0 = j
	K = 4
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = an << 1
	if uint32(K) < uint32(ao) {
		goto y
	}
	L = K
z:
	Fn3691(m, j+K, an, bf, L, 4, 8)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bg != 1 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	v = u
	i = o + r
	goto c
C:
	bb = m.G1
	bc = m.G1
	Fn296(m, bc+76155, 43, bb+594372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a9 = m.G1
	ba = m.G1
	Fn296(m, ba+76155, 43, a9+594388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = p + 1
	if uint32(r) < uint32(k) {
		goto E
	}
	aX = m.G1
	aY = m.G0
	ae = 32
	d = aY - ae
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	aZ = m.G2
	aw = base.I64_extend_i32_u(aZ+ae) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw | base.I64_extend_i32_u(d+12)
	a0 = m.G1
	Fn217(m, a0+1375, d+16, aX+534572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aT = m.G1
	aU = m.G0
	ad = 32
	c = aU - ad
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	aV = m.G2
	av = base.I64_extend_i32_u(aV+ad) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av | base.I64_extend_i32_u(c+12)
	aW = m.G1
	Fn217(m, aW+1375, c+16, aT+534556)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	F = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if F == 57344 {
		s = 55295
		goto F
	}
	if F == 0 {
		goto G
	}
	af = F + -1
	if uint32(af^55296+-1114112) < 4293855232 {
		goto C
	}
	s = af
F:
	if uint32(s) < uint32(q) {
		goto H
	}
	ag = s
I:
	if uint32(q) < uint32(s) {
		goto J
	}
	ah = s
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != a1 {
		u = E
		goto i
	}
	a2 = m.G0
	h = a2 - 16
	m.G0 = h
	G = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = ai << 1
	if uint32(G) < uint32(aj) {
		goto L
	}
	H = G
M:
	Fn3691(m, h+G, ai, a3, H, 4, 8)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a4 != 1 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto D
H:
	ag = q
	goto I
J:
	ah = q
	goto K
i:
	ak = u + o<<3 + t
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = ag
	if b+-1 == r {
		goto B
	}
	E = u
	t = t + 8
	p = r
	goto p
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = a8
	goto i
L:
	H = aj
	goto M
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	m.G0 = h + 16
	goto O
g:
	if uint32(l) < uint32(b) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l == b {
		goto a
	}
	ar = l - b
	as = ar << 3
	if as == 0 {
		goto Q
	}
	base.MemoryCopy(m, O, O+b<<3, as)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	goto a
x:
	bp = m.G1
	bq = m.G1
	Fn296(m, bq+76155, 43, bp+594404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bl = m.G1
	bm = m.G0
	aq = 32
	e = bm - aq
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	bn = m.G2
	ax = base.I64_extend_i32_u(bn+aq) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ax | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ax | base.I64_extend_i32_u(e+12)
	bo = m.G1
	Fn217(m, bo+1375, e+16, bl+534540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = N + i<<3
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	O = N
	l = i + 1
	goto g
R:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = bk
	goto h
y:
	L = ao
	goto z
A:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	m.G0 = j + 16
	goto R
P:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	P = n + 4
	br = m.G1
	at = br + 534252
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if bs != 1 {
		goto S
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Fn241(m, au, bt, l, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn241(m, 0, au, l, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, G, H, I, J, K, q, L, c, N, O, aW, r, P, Q int32
	var R, s, S, T, U, aX, t, V, W, X, u, Y, Z, aa, aY, v int32
	var ab, ac, ad, w, ae, af, ag, aZ, x, ah, ai, aj, y, ak, al, am int32
	var a0, z, an, ao, ap, A, aq, ar, as, a1, B, at, au, av, C, aw int32
	var ax, ay, a2, D, az, aA, aB, aC, aD, e, a3, E, aE, a4, aF, d int32
	var aG, f, aH, g, aI, h, aJ, i, j, k, aK, aL, aM, l, n, aN int32
	var aO, F, aP, aQ, aR, aS, o, p, aT, aU, a5, a6 int32
	var a7, a8 int64
	aV = m.G0
	b = aV - 16
	m.G0 = b
	G = m.G1
	H = 10
	if uint32(l2) < uint32(H) {
		goto b
	}
	I = H
c:
	J = m.Env.Memcmp(m, G+329015, l1, I)
	a = m.M
	if J != 0 {
		goto d
	}
	K = 10 - l2
e:
	if 0 < K {
		goto f
	}
	q = 85
g:
	L = q | 42
	c = G + 586660
	N = 4
	O = c + L<<(uint(N)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	r = *(*int32)(unsafe.Add(a, uint32(O+N)))
	if uint32(r) < uint32(l2) {
		goto h
	}
	P = l2
i:
	Q = m.Env.Memcmp(m, aW, l1, P)
	a = m.M
	if Q != 0 {
		goto j
	}
	R = r - l2
k:
	if 0 < R {
		goto l
	}
	s = L
m:
	S = s + 21
	T = 4
	U = c + S<<(uint(T)%32)
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	t = *(*int32)(unsafe.Add(a, uint32(U+T)))
	if uint32(t) < uint32(l2) {
		goto n
	}
	V = l2
o:
	W = m.Env.Memcmp(m, aX, l1, V)
	a = m.M
	if W != 0 {
		goto p
	}
	X = t - l2
q:
	if 0 < X {
		goto r
	}
	u = S
s:
	Y = u + 11
	Z = 4
	aa = c + Y<<(uint(Z)%32)
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = *(*int32)(unsafe.Add(a, uint32(aa+Z)))
	if uint32(v) < uint32(l2) {
		goto t
	}
	ab = l2
u:
	ac = m.Env.Memcmp(m, aY, l1, ab)
	a = m.M
	if ac != 0 {
		goto v
	}
	ad = v - l2
w:
	if 0 < ad {
		goto x
	}
	w = Y
y:
	ae = w + 5
	af = 4
	ag = c + ae<<(uint(af)%32)
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = *(*int32)(unsafe.Add(a, uint32(ag+af)))
	if uint32(x) < uint32(l2) {
		goto z
	}
	ah = l2
A:
	ai = m.Env.Memcmp(m, aZ, l1, ah)
	a = m.M
	if ai != 0 {
		goto B
	}
	aj = x - l2
C:
	if 0 < aj {
		goto D
	}
	y = ae
E:
	ak = y + 3
	al = 4
	am = c + ak<<(uint(al)%32)
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	z = *(*int32)(unsafe.Add(a, uint32(am+al)))
	if uint32(z) < uint32(l2) {
		goto F
	}
	an = l2
G:
	ao = m.Env.Memcmp(m, a0, l1, an)
	a = m.M
	if ao != 0 {
		goto H
	}
	ap = z - l2
I:
	if 0 < ap {
		goto J
	}
	A = ak
K:
	aq = A + 1
	ar = 4
	as = c + aq<<(uint(ar)%32)
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	B = *(*int32)(unsafe.Add(a, uint32(as+ar)))
	if uint32(B) < uint32(l2) {
		goto L
	}
	at = l2
M:
	au = m.Env.Memcmp(m, a1, l1, at)
	a = m.M
	if au != 0 {
		goto N
	}
	av = B - l2
O:
	if 0 < av {
		goto P
	}
	C = aq
Q:
	aw = C + 1
	ax = 4
	ay = c + aw<<(uint(ax)%32)
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	D = *(*int32)(unsafe.Add(a, uint32(ay+ax)))
	if uint32(D) < uint32(l2) {
		goto R
	}
	az = l2
S:
	aA = m.Env.Memcmp(m, a2, l1, az)
	a = m.M
	if aA != 0 {
		goto T
	}
	aB = D - l2
U:
	if 0 < aB {
		goto V
	}
	aC = aw
W:
	aD = 4
	e = c + aC<<(uint(aD)%32)
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e+aD)))
	if uint32(E) < uint32(l2) {
		goto X
	}
	aE = l2
Y:
	a4 = m.Env.Memcmp(m, a3, l1, aE)
	a = m.M
	if E != l2 {
		goto a
	}
	if a4 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = d << 3
	f = m.Env.Malloc(m, aG)
	a = m.M
	if f == 0 {
		goto Z
	}
	if d == 1 {
		aP = 0
		goto aa
	}
	aH = 0
	g = aH
	aI = aH
ab:
	h = f + g
	aJ = 4
	i = aF + g
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(i+aJ)))
	if uint32(k) < uint32(j) {
		goto ac
	}
	aK = k
ad:
	*(*int32)(unsafe.Add(a, uint32(h+aJ))) = aK
	if uint32(j) < uint32(k) {
		goto ae
	}
	aL = k
af:
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	aM = 12
	l = *(*int32)(unsafe.Add(a, uint32(i+8)))
	n = *(*int32)(unsafe.Add(a, uint32(i+aM)))
	if uint32(n) < uint32(l) {
		goto ag
	}
	aN = n
ah:
	*(*int32)(unsafe.Add(a, uint32(h+aM))) = aN
	if uint32(l) < uint32(n) {
		goto ai
	}
	aO = n
aj:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aO
	F = aI + 2
	if d&-2 != F {
		g = g + 16
		aI = F
		goto ab
	}
	if d&1 == 0 {
		goto ak
	}
	aP = F
aa:
	aQ = aP << 3
	aR = f + aQ
	aS = aF + aQ
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	p = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if uint32(p) < uint32(o) {
		goto al
	}
	aT = p
am:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aT
	if uint32(o) < uint32(p) {
		goto an
	}
	aU = p
ao:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
ak:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn3211(m, b)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
ap:
	m.G0 = b + 16
	return
b:
	I = l2
	goto c
d:
	K = J
	goto e
f:
	q = 0
	goto g
h:
	P = r
	goto i
j:
	R = Q
	goto k
l:
	s = q
	goto m
n:
	V = t
	goto o
p:
	X = W
	goto q
r:
	u = s
	goto s
t:
	ab = v
	goto u
v:
	ad = ac
	goto w
x:
	w = u
	goto y
z:
	ah = x
	goto A
B:
	aj = ai
	goto C
D:
	y = w
	goto E
F:
	an = z
	goto G
H:
	ap = ao
	goto I
J:
	A = y
	goto K
L:
	at = B
	goto M
N:
	av = au
	goto O
P:
	C = A
	goto Q
R:
	az = D
	goto S
T:
	aB = aA
	goto U
V:
	aC = C
	goto W
X:
	aE = E
	goto Y
Z:
	Fn194(m, 4, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a6)
	goto ap
ac:
	aK = j
	goto ad
ae:
	aL = j
	goto af
ag:
	aN = l
	goto ah
ai:
	aO = l
	goto aj
al:
	aT = o
	goto am
an:
	aU = o
	goto ao
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, S, t, T, U, V, W, u, X, v, f, Y, Z, aa, ab int32
	var w, g, h, ac, ad, x, ae, af, y, z, A, i, j, ag, ah, B int32
	var ai, C, aj, D, E, ak, al, am, an, F, ao, ap, aq, ar, as, at int32
	var au, av, k, G, H, aw, ax, ay, az, aA, l, aB, aC, aD, n, o int32
	var I, aE, J, K, p, aF, aG, aH, q, r, L, aI, N, O, aJ, aK int32
	var d, aL, e, aM, aN, aO, aP, aQ, P, aR, aS, aT, Q, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, R, a9, ba, bb int32
	var b int32
	c = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != S {
		b = c
		goto a
	}
	switch s {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if aL != aM {
		b = c
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	if aN != aO {
		b = c
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if aP != aQ {
		b = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR != 1 {
		goto n
	}
	if P == 0 {
		b = c
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aS == aT {
		goto d
	}
	b = c
a:
	return b
o:
	return R ^ 1
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aJ != aK {
		b = c
		goto a
	}
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != aF {
		b = c
		goto a
	}
	if p == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = aG
	r = aH
	L = p
p:
	aI = Fn3759(m, q, r)
	a = m.M
	if aI == 0 {
		b = c
		goto a
	}
	N = 28
	O = L + -1
	if O == 0 {
		goto b
	}
	q = q + N
	r = r + N
	L = O
	goto p
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != aB {
		b = c
		goto a
	}
	if l == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = aC
	o = aD
	I = l
q:
	aE = Fn3759(m, n, o)
	a = m.M
	if aE == 0 {
		b = c
		goto a
	}
	J = 28
	K = I + -1
	if K == 0 {
		goto b
	}
	n = n + J
	o = o + J
	I = K
	goto q
k:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au != av {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto r
	}
	if k == 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H != aw {
		b = c
		goto a
	}
	ax = m.Env.Memcmp(m, G, k, H)
	a = m.M
	if ax == 0 {
		goto e
	}
	b = c
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak != al {
		b = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if am != an {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao != 1 {
		goto s
	}
	if F == 0 {
		b = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == aq {
		goto f
	}
	b = c
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != X {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto t
	}
	if f != v {
		b = c
		goto a
	}
	if f == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = f
	i = Y
	j = Z
u:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag != ah {
		b = c
		goto a
	}
	B = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i+B))))
	C = 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j+B))))
	if ai&C != aj&C {
		b = c
		goto a
	}
	D = 2
	E = A + -1
	if E == 0 {
		goto b
	}
	A = E
	i = i + D
	j = j + D
	goto u
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != T {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.Env.Memcmp(m, U, V, t)
	a = m.M
	if W == 0 {
		goto b
	}
	b = c
	goto a
t:
	if f != v {
		b = c
		goto a
	}
	if f == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = f
	g = aa
	h = ab
v:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ac != ad {
		b = c
		goto a
	}
	x = 4
	ae = *(*int32)(unsafe.Add(a, uint32(g+x)))
	af = *(*int32)(unsafe.Add(a, uint32(h+x)))
	if ae != af {
		b = c
		goto a
	}
	y = 8
	z = w + -1
	if z == 0 {
		goto b
	}
	w = z
	g = g + y
	h = h + y
	goto v
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = Fn3759(m, ar, as)
	a = m.M
	if at != 0 {
		goto b
	}
	b = c
	goto a
s:
	if F != 0 {
		b = c
		goto a
	}
	goto f
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = Fn3759(m, ay, az)
	a = m.M
	if aA != 0 {
		goto b
	}
	b = c
	goto a
r:
	if k != 0 {
		b = c
		goto a
	}
	goto e
d:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 1 {
		goto w
	}
	if Q == 0 {
		b = c
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV == aW {
		goto c
	}
	b = c
	goto a
n:
	if P != 0 {
		b = c
		goto a
	}
	goto d
c:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aX != aY {
		b = c
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aZ != a0 {
		b = c
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a1 != a2 {
		b = c
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if a3 != a4 {
		b = c
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if a5 != a6 {
		b = c
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if a7 != a8 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a9 != 1 {
		goto o
	}
	if R == 0 {
		b = c
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = base.B2i32(ba == bb)
	goto a
w:
	if Q != 0 {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn3813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, ba, bb, bc, bd, l, H, ag, be, ah, I, bf, bg, bh, bi, ai int32
	var J, bj, w, bk, n, K, aj, bl, ak, L, al, bm, bn, bo, bp, am int32
	var bq, x, N, an, br, O, v, P, s, c, y, ao, ap, aq, z, Q int32
	var ar, R, S, as, at, bs, A, au, av, aw, ax, ay, B, az, bt, bu int32
	var aA, d, bv, bw, bx, by, aB, e, bz, bA, aC, aD, t, bB, bC, o int32
	var T, aE, bD, aF, U, bE, bF, bG, bH, bI, bJ, C, aG, aH, aI, bK int32
	var D, bL, p, V, aJ, bM, aK, W, aL, bN, bO, bP, bQ, bR, E, aM int32
	var aN, bS, bT, aO, f, bU, bV, bW, g, u, bX, bY, q, X, aP, bZ int32
	var aQ, Y, b0, b1, b2, b3, b4, F, aR, b5, b6, aS, h, b7, b8, Z int32
	var aa, ab, aT, aU, ac, aV, G, aW, b9, ca, aX, i, cb, cc, aY, cd int32
	var ce, aZ, j, cf, cg, a0, ch, ci, k, ad, cj, ck, r, ae, a1, cl int32
	var a2, af, a3, cm, cn, co, cp, cq int32
	var a4, a5, a6, a7, a8, a9 int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ba == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = bb
m:
	if x == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an != 0 {
		a0 = an
		goto a
	}
	if l2 != 0 {
		goto o
	}
	ac = x
	aV = N
	G = 0
p:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW + 1
	if uint32(G) < uint32(ac) {
		goto q
	}
	b9 = m.G1
	ca = m.G0
	aX = 32
	i = ca - aX
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	cb = m.G2
	a8 = base.I64_extend_i32_u(cb+aX) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a8 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a8 | base.I64_extend_i32_u(i+12)
	cc = m.G1
	Fn217(m, cc+1375, i+16, b9+571748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if bc != 0 {
		goto b
	}
	bd = m.G0
	l = bd - 16
	m.G0 = l
	H = 4
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = ag << 1
	if uint32(H) < uint32(ah) {
		goto r
	}
	I = H
s:
	Fn3691(m, l+H, ag, be, I, 4, 12)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bf != 1 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, bg, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = 17179869184
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != bj {
		goto c
	}
	w = b + 12
	bk = m.G0
	n = bk - 16
	m.G0 = n
	K = 4
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak = aj << 1
	if uint32(K) < uint32(ak) {
		goto u
	}
	L = K
v:
	al = 4
	Fn3691(m, n+K, aj, bl, L, al, al)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bm != 1 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bn, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto b
r:
	I = ah
	goto s
t:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	m.G0 = l + 16
	goto x
c:
	am = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bq+J<<2))) = 0
	x = am
	goto m
u:
	L = ak
	goto v
w:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bp
	m.G0 = n + 16
	goto c
a:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if ci == 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad != cj {
		goto e
	}
	ck = m.G0
	r = ck - 16
	m.G0 = r
	ae = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = a1 << 1
	if uint32(ae) < uint32(a2) {
		goto y
	}
	af = ae
z:
	a3 = 4
	Fn3691(m, r+ae, a1, cl, af, a3, a3)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cm != 1 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, cn, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = 0
	cd = m.G1
	ce = m.G0
	aZ = 32
	j = ce - aZ
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aY
	cf = m.G2
	a9 = base.I64_extend_i32_u(cf+aZ) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a9 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a9 | base.I64_extend_i32_u(j+12)
	cg = m.G1
	Fn217(m, cg+1375, j+16, cd+571668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = l1
	v = x
	P = N
	s = 0
	c = br
B:
	if uint32(c) <= uint32(s) {
		goto C
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = s * 12
	aq = ao + ap
	z = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	switch Q {
	case 0:
		t = Q
		goto D
	case 1:
		goto E
	default:
	}
	ar = y & 255
	R = 0
	S = Q
F:
	as = int32(uint32(S) >> 1)
	at = as + R
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z+at<<3))))
	if uint32(ar) < uint32(bs) {
		goto G
	}
	A = at
H:
	au = S - as
	if 1 < uint32(au) {
		R = A
		S = au
		goto F
	}
	av = z + A<<3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw == ar {
		ay = av
		goto f
	}
	aC = A
	aD = aw
I:
	t = aC + base.B2i32(uint32(aD) < uint32(y&255))
D:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != bB {
		C = v
		aG = ao
		goto g
	}
	bC = m.G0
	o = bC - 16
	m.G0 = o
	T = 4
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = aE << 1
	if uint32(T) < uint32(aF) {
		goto J
	}
	U = T
K:
	Fn3691(m, o+T, aE, bD, U, 4, 12)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bE != 1 {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bF, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ac = Z
	aV = aa
	G = ab
	goto p
h:
	aU = O + 1
	if aU != l1+l2 {
		O = aU
		v = Z
		P = aa
		s = ab
		c = aT
		goto B
	}
	goto M
N:
	bx = m.G1
	by = m.G0
	aB = 32
	e = by - aB
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	bz = m.G2
	a5 = base.I64_extend_i32_u(bz+aB) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a5 | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a5 | base.I64_extend_i32_u(e+12)
	bA = m.G1
	Fn217(m, bA+1375, e+16, bx+571700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bt = m.G1
	bu = m.G0
	aA = 32
	d = bu - aA
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	bv = m.G2
	a4 = base.I64_extend_i32_u(bv+aA) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4 | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a4 | base.I64_extend_i32_u(d+12)
	bw = m.G1
	Fn217(m, bw+1375, d+16, bt+571684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if uint32(v) <= uint32(B) {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(P+B<<2)))
	if az != 0 {
		a0 = az
		goto a
	}
	Z = v
	aa = P
	ab = B
	aT = c
	goto h
E:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax != y&255 {
		aC = 0
		aD = ax
		goto I
	}
	ay = z
	goto f
G:
	A = R
	goto H
g:
	aH = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = aG + c*12
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aI))) = 17179869184
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != bK {
		E = aH
		goto i
	}
	D = b + 12
	bL = m.G0
	p = bL - 16
	m.G0 = p
	V = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aK = aJ << 1
	if uint32(V) < uint32(aK) {
		goto O
	}
	W = V
P:
	aL = 4
	Fn3691(m, p+V, aJ, bM, W, aL, aL)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bN != 1 {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, bO, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = bI
	aG = bJ
	goto g
J:
	U = aF
	goto K
L:
	bH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	m.G0 = o + 16
	goto R
i:
	aM = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aN+C<<2))) = 0
	if uint32(s) < uint32(E) {
		goto S
	}
	bS = m.G1
	bT = m.G0
	aO = 32
	f = bT - aO
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	bU = m.G2
	a6 = base.I64_extend_i32_u(bU+aO) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a6 | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a6 | base.I64_extend_i32_u(f+12)
	bV = m.G1
	Fn217(m, bV+1375, f+16, bS+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = bR
	goto i
O:
	W = aK
	goto P
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bQ
	m.G0 = p + 16
	goto T
S:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = bW + ap
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(u) < uint32(t) {
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != bX {
		goto j
	}
	bY = m.G0
	q = bY - 16
	m.G0 = q
	X = 4
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = aP << 1
	if uint32(X) < uint32(aQ) {
		goto V
	}
	Y = X
W:
	Fn3691(m, q+X, aP, bZ, Y, 4, 8)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if b0 != 1 {
		goto X
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, b1, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b5 = m.G1
	b6 = m.G0
	aS = 32
	h = b6 - aS
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	b7 = m.G2
	a7 = base.I64_extend_i32_u(b7+aS) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a7 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a7 | base.I64_extend_i32_u(h+8)
	b8 = m.G1
	Fn217(m, b8+33071, h+16, b5+571732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = b4 + t<<3
	if uint32(u) <= uint32(t) {
		goto k
	}
	aR = (u - t) << 3
	if aR == 0 {
		goto k
	}
	base.MemoryCopy(m, F+8, F, aR)
k:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u + 1
	Z = aM
	aa = aN
	ab = c
	aT = E
	goto h
V:
	Y = aQ
	goto W
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b3
	m.G0 = q + 16
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(aV+G<<2))) = aW
	return 1
d:
	return 0
e:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(cq+ad<<2))) = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad + 1
	goto d
y:
	af = a2
	goto z
A:
	cp = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cp
	m.G0 = r + 16
	goto e
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, b, y, ba, c, bb, e, z, v, ah, l, A, f, bc, B, bd int32
	var n, ai, C, be, aj, bf, bg, ak, bh, bi, o, D, al, am, E, bj int32
	var bk, F, an, bl, bm, bn, i, p, q, d, bo, g, G, w, ao, r int32
	var H, h, bp, I, bq, s, ap, J, br, aq, bs, bt, ar, bu, bv, t int32
	var K, as, at, L, bw, bx, N, au, by, bz, bA, j, av, aw, bB, ax int32
	var O, ay, az, P, bC, aA, aB, aC, Q, bD, aD, aE, u, R, aF, S int32
	var bE, aG, aH, aI, T, bF, aJ, aK, U, aL, aM, bG, aN, aO, aP, x int32
	var V, W, bH, aQ, aR, X, bI, aS, aT, bJ, bK, bL int32
	var Y, aU, bM, Z, aV, aa, aW, aX, aY, ab, aZ, bN, ac, a0, ad, a1 int64
	var a2, a3, k, ae, af, bO, a4, a5, a6, a7, a8, ag, bP int64
	_, _ = bc, bp
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	y = m.Env.Malloc(m, int32(16))
	a = m.M
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16
	if l2 != 0 {
		goto l
	}
	ba = 45
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	c = b + 52
	bb = m.G0
	e = bb - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(v) <= uint32(z) {
		goto m
	}
	ah = 1
	l = z + ah
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = int32(*(*int8)(unsafe.Add(a, uint32(A+z))))
	bc = base.B2i32(-1 < f)
	if -1 < f {
		goto n
	}
	B = 2
o:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(B) <= uint32(bd-n) {
		goto p
	}
	Fn3820(m, c, n, B)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = ai + n
	if -1 < f {
		goto q
	}
	be = f & 191
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 2
	aj = 192
	bf = int32(uint32(f&aj)>>6) | aj
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bf)
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 13
	bn = Fn3826(m, l1, e+4)
	a = m.M
	i = bn
c:
	m.G0 = e + 16
	if i != 0 {
		av = i
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch q {
	case 0:
		goto a
	case 1:
		goto s
	default:
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ax = bB
t:
	switch ax&255 + -43 {
	case 0:
		goto u
	default:
		u = q
		R = p
	case 2:
		goto v
	}
w:
	if uint32(u) < 16 {
		goto x
	}
	aF = u
	S = R
	ab = 0
y:
	aZ = 63
	m.Env.X__multi3(m, b+16, ab, ab>>(uint(aZ)%64), int64(10), int64(0))
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bN != ac>>(uint(aZ)%64) {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aG = bE + -48
	if 9 < uint32(aG) {
		goto a
	}
	a0 = base.I64_extend_i32_u(aG)
	ad = ac + a0
	if base.B2i32(a0 < 0)^base.B2i32(ad < ac) != 0 {
		goto a
	}
	aH = aF + -1
	if aH != 0 {
		aF = aH
		S = S + 1
		ab = ad
		goto y
	}
	k = ad
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
i:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.Env.Free(m, bL)
	a = m.M
j:
	m.G0 = b + 64
	return
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ
	bP = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto j
k:
	Fn194(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch aL {
	case 0:
		goto a
	case 1:
		goto A
	default:
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aN = bG
B:
	aO = base.B2i32(aN&255 == 43)
	aP = U + aO
	x = aL - aO
	if uint32(x) < 17 {
		goto C
	}
	V = x
	W = aP
	ae = 0
D:
	if V == 0 {
		ag = ae
		goto e
	}
	af = 0
	m.Env.X__multi3(m, b, ae, af, int64(10), af)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bO != af {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aQ = bH + -48
	if 9 < uint32(aQ) {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	a5 = a4 + base.I64_extend_i32_u(aQ)
	if uint64(a4) <= uint64(a5) {
		V = V + -1
		W = W + 1
		ae = a5
		goto D
	}
	goto a
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aw + -43 {
	case 0, 2:
		goto a
	default:
		ax = aw
		goto t
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	goto i
l:
	d = b + 52
	bo = m.G0
	g = bo - 16
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(w) <= uint32(G) {
		goto E
	}
	ao = 1
	r = G + ao
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = int32(*(*int8)(unsafe.Add(a, uint32(H+G))))
	bp = base.B2i32(-1 < h)
	if -1 < h {
		goto F
	}
	I = 2
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(I) <= uint32(bq-s) {
		goto H
	}
	Fn3820(m, d, s, I)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = ap + s
	if -1 < h {
		goto I
	}
	br = h & 191
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 2
	aq = 192
	bs = int32(uint32(h&aq)>>6) | aq
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bs)
J:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 13
	bA = Fn3826(m, l1, g+4)
	a = m.M
	j = bA
d:
	m.G0 = g + 16
	if j == 0 {
		goto z
	}
	av = j
	goto h
q:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(f)
	ak = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	if f != 48 {
		goto K
	}
	if uint32(v) <= uint32(l) {
		goto L
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(A+l))))
	if uint32((bh+-48)&255) < 10 {
		goto M
	}
L:
	bi = Fn3829(m, l1, c)
	a = m.M
	i = bi
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	bg = Fn3826(m, l1, e+4)
	a = m.M
	i = bg
	goto c
n:
	B = ah
	goto o
f:
	bm = Fn3829(m, l1, c)
	a = m.M
	i = bm
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 13
	bl = Fn3823(m, l1, e+4)
	a = m.M
	i = bl
	goto c
K:
	if 8 < uint32((f+-49)&255) {
		goto r
	}
	if uint32(v) <= uint32(l) {
		goto f
	}
	o = ak
	D = l
	al = ai
N:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A+D))))
	if 10 <= uint32((am+-48)&255) {
		goto f
	}
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = E
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != bj {
		F = al
		goto O
	}
	Fn3820(m, c, o, 1)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = bk
O:
	an = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*uint8)(unsafe.Add(a, uint32(F+o))) = uint8(am)
	if v != E {
		o = an
		D = E
		al = F
		goto N
	}
	goto f
I:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(h)
	ar = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	if h != 48 {
		goto P
	}
	if uint32(w) <= uint32(r) {
		goto Q
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(H+r))))
	if uint32((bu+-48)&255) < 10 {
		goto R
	}
Q:
	bv = Fn3829(m, l1, d)
	a = m.M
	j = bv
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	bt = Fn3826(m, l1, g+4)
	a = m.M
	j = bt
	goto d
F:
	I = ao
	goto G
g:
	bz = Fn3829(m, l1, d)
	a = m.M
	j = bz
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 13
	by = Fn3823(m, l1, g+4)
	a = m.M
	j = by
	goto d
P:
	if 8 < uint32((h+-49)&255) {
		goto J
	}
	if uint32(w) <= uint32(r) {
		goto g
	}
	t = ar
	K = r
	as = ap
S:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H+K))))
	if 10 <= uint32((at+-48)&255) {
		goto g
	}
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if t != bw {
		N = as
		goto T
	}
	Fn3820(m, d, t, 1)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = bx
T:
	au = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*uint8)(unsafe.Add(a, uint32(N+t))) = uint8(at)
	if w != L {
		t = au
		K = L
		as = N
		goto S
	}
	goto g
u:
	u = q + -1
	R = p + 1
	goto w
v:
	O = q + -1
	ay = p + 1
	if uint32(q) < 17 {
		goto U
	}
	az = O
	P = ay
	Y = 0
V:
	aU = 63
	m.Env.X__multi3(m, b+32, Y, Y>>(uint(aU)%64), int64(10), int64(0))
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if bM != Z>>(uint(aU)%64) {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aA = bC + -48
	if 9 < uint32(aA) {
		goto a
	}
	aV = base.I64_extend_i32_u(aA)
	aa = Z - aV
	if base.B2i32(Z < aV)^base.B2i32(aa < 0) != 0 {
		goto a
	}
	aB = az + -1
	if aB != 0 {
		az = aB
		P = P + 1
		Y = aa
		goto V
	}
	k = aa
	goto b
U:
	aW = 0
	if O == 0 {
		k = aW
		goto b
	}
	aC = O
	Q = ay
	aX = aW
W:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aD = bD + -48
	if 9 < uint32(aD) {
		goto a
	}
	aY = aX*10 - base.I64_extend_i32_u(aD)
	aE = aC + -1
	if aE != 0 {
		aC = aE
		Q = Q + 1
		aX = aY
		goto W
	}
	k = aY
	goto b
x:
	a1 = 0
	if u == 0 {
		k = a1
		goto b
	}
	aI = u
	T = R
	a2 = a1
X:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aJ = bF + -48
	if 9 < uint32(aJ) {
		goto a
	}
	a3 = a2*10 + base.I64_extend_i32_u(aJ)
	aK = aI + -1
	if aK != 0 {
		aI = aK
		T = T + 1
		a2 = a3
		goto X
	}
	k = a3
	goto b
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch aM + -43 {
	case 0, 2:
		goto a
	default:
		aN = aM
		goto B
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
C:
	a6 = 0
	if x == 0 {
		ag = a6
		goto e
	}
	aR = x
	X = aP
	a7 = a6
Y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aS = bI + -48
	if 9 < uint32(aS) {
		goto a
	}
	a8 = a7*10 + base.I64_extend_i32_u(aS)
	aT = aR + -1
	if aT != 0 {
		aR = aT
		X = X + 1
		a7 = a8
		goto Y
	}
	ag = a8
	goto e
}
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var b, i, z, q, o, A, r, B, g, e, s, f, n, j, c, k int32
	var C, t, p, D, u, E, l, a, v, w, x, y, h int32
	if l2 != 37 {
		goto g
	}
	if l3 == l4 {
		s = l3
		goto h
	}
	b = l3
i:
	i = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	if i <= -1 {
		goto j
	}
	g = i & 255
	e = b + 1
c:
	if 13 < uint32(g) {
		f = g
		n = e
		goto e
	}
	if int32(1)<<(uint(g)%32)&9728 == 0 {
		f = g
		n = e
		goto e
	}
	if e != l4 {
		b = e
		goto i
	}
	s = e
h:
	f = -1
	n = s
e:
	j = 8
	if n == l4 {
		h = j
		goto b
	}
	c = n
k:
	k = int32(*(*int8)(unsafe.Add(d, uint32(c))))
	if k <= -1 {
		goto l
	}
	l = c + 1
	a = k & 255
d:
	if 13 < uint32(a) {
		goto f
	}
	if int32(1)<<(uint(a)%32)&9728 == 0 {
		goto f
	}
	if l != l4 {
		c = l
		goto k
	}
	h = j
b:
	m.T0[l1].(func(*base.Module, int32, int32))(m, l0, h)
	d = m.M
a:
	return
g:
	if uint32(l2&2097119+-65) < 26 {
		goto a
	}
	if uint32(l2+-48) < 10 {
		goto a
	}
	switch l2 + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 62, 93:
		goto a
	default:
	}
	if uint32(l2+-160) < 55136 {
		goto a
	}
	if uint32(l2+-57344) < 7632 {
		goto a
	}
	if uint32(l2+-65008) < 526 {
		goto a
	}
	if uint32(l2+-65536) < 65534 {
		goto a
	}
	if uint32(l2+-131072) < 65534 {
		goto a
	}
	if uint32(l2+-196608) < 65534 {
		goto a
	}
	if uint32(l2+-262144) < 65534 {
		goto a
	}
	if uint32(l2+-327680) < 65534 {
		goto a
	}
	if uint32(l2+-393216) < 65534 {
		goto a
	}
	if uint32(l2+-458752) < 65534 {
		goto a
	}
	if uint32(l2+-524288) < 65534 {
		goto a
	}
	if uint32(l2+-589824) < 65534 {
		goto a
	}
	if uint32(l2+-655360) < 65534 {
		goto a
	}
	if uint32(l2+-720896) < 65534 {
		goto a
	}
	if uint32(l2+-786432) < 65534 {
		goto a
	}
	if uint32(l2+-851968) < 65534 {
		goto a
	}
	if uint32(l2+-921600) < 61438 {
		goto a
	}
	if uint32(l2+-983040) < 65534 {
		goto a
	}
	if uint32(l2+-1048576) < 65534 {
		goto a
	}
	h = 6
	goto b
j:
	z = int32(*(*uint8)(unsafe.Add(d, uint32(b)+1)))
	q = z & 63
	o = i & 31
	if !(4294967263 < uint32(i)) {
		g = o<<6 | q
		e = b + 2
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(b)+2)))
	r = q<<6 | A&63
	if !(4294967280 <= uint32(i)) {
		g = r | o<<12
		e = b + 3
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(d, uint32(b)+3)))
	g = r<<6 | B&63 | o<<18&1835008
	e = b + 4
	goto c
m:
	if f == -1 {
		h = j
		goto b
	}
	if 64 < uint32(f) {
		goto n
	}
	v = base.B2i32(uint32(f+-48) < 10)
o:
	if 96 < uint32(f) {
		goto p
	}
	w = v
q:
	if w != 1 {
		h = j
		goto b
	}
	if 64 < uint32(a) {
		goto r
	}
	x = base.B2i32(uint32(a+-48) < 10)
s:
	if 96 < uint32(a) {
		goto t
	}
	y = x
u:
	if y == 0 {
		h = j
		goto b
	}
	goto a
l:
	C = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	t = C & 63
	p = k & 31
	if !(4294967263 < uint32(k)) {
		l = c + 2
		a = p<<6 | t
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	u = t<<6 | D&63
	if !(4294967280 <= uint32(k)) {
		l = c + 3
		a = u | p<<12
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(d, uint32(c)+3)))
	l = c + 4
	a = u<<6 | E&63 | p<<18&1835008
	goto d
f:
	goto m
n:
	v = base.B2i32(uint32(f) < 71)
	goto o
p:
	w = base.B2i32(uint32(f) < 103)
	goto q
r:
	x = base.B2i32(uint32(a) < 71)
	goto s
t:
	y = base.B2i32(uint32(a) < 103)
	goto u
}
