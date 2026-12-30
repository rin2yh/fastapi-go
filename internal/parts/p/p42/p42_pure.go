//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p41"
	"unsafe"
)

func Fn314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, f, ad, ae, v, af, w, e, ag, ah, ai, x, aj, y, h int32
	var ak, z, A, B, al, i, am, an, ao, ap, aq, j, C, ar, D, c int32
	var as, k, at, au, E, F, g, l, av, aw, ax, ay, az, n, G, aA int32
	var H, d, aB, I, aC, aD, aE, aF, o, J, K, p, q, L, N, r int32
	var O, P, aG, aH, aI, aJ, Q, aK, aL, u, R, S, s, aM, T, aN int32
	var U, aO, aP, aQ, aR, V, aS, W, aT, X, Y, Z, t, aU, aa, ab int32
	var aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk int64
	ac = m.G0
	b = ac - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G18
	if f == ad {
		goto k
	}
	ae = m.G18
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v {
		goto l
	}
	af = m.G18
	*(*int32)(unsafe.Add(a, uint32(af))) = v + 1
l:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
m:
	e = m.Env.PyType_GetModuleName(m, f)
	a = m.M
	if e == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ah&16 != 0 {
		goto o
	}
	ai = m.G6
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < x {
		goto p
	}
	aj = m.G6
	*(*int32)(unsafe.Add(a, uint32(aj))) = x + 1
p:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
q:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto r
	}
	ak = m.G6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 526564
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn440(m, b)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z + 1
u:
	t = m.Env.Malloc(m, int32(8))
	a = m.M
	if t == 0 {
		goto v
	}
	aU = m.G18
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aV + 526564
a:
	m.G0 = b + 96
	return
v:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = m.G18
	V = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < V {
		goto a
	}
	aS = m.G18
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = W
	if W != 0 {
		goto a
	}
	aT = m.G18
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto a
f:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aQ)
	goto b
w:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	goto f
x:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aO)
	aP = m.G19
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(l1 == aP))
	goto a
o:
	at = m.G1
	au = m.Env.PyUnicode_EqualToUTF8AndSize(m, e, at+206500, int32(5))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if au != 1 {
		goto t
	}
	g = m.Env.PyType_GetName(m, f)
	a = m.M
	if g != 0 {
		goto A
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto B
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	if ax == 2 {
		goto C
	}
	Fn187(m, b+95)
	a = m.M
C:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	if aw == az {
		goto z
	}
	n = b + 56
	G = 0
	aA = m.G0
	H = 48
	d = aA - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(G)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aB)
	Fn3039(m, d+36, d+47)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = a7
	m.G0 = d + H
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	p = b + 56
	a8 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn440(m, b)
	a = m.M
	q = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if O == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if P == 0 {
		goto i
	}
	aG = m.T0[P].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	switch aG {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	Fn286(m, b+48)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aJ != 0 {
		goto w
	}
	Fn189(m, b)
	a = m.M
	goto f
n:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto G
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	if ao == 2 {
		goto H
	}
	Fn187(m, b+95)
	a = m.M
H:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	if an == aq {
		goto x
	}
	j = b + 56
	C = 0
	ar = m.G0
	D = 48
	c = ar - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(C)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(as)
	Fn3039(m, c+36, c+47)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aZ
	m.G0 = c + D
I:
	k = b + 56
	a0 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	goto s
G:
	Fn189(m, b+56)
	a = m.M
	goto I
B:
	Fn189(m, b+56)
	a = m.M
	goto D
A:
	I = 1
	aC = m.G1
	aD = m.Env.PyUnicode_EqualToUTF8AndSize(m, g, aC+205057, int32(5))
	a = m.M
	if aD == I {
		o = I
		goto J
	}
	aE = m.G1
	aF = m.Env.PyUnicode_EqualToUTF8AndSize(m, g, aE+205062, int32(4))
	a = m.M
	o = base.B2i32(aF == 1)
J:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		q = o
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		q = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = o
	goto d
i:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	aK = m.G2
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aK+42)<<32 | base.I64_extend_i32_u(b+44)
	aL = m.G1
	Fn214(m, b+48, aL+28722, b)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	s = m.Env.Malloc(m, int32(12))
	a = m.M
	if s == 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aM
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(s))) = bc
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(T)
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN + 525828
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	goto b
F:
	aI = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aI)
	goto b
E:
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aH)
	goto b
}
func Fn459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bG, b, bH, bI, bJ, bK, t, aq, u, bL, ar, as, L, bM, N, at int32
	var O, au, av, aw, ax, c, ay, v, az, w, bN, i, aA, bO, aB, aC int32
	var P, bP, bQ, bR, bS, bT, bU, Q, R, aD, bV, x, bW, j, aE, bX int32
	var aF, aG, S, bY, bZ, b0, b1, b2, b3, T, U, aH, b4, y, b5, k int32
	var aI, b6, aJ, aK, V, b7, b8, b9, ca, cb, cc, W, aL, aM, cd, z int32
	var ce, l, aN, cf, aO, aP, X, cg, ch, ci, cj, ck, Y, A, aQ, aR int32
	var cl, Z, aa, B, C, cm, n, aS, cn, aT, aU, ab, co, cp, cq, cr int32
	var cs, aV, ct, aW, aX, ac, cu, g, D, aY, aZ, E, cv, cw, F, q int32
	var cx, a0, a1, a2, a3, a4, ad, a5, cy, cz, ae, a6, cA, af, a7, a8 int32
	var cB, p, r, ag, a9, ah, G, ba, bb, bc, bd, cC, be, bf, H, cD int32
	var ai, cE, e, bg, bh, cF, bi, bj, cG, h, cH, cI, cJ, aj, I, cK int32
	var o, bk, cL, bl, ak, cM, cN, cO, cP, cQ, bm, cR, bn, f, cS, bo int32
	var bp, bq, d, br, bs, al, cT, cU, cV, bt, cW, am, cX, bu, cY, bv int32
	var an, ao, bw, ap, bx, cZ, c0, s, c1, by, bz, bA, c2 int32
	var bB, bC, c3, bD, bE, J, c4, K, bF int64
	bG = m.G0
	b = bG - 32
	m.G0 = b
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	if bI == 2 {
		goto o
	}
	Fn458(m)
	a = m.M
o:
	bJ = m.G1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3]))))
	if bK != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto q
	}
	aq = 1
	u = m.Env.Malloc(m, aq)
	a = m.M
	if u == 0 {
		goto r
	}
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bL)
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	g = aq
	D = u
s:
	aY = -1
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(D+g+aY))))
	if aY < aZ {
		f = g
		goto c
	}
	if aZ != -128 {
		goto e
	}
	E = g
t:
	if E == 1 {
		goto u
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(D+-2+E))))
	if cv == 0 {
		E = E + -1
		goto t
	}
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != cJ {
		bm = D
		goto f
	}
	aj = 8
	I = b + aj
	cK = m.G0
	o = cK - 16
	m.G0 = o
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bl = bk << 1
	if uint32(aj) < uint32(bl) {
		goto v
	}
	ak = aj
w:
	Fn2750(m, o+4, bk, cL, ak)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cM != 1 {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, cN, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c2 = m.G1
	Fn167(m, c2+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	return
a:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bz = m.Env.PyLong_FromNativeBytes(m, by, s, int32(3))
	a = m.M
	if bz == 0 {
		goto y
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	if c1 == bA {
		goto d
	}
	m.Env.Free(m, by)
	a = m.M
	goto d
c:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cS != 0 {
		s = f
		goto a
	}
	if f != 0 {
		goto z
	}
	s = 0
	goto a
A:
	cI = m.G1
	Fn167(m, cI+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bj = m.G1
	cG = m.G0
	h = cG - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 67
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bj + 204582
	cH = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bj + 525620
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 1, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bi = 1
	Fn2748(m, bi, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 0 {
		goto D
	}
	bE = 0
E:
	a0 = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	a2 = base.I32_wrap_i64(bE)
	a3 = 30
	a4 = base.I32_div_u_s(a2, a3)
	ad = a4 + base.B2i32(a2-a4*a3 != a0)
	switch ad {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	a7 = m.Env.PyLongWriter_Create(m, base.B2i32(a1&255 == af), ad, b+20)
	a = m.M
	if a7 == af {
		goto B
	}
	a8 = F + q<<2
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = 0
	r = F
	ag = cB
	a9 = ad
	J = 0
H:
	if uint32(p) <= 29 {
		goto I
	}
	ah = r
	G = p
	K = J
g:
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.I32_wrap_i64(K) & 1073741823
	ba = G + -30
	if uint32(G) < uint32(ba) {
		goto J
	}
	bb = ba
K:
	bc = a9 + -1
	if bc != 0 {
		p = bb
		r = ah
		ag = ag + 4
		a9 = bc
		J = int64(uint64(K) >> 30)
		goto H
	}
	bd = m.Env.PyLongWriter_Finish(m, a7)
	a = m.M
	if bd != 0 {
		H = bd
		goto b
	}
	cC = m.G1
	Fn167(m, cC+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	as = 0
	bB = base.I64_extend_i32_u(t) << 5
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(L+t<<2+-4)))
	bC = base.I64_extend_i32_u(base.I32_clz(bM))
	if bB == bC {
		O = 1
		au = as
		goto L
	}
	N = base.I32_wrap_i64(int64(uint64(bB-bC+7) >> 3))
	at = m.Env.Malloc(m, N)
	a = m.M
	if at == 0 {
		goto C
	}
	O = at
	au = N
L:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	aw = t + -1
	ax = aw << 2
	if aw == av {
		aQ = as
		goto h
	}
	c = 0
	ay = O
M:
	v = *(*int32)(unsafe.Add(a, uint32(L+c)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != az {
		Q = ay
		R = az
		goto i
	}
	w = b + 20
	bN = m.G0
	i = bN - 16
	m.G0 = i
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aB = aA << 1
	aC = 8
	if uint32(aC) < uint32(aB) {
		goto N
	}
	P = aC
O:
	Fn2750(m, i+4, aA, bO, P)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bP != 1 {
		goto P
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bQ, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = *(*int32)(unsafe.Add(a, uint32(L+ax)))
	if aR == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = aR
	aa = cl
	B = aQ
Q:
	if B != aa {
		aV = aa
		goto k
	}
	C = b + 20
	cm = m.G0
	n = cm - 16
	m.G0 = n
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	cn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aT = aS << 1
	aU = 8
	if uint32(aU) < uint32(aT) {
		goto R
	}
	ab = aU
S:
	Fn2750(m, n+4, aS, cn, ab)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if co != 1 {
		goto T
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, cp, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = A
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(Q+c))) = uint8(v)
	aD = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	bV = int32(uint32(v) >> 8)
	if aD != R {
		T = Q
		U = R
		goto l
	}
	x = b + 20
	bW = m.G0
	j = bW - 16
	m.G0 = j
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aF = aE << 1
	aG = 8
	if uint32(aG) < uint32(aF) {
		goto V
	}
	S = aG
W:
	Fn2750(m, j+4, aE, bX, S)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bY != 1 {
		goto X
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bZ, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = bT
	R = bU
	goto i
N:
	P = aB
	goto O
P:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bS
	m.G0 = i + 16
	goto Y
l:
	*(*uint8)(unsafe.Add(a, uint32(T+c+1))) = uint8(bV)
	aH = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	b4 = int32(uint32(v) >> 16)
	if aH != U {
		W = T
		aL = U
		goto m
	}
	y = b + 20
	b5 = m.G0
	k = b5 - 16
	m.G0 = k
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = aI << 1
	aK = 8
	if uint32(aK) < uint32(aJ) {
		goto Z
	}
	V = aK
aa:
	Fn2750(m, k+4, aI, b6, V)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b7 != 1 {
		goto ab
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, b8, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = b2
	U = b3
	goto l
V:
	S = aF
	goto W
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b1
	m.G0 = j + 16
	goto ac
m:
	*(*uint8)(unsafe.Add(a, uint32(W+c+2))) = uint8(b4)
	aM = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	cd = int32(uint32(v) >> 24)
	if aM != aL {
		Y = W
		goto n
	}
	z = b + 20
	ce = m.G0
	l = ce - 16
	m.G0 = l
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aO = aN << 1
	aP = 8
	if uint32(aP) < uint32(aO) {
		goto ad
	}
	X = aP
ae:
	Fn2750(m, l+4, aN, cf, X)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cg != 1 {
		goto af
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, ch, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = cb
	aL = cc
	goto m
Z:
	V = aJ
	goto aa
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ca
	m.G0 = k + 16
	goto ag
n:
	*(*uint8)(unsafe.Add(a, uint32(Y+c+3))) = uint8(cd)
	A = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if ax != A {
		c = A
		ay = Y
		goto M
	}
	goto U
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = ck
	goto n
ad:
	X = aO
	goto ae
af:
	cj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cj
	m.G0 = l + 16
	goto ah
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	if ac != 0 {
		goto ai
	}
	s = 0
	goto a
k:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(ct+B))) = uint8(Z)
	aW = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	aX = int32(uint32(Z) >> 8)
	if aX != 0 {
		Z = aX
		aa = aV
		B = aW
		goto Q
	}
	goto j
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = cs
	goto k
R:
	ab = aT
	goto S
T:
	cr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cr
	m.G0 = n + 16
	goto aj
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = ac
	D = cu
	goto s
u:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cw != 0 {
		goto e
	}
	f = g
	goto c
ak:
	cD = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(cD)
	ai = m.G1
	cE = m.G0
	e = cE - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 206440
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai + 525556
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 20
	bg = m.G2
	bF = 32
	bh = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(bg+28)<<(uint(bF)%64) | base.I64_extend_i32_u(e+bh)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(bg+bh)<<(uint(bF)%64) | base.I64_extend_i32_u(e)
	cF = m.G1
	Fn217(m, cF+3518, e+16, ai+526612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cx = *(*int32)(unsafe.Add(a, uint32(F+q<<2+-4)))
	bD = base.I64_extend_i32_u(q)<<5 - base.I64_extend_i32_u(base.I32_clz(cx))
	if 4294967295 < uint64(bD) {
		goto ak
	}
	bE = bD
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	goto d
al:
	be = 0
	bf = m.Env.PyLong_FromInt32(m, be-ae)
	a = m.M
	if bf == be {
		goto A
	}
	H = bf
	goto b
G:
	if q == 0 {
		ae = a0
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = cz & 1073741823
am:
	if a1&255 == 0 {
		goto al
	}
	a6 = m.Env.PyLong_FromUInt32(m, ae)
	a = m.M
	if a6 != 0 {
		H = a6
		goto b
	}
	cA = m.G1
	Fn167(m, cA+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a5 = m.Env.Py_GetConstant(m, int32(5))
	a = m.M
	if a5 != 0 {
		H = a5
		goto b
	}
	cy = m.G1
	Fn167(m, cy+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if r == a8 {
		ah = a8
		G = p
		K = J
		goto g
	}
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	ah = r + 4
	G = p | 32
	K = c4<<(uint(base.I64_extend_i32_u(p))%64) | J
	goto g
J:
	bb = 0
	goto K
f:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+g))) = uint8(cR)
	bn = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	f = bn
	goto c
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = cQ
	goto f
v:
	ak = bl
	goto w
x:
	cP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cP
	m.G0 = o + 16
	goto an
z:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = 1
	if f == bp {
		ap = bo
		bx = bp
		goto ao
	}
	bq = 1
	d = bo
	br = f & -2
	bs = bq
ap:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cT = al ^ -1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cT)
	if bs&1 != 0 {
		goto aq
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cV = cU ^ -1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cV)
	an = d + 2
	ao = 0
ar:
	bw = br + -2
	if bw != 0 {
		d = an
		br = bw
		bs = ao
		goto ap
	}
	if f&bq == 0 {
		s = f
		goto a
	}
	ap = an
	bx = ao
ao:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	c0 = cZ ^ -1 + bx
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(c0)
	s = f
	goto a
aq:
	bt = 0
	cW = bt - al
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cW)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cX = am ^ -1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cX)
	if al&255 != 0 {
		bv = bt
		goto as
	}
	bu = 0
	cY = bu - am
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cY)
	bv = base.B2i32(am&255 == bu)
as:
	an = d + 2
	ao = bv
	goto ar
}
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, i, x, q, ad, y, h, ae, af, ag, ah, ai, r, l, z int32
	var aj, d, ak, al, c, A, B, s, am, an, ao, C, ap, D, E, e int32
	var n, aq, ar, as, at, au, o, F, av, G, f, aw, p, H, I, ax int32
	var t, ay, J, u, az, aA, aB, aC, K, aD, aE, aF, aG, aH, j, aI int32
	var aJ, aK, aL, aM, v, aN, L, w, aO, aP, aQ, aR, N, aS, aT, aU int32
	var aV, aW, k, aX, aY, aZ, a0, a1, g, a2, O, P, Q, R, S, T int32
	var a3, U, V, W, X, Y, Z, aa, ab int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	ac = m.G0
	b = ac - 128
	m.G0 = b
	i = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l2))
	a = m.M
	if i == 0 {
		goto m
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	q = m.Env.PyDict_GetItemRef(m, l1, i, b+4)
	a = m.M
	if q < x {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		goto o
	}
	y = 0
p:
	c = y
h:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if -1 < q {
		goto q
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
r:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	al = m.G1
	Fn167(m, al+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto s
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	if ag == 2 {
		goto t
	}
	Fn187(m, b+127)
	a = m.M
t:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	if af == ai {
		goto r
	}
	r = 48
	l = b + r
	z = 0
	aj = m.G0
	d = aj - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(z)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ak)
	Fn3039(m, d+36, d+47)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = a7
	m.G0 = d + r
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	c = h
	goto h
o:
	y = ad
	goto p
s:
	Fn189(m, b+8)
	a = m.M
	c = h
	goto h
q:
	s = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bg
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 127
	if am != 2 {
		goto u
	}
	C = s + 503724
v:
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	E = m.Env.PyDict_GetItemRef(m, l1, ap, b+40)
	a = m.M
	if E < D {
		goto w
	}
	if E == 0 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
u:
	an = m.G1
	ao = Fn272(m, an+503720, b+40)
	a = m.M
	C = ao
	goto v
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	aM = m.G28
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < v {
		w = v
		goto A
	}
	aN = m.G28
	L = v + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	w = L
A:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	if 0 < aP {
		goto B
	}
	aQ = m.G28
	Fn224(m, aQ)
	a = m.M
e:
	aT = m.G28
	if e == aT {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = m.G18
	if aU == aV {
		goto C
	}
	aW = m.G18
	k = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k {
		goto d
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = k + 1
	if k == 1073741823 {
		goto d
	}
	aY = m.G18
	*(*int32)(unsafe.Add(a, uint32(aY))) = k
	if k != 0 {
		goto d
	}
	aZ = m.G18
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
d:
	Fn818(m, b+40, c)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a1 != 1 {
		goto D
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aL = m.G19
	if c != aL {
		goto b
	}
	goto c
x:
	if c == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ax = m.G28
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < t {
		u = t
		goto G
	}
	ay = m.G28
	J = t + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	u = J
G:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	if 0 < aA {
		goto H
	}
	aB = m.G28
	Fn224(m, aB)
	a = m.M
g:
	aE = m.G28
	if c == aE {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G18
	if aF == aG {
		goto F
	}
	aH = m.G18
	j = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < j {
		goto b
	}
	aI = m.G18
	*(*int32)(unsafe.Add(a, uint32(aI))) = j + 1
	if j == 1073741823 {
		goto b
	}
	aJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j
	if j != 0 {
		goto b
	}
	aK = m.G18
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto b
w:
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto I
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	if as == 2 {
		goto J
	}
	Fn187(m, b+127)
	a = m.M
J:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[1])))
	if ar == au {
		goto E
	}
	o = b + 88
	F = 0
	av = m.G0
	G = 48
	f = av - G
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(F)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(aw)
	Fn3039(m, f+36, f+47)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bk
	m.G0 = f + G
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 88
	bl = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	if c == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
I:
	Fn189(m, b+88)
	a = m.M
	goto K
H:
	if 1073741823 < u {
		goto g
	}
	aC = m.G28
	K = u + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = K
	if K != 0 {
		goto g
	}
	aD = m.G28
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto g
B:
	if 1073741823 < w {
		goto e
	}
	aR = m.G28
	N = w + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = N
	if N != 0 {
		goto e
	}
	aS = m.G28
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
C:
	a0 = m.G19
	if e == a0 {
		goto c
	}
	goto d
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	Fn819(m, b+40, b+4, b)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a2 != 1 {
		goto L
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, Z, b, j, r, c, aa, k, ab, ac, ad, ae, af, l, x, ag int32
	var y, d, ah, n, ai, aj, z, ak, A, B, e, o, al, am, an, ao int32
	var ap, p, C, aq, D, f, ar, q, E, F, as, s, at, G, t, au int32
	var av, aw, ax, H, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, u int32
	var aI, I, v, aJ, aK, aL, aM, J, aN, aO, aP, aQ, aR, i, aS, aT int32
	var aU, aV, aW, g, aX, K, L, N, O, P, Q, aY, R, S, T, U int32
	var V, W, X, Y int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	w = 0
	Z = m.G0
	b = Z - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	j = m.Env.PyDict_GetItemRef(m, l1, l2, b+16)
	a = m.M
	if j < w {
		goto k
	}
	r = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aZ
	aa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 143
	if aa != 2 {
		goto l
	}
	z = r + 503724
m:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = m.Env.PyDict_GetItemRef(m, l1, ak, b+16)
	a = m.M
	if B < A {
		goto n
	}
	if B == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
a:
	m.G0 = b + 144
	return
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	aH = m.G28
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < u {
		v = u
		goto r
	}
	aI = m.G28
	I = u + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = I
	v = I
r:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	if 0 < aK {
		goto s
	}
	aL = m.G28
	Fn224(m, aL)
	a = m.M
e:
	aO = m.G28
	if e == aO {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = m.G18
	if aP == aQ {
		goto t
	}
	aR = m.G18
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < i {
		goto d
	}
	aS = m.G18
	*(*int32)(unsafe.Add(a, uint32(aS))) = i + 1
	if i == 1073741823 {
		goto d
	}
	aT = m.G18
	*(*int32)(unsafe.Add(a, uint32(aT))) = i
	if i != 0 {
		goto d
	}
	aU = m.G18
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
d:
	Fn818(m, b+16, c)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aW != 1 {
		goto u
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
v:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ai = m.G1
	aj = Fn272(m, ai+503720, b+16)
	a = m.M
	z = aj
	goto m
k:
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto x
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	if ad == 2 {
		goto y
	}
	Fn187(m, b+143)
	a = m.M
y:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	if ac == af {
		goto w
	}
	l = b + 64
	x = 0
	ag = m.G0
	y = 48
	d = ag - y
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(x)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ah)
	Fn3039(m, d+36, d+47)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = a3
	m.G0 = d + y
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 64
	a4 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	goto a
x:
	Fn189(m, b+64)
	a = m.M
	goto z
A:
	aG = m.G19
	if c != aG {
		goto b
	}
	goto c
o:
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	as = m.G28
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < s {
		t = s
		goto B
	}
	at = m.G28
	G = s + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = G
	t = G
B:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	if 0 < av {
		goto C
	}
	aw = m.G28
	Fn224(m, aw)
	a = m.M
g:
	az = m.G28
	if c == az {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G18
	if aA == aB {
		goto A
	}
	aC = m.G18
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h {
		goto b
	}
	aD = m.G18
	*(*int32)(unsafe.Add(a, uint32(aD))) = h + 1
	if h == 1073741823 {
		goto b
	}
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(aE))) = h
	if h != 0 {
		goto b
	}
	aF = m.G18
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
n:
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto D
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	if an == 2 {
		goto E
	}
	Fn187(m, b+143)
	a = m.M
E:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	if am == ap {
		goto v
	}
	p = b + 104
	C = 0
	aq = m.G0
	D = 48
	f = aq - D
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(C)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ar)
	Fn3039(m, f+36, f+47)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = bb
	m.G0 = f + D
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 104
	bc = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	if j == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	Fn189(m, b+104)
	a = m.M
	goto F
C:
	if 1073741823 < t {
		goto g
	}
	ax = m.G28
	H = t + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = H
	if H != 0 {
		goto g
	}
	ay = m.G28
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto g
s:
	if 1073741823 < v {
		goto e
	}
	aM = m.G28
	J = v + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = J
	if J != 0 {
		goto e
	}
	aN = m.G28
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto e
t:
	aV = m.G19
	if e == aV {
		goto c
	}
	goto d
G:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	Fn819(m, b+16, b+12, b+8)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aX != 1 {
		goto G
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, j, N, O, P, o, Q, R, d, S, T, U, V, W, g int32
	var X, Y, k, Z, aa, ab, p, ac, ad, c, ae, q, r, af, ag, ah int32
	var s, t, ai, u, h, v, w, f, l, aj, x, ak, al, e, am, y int32
	var z, n, A, B, i, an, ao, C, ap, D, aq, E, F, G, ar, as int32
	var H, I, J, K int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4 int64
	L = m.G0
	b = L - 240
	m.G0 = b
	j = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = at
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 239
	if N != 2 {
		goto h
	}
	o = j + 508852
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1049(m, b+24, Q, o)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 1 {
		goto j
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 240
	return
h:
	O = m.G1
	P = Fn272(m, O+508848, b+128)
	a = m.M
	o = P
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn1050(m, b+24, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 1 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aA
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto a
	}
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	Fn1051(m, b+152, b+4)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if X != 1 {
		goto m
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
g:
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
	goto f
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	k = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aG
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 239
	if Z != 2 {
		goto n
	}
	p = k + 508868
o:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn962(m, b+24, d, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad != 1 {
		goto p
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, as)
	a = m.M
	goto g
n:
	aa = m.G1
	ab = Fn272(m, aa+508864, b+128)
	a = m.M
	p = ab
	goto o
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	Fn850(m, b+24, b+128, l2, l3)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == 0 {
		goto r
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
c:
	l = 0
	Fn1052(m, b+192, b, l)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if aj == l {
		goto s
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + -1
	if G != 1 {
		goto b
	}
	Fn489(m, b+20)
	a = m.M
	goto b
t:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		f = h
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		f = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = h
	goto c
q:
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[11]))))
	if ag == 3 {
		goto u
	}
	Fn406(m)
	a = m.M
u:
	ah = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t <= -1 {
		goto t
	}
	ai = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	f = u
	goto c
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if x == 0 {
		i = l
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1053(m, b+24, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al == 0 {
		goto v
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
e:
	an = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(an+33)<<32 | base.I64_extend_i32_u(b+8)
	ao = m.G1
	C = b + 24
	Fn837(m, b+128, ao+30487, C)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(D)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a4
	aq = Fn1054(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	goto l
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	Fn850(m, b+24, b+128, l2, l3)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am != 1 {
		goto w
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
w:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		i = n
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		i = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto e
}
func Fn1055(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var g, d, h, e, i, f, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, a, b int32
	g = m.G0
	d = g - 48
	m.G0 = d
	h = m.G1
	e = 14
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	switch i {
	default:
		R = *(*int32)(unsafe.Add(c, uint32(l1)+12))
		S = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		a = S
		b = R
	case 2:
		a = h + 63505
		b = e
	case 3:
		f = 8
		j = *(*int32)(unsafe.Add(c, uint32(l1)+4))
		k = *(*int32)(unsafe.Add(c, uint32(j)+64))
		Fn1055(m, d+f, k+f)
		c = m.M
		l = *(*int32)(unsafe.Add(c, uint32(d)+12))
		n = *(*int32)(unsafe.Add(c, uint32(d)+8))
		a = n
		b = l
	case 4:
		o = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		Fn1055(m, d+16, o+8)
		c = m.M
		p = *(*int32)(unsafe.Add(c, uint32(d)+20))
		q = *(*int32)(unsafe.Add(c, uint32(d)+16))
		a = q
		b = p
	case 5:
		r = m.G1
		a = r + 203212
		b = 4
	case 6:
		s = m.G1
		a = s + 52835
		b = 8
	case 7:
		t = m.G1
		a = t + 203457
		b = 3
	case 8:
		u = m.G1
		a = u + 205062
		b = 4
	case 9:
		v = m.G1
		a = v + 203292
		b = 5
	case 10:
		w = m.G1
		a = w + 203044
		b = 7
	case 11:
		x = m.G1
		a = x + 52843
		b = 8
	case 12:
		y = m.G1
		a = y + 52851
		b = 3
	case 13:
		z = m.G1
		a = z + 461677
		b = 5
	case 14:
		A = m.G1
		a = A + 52854
		b = 8
	case 15:
		B = m.G1
		a = B + 52862
		b = 9
	case 16:
		C = m.G1
		a = C + 52871
		b = 4
	case 17:
		D = m.G1
		a = D + 51170
		b = 4
	case 22:
		E = m.G1
		a = E + 52888
		b = 9
	case 28, 38, 48:
		ab = *(*int32)(unsafe.Add(c, uint32(l1)+24))
		ac = *(*int32)(unsafe.Add(c, uint32(l1)+20))
		a = ac
		b = ab
	case 29:
		F = m.G1
		a = F + 42339
		b = 3
	case 30:
		G = m.G1
		a = G + 43233
		b = e
	case 31:
		H = m.G1
		a = H + 43161
		b = 4
	case 32:
		I = m.G1
		a = I + 225600
		b = 3
	case 33:
		J = m.G1
		a = J + 326546
		b = 6
	case 34:
		K = m.G1
		a = K + 52930
		b = 9
	case 35:
		L = m.G1
		a = L + 52939
		b = 7
	case 36:
		N = m.G1
		a = N + 49911
		b = 4
	case 39:
		O = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+48)))
		if O == 3 {
		} else {
			*(*int32)(unsafe.Add(c, uint32(d)+32)) = l1 + 36
			*(*int32)(unsafe.Add(c, uint32(d)+28)) = l1 + 4
			*(*int32)(unsafe.Add(c, uint32(d)+36)) = d + 47
			*(*int32)(unsafe.Add(c, uint32(d)+40)) = d + 28
			Fn1143(m, l1+48, d+40)
			c = m.M
		}
		P = *(*int32)(unsafe.Add(c, uint32(l1)+44))
		Q = *(*int32)(unsafe.Add(c, uint32(l1)+40))
		a = Q
		b = P
	case 41:
		T = m.G1
		a = T + 52977
		b = 16
	case 42:
		U = m.G1
		a = U + 52993
		b = 8
	case 43:
		V = m.G1
		a = V + 43846
		b = 4
	case 44:
		W = m.G1
		a = W + 43628
		b = e
	case 45:
		X = *(*int32)(unsafe.Add(c, uint32(l1)+32))
		Y = *(*int32)(unsafe.Add(c, uint32(l1)+28))
		a = Y
		b = X
	case 46:
		Z = m.G1
		a = Z + 53006
		b = 7
	case 47:
		aa = m.G1
		a = aa + 53013
		b = 10
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(c, uint32(l0))) = a
	m.G0 = d + 48
	return
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, b, r, aC, aD, aE, I, aF, aG, c, J, s, K, L, N, aH int32
	var t, O, P, aI, j, u, v, Q, R, k, S, T, i, w, U, aJ int32
	var x, V, W, y, X, aK, z, Y, Z, aL, l, aa, ab, aM, h, A int32
	var ac, B, ad, aN, ae, C, D, aO, aP, aQ, aR, aS, E, af, aT, n int32
	var ag, ah, aU, aV, d, e, g, aW, aX, o, ai, aj, ak, al, am, an int32
	var ao, ap, p, aY, aq, ar, aZ, as, at, q, F, au, G, a0, av, aw int32
	var ax, ay, a1, f, a2, a3, az, a4, a5, aA, H int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm int64
	aB = m.G0
	b = aB - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	r = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a6
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if aC != 2 {
		goto h
	}
	I = r + 507876
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1092(m, b+40, aF, I)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 1 {
		goto j
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 160
	return
h:
	aD = m.G1
	aE = Fn272(m, aD+507872, b+120)
	a = m.M
	I = aE
	goto i
k:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 92
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if uint32(s) < uint32(L) {
		goto m
	}
	N = L
n:
	if N == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	P = Fn1113(m, b+120, t)
	a = m.M
	if P != 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = aI
r:
	u = 4
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q <= 1073741823 {
		goto s
	}
	d = 0
	e = u
	g = v
b:
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if be != 1 {
		goto t
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	aW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d == 0 {
		goto u
	}
	o = e
	ai = d
v:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + -1
	if ak != 1 {
		goto w
	}
	Fn489(m, o)
	a = m.M
w:
	al = ai + -1
	if al != 0 {
		o = o + 4
		ai = al
		goto v
	}
u:
	if g == 0 {
		goto x
	}
	m.Env.Free(m, e)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
q:
	k = m.Env.Malloc(m, int32(16))
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	S = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	T = 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	i = S
	w = T
	U = k
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	V = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if uint32(W) < uint32(V) {
		goto z
	}
	X = V
A:
	if uint32(X) <= uint32(y) {
		n = x
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = *(*int32)(unsafe.Add(a, uint32(aK+y<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y + 1
	Z = Fn1113(m, b+144, z)
	a = m.M
	if Z == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i != aL {
		E = U
		goto d
	}
	l = b + 108
	aa = 1
	ab = 4
	aM = m.G0
	h = aM - 16
	m.G0 = h
	A = aa + i
	if uint32(aa) <= uint32(A) {
		goto D
	}
	ac = 0
	Fn257(m, ac, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j = c
	goto r
m:
	N = s
	goto n
s:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		d = 0
		e = u
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = 0
	e = u
	g = v
	goto b
c:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = i
	e = aV
	g = aU
	goto b
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	n = aT
	goto c
z:
	X = W
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(E+w))) = Z
	af = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	i = af
	w = w + 4
	U = E
	goto y
E:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = aS
	goto d
D:
	B = 4
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = ad << 1
	if uint32(A) < uint32(ae) {
		goto F
	}
	C = A
G:
	if uint32(C) < uint32(B) {
		goto H
	}
	D = C
I:
	Fn259(m, h+B, ad, aN, D, ab, ab)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aO != 1 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, aP, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	C = ae
	goto G
H:
	D = B
	goto I
J:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aR
	m.G0 = h + 16
	goto E
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	switch d {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if g != -1 {
		goto M
	}
	H = e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
N:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn194(m, 4, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aA = m.G1
	Fn217(m, aA+202154, 35, aA+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		H = as
		goto g
	}
	m.Env.Free(m, e)
	a = m.M
	H = as
	goto g
K:
	p = m.Env.Malloc(m, int32(8))
	a = m.M
	if p == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 34
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 51337
	if g == 0 {
		goto R
	}
	m.Env.Free(m, e)
	a = m.M
R:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aZ + 493600
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	goto a
M:
	if 268435456 <= uint32(d) {
		goto P
	}
	at = d << 3
	q = m.Env.Malloc(m, at)
	a = m.M
	if q == 0 {
		goto O
	}
	F = e
	au = d
	G = q
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	av = 8
	Fn1055(m, b, a0+av)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bl
	aw = au + -1
	if aw != 0 {
		F = F + 4
		au = aw
		G = G + av
		goto S
	}
	ax = b + 120
	ay = m.G1
	Fn997(m, ax, q, d, ay+208740, 2)
	a = m.M
	m.Env.Free(m, q)
	a = m.M
	a1 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(a1+33)<<32 | base.I64_extend_i32_u(ax)
	Fn214(m, b+40, ay+30507, b+80)
	a = m.M
	f = m.Env.Malloc(m, int32(112))
	a = m.M
	if f == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	a2 = 38
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	bm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bm
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a3
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == az {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.Env.Free(m, a5)
	a = m.M
	goto a
}
func Fn1112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, r, Y, Z, aa, x, ab, s, y, z, g, h, j, ac, ad int32
	var ae, af, ag, k, A, ah, B, d, ai, l, c, t, aj, ak, al, C int32
	var am, D, E, f, i, u, an, n, ao, ap, aq, ar, as, o, F, at int32
	var G, e, au, p, av, aw, H, I, ax, ay, J, az, aA, aB, aC, K int32
	var L, N, O, P, Q, q, aD, v, R, w, aE, S, T, aF, aG, U int32
	var V, W int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3 int64
	X = m.G0
	b = X - 144
	m.G0 = b
	r = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aH
	Y = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if Y != 2 {
		goto g
	}
	x = r + 501116
h:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	z = m.Env.PyDict_GetItemRef(m, s, ab, b+128)
	a = m.M
	if z < y {
		goto i
	}
	if z == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= h {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 1073741823 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		c = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = g
b:
	t = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aQ
	aj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if aj != 2 {
		goto k
	}
	C = t + 501148
l:
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	E = m.Env.PyDict_GetItemRef(m, s, am, b+128)
	a = m.M
	if E < D {
		goto m
	}
	if E == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if c != 0 {
		goto o
	}
	u = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aR
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 143
	if an != 2 {
		goto p
	}
	J = u + 501132
q:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn973(m, b+8, s, az)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aA == 0 {
		goto r
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	if 0 < aC {
		goto s
	}
	Fn224(m, f)
	a = m.M
a:
	m.G0 = b + 144
	return
g:
	Z = m.G1
	aa = Fn272(m, Z+501112, b+128)
	a = m.M
	x = aa
	goto h
t:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(W)
	goto a
u:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = 0
	goto b
i:
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto w
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	if ae == 2 {
		goto x
	}
	Fn187(m, b+143)
	a = m.M
x:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	if ad == ag {
		goto v
	}
	k = b + 56
	A = 0
	ah = m.G0
	B = 48
	d = ah - B
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(A)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ai)
	Fn3039(m, d+36, d+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aL
	m.G0 = d + B
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 56
	aM = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	goto a
w:
	Fn189(m, b+56)
	a = m.M
	goto y
k:
	ak = m.G1
	al = Fn272(m, ak+501144, b+128)
	a = m.M
	C = al
	goto l
d:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 43730
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w + 493600
	aE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if v < aE {
		goto A
	}
	Fn224(m, c)
	a = m.M
e:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	if 0 < aG {
		goto f
	}
	Fn224(m, f)
	a = m.M
	goto a
n:
	if c == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
o:
	q = m.Env.Malloc(m, int32(8))
	a = m.M
	if q != 0 {
		goto z
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = m.G1
	ay = Fn272(m, ax+501128, b+128)
	a = m.M
	J = ay
	goto q
m:
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto B
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	if aq == 2 {
		goto C
	}
	Fn187(m, b+143)
	a = m.M
C:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	if ap == as {
		goto u
	}
	o = b + 96
	F = 0
	at = m.G0
	G = 48
	e = at - G
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(F)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(au)
	Fn3039(m, e+36, e+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aV
	m.G0 = e + G
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 96
	aW = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	if c == 0 {
		goto a
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	if 0 < aw {
		goto E
	}
	Fn224(m, c)
	a = m.M
	goto a
B:
	Fn189(m, b+96)
	a = m.M
	goto D
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == N {
		goto F
	}
	Q = P
G:
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(Q)
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		goto d
	}
	goto a
F:
	Q = O
	goto G
f:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto a
	}
	goto d
A:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, b, ai, aW, C, D, aj, ak, o, al, am, aX, d, an, aY, ao int32
	var ap, E, F, aZ, a0, a1, a2, G, aq, ar, as, a3, k, p, H, at int32
	var au, a4, a5, e, q, av, a6, f, I, aw, ax, a7, ay, az, J, K int32
	var a8, a9, ba, bb, bc, bd, be, r, s, L, N, O, t, P, u, aA int32
	var Q, aB, aC, v, aD, aE, bf, g, R, aF, aG, bg, aH, aI, S, T int32
	var bh, bi, bj, bk, bl, bm, U, V, bn, l, bo, bp, h, W, w, aJ int32
	var bq, i, X, aK, aL, br, aM, aN, Y, Z, bs, bt, bu, bv, bw, bx int32
	var x, aa, ab, ac, ad, y, ae, aO, aP, by, c, bz, bA, bB, n, z int32
	var A, B, bC, j, af, aQ, aR, bD, aS, aT, ag, ah, bE, bF, bG, bH int32
	var bI, bJ, aU, bK int32
	var bL, bM int64
	aV = m.G0
	b = aV - 32
	m.G0 = b
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(ai) < 2 {
		goto i
	}
	switch ai + -2 {
	default:
	case 1:
		goto c
	}
	aP = m.G1
	by = m.G0
	c = by - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP + 204526
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP + 526044
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	return
a:
	if z != n {
		goto d
	}
	A = b + 20
	B = 1
	bC = m.G0
	j = bC - 16
	m.G0 = j
	af = B + z
	if uint32(B) <= uint32(af) {
		goto j
	}
	aQ = 0
	Fn257(m, aQ, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bA = m.G1
	bB = m.G1
	Fn296(m, bB+76355, 43, bA+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if D == aj {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	o = b + 20
	al = 12
	am = 1
	aX = m.G0
	d = aX - 16
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = 8
	ap = an << 1
	if uint32(al) < uint32(ap) {
		goto l
	}
	E = al
m:
	if uint32(E) < uint32(ao) {
		goto n
	}
	F = E
o:
	Fn259(m, d+4, an, aY, F, am, am)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ != 1 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, a0, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = G + aq
	as = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a3
	bL = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(ar))) = bL
	k = aq + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if H == 0 {
		n = k
		z = p
		goto a
	}
	at = 8
	au = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	Fn1055(m, b+at, a4+at)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p-k) < uint32(e) {
		goto r
	}
	if e != 0 {
		r = k
		s = G
		L = p
		goto e
	}
	N = k
	O = G
	t = p
f:
	P = N + e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	if H == 1 {
		n = P
		z = t
		goto a
	}
	u = P
	aA = O
	Q = au + 4
	aB = t
	aC = H<<2 + -4
s:
	if 1 < uint32(aB-u) {
		U = u
		V = aA
		goto g
	}
	v = b + 20
	aD = 2
	aE = 1
	bf = m.G0
	g = bf - 16
	m.G0 = g
	R = aD + u
	if uint32(aD) <= uint32(R) {
		goto t
	}
	aF = 0
	Fn257(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = ap
	goto m
n:
	F = ao
	goto o
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a2
	m.G0 = d + 16
	goto q
e:
	if e == 0 {
		N = r
		O = s
		t = L
		goto f
	}
	base.MemoryCopy(m, s+r, a5, e)
	N = r
	O = s
	t = L
	goto f
r:
	q = b + 20
	av = 1
	a6 = m.G0
	f = a6 - 16
	m.G0 = f
	I = e + k
	if uint32(e) <= uint32(I) {
		goto u
	}
	aw = 0
	Fn257(m, aw, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = be
	s = bd
	L = bc
	goto e
u:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ay = 8
	az = ax << 1
	if uint32(I) < uint32(az) {
		goto w
	}
	J = I
x:
	if uint32(J) < uint32(ay) {
		goto y
	}
	K = J
z:
	Fn259(m, f+4, ax, a7, K, av, av)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a8 != 1 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	J = az
	goto x
y:
	K = ay
	goto z
A:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bb
	m.G0 = f + 16
	goto v
g:
	bn = 8236
	*(*uint16)(unsafe.Add(a, uint32(V+U))) = uint16(bn)
	l = U + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn1055(m, b, bo+8)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(h) <= uint32(W-l) {
		goto B
	}
	w = b + 20
	aJ = 1
	bq = m.G0
	i = bq - 16
	m.G0 = i
	X = h + l
	if uint32(h) <= uint32(X) {
		goto C
	}
	aK = 0
	Fn257(m, aK, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = bm
	V = bl
	goto g
t:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = 8
	aI = aG << 1
	if uint32(R) < uint32(aI) {
		goto E
	}
	S = R
F:
	if uint32(S) < uint32(aH) {
		goto G
	}
	T = S
H:
	Fn259(m, g+4, aG, bg, T, aE, aE)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bh != 1 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	S = aI
	goto F
G:
	T = aH
	goto H
I:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bk
	m.G0 = g + 16
	goto D
b:
	ae = ac + h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	aO = aC + -4
	if aO != 0 {
		u = ae
		aA = ad
		Q = Q + 4
		aB = y
		aC = aO
		goto s
	}
	n = ae
	z = y
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == 0 {
		ac = x
		ad = ab
		y = aa
		goto b
	}
	base.MemoryCopy(m, ab+x, bp, h)
	ac = x
	ad = ab
	y = aa
	goto b
B:
	if h == 0 {
		ac = l
		ad = V
		y = W
		goto b
	}
	x = l
	aa = W
	goto h
J:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = bx
	aa = bw
	goto h
C:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM = 8
	aN = aL << 1
	if uint32(X) < uint32(aN) {
		goto K
	}
	Y = X
L:
	if uint32(Y) < uint32(aM) {
		goto M
	}
	Z = Y
N:
	Fn259(m, i+4, aL, br, Z, aJ, aJ)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bs != 1 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Y = aN
	goto L
M:
	Z = aM
	goto N
O:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bv
	m.G0 = i + 16
	goto J
d:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = 93
	*(*uint8)(unsafe.Add(a, uint32(bI+n))) = uint8(bJ)
	aU = n + 1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aU
	bM = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ak))) = bM
	bK = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	goto c
j:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aS = 8
	aT = aR << 1
	if uint32(af) < uint32(aT) {
		goto P
	}
	ag = af
Q:
	if uint32(ag) < uint32(aS) {
		goto R
	}
	ah = ag
S:
	Fn259(m, j+4, aR, bD, ah, B, B)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bE != 1 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bF, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ag = aT
	goto Q
R:
	ah = aS
	goto S
T:
	bH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bH
	m.G0 = j + 16
	goto d
}
func Fn1148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, b, at, au, av, E, aw, F, j, ax, G, H, ay, I, J, k int32
	var K, L, az, c, q, N, O, aA, aB, aC, P, aD, aE, r, Q, aF int32
	var R, aG, S, aH, l, T, U, V, s, aI, aJ, W, X, aK, aL, g int32
	var t, u, v, Y, Z, aa, h, w, x, aM, aN, n, ab, ac, aO, d int32
	var y, ad, z, ae, aP, af, A, B, aQ, aR, aS, aT, aU, C, ag, ah int32
	var D, ai, aj, aV, e, f, i, aW, aX, ak, o, aY, p, aZ, a0, al int32
	var am, an, a1, a2, ao, ap, aq, ar int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	as = m.G0
	b = as - 176
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&2 != 0 {
		goto j
	}
	av = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < E {
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = E + 1
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
l:
	j = m.Env.Malloc(m, int32(8))
	a = m.M
	if j == 0 {
		goto m
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay + 526564
a:
	m.G0 = b + 176
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto a
n:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 0 {
		goto q
	}
	k = m.Env.Malloc(m, int32(8))
	a = m.M
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 48
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 50122
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L + 493600
	goto d
q:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		O = q
		goto r
	}
	N = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = N
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&16 != 0 {
		goto s
	}
	aC = m.G6
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		r = O
		goto t
	}
	aD = m.G6
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aE
t:
	if 1073741823 < r {
		goto e
	}
	Q = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aF = m.G6
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < R {
		goto f
	}
	aG = m.G6
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = S
	if S != 0 {
		goto f
	}
	aH = m.G6
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
f:
	l = m.Env.Malloc(m, int32(8))
	a = m.M
	if l == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 50
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 50170
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U + 493664
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	V = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+32)
	a = m.M
	if V != 0 {
		goto u
	}
	s = b + 152
	Fn239(m, b+144)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	a3 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5
	goto d
u:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 32
	Fn1153(m, b+104, b+76)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == -1 {
		goto v
	}
	g = m.Env.Malloc(m, int32(64))
	a = m.M
	if g != 0 {
		goto w
	}
	Fn194(m, 4, 64)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if bc != 1 {
		goto x
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e == 0 {
		goto y
	}
	ak = e
	o = f
z:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6])))
	if 0 < a0 {
		goto A
	}
	Fn224(m, p)
	a = m.M
c:
	an = ak + -1
	if an != 0 {
		ak = an
		o = o + 16
		goto z
	}
y:
	if i == 0 {
		goto B
	}
	m.Env.Free(m, f)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	if 0 < a2 {
		goto C
	}
	Fn224(m, c)
	a = m.M
	goto a
w:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(g))) = a7
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 4
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	h = aa
	w = 16
	x = g
D:
	Fn1153(m, b+8, b+120)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == -1 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h != aN {
		C = x
		goto h
	}
	n = b + 92
	ab = 1
	ac = 16
	aO = m.G0
	d = aO - ac
	m.G0 = d
	y = ab + h
	if uint32(ab) <= uint32(y) {
		goto F
	}
	ad = 0
	Fn257(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	t = 4
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(Y <= 1073741823) {
		e = u
		f = t
		i = 0
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		e = u
		f = t
		i = 0
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = u
	f = t
	i = 0
	goto b
E:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = h
	f = x
	i = aV
	goto b
h:
	ag = C + w
	ba = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(ag))) = bb
	ah = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	h = ah
	w = w + 16
	x = C
	goto D
G:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	C = aU
	goto h
F:
	z = 4
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = ae << 1
	if uint32(y) < uint32(af) {
		goto H
	}
	A = y
I:
	if uint32(A) < uint32(z) {
		goto J
	}
	B = A
K:
	Fn259(m, d+z, ae, aP, B, 4, ac)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ != 1 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	A = af
	goto I
J:
	B = z
	goto K
L:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT
	m.G0 = d + 16
	goto G
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
A:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, b, am, h, y, r, an, z, i, ao, ap, aq, ar, as, o, A int32
	var at, B, c, au, av, C, aw, ax, f, D, E, j, ay, az, aA, aB int32
	var aC, p, F, aD, G, d, aE, aF, e, s, H, aG, aH, aI, I, J int32
	var g, aJ, aK, k, t, K, aL, aM, aN, L, N, aO, aP, aQ, l, u int32
	var O, aR, aS, aT, P, Q, v, R, aU, aV, n, aW, w, S, T, U int32
	var aX, aY, q, aZ, V, a0, W, a1, X, a2, Y, Z, aa, ab, ac, ad int32
	var a3, a4, a5, a6, a7, a8, a9, ba, ae, bb, bc, bd, be, af, bf, bg int64
	var bh, bi, bj, ag, bk, bl, x, bm, bn, ah, ai, aj, ak int64
	al = m.G0
	b = al - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if h == 0 {
		goto k
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	r = m.Env.PyDict_GetItemRef(m, am, h, b+112)
	a = m.M
	if r < y {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r != 0 {
		goto m
	}
	z = 0
n:
	f = z
e:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if 0 <= r {
		goto o
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
d:
	m.G0 = b + 128
	return
p:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = m.G1
	Fn167(m, ax+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = m.G2
	C = 8
	ae = base.I64_extend_i32_u(av+C) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae | base.I64_extend_i32_u(b+24)
	aw = m.G1
	Fn351(m, l0+C, aw+3932, b+72)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto d
l:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto q
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	if aq == 2 {
		goto r
	}
	Fn187(m, b+127)
	a = m.M
r:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	if ap == as {
		goto p
	}
	o = b + 80
	A = 0
	at = m.G0
	B = 48
	c = at - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(au)
	Fn3039(m, c+36, c+47)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a6
	m.G0 = c + B
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	f = i
	goto e
m:
	z = an
	goto n
q:
	Fn189(m, b+32)
	a = m.M
	f = i
	goto e
o:
	if f == 0 {
		goto s
	}
	af = m.Env.PyLong_AsLongLong(m, f)
	a = m.M
	if af != -1 {
		W = h
		goto g
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		W = j
		goto g
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	if aA == 2 {
		goto t
	}
	Fn187(m, b+127)
	a = m.M
t:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	if az == aC {
		goto u
	}
	p = b + 80
	F = 0
	aD = m.G0
	G = 48
	d = aD - G
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(F)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aE)
	Fn3039(m, d+36, d+47)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = bi
	m.G0 = d + G
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF == 0 {
		g = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H == 0 {
		goto w
	}
	m.T0[H].(func(*base.Module, int32))(m, s)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aG == 0 {
		g = e
		goto a
	}
	m.Env.Free(m, s)
	a = m.M
	g = e
a:
	Fn353(m, b+72, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == 0 {
		goto z
	}
	m.T0[K].(func(*base.Module, int32))(m, t)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aL == 0 {
		goto b
	}
	m.Env.Free(m, t)
	a = m.M
b:
	Fn434(m, b+72, f)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = -2147483645
	ab = aP
	aj = bj
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	ak = 0
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
h:
	aa = Y
	ab = Z
	aj = ai
	goto B
D:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a1 = m.G2
	X = 8
	ah = base.I64_extend_i32_u(a1+X) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah | base.I64_extend_i32_u(b+24)
	a2 = m.G1
	Fn351(m, l0+X, a2+3932, b+72)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto d
E:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Y = -2147483646
	Z = g
	ai = bn
	goto h
u:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = -2147483648
	Z = W
	ai = af
	goto h
v:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	if !(0 < aI) {
		Fn224(m, e)
		a = m.M
		g = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		g = e
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = e
	goto a
y:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	if !(0 < aN) {
		Fn224(m, k)
		a = m.M
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O == 0 {
		goto G
	}
	m.T0[O].(func(*base.Module, int32))(m, u)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aR == 0 {
		goto c
	}
	m.Env.Free(m, u)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aU = m.G2
	ag = base.I64_extend_i32_u(b + 64)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(aU+45)<<32 | ag
	aV = m.G1
	Fn214(m, b+72, aV+996, b+112)
	a = m.M
	n = m.Env.Malloc(m, int32(12))
	a = m.M
	if n == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aW
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(n))) = bk
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	U = 8
	m.T0[l6].(func(*base.Module, int32))(m, b+U)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	aX = m.G2
	x = base.I64_extend_i32_u(aX+U) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x | ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x | base.I64_extend_i32_u(b+24)
	aY = m.G1
	Fn214(m, b+112, aY+2208, b+72)
	a = m.M
	q = m.Env.Malloc(m, int32(12))
	a = m.M
	if q == 0 {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aZ
	bm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(q))) = bm
	Fn1107(m, n)
	a = m.M
	m.Env.Free(m, n)
	a = m.M
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(V)
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a0 + 493136
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	ak = 1
	goto C
F:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6])))
	if !(0 < aT) {
		Fn224(m, l)
		a = m.M
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
}
func Fn1722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bk, b, aM, bl, x, B, aN, bm, C, aO, D, E, F, bn, h, G int32
	var aP, bo, aQ, H, bp, bq, br, bs, bt, bu, I, aR, J, bv, bw, aS int32
	var aT, bx, K, aU, L, N, O, by, i, P, aV, bz, aW, Q, bA, bB int32
	var bC, bD, bE, bF, R, aX, S, bG, bH, l, d, T, p, U, V, W int32
	var bI, aY, q, X, Y, Z, aZ, bJ, r, aa, ab, f, ac, y, ad, bK int32
	var a0, bL, s, ae, af, z, ag, bM, a1, bN, t, ah, ai, a2, bO, aj int32
	var a3, ak, al, am, bP, j, an, a4, bQ, a5, ao, bR, bS, bT, bU, bV int32
	var bW, ap, a6, aq, bX, bY, a7, a8, bZ, ar, a9, as, at, au, b0, k int32
	var av, ba, b1, bb, aw, b2, b3, b4, b5, b6, b7, ax, bc, ay, b8, b9 int32
	var n, e, az, u, aA, aB, aC, bd, ca, v, aD, aE, aF, cb, be, w int32
	var aG, aH, g, c int32
	var o, cc, aI, bf, cd, aJ, bg, bh, A, ce, aK, bi, cf, aL, bj int64
	bk = m.G0
	b = bk - 16
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == -1 {
		goto j
	}
	if aM == -1 {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if x == B {
		goto l
	}
	c = base.B2i32(B < x) - base.B2i32(x < B)
a:
	m.G0 = b + 16
	return c
k:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < A {
		goto m
	}
	a2 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	ce = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	aj = 0
	a3 = 4
	ak = aj
	al = aj
	aK = 0 - A
	am = aj
n:
	if ak != am {
		ap = a3
		a6 = am
		goto f
	}
	bP = m.G0
	j = bP - 16
	m.G0 = j
	an = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = a4 << 1
	if uint32(an) < uint32(a5) {
		goto o
	}
	ao = an
p:
	Fn2827(m, j+an, a4, bQ, ao)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bR != 1 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bS, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = 0
	switch x {
	default:
	case 1:
		c = ac
		goto a
	case 2:
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == ad {
		goto s
	}
	c = base.B2i32(uint32(ad) < uint32(y)) - base.B2i32(uint32(y) < uint32(ad))
	goto a
j:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aM == -1 {
		goto t
	}
	if -1 < o {
		goto u
	}
	aN = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	cc = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	C = 0
	aO = 4
	D = C
	E = C
	aI = 0 - o
	F = C
v:
	if D != F {
		I = aO
		aR = F
		goto g
	}
	bn = m.G0
	h = bn - 16
	m.G0 = h
	G = 4
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = aP << 1
	if uint32(G) < uint32(aQ) {
		goto w
	}
	H = G
x:
	Fn2827(m, h+G, aP, bo, H)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bp != 1 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.B2i32(bh < o) - base.B2i32(o < bh)
	goto a
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if l == U {
		goto z
	}
	f = base.B2i32(U < l) - base.B2i32(l < U)
b:
	if T == 0 {
		c = f
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	c = f
	goto a
u:
	if base.B2i32(o == 0) == 0 {
		goto A
	}
	aS = 0
	l = 1
	d = aS
	T = aS
	p = 4
	goto d
B:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	l = 0
	d = J
	T = bw
	p = bv
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(I+E))) = base.I32_wrap_i64(aI)
	J = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	bf = int64(uint64(aI) >> 32)
	if base.B2i32(bf == 0) == 0 {
		aO = I
		D = J
		E = E + 4
		aI = bf
		F = aR
		goto v
	}
	goto B
C:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	I = bt
	aR = bu
	goto g
w:
	H = aQ
	goto x
y:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	m.G0 = h + 16
	goto C
A:
	aT = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	cd = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	K = 0
	aU = 4
	L = K
	N = K
	aJ = o
	O = K
D:
	if L != O {
		R = aU
		aX = O
		goto h
	}
	by = m.G0
	i = by - 16
	m.G0 = i
	P = 4
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = aV << 1
	if uint32(P) < uint32(aW) {
		goto E
	}
	Q = P
F:
	Fn2827(m, i+P, aV, bz, Q)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bA != 1 {
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bB, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	l = 2
	d = S
	T = bH
	p = bG
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(R+N))) = base.I32_wrap_i64(aJ)
	S = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	bg = int64(uint64(aJ) >> 32)
	if base.B2i32(bg == 0) == 0 {
		aU = R
		L = S
		N = N + 4
		aJ = bg
		O = aX
		goto D
	}
	goto H
I:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	R = bE
	aX = bF
	goto h
E:
	Q = aW
	goto F
G:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	m.G0 = i + 16
	goto I
z:
	V = 0
	switch l {
	default:
	case 1:
		f = V
		goto b
	case 2:
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == d {
		goto K
	}
	f = base.B2i32(uint32(d) < uint32(W)) - base.B2i32(uint32(W) < uint32(d))
	goto b
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == Z {
		goto L
	}
	f = base.B2i32(uint32(Z) < uint32(d)) - base.B2i32(uint32(d) < uint32(Z))
	goto b
K:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = -4
	q = d << 2
M:
	if q == 0 {
		f = V
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(bI+aY+q)))
	Y = *(*int32)(unsafe.Add(a, uint32(p+aY+q)))
	if X == Y {
		q = q + -4
		goto M
	}
	f = base.B2i32(uint32(Y) < uint32(X)) - base.B2i32(uint32(X) < uint32(Y))
	goto b
L:
	aZ = -4
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = d << 2
N:
	if r == 0 {
		f = V
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p+aZ+r)))
	ab = *(*int32)(unsafe.Add(a, uint32(bJ+aZ+r)))
	if aa == ab {
		r = r + -4
		goto N
	}
	f = base.B2i32(uint32(ab) < uint32(aa)) - base.B2i32(uint32(aa) < uint32(ab))
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == ag {
		goto O
	}
	c = base.B2i32(uint32(ag) < uint32(z)) - base.B2i32(uint32(z) < uint32(ag))
	goto a
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = -4
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = y << 2
P:
	if s == 0 {
		c = ac
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bK+a0+s)))
	af = *(*int32)(unsafe.Add(a, uint32(bL+a0+s)))
	if ae == af {
		s = s + -4
		goto P
	}
	c = base.B2i32(uint32(af) < uint32(ae)) - base.B2i32(uint32(ae) < uint32(af))
	goto a
O:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = -4
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = z << 2
Q:
	if t == 0 {
		c = ac
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bM+a1+t)))
	ai = *(*int32)(unsafe.Add(a, uint32(bN+a1+t)))
	if ah == ai {
		t = t + -4
		goto Q
	}
	c = base.B2i32(uint32(ai) < uint32(ah)) - base.B2i32(uint32(ah) < uint32(ai))
	goto a
e:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aA == n {
		goto R
	}
	g = base.B2i32(n < aA) - base.B2i32(aA < n)
c:
	if az == 0 {
		c = g
		goto a
	}
	m.Env.Free(m, u)
	a = m.M
	c = g
	goto a
m:
	if base.B2i32(A == 0) == 0 {
		goto S
	}
	a7 = 0
	n = 1
	e = a7
	az = a7
	u = 4
	goto e
T:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 0
	e = aq
	az = bY
	u = bX
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(ap+al))) = base.I32_wrap_i64(aK)
	aq = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	bi = int64(uint64(aK) >> 32)
	if base.B2i32(bi == 0) == 0 {
		a3 = ap
		ak = aq
		al = al + 4
		aK = bi
		am = a6
		goto n
	}
	goto T
U:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bV
	a6 = bW
	goto f
o:
	ao = a5
	goto p
q:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	m.G0 = j + 16
	goto U
S:
	a8 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	cf = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	ar = 0
	a9 = 4
	as = ar
	at = ar
	aL = A
	au = ar
V:
	if as != au {
		ax = a9
		bc = au
		goto i
	}
	b0 = m.G0
	k = b0 - 16
	m.G0 = k
	av = 4
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = ba << 1
	if uint32(av) < uint32(bb) {
		goto W
	}
	aw = av
X:
	Fn2827(m, k+av, ba, b1, aw)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b2 != 1 {
		goto Y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, b3, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 2
	e = ay
	az = b9
	u = b8
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(ax+at))) = base.I32_wrap_i64(aL)
	ay = as + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bj = int64(uint64(aL) >> 32)
	if base.B2i32(bj == 0) == 0 {
		a9 = ax
		as = ay
		at = at + 4
		aL = bj
		au = bc
		goto V
	}
	goto Z
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = b6
	bc = b7
	goto i
W:
	aw = bb
	goto X
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	m.G0 = k + 16
	goto aa
R:
	aB = 0
	switch n {
	default:
	case 1:
		g = aB
		goto c
	case 2:
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == aC {
		goto ac
	}
	g = base.B2i32(uint32(aC) < uint32(e)) - base.B2i32(uint32(e) < uint32(aC))
	goto c
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == e {
		goto ad
	}
	g = base.B2i32(uint32(e) < uint32(aF)) - base.B2i32(uint32(aF) < uint32(e))
	goto c
ac:
	bd = -4
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = e << 2
ae:
	if v == 0 {
		g = aB
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u+bd+v)))
	aE = *(*int32)(unsafe.Add(a, uint32(ca+bd+v)))
	if aD == aE {
		v = v + -4
		goto ae
	}
	g = base.B2i32(uint32(aE) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aE))
	goto c
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = -4
	w = e << 2
af:
	if w == 0 {
		g = aB
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(cb+be+w)))
	aH = *(*int32)(unsafe.Add(a, uint32(u+be+w)))
	if aG == aH {
		w = w + -4
		goto af
	}
	g = base.B2i32(uint32(aH) < uint32(aG)) - base.B2i32(uint32(aG) < uint32(aH))
	goto c
}
func Fn1730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, l, V, W, X, r, Y, Z, n, e, aa, ab, ac, o, ad int32
	var s, t, d, g, p, ae, i, af, ag, ah, ai, aj, j, u, ak, v int32
	var c, al, am, an, ao, ap, aq, ar, as, k, at, au, w, x, y, z int32
	var A, B, C, av, aw, D, ax, ay, az, aA, E, aB, f, h, aC, aD int32
	var aE, aF, aG, F, q, aH, aI, aJ, G, aK, aL, H, I, aM, aN, aO int32
	var J, K, L, N, O, P, Q, R, S int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, T, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	U = m.G0
	b = U - 112
	m.G0 = b
	l = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aP
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if V != 2 {
		goto j
	}
	r = l + 503468
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1049(m, b+8, Y, r)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z != 1 {
		goto l
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
j:
	W = m.G1
	X = Fn272(m, W+503464, b+96)
	a = m.M
	r = X
	goto k
l:
	n = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aU
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if aa != 2 {
		goto m
	}
	o = n + 503516
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = m.Env.PyDict_GetItemRef(m, e, ad, b+8)
	a = m.M
	if t < s {
		goto o
	}
	if t == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	if g == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	p = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aV
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if ae != 2 {
		goto q
	}
	E = p + 503484
r:
	Fn968(m, b+8, e, E)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB != 1 {
		goto s
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	if 0 < aN {
		goto t
	}
	Fn224(m, d)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R == 0 {
		goto f
	}
	goto a
m:
	ab = m.G1
	ac = Fn272(m, ab+503512, b+8)
	a = m.M
	o = ac
	goto n
f:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	S = m.G1
	Fn217(m, S+211340, 81, S+500328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	az = m.G1
	aA = Fn272(m, az+503480, b+96)
	a = m.M
	E = aA
	goto r
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	C = b + 65
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(C)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	D = b + 93
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(ay)
	goto b
p:
	ar = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(ar+124)<<32 | base.I64_extend_i32_u(b+52)
	as = m.G1
	Fn214(m, b+8, as+3861, b+96)
	a = m.M
	k = m.Env.Malloc(m, int32(12))
	a = m.M
	if k == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = a1
	au = m.G1
	w = 0
	x = k
	y = w
	z = au + 493648
	A = 1
	T = 0
	B = w
	goto g
o:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto w
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	if ah == 2 {
		goto x
	}
	Fn187(m, b+111)
	a = m.M
x:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[1])))
	if ag == aj {
		goto v
	}
	j = b + 64
	u = 0
	ak = m.G0
	v = 48
	c = ak - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(u)
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(al)
	Fn3039(m, c+36, c+47)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aZ
	m.G0 = c + v
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	x = ao
	y = am
	z = an
	A = ap
	T = a0
	B = aq
	goto g
w:
	Fn189(m, b+64)
	a = m.M
	goto y
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	goto f
s:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	h = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+96)
	a = m.M
	if h != 0 {
		goto A
	}
	Fn239(m, b+16)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a8
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	switch aE + -7 {
	case 0:
		goto C
	default:
		goto e
	case 2:
		goto D
	}
i:
	q = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bb
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if aH != 2 {
		goto E
	}
	G = q + 503500
F:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn1707(m, b+8, e, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != 1 {
		goto z
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	goto B
C:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h+3)))
	if aF^1764585326|(aG^1868983913) != 0 {
		goto e
	}
	F = 0
	goto i
D:
	a9 = *(*int64)(unsafe.Add(a, uint32(h)))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if base.B2i32(a9^7380952483053726071|(ba^111) == 0) == 0 {
		goto e
	}
	F = 1
	goto i
E:
	aI = m.G1
	aJ = Fn272(m, aI+503496, b+96)
	a = m.M
	G = aJ
	goto F
}
func Fn1783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, x, ab, ac, ad, B, y, ae, g, k, af, ag, ah, ai, aj int32
	var l, C, ak, D, c, al, n, E, o, am, an, ao, ap, aq, p, F int32
	var ar, G, d, as, q, z, at, au, av, H, aw, h, r, ax, ay, az int32
	var aA, aB, s, I, aC, J, e, aD, t, aE, A, aF, aG, aH, aI, K int32
	var aJ, i, u, aK, aL, aM, aN, aO, v, L, aP, N, f, aQ, w, aR int32
	var aS, j, aT, O, P, Q, R, aU, S, T, U, V, W, X, Y, Z int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	aa = m.G0
	b = aa - 304
	m.G0 = b
	x = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	ab = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 303
	if ab != 2 {
		goto h
	}
	B = x + 504012
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	g = m.Env.PyObject_GetAttr(m, y, ae)
	a = m.M
	if g != 0 {
		goto j
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto k
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	if ah == 2 {
		goto l
	}
	Fn187(m, b+303)
	a = m.M
l:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[1])))
	if ag == aj {
		goto m
	}
	l = b + 128
	C = 0
	ak = m.G0
	D = 48
	c = ak - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(C)
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(al)
	Fn3039(m, c+36, c+47)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aZ
	m.G0 = c + D
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 128
	a0 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
b:
	m.G0 = b + 304
	return
h:
	ac = m.G1
	ad = Fn272(m, ac+504008, b+204)
	a = m.M
	B = ad
	goto i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
o:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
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
	E = m.Env.PyLong_AsLong(m, g)
	a = m.M
	if E != -1 {
		goto d
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto d
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	if ao == 2 {
		goto r
	}
	Fn187(m, b+303)
	a = m.M
r:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	if an == aq {
		goto q
	}
	p = b + 264
	F = 0
	ar = m.G0
	G = 48
	d = ar - G
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(F)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(as)
	Fn3039(m, d+36, d+47)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = a7
	m.G0 = d + G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 264
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	goto a
k:
	Fn189(m, b+128)
	a = m.M
	goto n
d:
	z = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 303
	if at != 2 {
		goto s
	}
	H = z + 504044
t:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	h = m.Env.PyObject_GetAttr(m, y, aw)
	a = m.M
	if h != 0 {
		goto u
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto v
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	if az == 2 {
		goto w
	}
	Fn187(m, b+303)
	a = m.M
w:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	if ay == aB {
		goto p
	}
	s = b + 168
	I = 0
	aC = m.G0
	J = 48
	e = aC - J
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(I)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aD)
	Fn3039(m, e+36, e+47)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bg
	m.G0 = e + J
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 168
	bh = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	goto a
s:
	au = m.G1
	av = Fn272(m, au+504040, b+204)
	a = m.M
	H = av
	goto t
u:
	Fn815(m, b+40, h)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aE != 1 {
		goto y
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
v:
	Fn189(m, b+168)
	a = m.M
	goto x
z:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto b
y:
	A = m.G1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	bp = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	aG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 303
	if aG != 2 {
		goto A
	}
	K = A + 504028
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	i = m.Env.PyObject_GetAttr(m, y, aJ)
	a = m.M
	if i != 0 {
		goto C
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto D
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	if aM == 2 {
		goto E
	}
	Fn187(m, b+303)
	a = m.M
E:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	if aL == aO {
		goto o
	}
	v = b + 224
	L = 0
	aP = m.G0
	N = 48
	f = aP - N
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(L)
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(aQ)
	Fn3039(m, f+36, f+47)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bt
	m.G0 = f + N
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w = b + 224
	bu = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	goto c
A:
	aH = m.G1
	aI = Fn272(m, aH+504024, b+204)
	a = m.M
	K = aI
	goto B
C:
	Fn815(m, b+80, i)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aR != 1 {
		goto G
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
D:
	Fn189(m, b+224)
	a = m.M
	goto F
G:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	j = 0
	Fn1786(m, b, E, aF, aS, j, j, j, j, j)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT != 1 {
		goto z
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto H
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, a9, ba, bb, bc, bd, be, w, p, bf, bg, bh, bi, x, q int32
	var bj, y, bk, r, bl, bm, bn, bo, bp, z, bq, s, br, bs, bt, g int32
	var O, P, t, Q, bu, h, R, S, u, T, bv, U, V, W, bw, bx int32
	var A, f, X, B, by, Y, bz, Z, aa, ab, bA, ac, bB, ad, ae, af int32
	var ag, ah, bC, ai, aj, ak, al, am, an, ao, E, ap, F, aq, ar, bD int32
	var bE, as, at, G, au, av, c, d, e, aw, bF, bG, ax, H, bH, i int32
	var ay, az, bI, I, bJ, j, aA, aB, bK, J, bL, k, aC, aD, bM, aE int32
	var bN, v, bO, o, aF, aG, aH, bP, aI, aJ, C, aK, bQ, bR, bS, bT int32
	var bU, K, bV, bW, aL, aM, aN, bX, bY, n, aO, aP, bZ, b0, aQ, aR int32
	var b1 int32
	var b2, aS, aT, aU, aV, aW, b3, aX, aY, aZ, a0, a1, b4, b5, b6, b7 int64
	var b8, b9, ca, a2, cb, cc, cd, ce, a3, cf, cg, ch, ci, a4, l, a5 int64
	var a6, a7, L, N, cj, D int64
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn450(m, b)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba == 1 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if a9 == bc {
		goto o
	}
	Fn450(m, b)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd == 1 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(be)))
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = p + 1
	if p == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	bf = Fn338(m, l1)
	a = m.M
	if bf != 0 {
		goto q
	}
	bg = Fn339(m, l1)
	a = m.M
	if bg != 0 {
		goto r
	}
	Fn450(m, b)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh == 1 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = q + 1
	if q == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if l2 != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	if y&268435456 != 0 {
		goto t
	}
	bk = m.G6
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < r {
		z = y
		goto f
	}
	bl = m.G6
	*(*int32)(unsafe.Add(a, uint32(bl))) = r + 1
	if r == 1073741823 {
		z = y
		goto f
	}
	bm = m.G6
	*(*int32)(unsafe.Add(a, uint32(bm))) = r
	if r != 0 {
		z = y
		goto f
	}
	bn = m.G6
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	z = bp
f:
	if z&134217728 != 0 {
		goto u
	}
	bq = m.G25
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741824 <= s {
		goto c
	}
	br = m.G25
	*(*int32)(unsafe.Add(a, uint32(br))) = s + 1
	if s == 1073741823 {
		goto c
	}
	bs = m.G25
	*(*int32)(unsafe.Add(a, uint32(bs))) = s
	if s != 0 {
		goto c
	}
	bt = m.G25
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
c:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	P = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	b2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b2
	t = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 80
	return
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ << 16
	goto b
i:
	Fn1795(m, b, f, A)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if bN == 0 {
		aL = aE
		goto y
	}
	v = b + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bO = m.G0
	o = bO - 16
	m.G0 = o
	aF = l3 & 255
	switch aF {
	default:
		D = l
		C = aF
	case 1:
		goto z
	case 2:
		goto A
	}
g:
	Fn1785(m, o+4, D)
	a = m.M
	aK = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bQ != aK {
		goto B
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bR)
	K = aK
j:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(K)
	m.G0 = o + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bV != 1 {
		goto C
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	aL = bW
y:
	aM = m.G1
	aN = aL & 255
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+490516+aN))))
	bY = *(*int32)(unsafe.Add(a, uint32(aM+598512+aN<<2)))
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aO {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO + 1
D:
	aP = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bX
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	J = m.G1
	bL = m.G0
	k = bL - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 206064
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J + 525636
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 48
	aC = m.G2
	a4 = 32
	aD = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(aC+28)<<(uint(a4)%64) | base.I64_extend_i32_u(k+aD)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(aC+aD)<<(uint(a4)%64) | base.I64_extend_i32_u(k)
	bM = m.G1
	Fn217(m, bM+3518, k+16, J+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	I = m.G1
	bJ = m.G0
	j = bJ - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 206064
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I + 525636
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 48
	aA = m.G2
	a3 = 32
	aB = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(aA+28)<<(uint(a3)%64) | base.I64_extend_i32_u(j+aB)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(aA+aB)<<(uint(a3)%64) | base.I64_extend_i32_u(j)
	bK = m.G1
	Fn217(m, bK+3518, j+16, I+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	H = m.G1
	bH = m.G0
	i = bH - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 206064
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H + 525636
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 48
	ay = m.G2
	a2 = 32
	az = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(ay+28)<<(uint(a2)%64) | base.I64_extend_i32_u(i+az)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(ay+az)<<(uint(a2)%64) | base.I64_extend_i32_u(i)
	bI = m.G1
	Fn217(m, bI+3518, i+16, H+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 10 <= uint32(A) {
		goto F
	}
	X = 1
	c = X
	d = 0
	e = X
a:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(d)
	aw = 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bF != aw {
		goto G
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aE = bG
	goto i
u:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = bx
	f = l1 + 16
	goto k
t:
	Fn1265(m, b, l1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == -1 {
		A = U
		f = V
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bw
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
H:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_extend_i32_u(l1)<<32 | 1
	goto b
q:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	S = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	b3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b3
	u = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + 1
J:
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_extend_i32_u(l1)<<32 | 1
	goto b
F:
	B = 5
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = (by + -48) & 255
	if !(uint32(Y) <= 9) {
		c = 1
		d = B
		e = 1
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	Z = bz + -48
	if !(uint32(Z&255) <= 9) {
		c = 1
		d = B
		e = 1
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if !(uint32((aa+-48)&255) <= 9) {
		c = 1
		d = B
		e = 1
		goto a
	}
	ab = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ac = bA + -48
	if 9 < uint32(ac&255) {
		c = ab
		d = B
		e = ab
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bB != 45 {
		c = 1
		d = 3
		e = 1
		goto a
	}
	ad = 6
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if !(uint32((ae+-48)&255) <= 9) {
		c = 1
		d = ad
		e = 1
		goto a
	}
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if 9 < uint32((ag+-48)&255) {
		c = af
		d = ad
		e = af
		goto a
	}
	ah = 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if bC != 45 {
		c = ah
		d = 3
		e = ah
		goto a
	}
	ai = 7
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if !(uint32((aj+-48)&255) <= 9) {
		c = 1
		d = ai
		e = 1
		goto a
	}
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if 9 < uint32((al+-48)&255) {
		c = ak
		d = ai
		e = ak
		goto a
	}
	am = 1
	an = 20
	ao = ae*10 + ag + -16
	E = ao & 255
	if !(uint32(E) <= 12) {
		c = am
		d = an
		e = 1
		goto a
	}
	ap = 255
	F = Z&ap*100 + Y*1000 + (aa*10+32)&254 + ac&ap
	aq = int32(1) << (uint(E) % 32)
	if aq&5546 != 0 {
		G = 31
		goto l
	}
	if aq&2640 != 0 {
		goto K
	}
	if E != 2 {
		c = am
		d = an
		e = 1
		goto a
	}
	ar = F & 65535
	bD = base.I32_rem_u_s(ar, int32(100))
	if bD == 0 {
		goto L
	}
	as = F & 3
M:
	if as != 0 {
		goto N
	}
	at = 29
O:
	G = at
l:
	au = al + aj*10
	if uint32((au+-17)&255) < uint32(G) {
		goto P
	}
	av = 1
	c = av
	d = 21
	e = av
	goto a
L:
	bE = base.I32_rem_u_s(ar, int32(400))
	as = bE
	goto M
K:
	G = 30
	goto l
N:
	at = 28
	goto O
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ao)
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(F)
	c = 5
	d = au + -16
	e = 0
	goto a
G:
	if 10 < uint32(A) {
		aE = aw
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+2))
	aQ = ax
	aR = int32(uint32(ax) >> 16)
	goto h
C:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	aQ = b0
	aR = bZ
	goto h
m:
	K = 1
	goto j
z:
	N = base.I64_rem_s(l, int64(1000))
	aI = base.I32_wrap_i64(N) * 1000
	if N < 0 {
		goto Q
	}
	aJ = aI
R:
	cj = base.I64_div_s(l, int64(1000))
	D = N>>63 + cj
	C = aJ
	goto g
A:
	if -1 < l {
		a5 = l
		goto S
	}
	if l == int64(-9223372036854775807-1) {
		goto T
	}
	a5 = 0 - l
S:
	if uint64(a5) < 20000000001 {
		D = l
		C = 0
		goto g
	}
	a6 = 1000
	a7 = base.I64_div_s(l, a6)
	L = l - a7*a6
	aG = base.I32_wrap_i64(L) * 1000
	if L < 0 {
		goto U
	}
	aH = aG
V:
	D = L>>63 + a7
	C = aH
	goto g
T:
	bP = 37
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bP)
	goto m
U:
	aH = aG + 1000000
	goto V
Q:
	aJ = aI + 1000000
	goto R
B:
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bS|C == 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
		*(*int32)(unsafe.Add(a, uint32(v)+2)) = bT
		K = 0
		goto j
	}
	bU = 4
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bU)
	goto m
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, e, G, o, b, p, q, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, d, W, r, X, Y, Z, aa, h, s, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, t, ap, aq, ar int32
	var as, at, au, av, aw, ax, k, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, i, aS, c, aT, aU int32
	var l, u, aV, n, v, j, aW, g, aX, w, x, aY, y, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, z, A, a7, f, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, B, bj, bk, bl, bm, bn, bo, C, D, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, E, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	F = m.G0
	e = F - 32
	m.G0 = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if G != 0 {
		goto j
	}
	o = 20
k:
	b = l1
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < p {
		goto l
	}
	q = 44
m:
	switch q {
	default:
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
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	case 18:
		goto E
	case 19:
		goto F
	case 20:
		goto G
	case 21:
		goto H
	case 22:
		goto I
	case 23:
		goto J
	case 24:
		goto K
	case 25:
		goto L
	case 26:
		goto M
	case 27:
		goto N
	case 28:
		goto O
	case 29:
		goto P
	case 30:
		goto Q
	case 31:
		goto R
	case 32:
		goto S
	case 33:
		goto T
	case 34:
		goto U
	case 35:
		goto V
	case 36:
		goto W
	case 37:
		goto X
	case 38:
		goto Y
	case 39:
		goto Z
	case 40:
		goto aa
	case 41:
		goto ab
	case 42:
		goto ac
	case 43:
		goto ad
	case 44:
		goto ae
	case 45:
		goto af
	case 46:
		goto ag
	case 47:
		goto ah
	case 48:
		goto ai
	case 49:
		goto aj
	case 50:
		goto ak
	case 51:
		goto al
	case 52:
		goto am
	case 53:
		goto an
	case 54:
		goto ao
	case 55:
		goto ap
	case 56:
		goto aq
	case 57:
		goto ar
	case 58:
		goto as
	case 59:
		goto at
	case 60:
		goto au
	case 61:
		goto av
	case 62:
		goto aw
	case 63:
		goto ax
	case 64:
		goto ay
	}
	Fn2519(m, l0, b+4, l2, l3)
	a = m.M
a:
	m.G0 = e + 32
	return
j:
	o = 16
	goto k
e:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	b = bp + 8
	goto d
f:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
aA:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bo)
	goto f
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = bn + 60
	goto e
ax:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2518(m, l0, bk, bl, bm, l3)
	a = m.M
	goto a
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(b+o)))
	b = bj + 8
	goto d
av:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	B = b + 4
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 8
	Fn2517(m, l0, B, e+12)
	a = m.M
	goto a
au:
	Fn2516(m, l0, b+4, l2, l3)
	a = m.M
	goto a
at:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2515(m, l0, bh, l2, l3)
	a = m.M
	goto a
as:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2514(m, l0, be, bf, bg, l3)
	a = m.M
	goto a
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2513(m, l0, bb, bc, bd, l3)
	a = m.M
	goto a
aq:
	z = 8
	A = b + z
	a7 = m.G0
	f = a7 - 48
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	Fn1876(m, l0, a8+z, l2, l3)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 == -1 {
		goto aB
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2084(m, f+8, A, ba)
	a = m.M
	Fn1261(m, l0)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
aB:
	m.G0 = f + 48
	goto a
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2511(m, l0, a6, l3)
	a = m.M
	goto a
ao:
	j = b + 4
	aW = m.G0
	g = aW - 48
	m.G0 = g
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if w == 2 {
		goto aC
	}
	x = w
aD:
	if x&1 != 0 {
		goto aE
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if aY == 255 {
		goto c
	}
	y = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fn1876(m, g+y, aZ+y, l2, l3)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0 != -1 {
		goto aF
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
g:
	m.G0 = g + 48
	goto a
an:
	Fn2509(m, l0, b+4, l2, l3)
	a = m.M
	goto a
am:
	i = b + 4
	aS = m.G0
	c = aS - 128
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn1876(m, l0, aT+8, l2, l3)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == -1 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	if base.I32_wrap_i64(E) != 3 {
		goto aG
	}
	Fn2080(m, c+88, i, 0, l0, l3)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+92))
	u = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if u == -1 {
		goto aH
	}
	bz = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	Fn1261(m, c+8)
	a = m.M
b:
	m.G0 = c + 128
	goto a
al:
	Fn2507(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2506(m, l0, aR, l3)
	a = m.M
	goto a
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2505(m, l0, aQ, l3)
	a = m.M
	goto a
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2504(m, l0, aP)
	a = m.M
	goto a
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2503(m, l0, aO)
	a = m.M
	goto a
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2502(m, l0, b+4, aM, aN, l3)
	a = m.M
	goto a
af:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2501(m, l0, aL)
	a = m.M
	goto a
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2500(m, l0, b, aJ, aK, l3)
	a = m.M
	goto a
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2499(m, l0, b+4, aH, aI, l3)
	a = m.M
	goto a
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2498(m, l0, b+4, aF, aG, l3)
	a = m.M
	goto a
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2497(m, l0, b+4, aD, aE, l3)
	a = m.M
	goto a
aa:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2496(m, l0, az, aA, aB, aC, l3)
	a = m.M
	goto a
Z:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ay == 2 {
		goto aA
	}
	goto f
Y:
	Fn2495(m, l0, b+4, l2, l3)
	a = m.M
	goto a
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2494(m, l0, b+4, aw, ax, l3)
	a = m.M
	goto a
W:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2493(m, l0, b+4, au, av, l3)
	a = m.M
	goto a
V:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2492(m, l0, b+4, as, at, l3)
	a = m.M
	goto a
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2491(m, l0, ar)
	a = m.M
	goto a
T:
	Fn2490(m, l0, b+4, l2, l3)
	a = m.M
	goto a
S:
	Fn2489(m, l0, b+4, l2)
	a = m.M
	goto a
R:
	Fn2488(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2487(m, l0, b+4, aq, l3)
	a = m.M
	goto a
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2486(m, l0, b+4, ap, l3)
	a = m.M
	goto a
O:
	t = b + 4
	Fn2485(m, l0, t, t, l2, l3)
	a = m.M
	goto a
N:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2484(m, l0, b+4, ao, l3)
	a = m.M
	goto a
M:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2483(m, l0, an)
	a = m.M
	goto a
L:
	Fn2482(m, l0, b+4, l2, l3)
	a = m.M
	goto a
K:
	Fn2481(m, l0, b+4, l2, l3)
	a = m.M
	goto a
J:
	Fn2480(m, l0, b+4, l2, l3)
	a = m.M
	goto a
I:
	Fn2479(m, l0, b+4, l2, l3)
	a = m.M
	goto a
H:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2478(m, l0, am, l3)
	a = m.M
	goto a
G:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2477(m, l0, al)
	a = m.M
	goto a
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2476(m, l0, ak)
	a = m.M
	goto a
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2475(m, l0, aj)
	a = m.M
	goto a
D:
	Fn2474(m, l0, b+4, l2, l3)
	a = m.M
	goto a
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2473(m, l0, b+8, ah, ai, l3)
	a = m.M
	goto a
B:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2472(m, l0, b+8, af, ag, l3)
	a = m.M
	goto a
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2471(m, l0, ab, ac, ad, ae, l3)
	a = m.M
	goto a
z:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = m.G0
	d = V - 48
	m.G0 = d
	Fn2529(m, d+8, T, U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == -1 {
		goto aI
	}
	bq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
aJ:
	m.G0 = d + 48
	goto a
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2469(m, l0, Q, R, S, l3)
	a = m.M
	goto a
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2468(m, l0, N, O, P, l3)
	a = m.M
	goto a
w:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2467(m, l0, b+4, K, L, l3)
	a = m.M
	goto a
v:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2466(m, l0, I, J, l3)
	a = m.M
	goto a
u:
	Fn2465(m, l0, b+4, l2, l3)
	a = m.M
	goto a
t:
	Fn2464(m, l0, b+4, l2, l3)
	a = m.M
	goto a
s:
	Fn2463(m, l0, b+4, l2, l3)
	a = m.M
	goto a
r:
	Fn2462(m, l0, b+8, l2, l3)
	a = m.M
	goto a
q:
	Fn2461(m, l0, b+4, l2, l3)
	a = m.M
	goto a
p:
	D = b + 16
	goto e
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2460(m, l0, H, l2, l3)
	a = m.M
	goto a
n:
	Fn2459(m, l0, b+8, l2, l3)
	a = m.M
	goto a
l:
	q = p + -3
	goto m
aI:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch Y {
	default:
	case 1:
		goto aK
	case 2:
		goto h
	}
i:
	Z = m.G31
	aa = m.G19
	if X&1 != 0 {
		goto aL
	}
	h = Z
aM:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto aJ
h:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(r)
	goto i
aK:
	if r&255 != 0 {
		goto i
	}
	goto h
aL:
	h = aa
	goto aM
aG:
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bH
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+30)))
	switch aV {
	default:
		goto b
	case 1:
		goto aO
	case 2:
		goto aP
	}
aH:
	if l == 0 {
		goto b
	}
	Fn1261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn1261(m, c+48)
	a = m.M
	goto b
aP:
	Fn2080(m, c+88, i, 0, l0, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+92))
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if v != -1 {
		bI = *(*int64)(unsafe.Add(a, uint32(c)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(c)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(c)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(c)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		Fn1261(m, c+48)
		a = m.M
		goto b
	}
	if n == 0 {
		goto b
	}
	Fn1261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn1876(m, l0, a5+8, l2, l3)
	a = m.M
	goto g
aE:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fn1876(m, l0, a4+8, l2, l3)
	a = m.M
	goto g
aC:
	x = aX
	goto aD
aF:
	Fn1261(m, g+8)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((a2+-1)&255) {
		goto c
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(a3)
	goto c
}
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, d, C, j, b, k, l, D, E, F, G, H, n, I, J, K int32
	var L, N, O, P, Q, R, c, o, p, S, q, T, U, V, W, g int32
	var r, X, Y, Z, aa, ab, s, t, ac, ad, ae, af, i, ag, ah, ai int32
	var aj, ak, al, am, an, ao, h, ap, f, aq, u, v, ar, w, as, at int32
	var au, av, aw, ax, ay, az, x, y, aA, e, aB, aC, aD, aE, aF, aG int32
	var z, aH, aI, aJ, aK, aL, aM, A int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	B = m.G0
	d = B - 32
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if C != 0 {
		goto h
	}
	j = 20
i:
	b = l1
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < k {
		goto j
	}
	l = 44
k:
	switch l {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 19:
		goto D
	case 20:
		goto E
	case 21:
		goto F
	case 22:
		goto G
	case 23:
		goto H
	case 24:
		goto I
	case 25:
		goto J
	case 26:
		goto K
	case 27:
		goto L
	case 28:
		goto M
	case 29:
		goto N
	case 30:
		goto O
	case 31:
		goto P
	case 32:
		goto Q
	case 33:
		goto R
	case 34:
		goto S
	case 35:
		goto T
	case 36:
		goto U
	case 37:
		goto V
	case 38:
		goto W
	case 39:
		goto X
	case 40:
		goto Y
	case 41:
		goto Z
	case 42:
		goto aa
	case 43:
		goto ab
	case 44:
		goto ac
	case 45:
		goto ad
	case 46:
		goto ae
	case 47:
		goto af
	case 48:
		goto ag
	case 49:
		goto ah
	case 50:
		goto ai
	case 51:
		goto aj
	case 52:
		goto ak
	case 53:
		goto al
	case 54:
		goto am
	case 55:
		goto an
	case 56:
		goto ao
	case 57:
		goto ap
	case 58:
		goto aq
	case 59:
		goto ar
	case 60:
		goto as
	case 61:
		goto at
	case 62:
		goto au
	case 63:
		goto av
	case 64:
		goto aw
	}
	Fn1954(m, l0, b+4, l2, l3)
	a = m.M
a:
	m.G0 = d + 32
	return
h:
	j = 16
	goto i
d:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
ay:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aM)
	goto d
aw:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+60))
	b = aL + 8
	goto c
av:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1953(m, l0, aI, aJ, l3)
	a = m.M
	goto a
au:
	aH = *(*int32)(unsafe.Add(a, uint32(b+j)))
	b = aH + 8
	goto c
at:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	z = b + 4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 8
	Fn1952(m, l0, z, d+12)
	a = m.M
	goto a
as:
	Fn1951(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ar:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1950(m, l0, aF, l2, l3)
	a = m.M
	goto a
aq:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1949(m, l0, aE, l2, l3)
	a = m.M
	goto a
ap:
	Fn1948(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ao:
	x = 8
	y = b + x
	aA = m.G0
	e = aA - 48
	m.G0 = e
	aB = *(*int32)(unsafe.Add(a, uint32(y)+40))
	Fn1891(m, l0, aB+x, l2, l3)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == -1 {
		goto az
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2084(m, e+8, y, aD)
	a = m.M
	Fn1261(m, l0)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
az:
	m.G0 = e + 48
	goto a
an:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1946(m, l0, b+4, az, l3)
	a = m.M
	goto a
am:
	h = b + 4
	ap = m.G0
	f = ap - 48
	m.G0 = f
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if u == 2 {
		goto aA
	}
	v = u
aB:
	if v&1 != 0 {
		goto aC
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ar == 255 {
		goto b
	}
	w = 8
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1891(m, f+w, as+w, l2, l3)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if at != -1 {
		goto aD
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
e:
	m.G0 = f + 48
	goto a
al:
	Fn1944(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ak:
	Fn1943(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aj:
	Fn1942(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ai:
	Fn1941(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1940(m, l0, ao, l3)
	a = m.M
	goto a
ag:
	Fn1939(m, l0, b+4, l2)
	a = m.M
	goto a
af:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1938(m, l0, b+4, an)
	a = m.M
	goto a
ae:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1937(m, l0, b+4, am, l3)
	a = m.M
	goto a
ad:
	Fn1936(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ac:
	Fn1935(m, l0, b, l2, l3)
	a = m.M
	goto a
ab:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1934(m, l0, b+4, al, l3)
	a = m.M
	goto a
aa:
	Fn1933(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1932(m, l0, b+4, ak, l3)
	a = m.M
	goto a
Y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1931(m, l0, ah, ai, aj, l3)
	a = m.M
	goto a
X:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ag == 2 {
		goto ay
	}
	goto d
W:
	Fn1930(m, l0, b+4, l2, l3)
	a = m.M
	goto a
V:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1929(m, l0, b+4, af, l3)
	a = m.M
	goto a
U:
	Fn1928(m, l0, b+4, l2, l3)
	a = m.M
	goto a
T:
	Fn1927(m, l0, b+4, l2, l3)
	a = m.M
	goto a
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1926(m, l0, ae)
	a = m.M
	goto a
R:
	Fn1925(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Q:
	Fn1924(m, l0, b+4, l2)
	a = m.M
	goto a
P:
	Fn1923(m, l0, b+4, l2, l3)
	a = m.M
	goto a
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1922(m, l0, b+4, ad, l3)
	a = m.M
	goto a
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1921(m, l0, b+4, ac, l3)
	a = m.M
	goto a
M:
	t = b + 4
	Fn1920(m, l0, t, t, l2, l3)
	a = m.M
	goto a
L:
	s = b + 4
	Fn1919(m, l0, s, s, l2, l3)
	a = m.M
	goto a
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1918(m, l0, ab)
	a = m.M
	goto a
J:
	Fn1917(m, l0, b+4, l2, l3)
	a = m.M
	goto a
I:
	Fn1916(m, l0, b+4, l2, l3)
	a = m.M
	goto a
H:
	Fn1915(m, l0, b+4, l2, l3)
	a = m.M
	goto a
G:
	Fn1914(m, l0, b+4, l2, l3)
	a = m.M
	goto a
F:
	Fn1913(m, l0, b+4, l2, l3)
	a = m.M
	goto a
E:
	Fn1912(m, l0, b+4, l2, l3)
	a = m.M
	goto a
D:
	Fn1911(m, l0, b+4, l2, l3)
	a = m.M
	goto a
C:
	Fn1910(m, l0, b+4, l2, l3)
	a = m.M
	goto a
B:
	Fn1909(m, l0, b+4, l2, l3)
	a = m.M
	goto a
A:
	Fn1908(m, l0, b+8, l2, l3)
	a = m.M
	goto a
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1907(m, l0, b+8, aa, l3)
	a = m.M
	goto a
y:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1906(m, l0, X, Y, Z, l3)
	a = m.M
	goto a
x:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = m.G0
	c = R - 48
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if o == 2 {
		goto aE
	}
	p = o
aF:
	Fn1697(m, c+8, Q, p&1)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == -1 {
		goto aG
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
aH:
	m.G0 = c + 48
	goto a
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1904(m, l0, O, l2, l3)
	a = m.M
	goto a
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn1903(m, l0, N, l2, l3)
	a = m.M
	goto a
u:
	Fn1902(m, l0, b+4, l2, l3)
	a = m.M
	goto a
t:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn1901(m, l0, K, L, l2, l3)
	a = m.M
	goto a
s:
	Fn1900(m, l0, b+4, l2, l3)
	a = m.M
	goto a
r:
	Fn1899(m, l0, b+4, l2, l3)
	a = m.M
	goto a
q:
	Fn1898(m, l0, b+4, l2, l3)
	a = m.M
	goto a
p:
	Fn1897(m, l0, b+8, l2, l3)
	a = m.M
	goto a
o:
	Fn1896(m, l0, b+4, l2, l3)
	a = m.M
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = m.G15
	if E == F {
		goto aI
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	Fn1891(m, l0, G+8, l2, l3)
	a = m.M
aJ:
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1894(m, l0, D, l2, l3)
	a = m.M
	goto a
l:
	Fn1893(m, l0, b+8, l2, l3)
	a = m.M
	goto a
j:
	l = k + -3
	goto k
aI:
	H = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= n {
		goto aK
	}
	I = m.G15
	*(*int32)(unsafe.Add(a, uint32(I))) = n + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	J = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto aJ
aE:
	p = P
	goto aF
aG:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch U {
	default:
	case 1:
		goto aL
	case 2:
		goto f
	}
g:
	V = m.G31
	W = m.G19
	if T&1 != 0 {
		goto aM
	}
	g = V
aN:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto aH
f:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(q)
	goto g
aL:
	if q&255 != 0 {
		goto g
	}
	goto f
aM:
	g = W
	goto aN
b:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn1891(m, l0, ay+8, l2, l3)
	a = m.M
	goto e
aC:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1891(m, l0, ax+8, l2, l3)
	a = m.M
	goto e
aA:
	v = aq
	goto aB
aD:
	Fn1261(m, f+8)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((av+-1)&255) {
		goto b
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aw)
	goto b
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, k, ao, i, F, ap, f, aq, ar, G, H, as, I, at, au int32
	var J, av, aw, l, t, u, v, j, g, h, e, n, K, w, ax, ay int32
	var L, N, o, O, x, az, P, Q, R, aA, S, y, z, A, T, aB int32
	var aC, aD, aE, d, U, V, B, aF, C, W, D, X, Y, Z, aa, p int32
	var aG, aH, aI, aJ, aK, q, ab, aL, ac, c, aM, ad, ae, E, af, ag int32
	var r, ah, ai, aj, ak, aN, aO, aP, al, am, s, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	an = m.G0
	b = an - 256
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if ao != 2 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
n:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = m.Env.PyObject_CallOneArg(m, ap, i)
	a = m.M
	if f == 0 {
		goto o
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if f == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aN = m.G15
	if f == aN {
		goto q
	}
	Fn1980(m, l0, l1, b+88, l2, l3)
	a = m.M
r:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	if 0 < aP {
		goto s
	}
	Fn224(m, f)
	a = m.M
a:
	m.G0 = b + 256
	return
g:
	if uint32(u) < 2 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
i:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	goto g
o:
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto t
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	if aI == 2 {
		goto u
	}
	Fn187(m, b+255)
	a = m.M
u:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	if aH == aK {
		goto v
	}
	q = b + 216
	ab = 0
	aL = m.G0
	ac = 48
	c = aL - ac
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ab)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aM)
	Fn3039(m, c+36, c+47)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = bo
	m.G0 = c + ac
	goto e
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+15)))
	if G == 2 {
		goto w
	}
	H = G
x:
	Fn1978(m, b+128, l2, aq&1, H&3)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == -1 {
		goto y
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	aV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	goto a
w:
	H = ar
	goto x
y:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	J = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(J) < 2 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = aw
	t = av
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto b
	}
	v = t * 24
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = b + 56
	h = b + 176
	e = b + 48 | 4
	switch u {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	n = b + 96
	K = v
	w = l
D:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn613(m, b+88, w, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L != 0 {
		d = L
		goto c
	}
	N = K + -24
	if N != 0 {
		K = N
		w = w + 24
		goto D
	}
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1979(m, l0, l1, aB)
	a = m.M
	goto g
z:
	l = k + 4
	t = J
	goto A
c:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	Fn1980(m, l0, l1, b+128, l2, l3)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= V {
		goto d
	}
	B = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		C = B
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aF
G:
	if 1073741823 < C {
		goto d
	}
	W = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if uint32(u) < 2 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if j == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
k:
	bh = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = aE
	ae = 1
	goto i
H:
	a9 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(e))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bg
	aD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	goto k
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(e))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a8
	aC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aC
	goto k
C:
	if j != 0 {
		goto I
	}
	R = 0
J:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = v
	y = l
K:
	Fn1959(m, b+48, y, aA, R)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == -1 {
		goto L
	}
	aX = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	if A == -2 {
		goto l
	}
	ad = z
	ae = A
	goto i
B:
	o = b + 136
	O = v
	x = l
M:
	Fn1958(m, b+128, x, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az != 0 {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P != 0 {
		d = P
		goto c
	}
	Q = O + -24
	if Q != 0 {
		O = Q
		x = x + 24
		goto M
	}
	goto b
I:
	R = b | 4
	goto J
l:
	T = S + -24
	if T != 0 {
		S = T
		y = y + 24
		goto K
	}
	goto b
L:
	if z != 0 {
		d = z
		goto c
	}
	goto l
v:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn189(m, b+216)
	a = m.M
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 216
	bt = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bA
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	goto a
q:
	Fn1979(m, l0, l1, i)
	a = m.M
	goto r
s:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bY, b, bZ, ar, as, b0, b1, Q, at, b2, b3, au, k, v, av, aw int32
	var ax, b4, b5, C, q, ay, az, aA, R, g, l, w, b6, aB, S, b7 int32
	var aC, b8, e, f, o, aD, b9, ca, cb, cc, aE, h, i, j, r, aF int32
	var aG, T, aH, aI, aJ, aK, aL, aM, aN, cd, aO, aP, aQ, aR, U, n int32
	var aS, ce, cf, cg, ch, D, x, ci, cj, d, c, ck, cl, aT, V, W int32
	var X, cm, aU, cn, aV, co, aW, cp, aX, cq, Y, s, aY, aZ, a0, a1 int32
	var a2, a3, E, Z, aa, ab, a4, a5, a6, ac, F, cr, G, cs, ct, cu int32
	var a7, ad, a8, a9, ba, bb, ae, cv, bc, bd, be, bf, af, cw, bg, cx int32
	var bh, cy, H, y, ag, z, bi, A, ah, bj, bk, t, bl, bm, I, J int32
	var K, L, bn, bo, bp, bq, br, ai, bs, bt, aj, bu, bv, bw, bx, by int32
	var N, bz, bA, bB, bC, bD, ak, O, cz, P, cA, cB, cC, al, am, bE int32
	var bF, bG, an, bH, cD, bI, bJ, B, bK, bL, cE, ao, p, bM, bN, cF int32
	var cG, cH, cI, cJ, cK, bO, cL, cM, cN, cO, cP, bP, cQ, bQ, ap, cR int32
	var bR, cS, cT, aq, cU, cV, bS, cW, bT, cX, cY, u, bU, bV, bW, bX int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	bY = m.G0
	b = bY - 112
	m.G0 = b
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ar == 2 {
		goto v
	}
	as = ar
w:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	Fn1967(m, b+72, l2, as&3, b0)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == -1 {
		goto x
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+97))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = c2
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c3
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
a:
	m.G0 = b + 112
	return
v:
	as = bZ
	goto w
x:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch b3 {
	default:
	case 1:
		goto y
	case 2:
		au = Q
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v != -2 {
		goto z
	}
	Fn1265(m, b+72, k)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == -1 {
		C = av
		q = aw
		goto q
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
A:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto a
	}
r:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(au)
	goto p
y:
	if Q&255 != 0 {
		goto p
	}
	au = 0
	goto o
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if ay == 0 {
		d = C
		c = q
		goto B
	}
	az = b + 8
	aA = 0
	R = q + C
	if C != 0 {
		goto C
	}
	h = q
	i = aA
	j = 0
b:
	if h == R {
		D = i
		x = j
		goto j
	}
	r = R
D:
	aF = -1
	aG = r + aF
	T = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if aF < T {
		U = aG
		n = T
		goto E
	}
	aH = r + -2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aJ = base.I32_extend8_s(aI)
	if aJ < -64 {
		goto F
	}
	aQ = aH
	aR = aI & 31
G:
	U = aQ
	n = aR<<6 | T&63
E:
	if uint32(n+-9) < 5 {
		goto f
	}
	if n == 32 {
		goto f
	}
	if uint32(n) < 133 {
		goto c
	}
	aS = int32(uint32(n) >> 8)
	switch aS + -22 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto c
	case 10:
		goto I
	case 26:
		goto J
	default:
	}
	if aS != 0 {
		goto c
	}
	cg = m.G1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg+462338+n&255))))
	if ch&1 == 0 {
		goto c
	}
f:
	if h != U {
		r = U
		goto D
	}
	D = i
	x = j
j:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = D - x
	*(*int32)(unsafe.Add(a, uint32(az))) = q + x
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = ci
	c = cj
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if ck == 0 {
		goto d
	}
	if uint32(d) < 4 {
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&-2139062144 != 0 {
		goto e
	}
	aT = (c + 3) & -4
	if aT == c {
		goto L
	}
	V = aT - c
M:
	W = d + -4
	if uint32(W) <= uint32(V) {
		goto N
	}
	X = V
O:
	cm = *(*int32)(unsafe.Add(a, uint32(c+X)))
	if cm&-2139062144 != 0 {
		goto e
	}
	aU = X + 4
	if uint32(aU) < uint32(W) {
		X = aU
		goto O
	}
N:
	cn = *(*int32)(unsafe.Add(a, uint32(c+W)))
	if cn&-2139062144 == 0 {
		goto d
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = m.Env.Malloc(m, int32(72))
	a = m.M
	if s == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aY {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY + 1
Q:
	aZ = -1
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 2147483682
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
i:
	if v == -2 {
		goto A
	}
	if v < 1 {
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	goto a
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = b5
	q = k
	goto q
C:
	g = q
	l = aA
R:
	w = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if w <= -1 {
		goto S
	}
	e = g + 1
	f = w & 255
k:
	o = e - g + l
	if uint32(f+-9) < 5 {
		goto g
	}
	if f == 32 {
		goto g
	}
	if uint32(f) < 133 {
		h = e
		i = o
		j = l
		goto b
	}
	aD = int32(uint32(f) >> 8)
	switch aD + -22 {
	case 0:
		goto T
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		h = e
		i = o
		j = l
		goto b
	case 10:
		goto U
	case 26:
		goto V
	default:
	}
	if aD != 0 {
		h = e
		i = o
		j = l
		goto b
	}
	b9 = m.G1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+462338+f&255))))
	if ca&1 == 0 {
		h = e
		i = o
		j = l
		goto b
	}
g:
	if e != R {
		g = e
		l = o
		goto R
	}
	aE = 0
	D = aE
	x = aE
	goto j
S:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aB = b6 & 63
	S = w & 31
	if !(4294967263 < uint32(w)) {
		e = g + 2
		f = S<<6 | aB
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aC = aB<<6 | b7&63
	if !(4294967280 <= uint32(w)) {
		e = g + 3
		f = aC | S<<12
		goto k
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	e = g + 4
	f = aC<<6 | b8&63 | S<<18&1835008
	goto k
U:
	cb = m.G1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+462338+f&255))))
	if cc&2 == 0 {
		h = e
		i = o
		j = l
		goto b
	}
	goto g
V:
	if f != 12288 {
		h = e
		i = o
		j = l
		goto b
	}
	goto g
T:
	if f != 5760 {
		h = e
		i = o
		j = l
		goto b
	}
	goto g
W:
	D = i - h + r
	x = j
	goto j
F:
	aK = r + -3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aM = base.I32_extend8_s(aL)
	if aM < -64 {
		goto X
	}
	aO = aK
	aP = aL & 15
Y:
	aQ = aO
	aR = aP<<6 | aJ&63
	goto G
X:
	aN = r + -4
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = aN
	aP = cd&7<<6 | aM&63
	goto Y
c:
	goto W
I:
	ce = m.G1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+462338+n&255))))
	if cf&2 != 0 {
		goto f
	}
	goto c
J:
	if n == 12288 {
		goto f
	}
	goto c
H:
	if n == 5760 {
		goto f
	}
	goto c
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0|a1 == 0 {
		goto l
	}
	if uint32(d) < 16 {
		goto Z
	}
	a2 = 0
	a3 = 3
	E = (c + a3) & -4
	Z = c - E
	aa = d + Z
	ab = aa & a3
	if c == E {
		bf = a2
		goto aa
	}
	a4 = 0
	if 4294967292 < uint32(Z) {
		a8 = a4
		a9 = a4
		goto ab
	}
	a5 = 0
	a6 = a5
	ac = a5
ac:
	F = c + ac
	cr = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	G = -65
	cs = int32(*(*int8)(unsafe.Add(a, uint32(F+1))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(F+2))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(F+3))))
	a7 = a6 + base.B2i32(G < cr) + base.B2i32(G < cs) + base.B2i32(G < ct) + base.B2i32(G < cu)
	ad = ac + 4
	if ad != 0 {
		a6 = a7
		ac = ad
		goto ac
	}
	a8 = a7
	a9 = ad
ab:
	ba = a8
	bb = Z
	ae = c + a9
ad:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bc = ba + base.B2i32(-65 < cv)
	bd = 1
	be = bb + bd
	if be != 0 {
		ba = bc
		bb = be
		ae = ae + bd
		goto ad
	}
	bf = bc
aa:
	if ab == 0 {
		H = a2
		goto m
	}
	af = E + aa&2147483644
	cw = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bg = base.B2i32(-65 < cw)
	if ab == 1 {
		H = bg
		goto m
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(af)+1)))
	bh = bg + base.B2i32(-65 < cx)
	if ab == 2 {
		H = bh
		goto m
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(af)+2)))
	H = bh + base.B2i32(-65 < cy)
m:
	y = E
	ag = H + bf
	z = int32(uint32(aa) >> 2)
ae:
	if z == 0 {
		bz = ag
		goto af
	}
	bi = 192
	if uint32(z) < uint32(bi) {
		goto ag
	}
	A = bi
ah:
	ah = A & 3
	bj = A << 2
	bk = bj & 1008
	if bk != 0 {
		goto ai
	}
	ai = 0
aj:
	bs = 16711935
	bt = int32(uint32((int32(uint32(ai)>>8)&bs+ai&bs)*65537)>>16) + ag
	if ah == 0 {
		y = y + bj
		ag = bt
		z = z - A
		goto ae
	}
	aj = y + A&252<<2
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	bv = (int32(uint32(bu^-1)>>7) | int32(uint32(bu)>>6)) & 16843009
	if ah == 1 {
		N = bv
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bx = (int32(uint32(bw^-1)>>7)|int32(uint32(bw)>>6))&16843009 + bv
	if ah == 2 {
		N = bx
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	N = (int32(uint32(by^-1)>>7)|int32(uint32(by)>>6))&16843009 + bx
s:
	bz = int32(uint32((int32(uint32(N)>>8)&459007+N&16711935)*65537)>>16) + bt
af:
	B = bz
n:
	if a1 == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(B) < uint32(bK) {
		goto al
	}
ak:
	if a0 == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(B) <= uint32(bL) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 2147483680
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1267(m, l0, b+72, cE)
	a = m.M
	goto i
K:
	if d == 0 {
		goto d
	}
	aV = d + -1
	co = int32(*(*int8)(unsafe.Add(a, uint32(c+aV))))
	if co < 0 {
		goto e
	}
	if aV == 0 {
		goto d
	}
	aW = d + -2
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c+aW))))
	if cp < 0 {
		goto e
	}
	if aW == 0 {
		goto d
	}
	aX = d + -3
	cq = int32(*(*int8)(unsafe.Add(a, uint32(c+aX))))
	if cq < 0 {
		goto e
	}
	if aX == 0 {
		goto d
	}
	goto e
L:
	V = 4
	goto M
P:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cF == -1 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn2003(m, b+16, cG, cH, c, d)
	a = m.M
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cI == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = de
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cJ
	goto i
Z:
	if d != 0 {
		goto an
	}
	B = 0
	goto n
ag:
	A = z
	goto ah
ai:
	t = y
	bl = 0
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(t+12)))
	I = -1
	J = 7
	K = 6
	L = 16843009
	bn = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = (int32(uint32(bm^I)>>(uint(J)%32))|int32(uint32(bm)>>(uint(K)%32)))&L + ((int32(uint32(bn^I)>>(uint(J)%32))|int32(uint32(bn)>>(uint(K)%32)))&L + ((int32(uint32(bo^I)>>(uint(J)%32))|int32(uint32(bo)>>(uint(K)%32)))&L + ((int32(uint32(bp^I)>>(uint(J)%32))|int32(uint32(bp)>>(uint(K)%32)))&L + bl)))
	br = t + 16
	if br != y+bk {
		t = br
		bl = bq
		goto ao
	}
	ai = bq
	goto aj
an:
	bA = d & 3
	bB = 0
	if uint32(d) < 4 {
		bE = bB
		bF = bB
		goto ap
	}
	bC = 0
	bD = bC
	ak = bC
aq:
	O = c + ak
	cz = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	P = -65
	cA = int32(*(*int8)(unsafe.Add(a, uint32(O+1))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(O+2))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(O+3))))
	al = bD + base.B2i32(P < cz) + base.B2i32(P < cA) + base.B2i32(P < cB) + base.B2i32(P < cC)
	am = ak + 4
	if d&12 != am {
		bD = al
		ak = am
		goto aq
	}
	if bA == 0 {
		B = al
		goto n
	}
	bE = al
	bF = am
ap:
	bG = bE
	an = c + bF
	bH = bA
ar:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	bI = bG + base.B2i32(-65 < cD)
	bJ = bH + -1
	if bJ != 0 {
		bG = bI
		an = an + 1
		bH = bJ
		goto ar
	}
	B = bI
	goto n
al:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto as
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
at:
	bN = -1
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 2147483679
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto i
as:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if cO != 0 {
		goto au
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if cP != 0 {
		goto av
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ay != 0 {
		goto aw
	}
	cQ = Fn1990(m, b+56, bP)
	a = m.M
	u = cQ
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	if v == -2 {
		goto ax
	}
	if 4294967293 < uint32(v+-1) {
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	goto a
am:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if cK != 0 {
		goto t
	}
	bO = b + 72
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1291(m, bO|4, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483615
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1267(m, l0, bO, cN)
	a = m.M
	goto i
aw:
	cY = Fn2005(m, bP, c, d)
	a = m.M
	u = cY
	goto h
av:
	Fn2004(m, b+72, c, d)
	a = m.M
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bT = Fn2005(m, cV, bS, cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cX == 0 {
		u = bT
		goto h
	}
	m.Env.Free(m, bS)
	a = m.M
	u = bT
	goto h
au:
	Fn1026(m, b+72, c, d)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if cR == 0 {
		goto ay
	}
	bR = m.Env.PyUnicode_FromStringAndSize(m, ap, bQ)
	a = m.M
	if bR != 0 {
		aq = bR
		goto u
	}
	cS = m.G1
	Fn167(m, cS+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cU == 0 {
		u = aq
		goto h
	}
	m.Env.Free(m, ap)
	a = m.M
	u = aq
	goto h
ay:
	cT = Fn1970(m, ap, bQ)
	a = m.M
	aq = cT
	goto u
ax:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bY, b, bZ, ap, aq, b0, b1, O, ar, b2, b3, as, k, t, at, au int32
	var av, b4, b5, A, p, aw, ax, ay, P, g, l, u, b6, az, Q, b7 int32
	var aA, b8, e, f, o, aB, b9, ca, cb, cc, aC, h, i, j, q, aD int32
	var aE, R, aF, aG, aH, aI, aJ, aK, aL, cd, aM, aN, aO, aP, S, n int32
	var aQ, ce, cf, cg, ch, B, v, ci, cj, d, c, ck, cl, aR, T, U int32
	var V, cm, aS, cn, aT, co, aU, cp, aV, cq, W, aW, aX, aY, aZ, a0 int32
	var a1, a2, C, X, Y, Z, a3, a4, a5, aa, D, cr, E, cs, ct, cu int32
	var a6, ab, a7, a8, a9, ba, ac, cv, bb, bc, bd, be, ad, cw, bf, cx int32
	var bg, cy, F, w, ae, x, bh, y, af, bi, bj, r, bk, bl, G, H int32
	var I, J, bm, bn, bo, bp, bq, ag, br, bs, ah, bt, bu, bv, bw, bx int32
	var K, by, bz, bA, bB, bC, ai, L, cz, N, cA, cB, cC, aj, ak, bD int32
	var bE, bF, al, bG, cD, bH, bI, z, bJ, bK, am, bL, bM, bN, cE, cF int32
	var cG, cH, cI, cJ, bO, cK, cL, cM, cN, bP, cO, bQ, an, cP, bR, cQ int32
	var cR, ao, cS, cT, bS, cU, bT, cV, cW, s, bU, bV, bW, bX int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	bY = m.G0
	b = bY - 160
	m.G0 = b
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ap == 2 {
		goto v
	}
	aq = ap
w:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	Fn2203(m, b+72, l2, aq&3, b0)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == -1 {
		goto x
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+97))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = c0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b2
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
a:
	m.G0 = b + 160
	return
v:
	aq = bZ
	goto w
x:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch b3 {
	default:
	case 1:
		goto y
	case 2:
		as = O
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t != -2 {
		goto z
	}
	Fn1265(m, b+72, k)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == -1 {
		A = at
		p = au
		goto q
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c4
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
A:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto a
	}
r:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(as)
	goto p
y:
	if O&255 != 0 {
		goto p
	}
	as = 0
	goto o
q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if aw == 0 {
		d = A
		c = p
		goto B
	}
	ax = b + 8
	ay = 0
	P = p + A
	if A != 0 {
		goto C
	}
	h = p
	i = ay
	j = 0
b:
	if h == P {
		B = i
		v = j
		goto j
	}
	q = P
D:
	aD = -1
	aE = q + aD
	R = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if aD < R {
		S = aE
		n = R
		goto E
	}
	aF = q + -2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = base.I32_extend8_s(aG)
	if aH < -64 {
		goto F
	}
	aO = aF
	aP = aG & 31
G:
	S = aO
	n = aP<<6 | R&63
E:
	if uint32(n+-9) < 5 {
		goto f
	}
	if n == 32 {
		goto f
	}
	if uint32(n) < 133 {
		goto c
	}
	aQ = int32(uint32(n) >> 8)
	switch aQ + -22 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto c
	case 10:
		goto I
	case 26:
		goto J
	default:
	}
	if aQ != 0 {
		goto c
	}
	cg = m.G1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg+462338+n&255))))
	if ch&1 == 0 {
		goto c
	}
f:
	if h != S {
		q = S
		goto D
	}
	B = i
	v = j
j:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = B - v
	*(*int32)(unsafe.Add(a, uint32(ax))) = p + v
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = ci
	c = cj
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if ck == 0 {
		goto d
	}
	if uint32(d) < 4 {
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&-2139062144 != 0 {
		goto e
	}
	aR = (c + 3) & -4
	if aR == c {
		goto L
	}
	T = aR - c
M:
	U = d + -4
	if uint32(U) <= uint32(T) {
		goto N
	}
	V = T
O:
	cm = *(*int32)(unsafe.Add(a, uint32(c+V)))
	if cm&-2139062144 != 0 {
		goto e
	}
	aS = V + 4
	if uint32(aS) < uint32(U) {
		V = aS
		goto O
	}
N:
	cn = *(*int32)(unsafe.Add(a, uint32(c+U)))
	if cn&-2139062144 == 0 {
		goto d
	}
e:
	W = m.Env.Malloc(m, int32(72))
	a = m.M
	if W == 0 {
		goto P
	}
	aW = b + 144
	Fn2183(m, aW, l2)
	a = m.M
	aX = 72
	aY = b + aX
	Fn2184(m, aY, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2147483682
	base.MemoryCopy(m, W, aY, aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
i:
	if t == -2 {
		goto A
	}
	if t < 1 {
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	goto a
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = b5
	p = k
	goto q
C:
	g = p
	l = ay
Q:
	u = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if u <= -1 {
		goto R
	}
	e = g + 1
	f = u & 255
k:
	o = e - g + l
	if uint32(f+-9) < 5 {
		goto g
	}
	if f == 32 {
		goto g
	}
	if uint32(f) < 133 {
		h = e
		i = o
		j = l
		goto b
	}
	aB = int32(uint32(f) >> 8)
	switch aB + -22 {
	case 0:
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		h = e
		i = o
		j = l
		goto b
	case 10:
		goto T
	case 26:
		goto U
	default:
	}
	if aB != 0 {
		h = e
		i = o
		j = l
		goto b
	}
	b9 = m.G1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+462338+f&255))))
	if ca&1 == 0 {
		h = e
		i = o
		j = l
		goto b
	}
g:
	if e != P {
		g = e
		l = o
		goto Q
	}
	aC = 0
	B = aC
	v = aC
	goto j
R:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	az = b6 & 63
	Q = u & 31
	if !(4294967263 < uint32(u)) {
		e = g + 2
		f = Q<<6 | az
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aA = az<<6 | b7&63
	if !(4294967280 <= uint32(u)) {
		e = g + 3
		f = aA | Q<<12
		goto k
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	e = g + 4
	f = aA<<6 | b8&63 | Q<<18&1835008
	goto k
T:
	cb = m.G1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+462338+f&255))))
	if cc&2 == 0 {
		h = e
		i = o
		j = l
		goto b
	}
	goto g
U:
	if f != 12288 {
		h = e
		i = o
		j = l
		goto b
	}
	goto g
S:
	if f != 5760 {
		h = e
		i = o
		j = l
		goto b
	}
	goto g
V:
	B = i - h + q
	v = j
	goto j
F:
	aI = q + -3
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aK = base.I32_extend8_s(aJ)
	if aK < -64 {
		goto W
	}
	aM = aI
	aN = aJ & 15
X:
	aO = aM
	aP = aN<<6 | aH&63
	goto G
W:
	aL = q + -4
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = aL
	aN = cd&7<<6 | aK&63
	goto X
c:
	goto V
I:
	ce = m.G1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+462338+n&255))))
	if cf&2 != 0 {
		goto f
	}
	goto c
J:
	if n == 12288 {
		goto f
	}
	goto c
H:
	if n == 5760 {
		goto f
	}
	goto c
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ|a0 == 0 {
		goto l
	}
	if uint32(d) < 16 {
		goto Y
	}
	a1 = 0
	a2 = 3
	C = (c + a2) & -4
	X = c - C
	Y = d + X
	Z = Y & a2
	if c == C {
		be = a1
		goto Z
	}
	a3 = 0
	if 4294967292 < uint32(X) {
		a7 = a3
		a8 = a3
		goto aa
	}
	a4 = 0
	a5 = a4
	aa = a4
ab:
	D = c + aa
	cr = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	E = -65
	cs = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(D+3))))
	a6 = a5 + base.B2i32(E < cr) + base.B2i32(E < cs) + base.B2i32(E < ct) + base.B2i32(E < cu)
	ab = aa + 4
	if ab != 0 {
		a5 = a6
		aa = ab
		goto ab
	}
	a7 = a6
	a8 = ab
aa:
	a9 = a7
	ba = X
	ac = c + a8
ac:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bb = a9 + base.B2i32(-65 < cv)
	bc = 1
	bd = ba + bc
	if bd != 0 {
		a9 = bb
		ba = bd
		ac = ac + bc
		goto ac
	}
	be = bb
Z:
	if Z == 0 {
		F = a1
		goto m
	}
	ad = C + Y&2147483644
	cw = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bf = base.B2i32(-65 < cw)
	if Z == 1 {
		F = bf
		goto m
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	bg = bf + base.B2i32(-65 < cx)
	if Z == 2 {
		F = bg
		goto m
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(ad)+2)))
	F = bg + base.B2i32(-65 < cy)
m:
	w = C
	ae = F + be
	x = int32(uint32(Y) >> 2)
ad:
	if x == 0 {
		by = ae
		goto ae
	}
	bh = 192
	if uint32(x) < uint32(bh) {
		goto af
	}
	y = bh
ag:
	af = y & 3
	bi = y << 2
	bj = bi & 1008
	if bj != 0 {
		goto ah
	}
	ag = 0
ai:
	br = 16711935
	bs = int32(uint32((int32(uint32(ag)>>8)&br+ag&br)*65537)>>16) + ae
	if af == 0 {
		w = w + bi
		ae = bs
		x = x - y
		goto ad
	}
	ah = w + y&252<<2
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	bu = (int32(uint32(bt^-1)>>7) | int32(uint32(bt)>>6)) & 16843009
	if af == 1 {
		K = bu
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bw = (int32(uint32(bv^-1)>>7)|int32(uint32(bv)>>6))&16843009 + bu
	if af == 2 {
		K = bw
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	K = (int32(uint32(bx^-1)>>7)|int32(uint32(bx)>>6))&16843009 + bw
s:
	by = int32(uint32((int32(uint32(K)>>8)&459007+K&16711935)*65537)>>16) + bs
ae:
	z = by
n:
	if a0 == 0 {
		goto aj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(z) < uint32(bJ) {
		goto ak
	}
aj:
	if aZ == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(z) <= uint32(bK) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 2147483680
	Fn2204(m, l0, b+72, l2)
	a = m.M
	goto i
K:
	if d == 0 {
		goto d
	}
	aT = d + -1
	co = int32(*(*int8)(unsafe.Add(a, uint32(c+aT))))
	if co < 0 {
		goto e
	}
	if aT == 0 {
		goto d
	}
	aU = d + -2
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c+aU))))
	if cp < 0 {
		goto e
	}
	if aU == 0 {
		goto d
	}
	aV = d + -3
	cq = int32(*(*int8)(unsafe.Add(a, uint32(c+aV))))
	if cq < 0 {
		goto e
	}
	if aV == 0 {
		goto d
	}
	goto e
L:
	T = 4
	goto M
P:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cE == -1 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn2003(m, b+16, cF, cG, c, d)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cH == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dc
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cI
	goto i
Y:
	if d != 0 {
		goto am
	}
	z = 0
	goto n
af:
	y = x
	goto ag
ah:
	r = w
	bk = 0
an:
	bl = *(*int32)(unsafe.Add(a, uint32(r+12)))
	G = -1
	H = 7
	I = 6
	J = 16843009
	bm = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	bp = (int32(uint32(bl^G)>>(uint(H)%32))|int32(uint32(bl)>>(uint(I)%32)))&J + ((int32(uint32(bm^G)>>(uint(H)%32))|int32(uint32(bm)>>(uint(I)%32)))&J + ((int32(uint32(bn^G)>>(uint(H)%32))|int32(uint32(bn)>>(uint(I)%32)))&J + ((int32(uint32(bo^G)>>(uint(H)%32))|int32(uint32(bo)>>(uint(I)%32)))&J + bk)))
	bq = r + 16
	if bq != w+bj {
		r = bq
		bk = bp
		goto an
	}
	ag = bp
	goto ai
am:
	bz = d & 3
	bA = 0
	if uint32(d) < 4 {
		bD = bA
		bE = bA
		goto ao
	}
	bB = 0
	bC = bB
	ai = bB
ap:
	L = c + ai
	cz = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	N = -65
	cA = int32(*(*int8)(unsafe.Add(a, uint32(L+1))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(L+2))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(L+3))))
	aj = bC + base.B2i32(N < cz) + base.B2i32(N < cA) + base.B2i32(N < cB) + base.B2i32(N < cC)
	ak = ai + 4
	if d&12 != ak {
		bC = aj
		ai = ak
		goto ap
	}
	if bz == 0 {
		z = aj
		goto n
	}
	bD = aj
	bE = ak
ao:
	bF = bD
	al = c + bE
	bG = bz
aq:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bH = bF + base.B2i32(-65 < cD)
	bI = bG + -1
	if bI != 0 {
		bF = bH
		al = al + 1
		bG = bI
		goto aq
	}
	z = bH
	goto n
ak:
	am = m.Env.Malloc(m, int32(72))
	a = m.M
	if am != 0 {
		bL = b + 144
		Fn2183(m, bL, l2)
		a = m.M
		bM = 72
		bN = b + bM
		Fn2184(m, bN, bL)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2147483679
		base.MemoryCopy(m, am, bN, bM)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		goto i
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if cM != 0 {
		goto ar
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if cN != 0 {
		goto as
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aw != 0 {
		goto at
	}
	cO = Fn1990(m, b+56, bP)
	a = m.M
	s = cO
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	if t == -2 {
		goto au
	}
	if 4294967293 < uint32(t+-1) {
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	goto a
al:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if cJ != 0 {
		goto t
	}
	bO = b + 72
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1291(m, bO|4, cK, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483615
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn2204(m, l0, bO, l2)
	a = m.M
	goto i
at:
	cW = Fn2005(m, bP, c, d)
	a = m.M
	s = cW
	goto h
as:
	Fn2004(m, b+72, c, d)
	a = m.M
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bT = Fn2005(m, cT, bS, cU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cV == 0 {
		s = bT
		goto h
	}
	m.Env.Free(m, bS)
	a = m.M
	s = bT
	goto h
ar:
	Fn1026(m, b+72, c, d)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if cP == 0 {
		goto av
	}
	bR = m.Env.PyUnicode_FromStringAndSize(m, an, bQ)
	a = m.M
	if bR != 0 {
		ao = bR
		goto u
	}
	cQ = m.G1
	Fn167(m, cQ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS == 0 {
		s = ao
		goto h
	}
	m.Env.Free(m, an)
	a = m.M
	s = ao
	goto h
av:
	cR = Fn1970(m, an, bQ)
	a = m.M
	ao = cR
	goto u
au:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, A, B, ae, af, ag, j, ah, ai, s, e, aj, k, t int32
	var u, C, D, ak, al, E, v, F, am, an, G, d, ao, ap, H, h int32
	var aq, I, w, J, K, ar, as, at, l, n, o, au, av, aw, ax, ay int32
	var p, L, az, N, c, aA, q, O, P, Q, R, i, aB, aC, g, x int32
	var aD, f, aE, r, y, z, S, T, U, aF, aG, aH, V, W int32
	var X, aI, aJ, aK, aL, aM, Y, Z, aa, ab, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	ac = m.G0
	b = ac - 192
	m.G0 = b
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if A == 2 {
		goto h
	}
	B = A
i:
	if B&1 == 0 {
		goto j
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if ae&255 == 0 {
		goto k
	}
j:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((af+-1)&255) {
		goto l
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ag)
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai == -2147483643 {
		goto m
	}
	s = m.Env.Malloc(m, int32(72))
	a = m.M
	if s != 0 {
		goto n
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2748(m, 72, 8)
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
a:
	m.G0 = b + 192
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	if n != 0 {
		goto q
	}
	i = b + 40
	aB = Fn2051(m, i)
	a = m.M
	if aB != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aZ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a6
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aC
	goto a
s:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	goto a
b:
	Fn2187(m, b+112, l2)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto v
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ab
	aN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aa
	aO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = Z
	aP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = Y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aQ
	as = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	goto a
w:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+116))
	I = aq + v<<2
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		O = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if K != 0 {
		O = K
		goto e
	}
	goto b
n:
	Fn2183(m, b, l2)
	a = m.M
	H = b + 112
	Fn2184(m, H, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	h = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	base.MemoryCopy(m, s, H, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	Fn1261(m, b+32)
	a = m.M
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E = Fn2221(m, j+64, ak, al)
	a = m.M
	if E == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if uint32(v) < uint32(F) {
		goto w
	}
	am = m.G1
	an = m.G0
	G = 32
	d = an - G
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	ao = m.G2
	X = base.I64_extend_i32_u(ao+G) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X | base.I64_extend_i32_u(d+12)
	ap = m.G1
	Fn217(m, ap+1375, d+16, am+492896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != 0 {
		goto x
	}
	t = 1
f:
	u = m.Env.Malloc(m, int32(72))
	a = m.M
	if u == 0 {
		goto t
	}
	C = b + 32
	Fn2183(m, C, l2)
	a = m.M
	D = b + 112
	Fn2184(m, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483564
	base.MemoryCopy(m, u, D, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
h:
	B = ad
	goto i
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = m.Env.Malloc(m, e)
	a = m.M
	if k == 0 {
		goto u
	}
	if e == 0 {
		t = k
		goto f
	}
	base.MemoryCopy(m, k, aj, e)
	t = k
	goto f
v:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n = m.Env.PyObject_CallOneArg(m, at, l)
	a = m.M
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
		P = 0
		goto c
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto y
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	if aw == 2 {
		goto z
	}
	Fn187(m, b+191)
	a = m.M
z:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	if av == ay {
		goto s
	}
	p = b + 80
	L = 0
	az = m.G0
	N = 48
	c = az - N
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(L)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aA)
	Fn3039(m, c+36, c+47)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	m.G0 = c + N
A:
	q = b + 80
	aV = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	P = 1
	goto c
y:
	Fn189(m, b+80)
	a = m.M
	goto A
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto B
	}
	y = 1
g:
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto o
	}
	Fn2183(m, b, l2)
	a = m.M
	S = b + 112
	Fn2184(m, S, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483613
	base.MemoryCopy(m, z, S, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if aD == T {
		goto a
	}
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == 0 {
		goto D
	}
	m.T0[U].(func(*base.Module, int32))(m, x)
	a = m.M
D:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aF == 0 {
		goto a
	}
	m.Env.Free(m, x)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
B:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = m.Env.Malloc(m, f)
	a = m.M
	if r == 0 {
		goto p
	}
	if f == 0 {
		y = r
		goto g
	}
	base.MemoryCopy(m, r, aE, f)
	y = r
	goto g
C:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	if !(0 < aH) {
		Fn224(m, g)
		a = m.M
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, d, O, q, b, r, s, P, Q, R, S, T, U, V, W, X int32
	var e, Y, t, Z, aa, ab, ac, j, u, ad, ae, v, w, af, ag, ah int32
	var ai, aj, k, ak, c, al, am, o, x, an, p, y, l, ao, h, ap int32
	var z, A, aq, B, ar, as, at, au, av, aw, ax, C, D, ay, g, az int32
	var aA, aB, aC, aD, E, F, G, f, aE, i, n, H, aF, aG, I, aH int32
	var aI, aJ, J, aK, aL, aM, aN, aO, K, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, L, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	N = m.G0
	d = N - 32
	m.G0 = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if O != 0 {
		goto j
	}
	q = 20
k:
	b = l1
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < r {
		goto l
	}
	s = 44
m:
	switch s {
	default:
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
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	case 18:
		goto E
	case 19:
		goto F
	case 20:
		goto G
	case 21:
		goto H
	case 23:
		goto I
	case 24:
		goto J
	case 25:
		goto K
	case 26:
		goto L
	case 27:
		goto M
	case 28:
		goto N
	case 29:
		goto O
	case 30:
		goto P
	case 31:
		goto Q
	case 32:
		goto R
	case 33:
		goto S
	case 34:
		goto T
	case 35:
		goto U
	case 36:
		goto V
	case 37:
		goto W
	case 38:
		goto X
	case 39:
		goto Y
	case 40:
		goto Z
	case 41:
		goto aa
	case 42:
		goto ab
	case 43:
		goto ac
	case 44:
		goto ad
	case 45:
		goto ae
	case 46:
		goto af
	case 47:
		goto ag
	case 48:
		goto ah
	case 49:
		goto ai
	case 50:
		goto aj
	case 51:
		goto ak
	case 52:
		goto al
	case 53:
		goto am
	case 54:
		goto an
	case 55:
		goto ao
	case 56:
		goto ap
	case 57:
		goto aq
	case 58:
		goto ar
	case 59:
		goto as
	case 60:
		goto at
	case 61:
		goto au
	case 62:
		goto av
	case 63:
		goto aw
	case 64:
		goto ax
	}
	Fn2339(m, l0, l2, l3)
	a = m.M
a:
	m.G0 = d + 32
	return
j:
	q = 16
	goto k
f:
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	b = aP + 8
	goto e
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = aO + 60
	goto f
aw:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn2338(m, l0, aN, l2, l3, l4)
	a = m.M
	goto a
av:
	aM = *(*int32)(unsafe.Add(a, uint32(b+q)))
	b = aM + 8
	goto e
au:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	E = 4
	F = b + E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + E
	G = d + 12
	f = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if f == -1 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	i = aE
ay:
	if i == 0 {
		goto c
	}
	if i <= -1 {
		goto az
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == i {
		goto aA
	}
	H = n
aB:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if n != i {
		i = n
		goto ay
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if aF != 3 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn2216(m, l0, aG+8, aH, aI, aJ)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + -1
	if J != 1 {
		goto aC
	}
	Fn1378(m, f)
	a = m.M
aC:
	goto a
at:
	Fn2336(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
as:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2335(m, l0, aC, l2, l3, l4)
	a = m.M
	goto a
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2334(m, l0, aB, l2, l3, l4)
	a = m.M
	goto a
aq:
	Fn2333(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
ap:
	C = 8
	D = b + C
	ay = m.G0
	g = ay - 48
	m.G0 = g
	az = *(*int32)(unsafe.Add(a, uint32(D)+40))
	Fn2216(m, l0, az+C, l2, l3, l4)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == -1 {
		goto aD
	}
	Fn2342(m, g+8, D, l2, l3)
	a = m.M
	Fn1261(m, l0)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
aD:
	m.G0 = g + 48
	goto a
ao:
	Fn2331(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
an:
	l = b + 4
	ao = m.G0
	h = ao - 48
	m.G0 = h
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if z == 2 {
		goto aE
	}
	A = z
aF:
	if A&1 != 0 {
		goto aG
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if aq == 255 {
		goto d
	}
	B = 8
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn2216(m, h+B, ar+B, l2, l3, l4)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if as != -1 {
		goto aH
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
g:
	m.G0 = h + 48
	goto a
am:
	Fn2329(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
al:
	k = b + 4
	ak = m.G0
	c = ak - 128
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Fn2216(m, l0, al+8, l2, l3, l4)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == -1 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aY
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	if base.I32_wrap_i64(L) != 3 {
		goto aI
	}
	Fn2080(m, c+88, k, 0, l0, l4)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+92))
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if x == -1 {
		goto aJ
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	Fn1261(m, c+8)
	a = m.M
b:
	m.G0 = c + 128
	goto a
ak:
	Fn2327(m, l0, l2, l3, l4)
	a = m.M
	goto a
aj:
	Fn2326(m, l0, l2, l3, l4)
	a = m.M
	goto a
ai:
	Fn2325(m, l0, l2, l3, l4)
	a = m.M
	goto a
ah:
	Fn2324(m, l0, l2, l3)
	a = m.M
	goto a
ag:
	Fn2323(m, l0, l2, l3)
	a = m.M
	goto a
af:
	Fn2322(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
ae:
	Fn2299(m, l0, l2, l3)
	a = m.M
	goto a
ad:
	Fn2321(m, l0, b, l2, l3, l4)
	a = m.M
	goto a
ac:
	Fn2320(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
ab:
	Fn2319(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
aa:
	Fn2318(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
Z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn2317(m, l0, ai, aj, l2, l3, l4)
	a = m.M
	goto a
Y:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if af != 2 {
		goto aK
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ag)
aK:
	ah = Fn357(m, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	goto a
X:
	Fn2316(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
W:
	Fn2315(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
V:
	Fn2314(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
U:
	Fn2313(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
T:
	Fn2312(m, l0, l2, l3)
	a = m.M
	goto a
S:
	Fn2311(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
R:
	Fn2310(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Q:
	Fn2309(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
P:
	Fn2308(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
O:
	Fn2307(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
N:
	w = b + 4
	Fn2306(m, l0, w, w, l2, l3, l4)
	a = m.M
	goto a
M:
	v = b + 4
	Fn2305(m, l0, v, v, l2, l3, l4)
	a = m.M
	goto a
L:
	Fn2304(m, l0, l2, l3)
	a = m.M
	goto a
K:
	Fn2303(m, l0, l2, l3)
	a = m.M
	goto a
J:
	Fn2302(m, l0, l2, l3)
	a = m.M
	goto a
I:
	Fn2301(m, l0, l2, l3)
	a = m.M
	goto a
H:
	Fn2300(m, l0, l2, l3, l4)
	a = m.M
	goto a
G:
	Fn2299(m, l0, l2, l3)
	a = m.M
	goto a
F:
	Fn2298(m, l0, l2, l3)
	a = m.M
	goto a
E:
	Fn2297(m, l0, l2, l3)
	a = m.M
	goto a
D:
	Fn2296(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
C:
	Fn2295(m, l0, b+8, l2, l3, l4)
	a = m.M
	goto a
B:
	Fn2294(m, l0, b+8, l2, l3, l4)
	a = m.M
	goto a
A:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn2293(m, l0, ad, ae, l2, l3, l4)
	a = m.M
	goto a
z:
	X = m.G0
	e = X - 48
	m.G0 = e
	Fn2349(m, e+8, l2, l3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y == -1 {
		goto aL
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
aM:
	m.G0 = e + 48
	goto a
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2291(m, l0, W, l2, l3, l4)
	a = m.M
	goto a
x:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn2290(m, l0, V, l2, l3, l4)
	a = m.M
	goto a
w:
	Fn2289(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
v:
	Fn2288(m, l0, l2, l3, l4)
	a = m.M
	goto a
u:
	T = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Fn2287(m, l0, T, U, l2, l3, l4)
	a = m.M
	goto a
t:
	Fn2286(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b+32)))
	R = *(*int32)(unsafe.Add(a, uint32(b+28)))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(S)
	Fn2285(m, l0, l2, l3, R, Q)
	a = m.M
	goto a
r:
	Fn2284(m, l0, b+8, l2, l3, l4)
	a = m.M
	goto a
q:
	Fn2283(m, l0, b+4, l2, l3, l4)
	a = m.M
	goto a
p:
	K = b + 16
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2282(m, l0, P, l2, l3, l4)
	a = m.M
	goto a
n:
	Fn2281(m, l0, b+8, l2, l3, l4)
	a = m.M
	goto a
l:
	s = r + -3
	goto m
aL:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aa {
	default:
	case 1:
		goto aN
	case 2:
		goto h
	}
i:
	ab = m.G31
	ac = m.G19
	if Z&1 != 0 {
		goto aO
	}
	j = ab
aP:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto aM
h:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(t)
	goto i
aN:
	if t&255 != 0 {
		goto i
	}
	goto h
aO:
	j = ac
	goto aP
aI:
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a7
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+30)))
	switch an {
	default:
		goto b
	case 1:
		goto aR
	case 2:
		goto aS
	}
aJ:
	if o == 0 {
		goto b
	}
	Fn1261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn1261(m, c+48)
	a = m.M
	goto b
aS:
	Fn2080(m, c+88, k, 0, l0, l4)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+92))
	y = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if y != -1 {
		a8 = *(*int64)(unsafe.Add(a, uint32(c)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(c)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(c)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(c)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(l0))) = y
		Fn1261(m, c+48)
		a = m.M
		goto b
	}
	if p == 0 {
		goto b
	}
	Fn1261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn2216(m, l0, ax+8, l2, l3, l4)
	a = m.M
	goto g
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn2216(m, l0, aw+8, l2, l3, l4)
	a = m.M
	goto g
aE:
	A = ap
	goto aF
aH:
	Fn1261(m, h+8)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((au+-1)&255) {
		goto d
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(av)
	goto d
c:
	aL = m.G1
	Fn247(m, aL+494656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aK = m.G1
	Fn552(m, aK+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	H = i + 1
	goto aB
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bX, b, f, ao, ap, v, aq, ar, bY, bZ, C, q, as, b0, at, au int32
	var Q, h, l, w, b1, av, R, b2, aw, b3, e, g, o, ax, b4, b5 int32
	var b6, b7, ay, i, j, k, r, az, aA, S, aB, aC, aD, aE, aF, aG int32
	var aH, b8, aI, aJ, aK, aL, T, n, aM, b9, ca, cb, cc, D, x, cd int32
	var ce, d, c, cf, cg, aN, U, V, W, ch, aO, ci, aP, cj, aQ, ck int32
	var aR, cl, s, aS, aT, aU, aV, aW, aX, E, X, Y, Z, aY, aZ, a0 int32
	var aa, F, cm, G, cn, co, cp, a1, ab, a2, a3, a4, a5, ac, cq, a6 int32
	var a7, a8, a9, ad, cr, ba, cs, bb, ct, H, y, ae, z, bc, A, af int32
	var bd, be, t, bf, bg, I, J, K, L, bh, bi, bj, bk, bl, ag, bm int32
	var bn, ah, bo, bp, bq, br, bs, N, bt, bu, bv, bw, bx, ai, O, cu int32
	var P, cv, cw, cx, aj, ak, by, bz, bA, al, bB, cy, bC, bD, B, bE int32
	var bF, p, bG, bH, cz, cA, cB, cC, cD, cE, bI, cF, cG, cH, cI, bJ int32
	var cJ, bK, am, cK, bL, cL, cM, an, cN, cO, bM, cP, bN, cQ, cR, u int32
	var bO, bP, bQ, bR int32
	var cS, bS, bT, bU, bV, bW, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3 int64
	bX = m.G0
	b = bX - 112
	m.G0 = b
	if l2 != 1 {
		goto s
	}
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ao {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 1
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	cS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cS
	v = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ap
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = b + 112
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -2
	Fn1265(m, b+64, l3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == -1 {
		goto v
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cV
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = bR
	if bR != 0 {
		goto e
	}
w:
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	goto e
x:
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bZ)
	goto o
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ar {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar + 1
y:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if bY == 2 {
		goto x
	}
	goto o
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if at == 0 {
		d = C
		c = q
		goto z
	}
	au = 0
	Q = q + C
	if C != 0 {
		goto A
	}
	i = q
	j = au
	k = 0
a:
	if i == Q {
		D = j
		x = k
		goto j
	}
	r = Q
B:
	az = -1
	aA = r + az
	S = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if az < S {
		T = aA
		n = S
		goto C
	}
	aB = r + -2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = base.I32_extend8_s(aC)
	if aD < -64 {
		goto D
	}
	aK = aB
	aL = aC & 31
E:
	T = aK
	n = aL<<6 | S&63
C:
	if uint32(n+-9) < 5 {
		goto g
	}
	if n == 32 {
		goto g
	}
	if uint32(n) < 133 {
		goto b
	}
	aM = int32(uint32(n) >> 8)
	switch aM + -22 {
	case 0:
		goto F
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto G
	case 26:
		goto H
	default:
	}
	if aM != 0 {
		goto b
	}
	cb = m.G1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+462338+n&255))))
	if cc&1 == 0 {
		goto b
	}
g:
	if i != T {
		r = T
		goto B
	}
	D = j
	x = k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D - x
	*(*int32)(unsafe.Add(a, uint32(b))) = q + x
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	d = cd
	c = ce
z:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if cf == 0 {
		goto c
	}
	if uint32(d) < 4 {
		goto I
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&-2139062144 != 0 {
		goto d
	}
	aN = (c + 3) & -4
	if aN == c {
		goto J
	}
	U = aN - c
K:
	V = d + -4
	if uint32(V) <= uint32(U) {
		goto L
	}
	W = U
M:
	ch = *(*int32)(unsafe.Add(a, uint32(c+W)))
	if ch&-2139062144 != 0 {
		goto d
	}
	aO = W + 4
	if uint32(aO) < uint32(V) {
		W = aO
		goto M
	}
L:
	ci = *(*int32)(unsafe.Add(a, uint32(c+V)))
	if ci&-2139062144 == 0 {
		goto c
	}
d:
	s = m.Env.Malloc(m, int32(72))
	a = m.M
	if s == 0 {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aS {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aS + 1
O:
	aT = -1
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = aT
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 2147483682
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto f
A:
	h = q
	l = au
P:
	w = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if w <= -1 {
		goto Q
	}
	e = h + 1
	g = w & 255
k:
	o = e - h + l
	if uint32(g+-9) < 5 {
		goto h
	}
	if g == 32 {
		goto h
	}
	if uint32(g) < 133 {
		i = e
		j = o
		k = l
		goto a
	}
	ax = int32(uint32(g) >> 8)
	switch ax + -22 {
	case 0:
		goto R
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		i = e
		j = o
		k = l
		goto a
	case 10:
		goto S
	case 26:
		goto T
	default:
	}
	if ax != 0 {
		i = e
		j = o
		k = l
		goto a
	}
	b4 = m.G1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+462338+g&255))))
	if b5&1 == 0 {
		i = e
		j = o
		k = l
		goto a
	}
h:
	if e != Q {
		h = e
		l = o
		goto P
	}
	ay = 0
	D = ay
	x = ay
	goto j
Q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	av = b1 & 63
	R = w & 31
	if !(4294967263 < uint32(w)) {
		e = h + 2
		g = R<<6 | av
		goto k
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	aw = av<<6 | b2&63
	if !(4294967280 <= uint32(w)) {
		e = h + 3
		g = aw | R<<12
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	e = h + 4
	g = aw<<6 | b3&63 | R<<18&1835008
	goto k
S:
	b6 = m.G1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+462338+g&255))))
	if b7&2 == 0 {
		i = e
		j = o
		k = l
		goto a
	}
	goto h
T:
	if g != 12288 {
		i = e
		j = o
		k = l
		goto a
	}
	goto h
R:
	if g != 5760 {
		i = e
		j = o
		k = l
		goto a
	}
	goto h
U:
	D = j - i + r
	x = k
	goto j
D:
	aE = r + -3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aG = base.I32_extend8_s(aF)
	if aG < -64 {
		goto V
	}
	aI = aE
	aJ = aF & 15
W:
	aK = aI
	aL = aJ<<6 | aD&63
	goto E
V:
	aH = r + -4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = aH
	aJ = b8&7<<6 | aG&63
	goto W
b:
	goto U
G:
	b9 = m.G1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+462338+n&255))))
	if ca&2 != 0 {
		goto g
	}
	goto b
H:
	if n == 12288 {
		goto g
	}
	goto b
F:
	if n == 5760 {
		goto g
	}
	goto b
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU|aV == 0 {
		goto l
	}
	if uint32(d) < 16 {
		goto X
	}
	aW = 0
	aX = 3
	E = (c + aX) & -4
	X = c - E
	Y = d + X
	Z = Y & aX
	if c == E {
		a9 = aW
		goto Y
	}
	aY = 0
	if 4294967292 < uint32(X) {
		a2 = aY
		a3 = aY
		goto Z
	}
	aZ = 0
	a0 = aZ
	aa = aZ
aa:
	F = c + aa
	cm = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	G = -65
	cn = int32(*(*int8)(unsafe.Add(a, uint32(F+1))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(F+2))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(F+3))))
	a1 = a0 + base.B2i32(G < cm) + base.B2i32(G < cn) + base.B2i32(G < co) + base.B2i32(G < cp)
	ab = aa + 4
	if ab != 0 {
		a0 = a1
		aa = ab
		goto aa
	}
	a2 = a1
	a3 = ab
Z:
	a4 = a2
	a5 = X
	ac = c + a3
ab:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	a6 = a4 + base.B2i32(-65 < cq)
	a7 = 1
	a8 = a5 + a7
	if a8 != 0 {
		a4 = a6
		a5 = a8
		ac = ac + a7
		goto ab
	}
	a9 = a6
Y:
	if Z == 0 {
		H = aW
		goto m
	}
	ad = E + Y&2147483644
	cr = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	ba = base.B2i32(-65 < cr)
	if Z == 1 {
		H = ba
		goto m
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	bb = ba + base.B2i32(-65 < cs)
	if Z == 2 {
		H = bb
		goto m
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ad)+2)))
	H = bb + base.B2i32(-65 < ct)
m:
	y = E
	ae = H + a9
	z = int32(uint32(Y) >> 2)
ac:
	if z == 0 {
		bt = ae
		goto ad
	}
	bc = 192
	if uint32(z) < uint32(bc) {
		goto ae
	}
	A = bc
af:
	af = A & 3
	bd = A << 2
	be = bd & 1008
	if be != 0 {
		goto ag
	}
	ag = 0
ah:
	bm = 16711935
	bn = int32(uint32((int32(uint32(ag)>>8)&bm+ag&bm)*65537)>>16) + ae
	if af == 0 {
		y = y + bd
		ae = bn
		z = z - A
		goto ac
	}
	ah = y + A&252<<2
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	bp = (int32(uint32(bo^-1)>>7) | int32(uint32(bo)>>6)) & 16843009
	if af == 1 {
		N = bp
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	br = (int32(uint32(bq^-1)>>7)|int32(uint32(bq)>>6))&16843009 + bp
	if af == 2 {
		N = br
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	N = (int32(uint32(bs^-1)>>7)|int32(uint32(bs)>>6))&16843009 + br
p:
	bt = int32(uint32((int32(uint32(N)>>8)&459007+N&16711935)*65537)>>16) + bn
ad:
	B = bt
n:
	if aV == 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(B) < uint32(bE) {
		goto aj
	}
ai:
	if aU == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(B) <= uint32(bF) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 2147483680
	Fn1267(m, l0, b+64, l3)
	a = m.M
	goto f
I:
	if d == 0 {
		goto c
	}
	aP = d + -1
	cj = int32(*(*int8)(unsafe.Add(a, uint32(c+aP))))
	if cj < 0 {
		goto d
	}
	if aP == 0 {
		goto c
	}
	aQ = d + -2
	ck = int32(*(*int8)(unsafe.Add(a, uint32(c+aQ))))
	if ck < 0 {
		goto d
	}
	if aQ == 0 {
		goto c
	}
	aR = d + -3
	cl = int32(*(*int8)(unsafe.Add(a, uint32(c+aR))))
	if cl < 0 {
		goto d
	}
	if aR == 0 {
		goto c
	}
	goto d
J:
	U = 4
	goto K
N:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cz == -1 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn2003(m, b+24, cA, cB, c, d)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cC == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c3
	cD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
	goto f
X:
	if d != 0 {
		goto al
	}
	B = 0
	goto n
ae:
	A = z
	goto af
ag:
	t = y
	bf = 0
am:
	bg = *(*int32)(unsafe.Add(a, uint32(t+12)))
	I = -1
	J = 7
	K = 6
	L = 16843009
	bh = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = (int32(uint32(bg^I)>>(uint(J)%32))|int32(uint32(bg)>>(uint(K)%32)))&L + ((int32(uint32(bh^I)>>(uint(J)%32))|int32(uint32(bh)>>(uint(K)%32)))&L + ((int32(uint32(bi^I)>>(uint(J)%32))|int32(uint32(bi)>>(uint(K)%32)))&L + ((int32(uint32(bj^I)>>(uint(J)%32))|int32(uint32(bj)>>(uint(K)%32)))&L + bf)))
	bl = t + 16
	if bl != y+be {
		t = bl
		bf = bk
		goto am
	}
	ag = bk
	goto ah
al:
	bu = d & 3
	bv = 0
	if uint32(d) < 4 {
		by = bv
		bz = bv
		goto an
	}
	bw = 0
	bx = bw
	ai = bw
ao:
	O = c + ai
	cu = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	P = -65
	cv = int32(*(*int8)(unsafe.Add(a, uint32(O+1))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(O+2))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(O+3))))
	aj = bx + base.B2i32(P < cu) + base.B2i32(P < cv) + base.B2i32(P < cw) + base.B2i32(P < cx)
	ak = ai + 4
	if d&12 != ak {
		bx = aj
		ai = ak
		goto ao
	}
	if bu == 0 {
		B = aj
		goto n
	}
	by = aj
	bz = ak
an:
	bA = by
	al = c + bz
	bB = bu
ap:
	cy = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bC = bA + base.B2i32(-65 < cy)
	bD = bB + -1
	if bD != 0 {
		bA = bC
		al = al + 1
		bB = bD
		goto ap
	}
	B = bC
	goto n
aj:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto aq
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bG + 1
ar:
	bH = -1
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = bH
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 2147483679
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto f
aq:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if cH != 0 {
		goto as
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if cI != 0 {
		goto at
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if at != 0 {
		goto au
	}
	cJ = Fn1990(m, b+12, bJ)
	a = m.M
	u = cJ
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = bP
	if bP != 0 {
		goto e
	}
	goto w
ak:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cE != 0 {
		goto q
	}
	bI = b + 64
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1291(m, bI|4, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483615
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn1267(m, l0, bI, l3)
	a = m.M
	goto f
au:
	cR = Fn2005(m, bJ, c, d)
	a = m.M
	u = cR
	goto i
at:
	Fn2004(m, b+64, c, d)
	a = m.M
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bN = Fn2005(m, cO, bM, cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cQ == 0 {
		u = bN
		goto i
	}
	m.Env.Free(m, bM)
	a = m.M
	u = bN
	goto i
as:
	Fn1026(m, b+64, c, d)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if cK == 0 {
		goto av
	}
	bL = m.Env.PyUnicode_FromStringAndSize(m, am, bK)
	a = m.M
	if bL != 0 {
		an = bL
		goto r
	}
	cL = m.G1
	Fn167(m, cL+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cN == 0 {
		u = an
		goto i
	}
	m.Env.Free(m, am)
	a = m.M
	u = an
	goto i
av:
	cM = Fn1970(m, am, bK)
	a = m.M
	an = cM
	goto r
}
func Fn2493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, b, aq, C, D, ar, as, at, k, au, h, av, p, v, e, E int32
	var F, d, G, H, l, I, J, K, w, aw, L, x, y, ax, ay, N int32
	var g, az, aA, O, P, aB, Q, n, R, S, T, z, U, V, W, X int32
	var aC, q, r, aD, aE, aF, aG, aH, s, Y, aI, Z, c, aJ, t, aa int32
	var ab, ac, o, aK, aL, j, A, aM, i, aN, u, B, f, ad, ae, af int32
	var ag, aO, aP, aQ, ah, ai int32
	var aR, aj, ak, al, am, an, aS, aT, aU, ao, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	ap = m.G0
	b = ap - 160
	m.G0 = b
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if C == 2 {
		goto g
	}
	D = C
h:
	if D&1 == 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if ar&255 == 0 {
		goto j
	}
i:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((as+-1)&255) {
		goto k
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(at)
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	au = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if au != 0 {
		goto l
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < X {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = X + 1
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = m.Env.PyObject_CallOneArg(m, aC, l3)
	a = m.M
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aa = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
c:
	if q != 0 {
		goto p
	}
	o = b + 72
	aK = Fn2051(m, o)
	a = m.M
	if aK != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a6 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bd
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL
a:
	m.G0 = b + 160
	return
r:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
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
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l2 != 1 {
		goto w
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	H = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	l = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn1261(m, b+24)
	a = m.M
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto y
	}
	v = 1
d:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = E + 1
z:
	F = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	D = aq
	goto h
y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = m.Env.Malloc(m, h)
	a = m.M
	if p == 0 {
		goto v
	}
	if h == 0 {
		v = p
		goto d
	}
	base.MemoryCopy(m, p, av, h)
	v = p
	goto d
w:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I + 1
A:
	Fn1265(m, b+64, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == -1 {
		goto B
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = aw
	n = K
	R = J
C:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
e:
	if w != -1 {
		goto D
	}
	if n == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= U {
		W = z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if V == 0 {
		goto b
	}
	W = V
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	goto a
B:
	L = Fn2221(m, k+64, K, J)
	a = m.M
	if L == 0 {
		goto F
	}
	x = *(*int32)(unsafe.Add(a, uint32(L)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if uint32(x) < uint32(y) {
		goto G
	}
	ax = m.G1
	ay = m.G0
	N = 32
	g = ay - N
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	az = m.G2
	ao = base.I64_extend_i32_u(az+N) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ao | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ao | base.I64_extend_i32_u(g+12)
	aA = m.G1
	Fn217(m, aA+1375, g+16, ax+492896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+116))
	Q = k
	n = aB + x<<2
	R = y
	goto C
F:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	goto b
D:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto a
n:
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto H
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	if aF == 2 {
		goto I
	}
	Fn187(m, b+159)
	a = m.M
I:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	if aE == aH {
		goto J
	}
	s = b + 120
	Y = 0
	aI = m.G0
	Z = 48
	c = aI - Z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Y)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aJ)
	Fn3039(m, c+36, c+47)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = a1
	m.G0 = c + Z
K:
	t = b + 120
	a2 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	aa = 1
	goto o
J:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn189(m, b+120)
	a = m.M
	goto K
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto L
	}
	B = 1
f:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad + 1
M:
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ae
	af = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if aM == af {
		goto a
	}
	if A == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == 0 {
		goto O
	}
	m.T0[ag].(func(*base.Module, int32))(m, A)
	a = m.M
O:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aO == 0 {
		goto a
	}
	m.Env.Free(m, A)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto a
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = m.Env.Malloc(m, i)
	a = m.M
	if u == 0 {
		goto s
	}
	if i == 0 {
		B = u
		goto f
	}
	base.MemoryCopy(m, u, aN, i)
	B = u
	goto f
N:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	if !(0 < aQ) {
		Fn224(m, j)
		a = m.M
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
}
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, ao, ap, y, z float64
	var aq, b, f, A, B, o, C, ar, as, at, au, e, s, av, aw, ax int32
	var ay, az, t, D, aA, E, d, aB, aC, k, F, aD, aE, aF, aG, G int32
	var aH, l, H, aI, I, J, K, L, aJ, aK, c, N, O, p, u, j int32
	var aL, n, w, P, aM, q, aN, aO, Q, R, g, h, i, S, aP, aQ int32
	var aR, aS, T, aT, aU, U, V, r, W, X, aV, aW, aX, aY, aZ, Y int32
	var Z, aa, ab, ac, a0, a1, v, a2, ad, a3 int32
	var a4, ae, af, ag, ah, ai, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, aj, ak, al, am, an, bl, bm, bn int64
	x = float64(0)
	aq = m.G0
	b = aq - 192
	m.G0 = b
	if l2 != 1 {
		goto j
	}
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
l:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	B = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a4
	o = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = B
	C = 1
	Y = f
	Z = 0
	aa = C
	ab = C
	ac = 0
	y = x
	z = x
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+33)) = a1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
n:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto n
o:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(a3)
	goto e
p:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G1
	Fn217(m, ad+211340, 81, ad+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn193(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if a2 == 2 {
		goto o
	}
	goto e
j:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	if as == 2 {
		goto r
	}
	Fn2101(m, b+191)
	a = m.M
r:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[50])))
	e = m.Env.PyObject_CallOneArg(m, au, l3)
	a = m.M
	if e != 0 {
		goto s
	}
	s = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if s == 0 {
		goto t
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	if ax == 2 {
		goto u
	}
	Fn187(m, b+191)
	a = m.M
u:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	if aw == az {
		goto q
	}
	t = b + 144
	D = 0
	aA = m.G0
	E = 48
	d = aA - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(D)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aB)
	Fn3039(m, d+36, d+47)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = a8
	m.G0 = d + E
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	aC = m.G9
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
w:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aD == 3 {
		goto x
	}
	aE = Fn615(m, b+48)
	a = m.M
	G = aE
y:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	l = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
z:
	aI = m.Env.PyErr_GivenExceptionMatches(m, l, k)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if aI != 0 {
		goto A
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = aK
	h = aJ
	i = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == -1 {
		v = W
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+41))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+3)) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+32))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = aZ
	Z = X
	aa = aY
	ab = W
	ac = aX
	y = ao
	z = ap
	goto m
s:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G24
	if S == aP {
		goto i
	}
	aQ = m.G24
	aR = m.Env.PyType_IsSubtype(m, S, aQ)
	a = m.M
	if aR != 0 {
		goto i
	}
	aS = m.G24
	T = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < T {
		goto B
	}
	aT = m.G24
	*(*int32)(unsafe.Add(a, uint32(aT))) = T + 1
B:
	aU = m.G24
	Fn1984(m, b+8, e, aU)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		goto d
	}
	goto c
t:
	Fn189(m, b+104)
	a = m.M
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF != 1 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG != 0 {
		goto f
	}
	G = b + 72
	goto y
A:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	O = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	bk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	p = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	u = 0
	j = 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == u {
		g = c
		h = j
		i = u
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P == 0 {
		goto E
	}
	m.T0[P].(func(*base.Module, int32))(m, w)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aM == 0 {
		g = c
		h = j
		i = u
		goto a
	}
	m.Env.Free(m, w)
	a = m.M
	g = c
	h = j
	i = u
	goto a
D:
	q = 0
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	if !(q < aO) {
		Fn224(m, n)
		a = m.M
		g = c
		h = j
		i = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		g = c
		h = j
		i = q
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		g = c
		h = j
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = c
	h = j
	i = q
	goto a
d:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		v = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	if r == 1073741823 {
		v = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		v = e
		goto b
	}
	goto d
	goto d
}
func Fn2585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bG, b, bH, s, B, j, h, bI, bJ, bK, aG, t, bL, d, X, C int32
	var Y, bM, aH, bN, aI, aJ, aK, Z, bO, bP, aL, bQ, K, F, aM, f int32
	var l, n, bR, e, c, aN, aO, aa, bS, aP, aQ, bT, bU, bV, aR, bW int32
	var o, bX, bY, aS, bZ, p, b0, aT, L, aU, aV, b1, u, ab, aW, aX int32
	var b2, aY, aZ, ac, ad, b3, b4, b5, b6, b7, i, v, ae, b8, N, a0 int32
	var b9, w, af, a1, a2, ca, a3, a4, ag, ah, cb, cc, cd, ce, cf, cg int32
	var ai, aj, a5, ak, al, a6, ch, a7, a8, a9, ba, bb, O, P, bc, ci int32
	var bd, be, q, am, an, ao, bf, cj, bg, bh, bi, bj, ap, x, D, ck int32
	var Q, bk, cl, y, aq, bl, bm, cm, bn, bo, ar, as, cn, co, cp, cq int32
	var cr, cs, G, H, k, ct, at, au, av, cu, I, bp, aw, cv, bq, br int32
	var cw, cx, ax, R, g, bs, S, cy, bt, T, bu, cz, z, ay, bv, bw int32
	var cA, bx, by, az, aA, cB, cC, cD, cE, cF, cG, E, U, J, aB, aC int32
	var aD, bz, cH, bA, bB, bC, bD, bE, V, aE, aF, A, r, bF, W, cI int32
	var cJ int32
	var cK int64
	_ = ct
	bG = m.G0
	b = bG - 48
	m.G0 = b
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+52)))
	if bH != 1 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if uint32(j) < uint32(h) {
		goto c
	}
	if uint32(s) < uint32(j) {
		goto c
	}
	if h == s {
		goto d
	}
	if h == 0 {
		goto v
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(B+h))))
	if bI <= -65 {
		goto c
	}
v:
	if j == s {
		goto d
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(B+j))))
	if -65 < bJ {
		goto d
	}
c:
	bK = m.G1
	Fn2785(m, B, s, h, j, bK+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 48
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto n
d:
	aG = B + h
	t = j - h
	bL = m.G0
	d = bL - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if C == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(C) < uint32(Y) {
		goto w
	}
	if C == Y {
		goto e
	}
x:
	bQ = m.G1
	Fn258(m, X, Y, 0, C, bQ+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if aL == 0 {
		goto m
	}
	if l2 != 0 {
		goto z
	}
	F = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	Fn2575(m, b+24, aG, t)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aM == -1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if n == 0 {
		goto g
	}
	if uint32(n) < uint32(s) {
		goto A
	}
	if n == s {
		goto g
	}
B:
	cJ = m.G1
	Fn2785(m, B, s, 0, n, cJ+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aH = 0
	bN = Fn779(m, X, C)
	a = m.M
	if bN == aH {
		aL = aH
		goto C
	}
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aI)
	aK = 46
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
p:
	Fn996(m, d, d+8)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bO) < 4 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bP != 757952120 {
		goto p
	}
D:
	aL = base.B2i32(Z != 0)
C:
	m.G0 = d + 48
	goto y
w:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(X+C))))
	if bM < -64 {
		goto x
	}
	goto e
f:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cI
	cK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	goto n
h:
	if c == 0 {
		goto i
	}
	if uint32(l2) <= uint32(c) {
		goto i
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(F+c))))
	if -65 < bY {
		goto i
	}
	aS = m.G1
	bZ = m.G0
	p = bZ - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aS + 256
	b0 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aS + 499984
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2772(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	K = m.Env.Malloc(m, l2)
	a = m.M
	if K == 0 {
		goto E
	}
	if l2 == 0 {
		F = K
		goto o
	}
	base.MemoryCopy(m, K, l1, l2)
	F = K
	goto o
g:
	e = n + 3
	c = e + t
	if uint32(c) <= uint32(l2) {
		goto F
	}
	aN = 0
	aO = c
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aa = b + 36
	bS = m.G1
	aP = bS + 499984
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bT != 1 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	Fn241(m, aQ, bU, l2, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(B+n))))
	if bR < -64 {
		goto B
	}
	goto g
I:
	if e == 0 {
		goto h
	}
	if uint32(l2) <= uint32(e) {
		goto h
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(F+e))))
	if -65 < bV {
		goto h
	}
	aR = m.G1
	bW = m.G0
	o = bW - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 91
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aR + 475852
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aR + 499984
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2772(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(e) <= uint32(c) {
		goto I
	}
	aN = 1
	aO = e
	goto G
H:
	Fn241(m, 0, aQ, l2, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(e) < uint32(c) {
		goto J
	}
	if f == 0 {
		i = l2
		goto j
	}
	aT = 0
K:
	L = b + 12
	aU = f - aT
	aV = 1
	b1 = m.G0
	u = b1 - 16
	m.G0 = u
	ab = aU + l2
	if uint32(aU) <= uint32(ab) {
		goto L
	}
	aW = 0
	Fn257(m, aW, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(i) < uint32(c) {
		goto M
	}
	v = l + f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != c {
		goto N
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) <= uint32(b8-e) {
		goto O
	}
	N = b + 12
	a0 = 1
	b9 = m.G0
	w = b9 - 16
	m.G0 = w
	af = f + e
	if uint32(f) <= uint32(af) {
		goto P
	}
	a1 = 0
	Fn257(m, a1, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if uint32(f) <= uint32(t) {
		i = l2
		goto j
	}
	aT = t
	goto K
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = b7
	goto j
L:
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aY = 8
	aZ = aX << 1
	if uint32(ab) < uint32(aZ) {
		goto R
	}
	ac = ab
S:
	if uint32(ac) < uint32(aY) {
		goto T
	}
	ad = ac
U:
	Fn259(m, u+4, aX, b2, ad, aV, aV)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b3 != 1 {
		goto V
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, b4, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ac = aZ
	goto S
T:
	ad = aY
	goto U
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b6
	m.G0 = u + 16
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if aM == 0 {
		goto f
	}
	m.Env.Free(m, l)
	a = m.M
	goto f
a:
	if A == r {
		goto q
	}
	if q == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bF+r, bF+A, q)
q:
	W = r + q
	goto b
r:
	if g <= -1 {
		goto W
	}
	if v != ax {
		goto X
	}
	A = k
	r = R
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	ax = I
	R = k
	g = v - I
	bs = base.B2i32(v == I)
	goto r
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aw = b + 36
	cv = m.G1
	bq = cv + 534444
	br = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cw != 1 {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	Fn241(m, br, cx, i, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	q = i - c
	if uint32(e) < uint32(c) {
		goto aa
	}
	ap = e
	x = l
ab:
	if v == x {
		A = c
		r = ap
		goto a
	}
	D = v - x
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(D) <= uint32(ck-i) {
		G = ap
		H = ae
		goto s
	}
	Q = b + 12
	bk = 1
	cl = m.G0
	y = cl - 16
	m.G0 = y
	aq = D + i
	if uint32(D) <= uint32(aq) {
		goto ac
	}
	bl = 0
	Fn257(m, bl, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a5 = f & 3
	if a5 != 0 {
		goto ad
	}
	bb = l
	O = ai
ae:
	if uint32(f+-1) < 3 {
		W = O
		goto b
	}
	P = 0
af:
	bc = bb + P
	ci = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(aj+O+P))) = ci
	bd = 4
	be = P + bd
	if bc+bd != v {
		P = be
		goto af
	}
	W = O + be
	goto b
O:
	if f == 0 {
		W = e
		goto b
	}
	ai = e
	aj = ae
	goto t
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ai = cg
	aj = cf
	goto t
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a3 = 8
	a4 = a2 << 1
	if uint32(af) < uint32(a4) {
		goto ah
	}
	ag = af
ai:
	if uint32(ag) < uint32(a3) {
		goto aj
	}
	ah = ag
ak:
	Fn259(m, w+4, a2, ca, ah, a0, a0)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cb != 1 {
		goto al
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, cc, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ag = a4
	goto ai
aj:
	ah = a3
	goto ak
al:
	ce = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ce
	m.G0 = w + 16
	goto ag
ad:
	ak = l
	al = ai
	a6 = a5
am:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ch)
	a7 = 1
	a8 = al + a7
	a9 = ak + a7
	ba = a6 + -1
	if ba != 0 {
		ak = a9
		al = a8
		a6 = ba
		goto am
	}
	bb = a9
	O = a8
	goto ae
aa:
	if f == 0 {
		A = c
		r = e
		goto a
	}
	am = e
	an = l
	ao = h ^ -1 + j
	bf = f
an:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(ae+am))) = uint8(cj)
	bg = an + 1
	if ao == 0 {
		goto ao
	}
	bh = am + 1
	bi = -1
	bj = bf + bi
	if bj == 0 {
		A = c
		r = bh
		goto a
	}
	am = bh
	an = bg
	ao = ao + bi
	bf = bj
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	ap = c
	x = bg
	goto ab
s:
	k = D + c
	ct = base.B2i32(q == 0)
	if q == 0 {
		goto ap
	}
	base.MemoryCopy(m, H+k, H+c, q)
ap:
	if uint32(G) < uint32(k) {
		goto aq
	}
	ax = x
	R = G
	g = D
	bs = 0
	goto r
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = cr
	H = cs
	goto s
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bn = 8
	bo = bm << 1
	if uint32(aq) < uint32(bo) {
		goto as
	}
	ar = aq
at:
	if uint32(ar) < uint32(bn) {
		goto au
	}
	as = ar
av:
	Fn259(m, y+4, bm, cm, as, bk, bk)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cn != 1 {
		goto aw
	}
	co = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, co, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ar = bo
	goto at
au:
	as = bn
	goto av
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cq
	m.G0 = y + 16
	goto ar
aq:
	at = x
	au = G
	av = j + n + f + l - G - h - x + 2
ax:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(H+au))) = uint8(cu)
	I = at + 1
	if av == 0 {
		goto Y
	}
	bp = au + 1
	if I != v {
		at = I
		au = bp
		av = av + -1
		goto ax
	}
	A = k
	r = bp
	goto a
Z:
	Fn241(m, 0, br, i, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.Env.Free(m, S)
	a = m.M
	A = aE
	r = aF
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	aE = J
	aF = V
	goto k
W:
	bE = m.G1
	Fn217(m, bE+202154, 35, bE+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	S = Fn252(m, g, 1)
	a = m.M
	if S != 0 {
		goto ay
	}
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if g == 0 {
		goto az
	}
	base.MemoryCopy(m, S, ax, g)
az:
	if bs != 0 {
		aE = k
		aF = R
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = D + i
	if uint32(g) <= uint32(cy-bt) {
		E = R
		U = H
		goto u
	}
	T = b + 12
	bu = 1
	cz = m.G0
	z = cz - 16
	m.G0 = z
	ay = g + bt
	if uint32(g) <= uint32(ay) {
		goto aA
	}
	bv = 0
	Fn257(m, bv, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	J = g + k
	if q == 0 {
		goto aB
	}
	base.MemoryCopy(m, U+J, U+k, q)
aB:
	if uint32(J) <= uint32(E) {
		aE = J
		aF = E
		goto k
	}
	if g == 0 {
		V = E
		goto l
	}
	aB = g + j + n + f + l - E - h - x + 2
	aC = E
	aD = S
	bz = g
aC:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(U+aC))) = uint8(cH)
	if aB == 0 {
		goto aD
	}
	bA = 1
	bB = aC + bA
	bC = -1
	bD = bz + bC
	if bD == 0 {
		V = bB
		goto l
	}
	aB = aB + bC
	aC = bB
	aD = aD + bA
	bz = bD
	goto aC
aE:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = cF
	U = cG
	goto u
aA:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	cA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bx = 8
	by = bw << 1
	if uint32(ay) < uint32(by) {
		goto aF
	}
	az = ay
aG:
	if uint32(az) < uint32(bx) {
		goto aH
	}
	aA = az
aI:
	Fn259(m, z+4, bw, cA, aA, bu, bu)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cB != 1 {
		goto aJ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, cC, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	az = by
	goto aG
aH:
	aA = bx
	goto aI
aJ:
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cE
	m.G0 = z + 16
	goto aE
aD:
	V = J
	goto l
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, b, az, n, D, aA, E, aB, aC, F, d, j, aD, aE, aF, G int32
	var H, I, aG, J, aH, aI, K, e, k, aJ, aK, aL, L, o, N, O int32
	var l, P, Q, R, aM, S, T, f, g, p, q, U, V, W, X, aN int32
	var Y, aO, r, s, Z, aa, ab, ac, aP, ad, aQ, ae, aR, aS, aT, aU int32
	var t, aV, aW, aX, aY, af, aZ, a0, a1, a2, u, a3, a4, a5, a6, v int32
	var w, ag, ah, ai, aj, a7, ak, a8, x, y, al, am, an, ao, a9, ap int32
	var ba, c, bb, bc, i, aq, bd, be, ar, bf, z, bg, as, A, at, bh int32
	var bi, bj, bk, h, B, au, bl, bm, bn, av, aw, bo, C, ax, bp int32
	ay = m.G0
	b = ay - 128
	m.G0 = b
	az = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	if n <= -1 {
		goto e
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = n + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[61]))))
	if aA == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	E = m.G1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[62]))))
	if aB != 3 {
		goto g
	}
	G = E + 513256
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == I {
		goto c
	}
	aG = m.Env.PyType_IsSubtype(m, H, I)
	a = m.M
	if aG != 0 {
		goto c
	}
	J = m.G1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[62]))))
	if aH != 3 {
		goto i
	}
	L = J + 513256
j:
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
l:
	l = m.Env.Malloc(m, int32(8))
	a = m.M
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 526564
	Fn265(m, b+16, R+326931, 5, b+56)
	a = m.M
	aM = m.G38
	S = *(*int32)(unsafe.Add(a, uint32(aM)))
	if S < 1073741824 {
		goto n
	}
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au == 0 {
		goto q
	}
	m.T0[au].(func(*base.Module, int32))(m, B)
	a = m.M
q:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bl == 0 {
		goto a
	}
	m.Env.Free(m, B)
	a = m.M
a:
	bo = m.G38
	C = bo
d:
	ax = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6]))) = bp + -1
	m.G0 = b + 128
	return C
r:
	bj = m.G38
	*(*int32)(unsafe.Add(a, uint32(bj))) = ar + 1
	goto a
m:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bi = m.G1
	Fn225(m, b+96, bi+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bh = m.G1
	Fn225(m, b+96, bh+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = m.G0
	z = bf - 16
	m.G0 = z
	if n != -1 {
		goto u
	}
	bg = m.G2
	as = 8
	A = m.G1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(bg+as)<<32 | base.I64_extend_i32_u(A+525876)
	Fn217(m, A+3861, z+as, A+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G0
	F = 16
	d = aC - F
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j + 514228
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j + 68004
	aD = m.G2
	Fn196(m, b+88, j+513216, aD+2, j+41782, 12, d+4)
	a = m.M
	m.G0 = d + F
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE != 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	G = aF
	goto h
v:
	be = m.G38
	ar = *(*int32)(unsafe.Add(a, uint32(be)))
	if ar < 1073741824 {
		goto r
	}
	goto a
n:
	bd = m.G38
	*(*int32)(unsafe.Add(a, uint32(bd))) = S + 1
	goto o
c:
	T = 8
	f = l0 + T
	g = l1 + T
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
		goto v
	}
i:
	aI = m.G0
	K = 16
	e = aI - K
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 514228
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k + 68004
	aJ = m.G2
	Fn196(m, b+88, k+513216, aJ+2, k+41782, 12, e+4)
	a = m.M
	m.G0 = e + K
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK != 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = aL
	goto j
b:
	bb = m.G31
	bc = m.G19
	if c != 0 {
		goto C
	}
	i = bb
D:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		C = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
	C = i
	goto d
B:
	Fn2610(m, b+48, f)
	a = m.M
	Fn2610(m, b+88, g)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(x) < uint32(y) {
		goto E
	}
	an = y
F:
	ao = m.Env.Memcmp(m, al, am, an)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a9 < 1 {
		goto G
	}
	m.Env.Free(m, am)
	a = m.M
G:
	if ao != 0 {
		goto H
	}
	ap = x - y
I:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ba < 1 {
		goto J
	}
	m.Env.Free(m, al)
	a = m.M
J:
	c = base.B2i32(-1 < ap)
	goto b
A:
	Fn2610(m, b+48, f)
	a = m.M
	Fn2610(m, b+88, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(v) < uint32(w) {
		goto K
	}
	ai = w
L:
	aj = m.Env.Memcmp(m, ag, ah, ai)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 < 1 {
		goto M
	}
	m.Env.Free(m, ah)
	a = m.M
M:
	if aj != 0 {
		goto N
	}
	ak = v - w
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a8 < 1 {
		goto P
	}
	m.Env.Free(m, ag)
	a = m.M
P:
	c = base.B2i32(0 < ak)
	goto b
z:
	Fn2610(m, b+48, f)
	a = m.M
	Fn2610(m, b+88, g)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != aZ {
		u = 1
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a2 = m.Env.Memcmp(m, a0, a1, af)
	a = m.M
	u = base.B2i32(a2 != 0)
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 < 1 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, a4)
	a = m.M
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a5 < 1 {
		c = u
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, a6)
	a = m.M
	c = u
	goto b
y:
	Fn2610(m, b+48, f)
	a = m.M
	Fn2610(m, b+88, g)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae != aR {
		t = 0
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = m.Env.Memcmp(m, aS, aT, ae)
	a = m.M
	t = base.B2i32(aU == 0)
S:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV < 1 {
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, aW)
	a = m.M
T:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aX < 1 {
		c = t
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, aY)
	a = m.M
	c = t
	goto b
x:
	Fn2610(m, b+48, f)
	a = m.M
	Fn2610(m, b+88, g)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(r) < uint32(s) {
		goto U
	}
	ab = s
V:
	ac = m.Env.Memcmp(m, Z, aa, ab)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP < 1 {
		goto W
	}
	m.Env.Free(m, aa)
	a = m.M
W:
	if ac != 0 {
		goto X
	}
	ad = r - s
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ < 1 {
		goto Z
	}
	m.Env.Free(m, Z)
	a = m.M
Z:
	c = base.B2i32(ad < 1)
	goto b
w:
	Fn2610(m, b+48, f)
	a = m.M
	Fn2610(m, b+88, g)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(p) < uint32(q) {
		goto aa
	}
	W = q
ab:
	X = m.Env.Memcmp(m, U, V, W)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN < 1 {
		goto ac
	}
	m.Env.Free(m, V)
	a = m.M
ac:
	if X != 0 {
		goto ad
	}
	Y = p - q
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO < 1 {
		goto af
	}
	m.Env.Free(m, U)
	a = m.M
af:
	c = int32(uint32(Y) >> 31)
	goto b
aa:
	W = p
	goto ab
ad:
	Y = X
	goto ae
U:
	ab = r
	goto V
X:
	ad = ac
	goto Y
K:
	ai = v
	goto L
N:
	ak = aj
	goto O
E:
	an = x
	goto F
H:
	ap = ao
	goto I
C:
	i = bc
	goto D
u:
	at = m.G1
	Fn217(m, at+205496, 125, at+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[6])))
	if !(0 < bn) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn2664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var W, bG, av, j, aw, K, bH, ax, X, ay, bI, az, aA, aB, bJ, bK int32
	var L, k, Y, Z, aC, bL, bM, aD, aE, aF, aa, N, O, P, aG, bN int32
	var bO, aH, aI, aJ, aK, bP, bQ, aL, ab, bR, aM, bS, aN, A, bT, bU int32
	var bV, aO, H, e, l, B, ac, aP, aQ, bW, aR, aS, ad, aT, ae, aU int32
	var af, ag, aV, aW, aX, bX, Q, bY, b, bZ, b0, b1, b2, b3, b4, b5 int32
	var n, I, d, ah, ai, aj, b6, b7, aY, o, b8, b9, C, ca, cb, aZ int32
	var z, a0, cc, cd, ce, cf, a1, p, cg, ch, a2, ak, ci, cj, ck, cl int32
	var a3, q, cm, cn, a4, a5, a6, a7, co, cp, a8, r, cq, cr, cs, ct int32
	var a9, s, cu, cv, cw, cx, ba, t, cy, cz, al, J, bb, D, cA, cB int32
	var cC, E, f, u, bc, bd, cD, be, bf, am, bg, an, ao, ap, bh, bi int32
	var bj, cE, R, cF, c, cG, cH, cI, cJ, cK, cL, cM, aq, g, ar, as int32
	var F, cN, cO, bk, at, S, au, cP, cQ, cR, cS, bl, v, cT, cU, bm int32
	var bn, cV, cW, bo, w, cX, cY, cZ, c0, bp, x, c1, c2, bq, T, c3 int32
	var c4, br, y, c5, c6, G, h, i int32
	var c7, U, bs, bt, bu, c8, bv, bw, bx, by, bz, c9, V, bA, bB, da int64
	var bC, bD, bE, bF int64
	W = 0
	bG = m.G0
	av = 16
	j = bG - av
	m.G0 = j
	if uint32(l4) < uint32(av) {
		goto n
	}
	aw = l1 + 24
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bH == 0 {
		goto o
	}
	if l6 != 0 {
		goto p
	}
q:
	h = 1
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = j + 16
	return
b:
	h = 0
	i = G
	goto a
p:
	if uint32(l4) < uint32(l6) {
		G = W
		goto b
	}
	bb = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = cC
	f = 0
	u = cA
r:
	if E != 0 {
		goto s
	}
	aq = 0
	g = f
	ar = u
c:
	as = l6 + bb + g
	if uint32(l4) <= uint32(as) {
		goto t
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(l3+as))))
	if int64(uint64(c9)>>(uint(da)%64))&1 == 0 {
		bq = l6
		goto d
	}
	if uint32(l6) <= uint32(D) {
		goto u
	}
	F = D
v:
	if uint32(l4) <= uint32(g+F) {
		goto w
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l5+F))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g+F))))
	if cN != cO {
		goto x
	}
	bk = F + 1
	if l6 != bk {
		F = bk
		goto v
	}
u:
	at = D
y:
	if at != 0 {
		goto z
	}
	h = 1
	i = g
	goto a
o:
	if l6 == 0 {
		goto q
	}
	if uint32(l4) < uint32(l6) {
		G = W
		goto b
	}
	aN = l6 - K
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = 0
	H = aO
	e = aO
	l = bT
	B = bV
A:
	if uint32(H) < uint32(A) {
		goto B
	}
	ac = H
C:
	if B != 0 {
		goto D
	}
	n = H
	I = ac
	d = e
	ah = l
	ai = 0
e:
	aj = l6 + -1 + d
	if uint32(aj) < uint32(l4) {
		goto E
	}
	b6 = m.G1
	b7 = m.G0
	aY = 32
	o = b7 - aY
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aj
	b8 = m.G2
	bu = base.I64_extend_i32_u(b8+aY) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bu | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bu | base.I64_extend_i32_u(o+12)
	b9 = m.G1
	Fn217(m, b9+1375, o+16, b6+524684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(l4) < uint32(l6) {
		G = W
		goto b
	}
	if l6 != 0 {
		goto F
	}
	aB = 0
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	L = aB
	k = l3
H:
	if bK != L {
		goto f
	}
	if uint32(l6) < 4 {
		N = k
		O = l5
		P = l6
		goto g
	}
	Y = k
	Z = l5
	aC = l6
I:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bL == bM {
		goto J
	}
	ab = 0
h:
	if ab == 0 {
		goto f
	}
	h = 1
	i = k - l3
	goto a
F:
	ax = 0
	X = l3
K:
	ay = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	az = ax<<(uint(ay)%32) + bI
	aA = X + ay
	if uint32(aA) < uint32(l3+l6) {
		ax = az
		X = aA
		goto K
	}
	aB = az
	goto G
f:
	if uint32(l3+l4-l6) <= uint32(k) {
		G = L
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aM = 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k+l6))))
	L = (L-bJ*bR)<<(uint(aM)%32) + bS
	k = k + aM
	goto H
g:
	aG = 1
	if uint32(P) <= uint32(aG) {
		aI = N
		aJ = O
		aK = P
		goto i
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bN == bO {
		goto L
	}
	ab = 0
	goto h
M:
	N = aF
	O = aE
	P = aa
	goto g
J:
	aD = 4
	aE = Z + aD
	aF = Y + aD
	aa = aC + -4
	if 3 < uint32(aa) {
		Y = aF
		Z = aE
		aC = aa
		goto I
	}
	goto M
i:
	if aK == 0 {
		aL = aG
		goto N
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aL = base.B2i32(bP == bQ)
N:
	ab = aL
	goto h
L:
	aH = 2
	aI = N + aH
	aJ = O + aH
	aK = P + -2
	goto i
B:
	ac = A
	goto C
D:
	if uint32(B) < 51 {
		goto O
	}
	if !(uint32(B<<3+-8) <= uint32(l)) {
		aP = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = aP
		n = H
		I = ac
		d = e
		ah = l
		ai = aP
		goto e
	}
O:
	if uint32(l4) < uint32(e) {
		goto P
	}
	aQ = l4 - e
	m.T0[bU].(func(*base.Module, int32, int32, int32, int32))(m, j+8, aw, l3+e, aQ)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bW&1 == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = B + 1
	if aS != 0 {
		goto R
	}
	ad = -1
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	aT = l + aR
	if uint32(aT) < uint32(l) {
		goto T
	}
	ae = aT
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	aU = 0
	af = aR + e
	if uint32(af+l6) <= uint32(l4) {
		n = aU
		I = A
		d = af
		ah = ae
		ai = ad
		goto e
	}
	h = aU
	i = af
	goto a
P:
	bX = m.G1
	Q = bX + 524668
	bY = m.G0
	b = bY - 32
	m.G0 = b
	if uint32(l4) < uint32(e) {
		goto V
	}
	if uint32(l4) < uint32(l4) {
		goto W
	}
	bZ = m.G2
	U = base.I64_extend_i32_u(bZ+32) << 32
	if uint32(e) <= uint32(l4) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U | base.I64_extend_i32_u(b+8)
	b0 = m.G1
	Fn217(m, b0+1206, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ag = B + 1
	if ag != 0 {
		goto Y
	}
	aV = -1
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	aW = l + aQ
	if uint32(aW) < uint32(l) {
		goto aa
	}
	aX = aW
ab:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX
	h = 0
	i = ag
	goto a
R:
	ad = aS
	goto S
T:
	ae = -1
	goto U
Y:
	aV = ag
	goto Z
aa:
	aX = -1
	goto ab
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U | base.I64_extend_i32_u(b+8)
	b5 = m.G1
	Fn217(m, b5+1881, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	b3 = m.G2
	bt = base.I64_extend_i32_u(b3+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt | base.I64_extend_i32_u(b+8)
	b4 = m.G1
	Fn217(m, b4+1881, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	b1 = m.G2
	bs = base.I64_extend_i32_u(b1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs | base.I64_extend_i32_u(b+8)
	b2 = m.G1
	Fn217(m, b2+1824, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if int64(uint64(c7)>>(uint(c8)%64))&1 == 0 {
		goto ac
	}
	if uint32(l6) <= uint32(I) {
		goto ad
	}
	C = I
ae:
	if uint32(l4) <= uint32(d+C) {
		goto af
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l5+C))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d+C))))
	if ca != cb {
		goto ag
	}
	aZ = C + 1
	if l6 != aZ {
		C = aZ
		goto ae
	}
ad:
	if uint32(A) <= uint32(n) {
		goto j
	}
	z = A
ah:
	if uint32(l6) <= uint32(z) {
		goto ai
	}
	a0 = d + z
	if uint32(l4) <= uint32(a0) {
		goto aj
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l5+z))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d+z))))
	if cc == cd {
		goto ak
	}
	al = aN
	J = K + d
k:
	if uint32(l4) < uint32(J+l6) {
		G = J
		goto b
	}
	H = al
	e = J
	l = ah
	B = ai
	goto A
ac:
	al = 0
	J = d + l6
	goto k
al:
	cw = m.G1
	cx = m.G0
	ba = 32
	t = cx - ba
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	cy = m.G2
	bz = base.I64_extend_i32_u(cy+ba) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bz | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bz | base.I64_extend_i32_u(t+12)
	cz = m.G1
	Fn217(m, cz+1375, t+16, cw+524748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cs = m.G1
	ct = m.G0
	a9 = 32
	s = ct - a9
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	cu = m.G2
	by = base.I64_extend_i32_u(cu+a9) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = by | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = by | base.I64_extend_i32_u(s+12)
	cv = m.G1
	Fn217(m, cv+1375, s+16, cs+524716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	a6 = I + d
	if uint32(a6) < uint32(l4) {
		goto am
	}
	a7 = a6
an:
	co = m.G1
	cp = m.G0
	a8 = 32
	r = cp - a8
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	cq = m.G2
	bx = base.I64_extend_i32_u(cq+a8) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bx | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bx | base.I64_extend_i32_u(r+12)
	cr = m.G1
	Fn217(m, cr+1375, r+16, co+524700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	al = a4
	J = a5 + d
	goto k
ag:
	a4 = 0
	a5 = C + (1 - A)
	goto l
j:
	if uint32(l6) <= uint32(n) {
		goto al
	}
	ak = d + n
	if uint32(l4) <= uint32(ak) {
		goto ao
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l5+n))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ak))))
	if ci != cj {
		a4 = aN
		a5 = K
		goto l
	}
	h = 1
	i = d
	goto a
ak:
	a2 = z + -1
	if uint32(n) < uint32(a2) {
		z = a2
		goto ah
	}
	goto j
aj:
	ce = m.G1
	cf = m.G0
	a1 = 32
	p = cf - a1
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a0
	cg = m.G2
	bv = base.I64_extend_i32_u(cg+a1) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bv | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bv | base.I64_extend_i32_u(p+12)
	ch = m.G1
	Fn217(m, ch+1375, p+16, ce+524732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ck = m.G1
	cl = m.G0
	a3 = 32
	q = cl - a3
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	cm = m.G2
	bw = base.I64_extend_i32_u(cm+a3) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bw | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bw | base.I64_extend_i32_u(q+12)
	cn = m.G1
	Fn217(m, cn+1375, q+16, ck+524764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a7 = l4
	goto an
ap:
	c3 = m.G1
	c4 = m.G0
	br = 32
	y = c4 - br
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	c5 = m.G2
	bF = base.I64_extend_i32_u(c5+br) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bF | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bF | base.I64_extend_i32_u(y+12)
	c6 = m.G1
	Fn217(m, c6+1375, y+16, c3+524604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(E) < 51 {
		goto aq
	}
	if !(uint32(E<<3+-8) <= uint32(u)) {
		bc = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = bc
		aq = bc
		g = f
		ar = u
		goto c
	}
aq:
	if uint32(l4) < uint32(f) {
		goto ar
	}
	bd = l4 - f
	m.T0[cB].(func(*base.Module, int32, int32, int32, int32))(m, j, aw, l3+f, bd)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if cD&1 == 0 {
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = E + 1
	if bf != 0 {
		goto at
	}
	am = -1
au:
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	bg = u + be
	if uint32(bg) < uint32(u) {
		goto av
	}
	an = bg
aw:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an
	ao = be + f
	if uint32(l4) < uint32(ao+l6) {
		G = ao
		goto b
	}
	aq = am
	g = ao
	ar = an
	goto c
ar:
	cE = m.G1
	R = cE + 524588
	cF = m.G0
	c = cF - 32
	m.G0 = c
	if uint32(l4) < uint32(f) {
		goto ax
	}
	if uint32(l4) < uint32(l4) {
		goto ay
	}
	cG = m.G2
	V = base.I64_extend_i32_u(cG+32) << 32
	if uint32(f) <= uint32(l4) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V | base.I64_extend_i32_u(c+8)
	cH = m.G1
	Fn217(m, cH+1206, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ap = E + 1
	if ap != 0 {
		goto aA
	}
	bh = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bh
	bi = u + bd
	if uint32(bi) < uint32(u) {
		goto aC
	}
	bj = bi
aD:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bj
	h = 0
	i = ap
	goto a
at:
	am = bf
	goto au
av:
	an = -1
	goto aw
aA:
	bh = ap
	goto aB
aC:
	bj = -1
	goto aD
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V | base.I64_extend_i32_u(c+8)
	cM = m.G1
	Fn217(m, cM+1881, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	cK = m.G2
	bB = base.I64_extend_i32_u(cK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB | base.I64_extend_i32_u(c+8)
	cL = m.G1
	Fn217(m, cL+1881, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	cI = m.G2
	bA = base.I64_extend_i32_u(cI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bA | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bA | base.I64_extend_i32_u(c+8)
	cJ = m.G1
	Fn217(m, cJ+1824, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto ap
m:
	if uint32(T+l6) <= uint32(l4) {
		E = aq
		f = T
		u = ar
		goto r
	}
	h = 0
	i = T
	goto a
d:
	T = bq + g
	goto m
aE:
	cZ = m.G1
	c0 = m.G0
	bp = 32
	x = c0 - bp
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	c1 = m.G2
	bE = base.I64_extend_i32_u(c1+bp) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bE | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bE | base.I64_extend_i32_u(x+12)
	c2 = m.G1
	Fn217(m, c2+1375, x+16, cZ+524636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = g + (1 - D) + F
	goto m
w:
	bm = D + g
	if uint32(bm) < uint32(l4) {
		goto aF
	}
	bn = bm
aG:
	cV = m.G1
	cW = m.G0
	bo = 32
	w = cW - bo
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bn
	cX = m.G2
	bD = base.I64_extend_i32_u(cX+bo) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bD | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bD | base.I64_extend_i32_u(w+12)
	cY = m.G1
	Fn217(m, cY+1375, w+16, cV+524620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cR = m.G1
	cS = m.G0
	bl = 32
	v = cS - bl
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = au
	cT = m.G2
	bC = base.I64_extend_i32_u(cT+bl) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bC | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bC | base.I64_extend_i32_u(v+12)
	cU = m.G1
	Fn217(m, cU+1375, v+16, cR+524652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bq = K
	goto d
z:
	S = at + -1
	if uint32(l6) <= uint32(D+bb) {
		goto aE
	}
	au = S + g
	if uint32(l4) <= uint32(au) {
		goto aH
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l5+S))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+au))))
	if cP == cQ {
		at = S
		goto y
	}
	goto aI
aF:
	bn = l4
	goto aG
}
func Fn2675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, k, Q, l, q, R, S, T, r, U, V, s, W, X, Y int32
	var Z, n, t, u, aa, ab, ac, ad, ae, v, w, f, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, x, at, au, av, aw, ax int32
	var y, z, A, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, d, B, C, j, e, aO, o, D, E, aP, aQ, aR int32
	var aS, aT, F, G, aU, aV, aW, aX, aY, aZ, a0, a1, H, a2, a3, a4 int32
	var a5, a6, I, J, K, h, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, i, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, c, L, p, N, by, bz, bA, bB, bC, O int32
	var bD, bE, bF, bG int64
	P = m.G0
	b = P - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+476492, q)
	a = m.M
	if k != 0 {
		goto h
	}
	p = r
f:
	N = 1
	if p&N != 0 {
		O = N
		goto i
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, bz, by+476493, 1)
	a = m.M
	O = bC
i:
	m.G0 = b + 48
	return O
h:
	if r != 0 {
		d = q
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if U&128 == 0 {
		goto j
	}
	V = m.G1
	s = 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+209068, s)
	a = m.M
	if Z != 0 {
		d = s
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bD
	n = m.G1
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n + 521948
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	u = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = Fn840(m, u, n+69220, 14)
	a = m.M
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ab)
	ad = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	ae = Fn302(m, b+40, n+460009, 3, b+36, ad+272)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if w != t {
		goto g
	}
	if v&1 != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if af&128 == 0 {
		goto k
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+208778, 1)
	a = m.M
	if ak == 0 {
		goto c
	}
d:
	d = 1
b:
	if k == 1 {
		p = d
		goto f
	}
	B = d
	C = k<<2 + -4
	j = l + 4
l:
	e = 1
	if B&e != 0 {
		c = e
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aO&128 == 0 {
		goto m
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bF
	o = m.G1
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o + 521948
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	E = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	aQ = Fn840(m, E, o+69220, 14)
	a = m.M
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aQ)
	aS = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	aT = Fn302(m, b+40, o+460009, 3, b+36, aS+272)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if G != D {
		goto n
	}
	if F&1 == 0 {
		goto o
	}
n:
	if G != 0 {
		c = e
		goto a
	}
	if F&1 == 0 {
		goto e
	}
	c = e
a:
	L = C + -4
	if L != 0 {
		B = c
		C = L
		j = j + 4
		goto l
	}
	p = c
	goto f
c:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, aJ+75299, 2)
	a = m.M
	d = aN
	goto b
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	x = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, aq, x+69220, 14)
	a = m.M
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	aw = m.G2
	ax = Fn302(m, b+20, x+460009, 3, b+4, aw+272)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	A = y | z
	if y != 1 {
		d = A
		goto b
	}
	if z&1 != 0 {
		d = A
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if ay&128 == 0 {
		goto p
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, az+208778, 1)
	a = m.M
	d = aD
	goto b
k:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+75474, 2)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto d
g:
	if w != 0 {
		goto d
	}
	if v&1 != 0 {
		goto d
	}
	goto c
p:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, aE+75474, 2)
	a = m.M
	d = aI
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(a6)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if bn&128 != 0 {
		goto r
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, bp, bo+75474, 2)
	a = m.M
	c = bs
	goto a
e:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, bj, bi+75299, 2)
	a = m.M
	c = bm
	goto a
o:
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if a7&128 != 0 {
		goto s
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, a9, a8+75474, 2)
	a = m.M
	if bc == 0 {
		goto e
	}
	c = e
	goto a
m:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+208740, 2)
	a = m.M
	if aY != 0 {
		c = e
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	H = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, aZ, H+69220, 14)
	a = m.M
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	a5 = m.G2
	a6 = Fn302(m, b+20, H+460009, 3, b+4, a5+272)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	K = I | J
	if I != 1 {
		c = K
		goto a
	}
	if J&1 == 0 {
		goto q
	}
	c = K
	goto a
s:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, be, bd+208778, 1)
	a = m.M
	if bh != 0 {
		c = e
		goto a
	}
	goto e
r:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, bu, bt+208778, 1)
	a = m.M
	c = bx
	goto a
}
func Fn2743(m *base.Module, l0 int32) {
	a := m.M
	var bP, e, j, ae, b, q, ax, g, ay, az, aA, k, l, aB, aC, af int32
	var ag, ah, aD, ai, aE, f, aF, Q, h, aG, aj, r, n, R, bQ, aH int32
	var aI, D, E, bR, bS, aJ, ak, U, al, aK, aL, aM, bT, aN, bU, bV int32
	var bW, bX, bY, F, bZ, b0, b1, aO, b2, s, b3, aP, aQ, G, H, b4 int32
	var b5, aR, am, V, an, aS, aT, aU, b6, aV, b7, b8, b9, ca, cb, aW int32
	var cc, aX, cd, ce, aY, aZ, I, J, cf, cg, a0, ao, W, ap, a1, a2 int32
	var a3, ch, a4, ci, cj, ck, cl, cm, a5, aq, a6, cn, o, a7, a8, co int32
	var a9, ba, ar, cp, S, cq, bb, cr, cs, bc, t, ct, cu, cv, cw, bd int32
	var u, cx, cy, as, be, cz, p, bf, bg, cA, cB, cC, cD, cE, bh, v int32
	var cF, cG, bi, cH, cI, cJ, K, L, bj, bk, T, bl, bm, bn, N, cK int32
	var i, cL, bo, O, at, cM, bp, X, au, av, cN, bq, cO, cP, br, w int32
	var cQ, cR, cS, cT, bs, x, cU, cV, cW, cX, bt, y, cY, cZ, z, P int32
	var Y, bu, aw, c0, bv, c1, Z, c2, c, c3, c4, c5, c6, c7, c8, c9 int32
	var aa, da, ab, db, d, dc, dd, de, df, dg, dh, di, dj, dk, bw, A int32
	var dl, dm, bx, dn, do, by, B, dp, dq, dr, ds, bz, C, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var bA, bB, bC, bD, bE, bF, bG, bH, ac, bI, bJ, ad, bK, bL, bM, bN int64
	var bO int64
	bP = m.G0
	e = bP - 48
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if uint32(ae) <= uint32(j) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 3 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if 1073741823 < uint32(b) {
		goto a
	}
	q = b << 2
	if 2147483645 <= uint32(q) {
		goto a
	}
	if q != 0 {
		goto h
	}
	g = 4
	ay = 0
i:
	if b == 0 {
		goto b
	}
	az = 7
	aA = b & az
	if uint32(b+-1) < uint32(az) {
		ag = 0
		goto j
	}
	k = 0
	l = g
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l+28))) = k + 7
	*(*int32)(unsafe.Add(a, uint32(l+24))) = k + 6
	*(*int32)(unsafe.Add(a, uint32(l+20))) = k + 5
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(l+16))) = k + aB
	*(*int32)(unsafe.Add(a, uint32(l+12))) = k + 3
	aC = 8
	*(*int32)(unsafe.Add(a, uint32(l+aC))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(l+aB))) = k + 1
	af = k + aC
	if af != b&1073741816 {
		k = af
		l = l + 32
		goto k
	}
	if aA == 0 {
		goto b
	}
	ag = af
j:
	ah = ag
	aD = aA
	ai = g + ag<<2
l:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	aE = aD + -1
	if aE != 0 {
		ah = ah + 1
		aD = aE
		ai = ai + 4
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	f = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aF = 4
	Q = aF
	h = aF
m:
	if uint32(b) < uint32(Q) {
		goto n
	}
	aG = b
o:
	aj = f + 8 + Q*20
	r = Q
p:
	if aG != r {
		goto q
	}
	n = h + -1
	if n != 3 {
		goto r
	}
	R = h + -2
	bQ = m.G0
	aH = bQ - 32
	m.G0 = aH
	if j == R {
		goto s
	}
	if uint32(b) <= uint32(j) {
		goto t
	}
	if uint32(b) <= uint32(R) {
		goto u
	}
	aI = 20
	D = f + j*aI
	dv = *(*int64)(unsafe.Add(a, uint32(D)))
	E = f + R*aI
	bR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dw = *(*int64)(unsafe.Add(a, uint32(E)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dw
	bS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bR
	*(*int64)(unsafe.Add(a, uint32(E))) = dv
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bS
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = int32(uint32(j) >> (uint(aJ) % 32))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(U) <= uint32(ak) {
		goto v
	}
	al = int32(uint32(R) >> (uint(aJ) % 32))
	if uint32(U) <= uint32(al) {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = 2
	aM = aK + ak<<(uint(aL)%32)
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aK + al<<(uint(aL)%32)
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU
	*(*int32)(unsafe.Add(a, uint32(aN))) = bT
s:
	m.G0 = aH + 32
	aW = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+780)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = h + -3
	if uint32(b) <= uint32(n) {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f+n*20)+8))
	if cc == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = n
z:
	if q != 0 {
		goto A
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bi
	cH = m.Env.Posix_memalign(m, e+16, int32(4), bi)
	a = m.M
	if cH != 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = cI
B:
	if K == 0 {
		goto c
	}
	if q == 0 {
		goto C
	}
	base.MemoryCopy(m, K, g, q)
C:
	L = 0
D:
	if L == b {
		goto E
	}
	bj = L << 2
	bk = *(*int32)(unsafe.Add(a, uint32(K+bj)))
	if L == bk {
		goto F
	}
	T = bk
G:
	if uint32(b) <= uint32(T) {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K+T<<2)))
	if L != bl {
		T = bl
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g+bj))) = T
F:
	bm = L + 1
	if bm != b {
		L = bm
		goto D
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+763)))
	N = bn + 1
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	O = f
I:
	at = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(b) <= uint32(at) {
		goto J
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g+at<<2)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cM
	bp = *(*int32)(unsafe.Add(a, uint32(O)))
	if bp == 0 {
		goto d
	}
	X = bp
K:
	if uint32(bo) <= uint32(X) {
		goto L
	}
	au = cL + X*9
	av = *(*int32)(unsafe.Add(a, uint32(au)+1))
	if uint32(b) <= uint32(av) {
		goto M
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g+av<<2)))
	*(*int32)(unsafe.Add(a, uint32(au)+1)) = cN
	bq = *(*int32)(unsafe.Add(a, uint32(au)+5))
	if bq == 0 {
		goto d
	}
	X = bq
	goto K
y:
	cD = m.G1
	cE = m.G0
	bh = 32
	v = cE - bh
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	cF = m.G2
	bE = base.I64_extend_i32_u(cF+bh) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bE | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bE | base.I64_extend_i32_u(v+12)
	cG = m.G1
	Fn217(m, cG+1375, v+16, cD+520488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cB = m.G1
	cC = m.G1
	Fn296(m, cC+76355, 43, cB+520504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(s)
	as = m.G1
	be = 16
	cz = m.G0
	p = cz - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 475994
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = as + 520456
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e + be
	bf = m.G2
	bD = 32
	bg = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(bf+28)<<(uint(bD)%64) | base.I64_extend_i32_u(p+bg)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(bf+bg)<<(uint(bD)%64) | base.I64_extend_i32_u(p)
	cA = m.G1
	Fn217(m, cA+3518, p+be, as+520520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cv = m.G1
	cw = m.G0
	bd = 32
	u = cw - bd
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	cx = m.G2
	bC = base.I64_extend_i32_u(cx+bd) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bC | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bC | base.I64_extend_i32_u(u+12)
	cy = m.G1
	Fn217(m, cy+1375, u+16, cv+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cr = m.G1
	cs = m.G0
	bc = 32
	t = cs - bc
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 3
	ct = m.G2
	bB = base.I64_extend_i32_u(ct+bc) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bB | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bB | base.I64_extend_i32_u(t+12)
	cu = m.G1
	Fn217(m, cu+1375, t+16, cr+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G1
	cp = m.G0
	S = cp - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ar + 68888
	cq = m.G1
	bb = cq + 521820
	Fn784(m, 0, S+8, bb, S+12, bb, ar+68892, 83, ar+520552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn194(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ba = m.G1
	Fn217(m, ba+202154, 35, ba+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G1
	Fn217(m, a9+68839, 95, a9+520472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.Env.Malloc(m, q)
	a = m.M
	if ax == 0 {
		goto R
	}
	g = ax
	ay = b
	goto i
S:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483647
	aq = m.G1
	a6 = 16
	cn = m.G0
	o = cn - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 475994
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aq + 520456
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e + a6
	a7 = m.G2
	bA = 32
	a8 = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(a7+28)<<(uint(bA)%64) | base.I64_extend_i32_u(o+a8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(a7+a8)<<(uint(bA)%64) | base.I64_extend_i32_u(o)
	co = m.G1
	Fn217(m, co+3518, o+a6, aq+520536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aG = Q
	goto o
T:
	ce = m.G0
	aY = ce - 32
	m.G0 = aY
	if r == h {
		goto U
	}
	if uint32(b) <= uint32(r) {
		goto V
	}
	if uint32(b) <= uint32(h) {
		goto W
	}
	aZ = 20
	I = f + r*aZ
	dH = *(*int64)(unsafe.Add(a, uint32(I)))
	J = f + h*aZ
	cf = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dI = *(*int64)(unsafe.Add(a, uint32(J)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dI
	cg = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(J))) = dH
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cg
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = int32(uint32(r) >> (uint(a0) % 32))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(W) <= uint32(ao) {
		goto X
	}
	ap = int32(uint32(h) >> (uint(a0) % 32))
	if uint32(W) <= uint32(ap) {
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = 2
	a3 = a1 + ao<<(uint(a2)%32)
	ch = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = a1 + ap<<(uint(a2)%32)
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ci
	*(*int32)(unsafe.Add(a, uint32(a4))) = ch
U:
	m.G0 = aY + 32
	a5 = h + 1
	if a5 != 2147483647 {
		Q = aX
		h = a5
		goto m
	}
	goto S
q:
	aX = r + 1
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cd == 0 {
		aj = aj + 20
		r = aX
		goto p
	}
	goto T
r:
	if uint32(b) < 4 {
		goto Q
	}
	if uint32(b) <= uint32(n) {
		goto P
	}
	F = f + n*20
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dz = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(f)+60))
	dB = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(f)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = dz
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bZ
	*(*int64)(unsafe.Add(a, uint32(F))) = dA
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = g + n<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(aO))) = b1
	s = h + -2
	if 2147483646 < uint32(s) {
		goto O
	}
	b3 = m.G0
	aP = b3 - 32
	m.G0 = aP
	if j == s {
		goto Z
	}
	if uint32(b) <= uint32(j) {
		goto aa
	}
	if uint32(b) <= uint32(s) {
		goto ab
	}
	aQ = 20
	G = f + j*aQ
	dD = *(*int64)(unsafe.Add(a, uint32(G)))
	H = f + s*aQ
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dE = *(*int64)(unsafe.Add(a, uint32(H)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = dE
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = b4
	*(*int64)(unsafe.Add(a, uint32(H))) = dD
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = b5
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = int32(uint32(j) >> (uint(aR) % 32))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(V) <= uint32(am) {
		goto ac
	}
	an = int32(uint32(s) >> (uint(aR) % 32))
	if uint32(V) <= uint32(an) {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = 2
	aU = aS + am<<(uint(aT)%32)
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aS + an<<(uint(aT)%32)
	b7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7
	*(*int32)(unsafe.Add(a, uint32(aV))) = b6
Z:
	m.G0 = aP + 32
	if uint32(h) < 3 {
		goto N
	}
	aW = s
	goto x
w:
	bY = m.G1
	Fn234(m, al, U, bY+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bX = m.G1
	Fn234(m, ak, U, bX+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bW = m.G1
	Fn234(m, R, b, bW+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bV = m.G1
	Fn234(m, j, b, bV+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cb = m.G1
	Fn234(m, an, V, cb+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ca = m.G1
	Fn234(m, am, V, ca+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	b9 = m.G1
	Fn234(m, s, b, b9+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b8 = m.G1
	Fn234(m, j, b, b8+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cm = m.G1
	Fn234(m, ap, W, cm+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cl = m.G1
	Fn234(m, ao, W, cl+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ck = m.G1
	Fn234(m, h, b, ck+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cj = m.G1
	Fn234(m, r, b, cj+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn194(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cJ = m.Env.Malloc(m, q)
	a = m.M
	K = cJ
	goto B
E:
	dr = m.G1
	ds = m.G0
	bz = 32
	C = ds - bz
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b
	dt = m.G2
	bO = base.I64_extend_i32_u(dt+bz) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bO | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bO | base.I64_extend_i32_u(C+12)
	du = m.G1
	Fn217(m, du+1375, C+16, dr+518660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dn = m.G1
	do = m.G0
	by = 32
	B = do - by
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = T
	dp = m.G2
	bN = base.I64_extend_i32_u(dp+by) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bN | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bN | base.I64_extend_i32_u(B+12)
	dq = m.G1
	Fn217(m, dq+1375, B+16, dn+518676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.Env.Free(m, K)
	a = m.M
	m.Env.Free(m, g)
	a = m.M
	m.G0 = e + 48
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if z == 0 {
		goto e
	}
	if uint32(i) < uint32(z) {
		goto af
	}
	P = i - z
	if uint32(P) <= uint32(bn) {
		goto ag
	}
	Y = cK + z<<2
	bu = N << 2
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(b) <= uint32(aw) {
		goto ai
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+aw<<2)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	bv = bu + -4
	if bv == 0 {
		goto e
	}
	Y = Y + 4
	bu = bv
	goto ah
M:
	cW = m.G1
	cX = m.G0
	bt = 32
	y = cX - bt
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = av
	cY = m.G2
	bH = base.I64_extend_i32_u(cY+bt) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bH | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bH | base.I64_extend_i32_u(y+12)
	cZ = m.G1
	Fn217(m, cZ+1375, y+16, cW+518964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cS = m.G1
	cT = m.G0
	bs = 32
	x = cT - bs
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	cU = m.G2
	bG = base.I64_extend_i32_u(cU+bs) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bG | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bG | base.I64_extend_i32_u(x+12)
	cV = m.G1
	Fn217(m, cV+1375, x+16, cS+518964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cO = m.G1
	cP = m.G0
	br = 32
	w = cP - br
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = X
	cQ = m.G2
	bF = base.I64_extend_i32_u(cQ+br) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bF | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bF | base.I64_extend_i32_u(w+12)
	cR = m.G1
	Fn217(m, cR+1375, w+16, cO+518836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = O + 20
	if bx != f+b*20 {
		O = bx
		goto I
	}
	goto ae
ai:
	dj = m.G1
	dk = m.G0
	bw = 32
	A = dk - bw
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aw
	dl = m.G2
	bM = base.I64_extend_i32_u(dl+bw) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bM | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bM | base.I64_extend_i32_u(A+12)
	dm = m.G1
	Fn217(m, dm+1375, A+16, dj+518964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aa = 0
	da = m.G1
	ab = da + 518804
	db = m.G0
	d = db - 32
	m.G0 = d
	if uint32(P) < uint32(aa) {
		goto aj
	}
	if uint32(P) < uint32(N) {
		goto ak
	}
	dc = m.G2
	ad = base.I64_extend_i32_u(dc+32) << 32
	if uint32(aa) <= uint32(N) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad | base.I64_extend_i32_u(d+8)
	dd = m.G1
	Fn217(m, dd+1206, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	c1 = m.G1
	Z = c1 + 518820
	c2 = m.G0
	c = c2 - 32
	m.G0 = c
	if uint32(i) < uint32(z) {
		goto am
	}
	if uint32(i) < uint32(i) {
		goto an
	}
	c3 = m.G2
	ac = base.I64_extend_i32_u(c3+32) << 32
	if uint32(z) <= uint32(i) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	c4 = m.G1
	Fn217(m, c4+1206, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	c9 = m.G1
	Fn217(m, c9+1881, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	c7 = m.G2
	bJ = base.I64_extend_i32_u(c7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bJ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ | base.I64_extend_i32_u(c+8)
	c8 = m.G1
	Fn217(m, c8+1881, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	c5 = m.G2
	bI = base.I64_extend_i32_u(c5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bI | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bI | base.I64_extend_i32_u(c+8)
	c6 = m.G1
	Fn217(m, c6+1824, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad | base.I64_extend_i32_u(d+8)
	di = m.G1
	Fn217(m, di+1881, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	dg = m.G2
	bL = base.I64_extend_i32_u(dg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bL | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL | base.I64_extend_i32_u(d+8)
	dh = m.G1
	Fn217(m, dh+1881, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	de = m.G2
	bK = base.I64_extend_i32_u(de+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bK | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bK | base.I64_extend_i32_u(d+8)
	df = m.G1
	Fn217(m, df+1824, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bt, b, K, ak, al, L, bu, N, bv, am, bw, c, bx, an, ao, by int32
	var ap, aq, bz, ar, as, bA, at, au, av, aw, ax, ay, az, aA, bB, n int32
	var aB, aC, aD, bC, o, aE, aF, bD, aG, aH, bE, bF, aI, f, bG, bH int32
	var t, p, aJ, u, q, O, aK, aL, aM, aN, aO, v, aP, aQ, aR, aS int32
	var aT, bI, bJ, bK, aU, aV, aW, aX, aY, aZ, a0, a1, bL, bM, a2, g int32
	var bN, bO, P, Q, R, S int32
	var i, T, U, B, V, r, a3, a4, a5, a6, W, s, a7, a8, d, X int64
	var bP, Y, a9, bQ, ba, bb, bc, bd, bR, be, Z, w, bf, aa, ab, ac int64
	var C, ad, j, bg, bh, D, ae, bi, E, x, h, bj, bk, F, y, G int64
	var H, z, bl, bm, e, bn, I, af, bo, J, ag, ah, A, bp, bq, ai int64
	var k, br, aj, l, bs int64
	_, _, _, _ = bx, by, bz, bD
	bt = m.G0
	b = bt - 80
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto m
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if U == 0 {
		goto n
	}
	B = U + i
	if uint64(B) < uint64(U) {
		goto o
	}
	if uint64(i) < uint64(T) {
		goto p
	}
	if 2305843009213693952 <= uint64(B) {
		goto q
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(K)
	V = i - T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	r = base.I64_clz(B)
	a3 = V << (uint(r) % 64)
	a4 = int64(uint64(a3) >> (uint(r) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	if a4 != V {
		goto r
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	a5 = i << (uint(r) % 64)
	a6 = int64(uint64(a5) >> (uint(r) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	if a6 != i {
		goto s
	}
	ak = K - base.I32_wrap_i64(r)
	al = 80
	L = base.I32_div_s(base.I32_extend16_s(-96-ak)*al+86960, int32(2126))
	if uint32(al) < uint32(L) {
		goto t
	}
	bu = m.G1
	N = bu + 84192 + L<<4
	W = *(*int64)(unsafe.Add(a, uint32(N)))
	s = 0
	m.Env.X__multi3(m, b+32, W, s, B<<(uint(r)%64), s)
	a = m.M
	m.Env.X__multi3(m, b+16, W, s, a3, s)
	a = m.M
	m.Env.X__multi3(m, b, W, s, a5, s)
	a = m.M
	a7 = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(N)+8)))
	am = 0 - (ak + bv)
	a8 = base.I64_extend_i32_u(am)
	d = a7 << (uint(a8) % 64)
	X = d + -1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(N)+10)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Y = 63
	a9 = bP >> (uint(Y) % 64)
	bQ = *(*int64)(unsafe.Add(a, uint32(b)))
	ba = int64(uint64(bQ) >> (uint(Y) % 64))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	be = int64(uint64(bR) >> (uint(Y) % 64))
	Z = bd + be
	w = Z + a7
	c = base.I32_wrap_i64(int64(uint64(w) >> (uint(a8) % 64)))
	if uint32(c) < 10000 {
		goto u
	}
	if uint32(c) < 1000000 {
		goto v
	}
	if uint32(c) < 100000000 {
		goto w
	}
	bx = base.B2i32(uint32(c) < 1000000000)
	if uint32(c) < 1000000000 {
		goto x
	}
	an = 9
y:
	if uint32(c) < 1000000000 {
		goto z
	}
	ao = 1000000000
A:
	t = ao
	p = an
a:
	aa = w & X
	ab = base.I64_extend_i32_u(am & 63)
	ac = ba + bb
	aJ = p - bw + 1
	C = a9 - bc + w + 1
	u = 0
	q = t
	O = c
B:
	aK = l2 + u
	aL = base.I32_div_u_s(O, q)
	aM = aL + 48
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aM)
	aN = u + 1
	aO = O - aL*q
	ad = base.I64_extend_i32_u(aO) << (uint(ab) % 64)
	j = ad + aa
	if uint64(j) < uint64(C) {
		goto C
	}
	if p != u {
		goto D
	}
	v = u
	bg = aa
	bh = C & X
	D = 1
E:
	if v == 16 {
		goto F
	}
	aP = 1
	ae = 10
	bi = bg * ae
	aQ = base.I32_wrap_i64(int64(uint64(bi)>>(uint(ab)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+v+aP))) = uint8(aQ)
	E = D * ae
	aR = v + aP
	x = bh * ae
	h = bi & X
	if uint64(x) <= uint64(h) {
		v = aR
		bg = h
		bh = x
		D = E
		goto E
	}
	bj = x - h
	aS = base.B2i32(uint64(bj) < uint64(d))
	bk = E * (w - ac)
	F = bk + E
	y = bk - E
	if uint64(y) <= uint64(h) {
		aj = h
		R = aS
		goto g
	}
	if uint64(d) <= uint64(bj) {
		goto G
	}
	aj = h
	R = aS
g:
	l = aj
	S = R
h:
	if uint64(F) <= uint64(l) {
		goto c
	}
	if S != 0 {
		goto c
	}
	bs = l + d
	if uint64(bs) < uint64(F) {
		goto H
	}
	if uint64(F-l) < uint64(bs-F) {
		goto c
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 80
	return
t:
	bE = m.G1
	bF = m.G0
	aI = 32
	f = bF - aI
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	bG = m.G2
	bf = base.I64_extend_i32_u(bG+aI) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bf | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bf | base.I64_extend_i32_u(f+12)
	bH = m.G1
	Fn217(m, bH+1375, f+16, bE+522448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bD = base.B2i32(uint32(c) < 100000)
	if uint32(c) < 100000 {
		goto I
	}
	aG = 5
J:
	if uint32(c) < 100000 {
		goto K
	}
	aH = 100000
L:
	t = aH
	p = aG
	goto a
s:
	aD = 0
	bC = m.G0
	o = bC - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 72
	aE = m.G1
	aF = aE + 521836
	Fn784(m, aD, o+8, aF, o+12, aF, aD, o, aE+521916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aA = 0
	bB = m.G0
	n = bB - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 72
	aB = m.G1
	aC = aB + 521836
	Fn784(m, aA, n+8, aC, n+12, aC, aA, n, aB+521916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	az = m.G1
	Fn217(m, az+85573, 91, az+522544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ay = m.G1
	Fn217(m, ay+85618, 111, ay+522592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ax = m.G1
	Fn217(m, ax+85673, 109, ax+522608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = m.G1
	Fn217(m, aw+85545, 57, aw+522528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	av = m.G1
	Fn217(m, av+85516, 59, av+522512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	au = m.G1
	Fn217(m, au+85488, 57, au+522496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if uint32(c) < 100 {
		goto M
	}
	bz = base.B2i32(uint32(c) < 1000)
	if uint32(c) < 1000 {
		goto N
	}
	ar = 3
O:
	if uint32(c) < 1000 {
		goto P
	}
	as = 1000
Q:
	t = as
	p = ar
	goto a
w:
	by = base.B2i32(uint32(c) < 10000000)
	if uint32(c) < 10000000 {
		goto R
	}
	ap = 7
S:
	if uint32(c) < 10000000 {
		goto T
	}
	aq = 10000000
U:
	t = aq
	p = ap
	goto a
x:
	an = 8
	goto y
z:
	ao = 100000000
	goto A
R:
	ap = 6
	goto S
T:
	aq = 1000000
	goto U
M:
	bA = base.B2i32(9 < uint32(c))
	if 9 < uint32(c) {
		goto V
	}
	at = 1
W:
	t = at
	p = bA
	goto a
N:
	ar = 2
	goto O
P:
	as = 100
	goto Q
V:
	at = 10
	goto W
I:
	aG = 4
	goto J
K:
	aH = 10000
	goto L
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	goto b
d:
	if uint64(I) <= uint64(k) {
		goto e
	}
	if Q != 0 {
		goto e
	}
	br = k + e
	if uint64(br) < uint64(I) {
		goto X
	}
	if uint64(I-k) < uint64(br-I) {
		goto e
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	Q = P
	k = ai
	goto d
F:
	a1 = 17
	bL = m.G1
	bM = m.G0
	a2 = 32
	g = bM - a2
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a1
	bN = m.G2
	bq = base.I64_extend_i32_u(bN+a2) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bq | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bq | base.I64_extend_i32_u(g+12)
	bO = m.G1
	Fn217(m, bO+1375, g+16, bL+522576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bm = C - j
	e = base.I64_extend_i32_u(q) << (uint(ab) % 64)
	aX = base.B2i32(uint64(bm) < uint64(e))
	bn = w - ac
	I = bn + 1
	af = bn + -1
	if uint64(af) <= uint64(j) {
		P = aX
		ai = j
		goto f
	}
	if uint64(bm) < uint64(e) {
		P = aX
		ai = j
		goto f
	}
	bo = aa + e
	J = 0
	ag = j
	ah = bo + ba + bb - be - bd + ad
	aY = aM
Y:
	A = ag + e
	if uint64(A) < uint64(af) {
		goto j
	}
	if uint64(ah) <= uint64(Z-ac-j+J) {
		goto j
	}
	P = 0
	ai = ag
	goto f
G:
	G = h
	H = 0 - h
	aU = aQ
Z:
	z = G + d
	if uint64(z) < uint64(y) {
		goto k
	}
	if uint64(d-y+G) <= uint64(y+H) {
		goto k
	}
	aj = G
	R = 0
	goto g
aa:
	bJ = m.G1
	bK = m.G1
	Fn217(m, bK+203691, 51, bJ+522560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aT = 10
	bI = base.I32_div_u_s(q, aT)
	if base.B2i32(uint32(q) < uint32(aT)) == 0 {
		u = aN
		q = bI
		O = aO
		goto B
	}
	goto aa
k:
	aV = aU + -1
	*(*uint8)(unsafe.Add(a, uint32(l2+aR))) = uint8(aV)
	bl = x - d + H
	aW = base.B2i32(uint64(bl) < uint64(d))
	if uint64(y) <= uint64(z) {
		l = z
		S = aW
		goto h
	}
	if uint64(bl) < uint64(d) {
		l = z
		S = aW
		goto h
	}
	G = z
	H = H - d
	aU = aV
	goto Z
j:
	aZ = aY + -1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aZ)
	bp = Z + a9 - bc - (bo + ad) + 2 + J
	a0 = base.B2i32(uint64(bp) < uint64(e))
	if uint64(af) <= uint64(A) {
		Q = a0
		k = A
		goto d
	}
	if uint64(bp) < uint64(e) {
		Q = a0
		k = A
		goto d
	}
	J = J - e
	ag = A
	ah = ah + e
	aY = aZ
	goto Y
e:
	if uint64(k) < 2 {
		goto ab
	}
	if uint64(k) <= uint64(C+-4) {
		goto ac
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ac:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	goto i
c:
	if uint64(l) < uint64(D*20) {
		goto ad
	}
	if uint64(l) <= uint64(x+D*-40) {
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ae:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 2
	goto i
}
func Fn3135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, w, e, l, ai, aj, K, ak, p, cu, al, am, an, q, ao, L int32
	var N, x, ap, aq, cv, g, cw, f, r, ar, cx, t, as, O, P, at int32
	var au, av, aw, Q, R, ax, ay, az, cy, cz, cA, aA, b, aB, aC, cB int32
	var aD, S, T, aE, U, aF, aG, cC, y, aH, z, aI, aJ, cD, aK, aL int32
	var aM, d, aN, V, W, aO, X, aP, aQ, aR, aS, aT, h, aU, Y, cE int32
	var aV, i, aW, cF, cG, cH, aX, c, aY, aZ, cI, Z, u, a0, aa, ab int32
	var a1, a2, cJ, v, a3, cK, a4, a5, ac, A, cL, cM, cN, a6, cO, cP int32
	var a7, cQ, a8, a9, cR, ba, bb, bc, cS, j, cT, bd, cU, k, cV int32
	var be, cW, ad, ae, af, cX, bf, bg, B, bh, cY, bi, cZ, c0, c1, c2 int64
	var bj, bk, C, bl, bm, D, bn, n, bo, bp, E, bq, br, bs, bt, F int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, c3, bM, c4, bN, bO, c5, c6, bP, bQ, bR, bS, bT, bU, bV int64
	var c7, ag, ah, bW, c8, bX, c9, da, db, dc, bY, bZ, G, b0, b1, H int64
	var b2, o, b3, b4, I, b5, b6, b7, b8, J, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, dd, cr, de, cs int64
	var ct, df, dg int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = s + 1
	if w == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = e + 1
	ai = int32(uint32(l) >> 3)
	aj = ai * 7
	if uint32(e) < 8 {
		goto f
	}
	K = aj
g:
	if uint32(w) <= uint32(int32(uint32(K)>>1)) {
		goto h
	}
	ak = K + 1
	if uint32(ak) < uint32(w) {
		goto i
	}
	p = ak
j:
	if uint32(p) < 15 {
		goto k
	}
	if 536870911 < uint32(p) {
		goto l
	}
	cu = base.I32_div_u_s(p<<3, int32(7))
	q = int32(1) << (uint(32-base.I32_clz(cu+-1)) % 32)
m:
	be = base.I64_extend_i32_u(q) * 12
	if base.I32_wrap_i64(int64(uint64(be)>>32)) != 0 {
		goto a
	}
	ao = base.I32_wrap_i64(be)
	if 4294967288 < uint32(ao) {
		goto a
	}
	L = (ao + 4) & -8
	N = q + 8
	x = L + N
	if uint32(x) < uint32(L) {
		goto a
	}
	if 2147483640 < uint32(x) {
		goto a
	}
	ap = m.Env.Malloc(m, x)
	a = m.M
	if ap != 0 {
		goto n
	}
	Fn2748(m, x, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bd = m.G1
	cU = m.G0
	k = cU - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bd + 86859
	cV = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bd + 523016
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G1
	cS = m.G0
	j = cS - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bc + 86859
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bc + 523016
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return -1
h:
	if l != 0 {
		goto o
	}
	bb = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb - s
	goto b
f:
	K = e
	goto g
n:
	f = ap + L
	if N == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(255), N)
q:
	r = q + -1
	if uint32(q) < 9 {
		goto r
	}
	ar = int32(uint32(q)>>3) * 7
s:
	if s != 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = cx
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar - s
	if e == 0 {
		goto b
	}
	aM = (e*12 + 19) & -8
	if e+aM == -9 {
		goto b
	}
	m.Env.Free(m, aL-aM)
	a = m.M
	return -1
l:
	aq = m.G1
	cv = m.G0
	g = cv - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq + 86859
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aq + 523016
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = 4
	am = 8
	if uint32(p) < uint32(al) {
		goto v
	}
	an = p&am + am
w:
	q = an
	goto m
i:
	p = w
	goto j
v:
	an = al
	goto w
r:
	ar = r
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int64)(unsafe.Add(a, uint32(t)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = s
	O = 0
	P = t
	af = (cW ^ -1) & -9187201950435737472
x:
	if af != 0 {
		R = O
		ax = P
		B = af
		goto y
	}
	at = O
	au = P
z:
	av = 8
	aw = at + av
	Q = au + av
	cX = *(*int64)(unsafe.Add(a, uint32(Q)))
	bf = -9187201950435737472
	bg = cX & bf
	if bg == bf {
		at = aw
		au = Q
		goto z
	}
	R = aw
	ax = Q
	B = bg ^ -9187201950435737472
y:
	ay = int32(uint32(base.I32_wrap_i64(base.I64_ctz(B)))>>3) + R
	az = t + (0-ay)*12
	cy = *(*int32)(unsafe.Add(a, uint32(az+-12)))
	cz = *(*int32)(unsafe.Add(a, uint32(az+-8)))
	bh = 0
	cA = m.G0
	aA = 80
	b = cA - aA
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae ^ 8317987319222330741
	aB = 8
	aC = b + aB
	Fn1342(m, aC, cy+aB, cz)
	a = m.M
	cB = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(cB)
	Fn1342(m, aC, b+79, 1)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + aA
	bj = c0 | cZ<<56
	bk = c1 ^ bj
	C = 16
	bl = bk + c2
	bm = base.I64_rotl(bk, C) ^ bl
	D = 21
	bn = bi + cY
	n = 32
	bo = bm + base.I64_rotl(bn, n)
	bp = base.I64_rotl(bm, D) ^ bo
	E = 13
	bq = base.I64_rotl(bi, E) ^ bn
	br = bl + bq
	bs = bp + (base.I64_rotl(br, n) ^ 255)
	bt = base.I64_rotl(bp, C) ^ bs
	F = 17
	bu = br ^ base.I64_rotl(bq, F)
	bv = bo ^ bj + bu
	bw = bt + base.I64_rotl(bv, n)
	bx = base.I64_rotl(bt, D) ^ bw
	by = bv ^ base.I64_rotl(bu, E)
	bz = by + bs
	bA = bx + base.I64_rotl(bz, n)
	bB = base.I64_rotl(bx, C) ^ bA
	bC = bz ^ base.I64_rotl(by, F)
	bD = bC + bw
	bE = bB + base.I64_rotl(bD, n)
	bF = base.I64_rotl(bB, D) ^ bE
	bG = base.I64_rotl(bC, E) ^ bD
	bH = bG + bA
	bI = bF + base.I64_rotl(bH, n)
	bJ = base.I64_rotl(bG, F) ^ bH
	bK = base.I64_rotl(bJ, E) ^ (bJ + bE)
	bL = bK + bI
	aD = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bF, C)^bI, D) ^ base.I64_rotl(bK, F) ^ base.I64_rotl(bL, n) ^ bL)
	S = r & aD
	c3 = *(*int64)(unsafe.Add(a, uint32(f+S)))
	bM = c3 & -9187201950435737472
	if bM != 0 {
		aF = S
		bO = bM
		goto A
	}
	T = 8
	aE = S
B:
	U = (aE + T) & r
	c4 = *(*int64)(unsafe.Add(a, uint32(f+U)))
	bN = c4 & -9187201950435737472
	if bN == 0 {
		T = T + 8
		aE = U
		goto B
	}
	aF = U
	bO = bN
A:
	aG = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bO)))>>3) + aF) & r
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f+aG))))
	if cC < 0 {
		y = aG
		goto C
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(f)))
	y = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c5&-9187201950435737472))) >> 3)
C:
	aH = int32(uint32(aD) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f+(y+-8)&r+8))) = uint8(aH)
	z = -12
	aI = f + y*z + z
	aJ = t + ay*z + z
	cD = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cD
	c6 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = c6
	aK = as + -1
	if aK != 0 {
		as = aK
		O = R
		P = ax
		af = (B + -1) & B
		goto x
	}
	aL = t
	goto u
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = 0
	V = ai + base.B2i32(l&7 != aN)
	if V == 1 {
		aS = aN
		goto D
	}
	W = 0
	aO = V & 1073741822
E:
	X = d + W
	bP = *(*int64)(unsafe.Add(a, uint32(X)))
	bQ = -1
	bR = 7
	bS = 72340172838076673
	bT = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(X))) = int64(uint64(bP^bQ)>>(uint(bR)%64))&bS + (bP | bT)
	aP = X + 8
	bU = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = int64(uint64(bU^bQ)>>(uint(bR)%64))&bS + (bU | bT)
	aQ = W + 16
	aR = aO + -2
	if aR != 0 {
		W = aQ
		aO = aR
		goto E
	}
	if V&1 == 0 {
		goto F
	}
	aS = aQ
D:
	aT = d + aS
	bV = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = int64(uint64(bV^-1)>>7)&72340172838076673 + (bV | 9187201950435737471)
F:
	if uint32(l) < 8 {
		goto G
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+l))) = c7
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 0
H:
	aU = h + 1
	Y = d + h
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cE != 128 {
		goto c
	}
	aV = -12
	i = d + aU*aV
	aW = d + (0-h)*12
I:
	cF = *(*int32)(unsafe.Add(a, uint32(aW+aV)))
	cG = *(*int32)(unsafe.Add(a, uint32(aW+-8)))
	bW = 0
	cH = m.G0
	aX = 80
	c = cH - aX
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah ^ 8317987319222330741
	aY = 8
	aZ = c + aY
	Fn1342(m, aZ, cF+aY, cG)
	a = m.M
	cI = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cI)
	Fn1342(m, aZ, c+79, 1)
	a = m.M
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	da = *(*int64)(unsafe.Add(a, uint32(c)+56))
	db = *(*int64)(unsafe.Add(a, uint32(c)+32))
	dc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aX
	bY = da | c9<<56
	bZ = db ^ bY
	G = 16
	b0 = bZ + dc
	b1 = base.I64_rotl(bZ, G) ^ b0
	H = 21
	b2 = bX + c8
	o = 32
	b3 = b1 + base.I64_rotl(b2, o)
	b4 = base.I64_rotl(b1, H) ^ b3
	I = 13
	b5 = base.I64_rotl(bX, I) ^ b2
	b6 = b0 + b5
	b7 = b4 + (base.I64_rotl(b6, o) ^ 255)
	b8 = base.I64_rotl(b4, G) ^ b7
	J = 17
	b9 = b6 ^ base.I64_rotl(b5, J)
	ca = b3 ^ bY + b9
	cb = b8 + base.I64_rotl(ca, o)
	cc = base.I64_rotl(b8, H) ^ cb
	cd = ca ^ base.I64_rotl(b9, I)
	ce = cd + b7
	cf = cc + base.I64_rotl(ce, o)
	cg = base.I64_rotl(cc, G) ^ cf
	ch = ce ^ base.I64_rotl(cd, J)
	ci = ch + cb
	cj = cg + base.I64_rotl(ci, o)
	ck = base.I64_rotl(cg, H) ^ cj
	cl = base.I64_rotl(ch, I) ^ ci
	cm = cl + cf
	cn = ck + base.I64_rotl(cm, o)
	co = base.I64_rotl(cl, J) ^ cm
	cp = base.I64_rotl(co, I) ^ (co + cj)
	cq = cp + cn
	Z = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(ck, G)^cn, H) ^ base.I64_rotl(cp, J) ^ base.I64_rotl(cq, o) ^ cq)
	u = e & Z
	dd = *(*int64)(unsafe.Add(a, uint32(d+u)))
	cr = dd & -9187201950435737472
	if cr != 0 {
		ct = cr
		a1 = u
		goto J
	}
	a0 = u
	aa = 8
K:
	ab = (a0 + aa) & e
	de = *(*int64)(unsafe.Add(a, uint32(d+ab)))
	cs = de & -9187201950435737472
	if cs == 0 {
		a0 = ab
		aa = aa + 8
		goto K
	}
	ct = cs
	a1 = ab
J:
	a2 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ct)))>>3) + a1) & e
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(d+a2))))
	if cJ < 0 {
		v = a2
		goto L
	}
	df = *(*int64)(unsafe.Add(a, uint32(d)))
	v = int32(uint32(base.I32_wrap_i64(base.I64_ctz(df&-9187201950435737472))) >> 3)
L:
	if uint32((v-u^(h-u))&e) < 8 {
		goto M
	}
	a3 = d + v
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(d+(v+-8)&e+8))) = uint8(a4)
	a5 = -12
	ac = d + v*a5
	A = ac + a5
	if cK == 255 {
		goto N
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = ac + -8
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(a6))) = cN
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = ac + -4
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(a7))) = cP
	goto I
G:
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, d+8, d, l)
	goto d
O:
	if uint32(e) < 8 {
		goto P
	}
	ba = aj
Q:
	bb = ba
	goto p
c:
	if h != e {
		h = aU
		goto H
	}
	goto O
N:
	a9 = 255
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(a9)
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cR
	dg = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(A))) = dg
	goto c
M:
	a8 = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(a8)
	goto c
P:
	ba = e
	goto Q
}
func Fn3137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, w, e, l, ai, aj, K, ak, p, cw, al, am, an, q, ao, L int32
	var N, x, ap, aq, cx, g, cy, f, r, ar, cz, t, as, O, P, at int32
	var au, av, aw, Q, R, ax, ay, az, cA, aA, cB, aB, b, aC, aD, aE int32
	var S, T, aF, U, aG, aH, cC, y, aI, z, aJ, aK, cD, aL, aM, aN int32
	var d, aO, V, W, aP, X, aQ, aR, aS, aT, aU, h, aV, Y, cE, aW int32
	var i, aX, cF, aY, cG, aZ, c, a0, a1, Z, u, a2, aa, ab, a3, a4 int32
	var cH, v, a5, cI, a6, a7, ac, A, cJ, cK, cL, a8, cM, cN, a9, cO int32
	var ba, bb, cP, bc, bd, be, cQ, j, cR, bf, cS, k, cT int32
	var bg, cU, ad, ae, af, cV, bh, bi, B, bj, cW, bk, cX, cY, cZ, c0 int64
	var bl, bm, C, bn, bo, D, bp, n, bq, br, E, bs, bt, bu, bv, F int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, c1, bO, c2, bP, bQ, c3, c4, bR, bS, bT, bU, bV, bW, bX int64
	var c5, ag, ah, bY, c6, bZ, c7, c8, c9, da, b0, b1, G, b2, b3, H int64
	var b4, o, b5, b6, I, b7, b8, b9, ca, J, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, db, ct, dc, cu int64
	var cv, dd, de int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = s + 1
	if w == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = e + 1
	ai = int32(uint32(l) >> 3)
	aj = ai * 7
	if uint32(e) < 8 {
		goto f
	}
	K = aj
g:
	if uint32(w) <= uint32(int32(uint32(K)>>1)) {
		goto h
	}
	ak = K + 1
	if uint32(ak) < uint32(w) {
		goto i
	}
	p = ak
j:
	if uint32(p) < 15 {
		goto k
	}
	if 536870911 < uint32(p) {
		goto l
	}
	cw = base.I32_div_u_s(p<<3, int32(7))
	q = int32(1) << (uint(32-base.I32_clz(cw+-1)) % 32)
m:
	bg = base.I64_extend_i32_u(q) * 12
	if base.I32_wrap_i64(int64(uint64(bg)>>32)) != 0 {
		goto a
	}
	ao = base.I32_wrap_i64(bg)
	if 4294967288 < uint32(ao) {
		goto a
	}
	L = (ao + 4) & -8
	N = q + 8
	x = L + N
	if uint32(x) < uint32(L) {
		goto a
	}
	if 2147483640 < uint32(x) {
		goto a
	}
	ap = m.Env.Malloc(m, x)
	a = m.M
	if ap != 0 {
		goto n
	}
	Fn2748(m, x, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bf = m.G1
	cS = m.G0
	k = cS - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bf + 86859
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bf + 523016
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G1
	cQ = m.G0
	j = cQ - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = be + 86859
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = be + 523016
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return -1
h:
	if l != 0 {
		goto o
	}
	bd = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd - s
	goto b
f:
	K = e
	goto g
n:
	f = ap + L
	if N == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(255), N)
q:
	r = q + -1
	if uint32(q) < 9 {
		goto r
	}
	ar = int32(uint32(q)>>3) * 7
s:
	if s != 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = cz
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar - s
	if e == 0 {
		goto b
	}
	aN = (e*12 + 19) & -8
	if e+aN == -9 {
		goto b
	}
	m.Env.Free(m, aM-aN)
	a = m.M
	return -1
l:
	aq = m.G1
	cx = m.G0
	g = cx - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq + 86859
	cy = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aq + 523016
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = 4
	am = 8
	if uint32(p) < uint32(al) {
		goto v
	}
	an = p&am + am
w:
	q = an
	goto m
i:
	p = w
	goto j
v:
	an = al
	goto w
r:
	ar = r
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int64)(unsafe.Add(a, uint32(t)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = s
	O = 0
	P = t
	af = (cU ^ -1) & -9187201950435737472
x:
	if af != 0 {
		R = O
		ax = P
		B = af
		goto y
	}
	at = O
	au = P
z:
	av = 8
	aw = at + av
	Q = au + av
	cV = *(*int64)(unsafe.Add(a, uint32(Q)))
	bh = -9187201950435737472
	bi = cV & bh
	if bi == bh {
		at = aw
		au = Q
		goto z
	}
	R = aw
	ax = Q
	B = bi ^ -9187201950435737472
y:
	ay = int32(uint32(base.I32_wrap_i64(base.I64_ctz(B)))>>3) + R
	az = t + (0-ay)*12
	cA = *(*int32)(unsafe.Add(a, uint32(az+-12)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+-8)))
	bj = 0
	cB = m.G0
	aB = 80
	b = cB - aB
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	aC = 8
	aD = b + aC
	Fn1342(m, aD, b+76, 4)
	a = m.M
	Fn1342(m, aD, cA+aC, aA)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + aB
	bl = cY | cX<<56
	bm = cZ ^ bl
	C = 16
	bn = bm + c0
	bo = base.I64_rotl(bm, C) ^ bn
	D = 21
	bp = bk + cW
	n = 32
	bq = bo + base.I64_rotl(bp, n)
	br = base.I64_rotl(bo, D) ^ bq
	E = 13
	bs = base.I64_rotl(bk, E) ^ bp
	bt = bn + bs
	bu = br + (base.I64_rotl(bt, n) ^ 255)
	bv = base.I64_rotl(br, C) ^ bu
	F = 17
	bw = bt ^ base.I64_rotl(bs, F)
	bx = bq ^ bl + bw
	by = bv + base.I64_rotl(bx, n)
	bz = base.I64_rotl(bv, D) ^ by
	bA = bx ^ base.I64_rotl(bw, E)
	bB = bA + bu
	bC = bz + base.I64_rotl(bB, n)
	bD = base.I64_rotl(bz, C) ^ bC
	bE = bB ^ base.I64_rotl(bA, F)
	bF = bE + by
	bG = bD + base.I64_rotl(bF, n)
	bH = base.I64_rotl(bD, D) ^ bG
	bI = base.I64_rotl(bE, E) ^ bF
	bJ = bI + bC
	bK = bH + base.I64_rotl(bJ, n)
	bL = base.I64_rotl(bI, F) ^ bJ
	bM = base.I64_rotl(bL, E) ^ (bL + bG)
	bN = bM + bK
	aE = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bH, C)^bK, D) ^ base.I64_rotl(bM, F) ^ base.I64_rotl(bN, n) ^ bN)
	S = r & aE
	c1 = *(*int64)(unsafe.Add(a, uint32(f+S)))
	bO = c1 & -9187201950435737472
	if bO != 0 {
		aG = S
		bQ = bO
		goto A
	}
	T = 8
	aF = S
B:
	U = (aF + T) & r
	c2 = *(*int64)(unsafe.Add(a, uint32(f+U)))
	bP = c2 & -9187201950435737472
	if bP == 0 {
		T = T + 8
		aF = U
		goto B
	}
	aG = U
	bQ = bP
A:
	aH = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bQ)))>>3) + aG) & r
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f+aH))))
	if cC < 0 {
		y = aH
		goto C
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(f)))
	y = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c3&-9187201950435737472))) >> 3)
C:
	aI = int32(uint32(aE) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(f+(y+-8)&r+8))) = uint8(aI)
	z = -12
	aJ = f + y*z + z
	aK = t + ay*z + z
	cD = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cD
	c4 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = c4
	aL = as + -1
	if aL != 0 {
		as = aL
		O = R
		P = ax
		af = (B + -1) & B
		goto x
	}
	aM = t
	goto u
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = 0
	V = ai + base.B2i32(l&7 != aO)
	if V == 1 {
		aT = aO
		goto D
	}
	W = 0
	aP = V & 1073741822
E:
	X = d + W
	bR = *(*int64)(unsafe.Add(a, uint32(X)))
	bS = -1
	bT = 7
	bU = 72340172838076673
	bV = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(X))) = int64(uint64(bR^bS)>>(uint(bT)%64))&bU + (bR | bV)
	aQ = X + 8
	bW = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = int64(uint64(bW^bS)>>(uint(bT)%64))&bU + (bW | bV)
	aR = W + 16
	aS = aP + -2
	if aS != 0 {
		W = aR
		aP = aS
		goto E
	}
	if V&1 == 0 {
		goto F
	}
	aT = aR
D:
	aU = d + aT
	bX = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = int64(uint64(bX^-1)>>7)&72340172838076673 + (bX | 9187201950435737471)
F:
	if uint32(l) < 8 {
		goto G
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+l))) = c5
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 0
H:
	aV = h + 1
	Y = d + h
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cE != 128 {
		goto c
	}
	aW = -12
	i = d + aV*aW
	aX = d + (0-h)*12
I:
	cF = *(*int32)(unsafe.Add(a, uint32(aX+aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+-8)))
	bY = 0
	cG = m.G0
	aZ = 80
	c = cG - aZ
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aY
	a0 = 8
	a1 = c + a0
	Fn1342(m, a1, c+76, 4)
	a = m.M
	Fn1342(m, a1, cF+a0, aY)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	da = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aZ
	b0 = c8 | c7<<56
	b1 = c9 ^ b0
	G = 16
	b2 = b1 + da
	b3 = base.I64_rotl(b1, G) ^ b2
	H = 21
	b4 = bZ + c6
	o = 32
	b5 = b3 + base.I64_rotl(b4, o)
	b6 = base.I64_rotl(b3, H) ^ b5
	I = 13
	b7 = base.I64_rotl(bZ, I) ^ b4
	b8 = b2 + b7
	b9 = b6 + (base.I64_rotl(b8, o) ^ 255)
	ca = base.I64_rotl(b6, G) ^ b9
	J = 17
	cb = b8 ^ base.I64_rotl(b7, J)
	cc = b5 ^ b0 + cb
	cd = ca + base.I64_rotl(cc, o)
	ce = base.I64_rotl(ca, H) ^ cd
	cf = cc ^ base.I64_rotl(cb, I)
	cg = cf + b9
	ch = ce + base.I64_rotl(cg, o)
	ci = base.I64_rotl(ce, G) ^ ch
	cj = cg ^ base.I64_rotl(cf, J)
	ck = cj + cd
	cl = ci + base.I64_rotl(ck, o)
	cm = base.I64_rotl(ci, H) ^ cl
	cn = base.I64_rotl(cj, I) ^ ck
	co = cn + ch
	cp = cm + base.I64_rotl(co, o)
	cq = base.I64_rotl(cn, J) ^ co
	cr = base.I64_rotl(cq, I) ^ (cq + cl)
	cs = cr + cp
	Z = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cm, G)^cp, H) ^ base.I64_rotl(cr, J) ^ base.I64_rotl(cs, o) ^ cs)
	u = e & Z
	db = *(*int64)(unsafe.Add(a, uint32(d+u)))
	ct = db & -9187201950435737472
	if ct != 0 {
		cv = ct
		a3 = u
		goto J
	}
	a2 = u
	aa = 8
K:
	ab = (a2 + aa) & e
	dc = *(*int64)(unsafe.Add(a, uint32(d+ab)))
	cu = dc & -9187201950435737472
	if cu == 0 {
		a2 = ab
		aa = aa + 8
		goto K
	}
	cv = cu
	a3 = ab
J:
	a4 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cv)))>>3) + a3) & e
	cH = int32(*(*int8)(unsafe.Add(a, uint32(d+a4))))
	if cH < 0 {
		v = a4
		goto L
	}
	dd = *(*int64)(unsafe.Add(a, uint32(d)))
	v = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dd&-9187201950435737472))) >> 3)
L:
	if uint32((v-u^(h-u))&e) < 8 {
		goto M
	}
	a5 = d + v
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d+(v+-8)&e+8))) = uint8(a6)
	a7 = -12
	ac = d + v*a7
	A = ac + a7
	if cI == 255 {
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a8 = ac + -8
	cM = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a9 = ac + -4
	cO = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(a9))) = cN
	goto I
G:
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, d+8, d, l)
	goto d
O:
	if uint32(e) < 8 {
		goto P
	}
	bc = aj
Q:
	bd = bc
	goto p
c:
	if h != e {
		h = aV
		goto H
	}
	goto O
N:
	bb = 255
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(bb)
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cP
	de = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(A))) = de
	goto c
M:
	ba = int32(uint32(Z) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(ba)
	goto c
P:
	bc = e
	goto Q
}
func Fn3174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, A, a5, aj, g, a6, cN, a7, cO, cP, cQ, a8, k, cR, cS, a9 int32
	var ba, cT, bb, ak, F, G, al, cU, l, bc, cV, bd, be, am, cW, cX int32
	var cY, cZ, c0, an, c1, c2, ao, bf, bg, bh, c3, bi, ap, H, I, aq int32
	var c4, n, bj, c5, bk, bl, ar, c6, c7, c8, c9, da, as, db, dc, at int32
	var bm, bn, bo, dd, bp, au, J, K, av, de, o, bq, df, br, bs, aw int32
	var dg, dh, di, dj, dk, ax, dl, dm, ay, bt, bu, bv, dn, do, bw, az int32
	var L, N, aA, dp, p, bx, dq, by, bz, aB, dr, ds, dt, du, dv, aC int32
	var dw, dx, aD, bA, bB, bC, dy, bD, aE, O, P, aF, dz, q, bE, dA int32
	var bF, bG, aG, dB, dC, dD, dE, dF, aH, dG, dH, aI, bH, bI, bJ, dI int32
	var bK, aJ, Q, R, aK, dJ, r, bL, dK, bM, bN, aL, dL, dM, dN, dO int32
	var dP, aM, dQ, dR, aN, bO, bP, bQ, dS, bR, aO, S, T, aP, dT, s int32
	var bS, dU, bT, bU, aQ, dV, dW, dX, dY, dZ, aR, d0, d1, aS, bV, U int32
	var bW, bX, d2, t, bY, d3, bZ, b0, aT, d4, d5, d6, d7, d8, V, b1 int32
	var b2, d9, u, b3, ea, b4, b5, aU, eb, ec, ed, ee, ef, W, b6, b7 int32
	var eg, v, b8, eh, b9, ca, aV, ei, ej, ek, el, em, E, cb, cc, en int32
	var w, cd, eo, ce, cf, aW, ep, eq, er, es, B, h, C, cg, et, aX int32
	var eu, ev, X, ew, Y, ex, b, ey, ez, eA, eB, eC, eD, eE, ch, aY int32
	var eF, aZ, eG, e, eH, eI, eJ, eK, eL, eM, Z, ci, cj, eN, x, ck int32
	var eO, cl, cm, a0, eP, eQ, eR, eS, eT, aa, cn, co, eU, y, cp, eV int32
	var cq, cr, a1, eW, eX, eY, eZ, e0, ab, cs, ct, e1, z, cu, e2, cv int32
	var cw, a2, e3, e4, e5, e6, e7, cx, ac, e8, ad, e9, c, fa, fb, fc int32
	var fd, fe, ff, fg, i, D, cy, fh, ae, fi, af, fj, d, fk, fl, fm int32
	var fn, fo, fp, fq, cz, a3, fr, a4, fs, f, ft, fu, fv, fw, fx, fy int32
	var cA, ag, cB, cC, cD, cE, cF, ah, cG, cH, ai, cI, cJ, cK, cL, cM int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(A) < uint32(j) {
		goto x
	}
	if j == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = a5
y:
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(a6) <= uint32(g) {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	a7 = cN + g*20
	cO = *(*int32)(unsafe.Add(a, uint32(a7)))
	switch cO {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4, 5:
		goto D
	case 6:
		goto a
	case 7:
		goto E
	case 8:
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bb = g - cT
	ak = bb<<1 ^ bb>>31
	if uint32(ak) < 128 {
		ab = ba
		cs = ak
		ct = a9
		goto c
	}
	F = ba
	G = ak
	al = a9
G:
	if F != al {
		an = al
		goto d
	}
	cU = m.G0
	l = cU - 16
	m.G0 = l
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bd = bc << 1
	be = 8
	if uint32(be) < uint32(bd) {
		goto H
	}
	am = be
I:
	Fn2750(m, l+4, bc, cV, am)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cW != 1 {
		goto J
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cX, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(i) < 5 {
		goto K
	}
	D = i + -5
	if uint32(D) <= 3 {
		goto L
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(cy)+5))
	if fh != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+1)) = 0
M:
	return
x:
	ac = 0
	e8 = m.G1
	ad = e8 + 531464
	e9 = m.G0
	c = e9 - 32
	m.G0 = c
	if uint32(A) < uint32(ac) {
		goto N
	}
	if uint32(A) < uint32(j) {
		goto O
	}
	fa = m.G2
	ah = base.I64_extend_i32_u(fa+32) << 32
	if uint32(ac) <= uint32(j) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah | base.I64_extend_i32_u(c+8)
	fb = m.G1
	Fn217(m, fb+1206, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cx = aj + 4
	if cx != a5+j<<2 {
		aj = cx
		goto y
	}
	goto b
c:
	if ab != ct {
		goto e
	}
	e1 = m.G0
	z = e1 - 16
	m.G0 = z
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cv = cu << 1
	cw = 8
	if uint32(cw) < uint32(cv) {
		goto Q
	}
	a2 = cw
R:
	Fn2750(m, z+4, cu, e2, a2)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if e3 != 1 {
		goto S
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, e4, e5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if aa != co {
		goto g
	}
	eU = m.G0
	y = eU - 16
	m.G0 = y
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cq = cp << 1
	cr = 8
	if uint32(cr) < uint32(cq) {
		goto T
	}
	a1 = cr
U:
	Fn2750(m, y+4, cp, eV, a1)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eW != 1 {
		goto V
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, eX, eY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if Z != cj {
		goto i
	}
	eN = m.G0
	x = eN - 16
	m.G0 = x
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	eO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cl = ck << 1
	cm = 8
	if uint32(cm) < uint32(cl) {
		goto W
	}
	a0 = cm
X:
	Fn2750(m, x+4, ck, eO, a0)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eP != 1 {
		goto Y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, eQ, eR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if E != cc {
		goto k
	}
	en = m.G0
	w = en - 16
	m.G0 = w
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ce = cd << 1
	cf = 8
	if uint32(cf) < uint32(ce) {
		goto Z
	}
	aW = cf
aa:
	Fn2750(m, w+4, cd, eo, aW)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ep != 1 {
		goto ab
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	er = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, eq, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if W != b7 {
		goto m
	}
	eg = m.G0
	v = eg - 16
	m.G0 = v
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	eh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b9 = b8 << 1
	ca = 8
	if uint32(ca) < uint32(b9) {
		goto ac
	}
	aV = ca
ad:
	Fn2750(m, v+4, b8, eh, aV)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ei != 1 {
		goto ae
	}
	ej = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, ej, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if V != b2 {
		goto o
	}
	d9 = m.G0
	u = d9 - 16
	m.G0 = u
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = b3 << 1
	b5 = 8
	if uint32(b5) < uint32(b4) {
		goto af
	}
	aU = b5
ag:
	Fn2750(m, u+4, b3, ea, aU)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eb != 1 {
		goto ah
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, ec, ed)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bR = g - dS
	aO = bR<<1 ^ bR>>31
	if uint32(aO) < 128 {
		U = bQ
		bW = aO
		bX = bP
		goto p
	}
	S = bQ
	T = aO
	aP = bP
ai:
	if S != aP {
		aR = aP
		goto q
	}
	dT = m.G0
	s = dT - 16
	m.G0 = s
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bT = bS << 1
	bU = 8
	if uint32(bU) < uint32(bT) {
		goto aj
	}
	aQ = bU
ak:
	Fn2750(m, s+4, bS, dU, aQ)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dV != 1 {
		goto al
	}
	dW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, dW, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bK = g - dI
	aJ = bK<<1 ^ bK>>31
	if uint32(aJ) < 128 {
		V = bJ
		b1 = aJ
		b2 = bI
		goto n
	}
	Q = bJ
	R = aJ
	aK = bI
am:
	if Q != aK {
		aM = aK
		goto r
	}
	dJ = m.G0
	r = dJ - 16
	m.G0 = r
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bM = bL << 1
	bN = 8
	if uint32(bN) < uint32(bM) {
		goto an
	}
	aL = bN
ao:
	Fn2750(m, r+4, bL, dK, aL)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dL != 1 {
		goto ap
	}
	dM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, dM, dN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bD = g - dy
	aE = bD<<1 ^ bD>>31
	if uint32(aE) < 128 {
		W = bC
		b6 = aE
		b7 = bB
		goto l
	}
	O = bC
	P = aE
	aF = bB
aq:
	if O != aF {
		aH = aF
		goto s
	}
	dz = m.G0
	q = dz - 16
	m.G0 = q
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bF = bE << 1
	bG = 8
	if uint32(bG) < uint32(bF) {
		goto ar
	}
	aG = bG
as:
	Fn2750(m, q+4, bE, dA, aG)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dB != 1 {
		goto at
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, dC, dD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	do = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bw = g - do
	az = bw<<1 ^ bw>>31
	if uint32(az) < 128 {
		E = bv
		cb = az
		cc = bu
		goto j
	}
	L = bv
	N = az
	aA = bu
au:
	if L != aA {
		aC = aA
		goto t
	}
	dp = m.G0
	p = dp - 16
	m.G0 = p
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	by = bx << 1
	bz = 8
	if uint32(bz) < uint32(by) {
		goto av
	}
	aB = bz
aw:
	Fn2750(m, p+4, bx, dq, aB)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dr != 1 {
		goto ax
	}
	ds = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, ds, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bp = g - dd
	au = bp<<1 ^ bp>>31
	if uint32(au) < 128 {
		Z = bo
		ci = au
		cj = bn
		goto h
	}
	J = bo
	K = au
	av = bn
ay:
	if J != av {
		ax = av
		goto u
	}
	de = m.G0
	o = de - 16
	m.G0 = o
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	br = bq << 1
	bs = 8
	if uint32(bs) < uint32(br) {
		goto az
	}
	aw = bs
aA:
	Fn2750(m, o+4, bq, df, aw)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dg != 1 {
		goto aB
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	di = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, dh, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bi = g - c3
	ap = bi<<1 ^ bi>>31
	if uint32(ap) < 128 {
		aa = bh
		cn = ap
		co = bg
		goto f
	}
	H = bh
	I = ap
	aq = bg
aC:
	if H != aq {
		as = aq
		goto v
	}
	c4 = m.G0
	n = c4 - 16
	m.G0 = n
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = bj << 1
	bl = 8
	if uint32(bl) < uint32(bk) {
		goto aD
	}
	ar = bl
aE:
	Fn2750(m, n+4, bj, c5, ar)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c6 != 1 {
		goto aF
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, c7, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cP = m.G1
	cQ = m.G0
	a8 = 32
	k = cQ - a8
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	cR = m.G2
	cA = base.I64_extend_i32_u(cR+a8) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cA | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cA | base.I64_extend_i32_u(k+12)
	cS = m.G1
	Fn217(m, cS+1375, k+16, cP+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = G | -128
	*(*uint8)(unsafe.Add(a, uint32(c1+F))) = uint8(c2)
	ao = F + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ao
	bf = int32(uint32(G) >> 7)
	if base.B2i32(16383 < uint32(G)) == 0 {
		ab = ao
		cs = bf
		ct = an
		goto c
	}
	F = ao
	G = bf
	al = an
	goto G
aG:
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = c0
	goto d
H:
	am = bd
	goto I
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cZ
	m.G0 = l + 16
	goto aG
v:
	db = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dc = I | -128
	*(*uint8)(unsafe.Add(a, uint32(db+H))) = uint8(dc)
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = at
	bm = int32(uint32(I) >> 7)
	if base.B2i32(16383 < uint32(I)) == 0 {
		aa = at
		cn = bm
		co = as
		goto f
	}
	H = at
	I = bm
	aq = as
	goto aC
aH:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = da
	goto v
aD:
	ar = bk
	goto aE
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c9
	m.G0 = n + 16
	goto aH
u:
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dm = K | -128
	*(*uint8)(unsafe.Add(a, uint32(dl+J))) = uint8(dm)
	ay = J + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ay
	bt = int32(uint32(K) >> 7)
	if base.B2i32(16383 < uint32(K)) == 0 {
		Z = ay
		ci = bt
		cj = ax
		goto h
	}
	J = ay
	K = bt
	av = ax
	goto ay
aI:
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = dk
	goto u
az:
	aw = br
	goto aA
aB:
	dj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dj
	m.G0 = o + 16
	goto aI
t:
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dx = N | -128
	*(*uint8)(unsafe.Add(a, uint32(dw+L))) = uint8(dx)
	aD = L + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aD
	bA = int32(uint32(N) >> 7)
	if base.B2i32(16383 < uint32(N)) == 0 {
		E = aD
		cb = bA
		cc = aC
		goto j
	}
	L = aD
	N = bA
	aA = aC
	goto au
aJ:
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = dv
	goto t
av:
	aB = by
	goto aw
ax:
	du = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = du
	m.G0 = p + 16
	goto aJ
s:
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dH = P | -128
	*(*uint8)(unsafe.Add(a, uint32(dG+O))) = uint8(dH)
	aI = O + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aI
	bH = int32(uint32(P) >> 7)
	if base.B2i32(16383 < uint32(P)) == 0 {
		W = aI
		b6 = bH
		b7 = aH
		goto l
	}
	O = aI
	P = bH
	aF = aH
	goto aq
aK:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = dF
	goto s
ar:
	aG = bF
	goto as
at:
	dE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dE
	m.G0 = q + 16
	goto aK
r:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dR = R | -128
	*(*uint8)(unsafe.Add(a, uint32(dQ+Q))) = uint8(dR)
	aN = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aN
	bO = int32(uint32(R) >> 7)
	if base.B2i32(16383 < uint32(R)) == 0 {
		V = aN
		b1 = bO
		b2 = aM
		goto n
	}
	Q = aN
	R = bO
	aK = aM
	goto am
aL:
	dP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = dP
	goto r
an:
	aL = bM
	goto ao
ap:
	dO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dO
	m.G0 = r + 16
	goto aL
p:
	if U != bX {
		goto w
	}
	d2 = m.G0
	t = d2 - 16
	m.G0 = t
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bZ = bY << 1
	b0 = 8
	if uint32(b0) < uint32(bZ) {
		goto aM
	}
	aT = b0
aN:
	Fn2750(m, t+4, bY, d3, aT)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if d4 != 1 {
		goto aO
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, d5, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	U = aS
	bW = bV
	bX = aR
	goto p
q:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d1 = T | -128
	*(*uint8)(unsafe.Add(a, uint32(d0+S))) = uint8(d1)
	aS = S + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aS
	bV = int32(uint32(T) >> 7)
	if 16383 < uint32(T) {
		S = aS
		T = bV
		aP = aR
		goto ai
	}
	goto aP
aQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = dZ
	goto q
aj:
	aQ = bT
	goto ak
al:
	dY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dY
	m.G0 = s + 16
	goto aQ
w:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(d8+U))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = U + 1
	goto a
aM:
	aT = bZ
	goto aN
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d7
	m.G0 = t + 16
	goto w
o:
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(ef+V))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = V + 1
	goto a
af:
	aU = b4
	goto ag
ah:
	ee = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aU
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ee
	m.G0 = u + 16
	goto o
m:
	em = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(em+W))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = W + 1
	goto a
ac:
	aV = b9
	goto ad
ae:
	el = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = el
	m.G0 = v + 16
	goto m
k:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+E))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	h = E + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	if uint32(h) < 5 {
		goto aR
	}
	C = E + -4
	if uint32(C) <= 3 {
		goto aS
	}
	cg = *(*int32)(unsafe.Add(a, uint32(B)+5))
	et = int32(uint32(cg) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(et)
	aX = cg | dn
	*(*uint8)(unsafe.Add(a, uint32(B)+5)) = uint8(aX)
	eu = int32(uint32(aX) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B)+7)) = uint8(eu)
	ev = int32(uint32(aX) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(B)+6)) = uint8(ev)
	goto a
Z:
	aW = ce
	goto aa
ab:
	es = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = es
	m.G0 = w + 16
	goto k
aS:
	ch = 0
	aY = 4
	eF = m.G1
	aZ = eF + 530536
	eG = m.G0
	e = eG - 32
	m.G0 = e
	if uint32(C) < uint32(ch) {
		goto aT
	}
	if uint32(C) < uint32(aY) {
		goto aU
	}
	eH = m.G2
	cD = base.I64_extend_i32_u(eH+32) << 32
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cD | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cD | base.I64_extend_i32_u(e+8)
	eM = m.G1
	Fn217(m, eM+1881, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	X = 5
	ew = m.G1
	Y = ew + 531112
	ex = m.G0
	b = ex - 32
	m.G0 = b
	if uint32(h) < uint32(X) {
		goto aV
	}
	if uint32(h) < uint32(h) {
		goto aW
	}
	ey = m.G2
	ag = base.I64_extend_i32_u(ey+32) << 32
	if uint32(X) <= uint32(h) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag | base.I64_extend_i32_u(b+8)
	ez = m.G1
	Fn217(m, ez+1206, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag | base.I64_extend_i32_u(b+8)
	eE = m.G1
	Fn217(m, eE+1881, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	eC = m.G2
	cC = base.I64_extend_i32_u(eC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC | base.I64_extend_i32_u(b+8)
	eD = m.G1
	Fn217(m, eD+1881, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	eA = m.G2
	cB = base.I64_extend_i32_u(eA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB | base.I64_extend_i32_u(b+8)
	eB = m.G1
	Fn217(m, eB+1824, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	eK = m.G2
	cF = base.I64_extend_i32_u(eK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cF | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cF | base.I64_extend_i32_u(e+8)
	eL = m.G1
	Fn217(m, eL+1881, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	eI = m.G2
	cE = base.I64_extend_i32_u(eI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cE | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cE | base.I64_extend_i32_u(e+8)
	eJ = m.G1
	Fn217(m, eJ+1824, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(eT+Z))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Z + 1
	goto a
W:
	a0 = cl
	goto X
Y:
	eS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eS
	m.G0 = x + 16
	goto i
g:
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(e0+aa))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aa + 1
	goto a
T:
	a1 = cq
	goto U
V:
	eZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eZ
	m.G0 = y + 16
	goto g
e:
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(e7+ab))) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ab + 1
	goto a
Q:
	a2 = cv
	goto R
S:
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = e6
	m.G0 = z + 16
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah | base.I64_extend_i32_u(c+8)
	fg = m.G1
	Fn217(m, fg+1881, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	fe = m.G2
	cH = base.I64_extend_i32_u(fe+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cH | base.I64_extend_i32_u(c+8)
	ff = m.G1
	Fn217(m, ff+1881, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	fc = m.G2
	cG = base.I64_extend_i32_u(fc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cG | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cG | base.I64_extend_i32_u(c+8)
	fd = m.G1
	Fn217(m, fd+1824, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cz = 0
	a3 = 4
	fr = m.G1
	a4 = fr + 530536
	fs = m.G0
	f = fs - 32
	m.G0 = f
	if uint32(D) < uint32(cz) {
		goto aY
	}
	if uint32(D) < uint32(a3) {
		goto aZ
	}
	ft = m.G2
	cK = base.I64_extend_i32_u(ft+32) << 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cK | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cK | base.I64_extend_i32_u(f+8)
	fy = m.G1
	Fn217(m, fy+1881, f+16, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ae = 5
	fi = m.G1
	af = fi + 531112
	fj = m.G0
	d = fj - 32
	m.G0 = d
	if uint32(i) < uint32(ae) {
		goto a0
	}
	if uint32(i) < uint32(i) {
		goto a1
	}
	fk = m.G2
	ai = base.I64_extend_i32_u(fk+32) << 32
	if uint32(ae) <= uint32(i) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai | base.I64_extend_i32_u(d+8)
	fl = m.G1
	Fn217(m, fl+1206, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai | base.I64_extend_i32_u(d+8)
	fq = m.G1
	Fn217(m, fq+1881, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	fo = m.G2
	cJ = base.I64_extend_i32_u(fo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cJ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cJ | base.I64_extend_i32_u(d+8)
	fp = m.G1
	Fn217(m, fp+1881, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	fm = m.G2
	cI = base.I64_extend_i32_u(fm+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cI | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cI | base.I64_extend_i32_u(d+8)
	fn = m.G1
	Fn217(m, fn+1824, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	fw = m.G2
	cM = base.I64_extend_i32_u(fw+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cM | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cM | base.I64_extend_i32_u(f+8)
	fx = m.G1
	Fn217(m, fx+1881, f+16, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	fu = m.G2
	cL = base.I64_extend_i32_u(fu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cL | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cL | base.I64_extend_i32_u(f+8)
	fv = m.G1
	Fn217(m, fv+1824, f+16, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3206(m *base.Module, l0 int32) {
	a := m.M
	var b, B, e, l, n, g, o, p, C, D, h, E, F, G, H, I int32
	var c, i, q, J, K, L, N, r, s, d, j, t, O, u, P, v int32
	var f, w, x, k, y, z, Q, A, R int32
	Fn3281(m, l0)
	a = m.M
	b = l0 + 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch B {
	case 0:
		goto d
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
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == 0 {
		goto o
	}
	g = l
	o = n
p:
	Fn3206(m, g)
	a = m.M
	p = o + -1
	if p != 0 {
		g = g + 8
		o = p
		goto p
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == 0 {
		goto q
	}
	m.Env.Free(m, l)
	a = m.M
q:
	m.Env.Free(m, e)
	a = m.M
	return
a:
	m.Env.Free(m, c)
	a = m.M
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(c+A)))
	m.Env.Free(m, R)
	a = m.M
	goto a
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x == 0 {
		goto r
	}
	k = w
	y = x
s:
	Fn3206(m, k)
	a = m.M
	z = y + -1
	if z != 0 {
		k = k + 8
		y = z
		goto s
	}
r:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == 0 {
		goto t
	}
	m.Env.Free(m, w)
	a = m.M
t:
	m.Env.Free(m, f)
	a = m.M
	return
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 0 {
		goto u
	}
	t = 1
v:
	switch t {
	case 0:
		goto b
	case 1:
		goto w
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 0 {
		goto b
	}
	u = 8
x:
	P = *(*int32)(unsafe.Add(a, uint32(d+u)))
	m.Env.Free(m, P)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn3206(m, v)
	a = m.M
	m.Env.Free(m, v)
	a = m.M
	m.Env.Free(m, d)
	a = m.M
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+36))
	Fn3206(m, s)
	a = m.M
	m.Env.Free(m, s)
	a = m.M
	m.Env.Free(m, r)
	a = m.M
	return
k:
	Fn3769(m, b)
	a = m.M
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, N)
	a = m.M
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i < 0 {
		goto y
	}
	q = 2
z:
	switch q {
	case 0:
		goto a
	case 1:
		goto A
	default:
	}
	if i == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.Env.Free(m, J)
	a = m.M
B:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto a
	}
	A = 16
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, I)
	a = m.M
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, H)
	a = m.M
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, G)
	a = m.M
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E == 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.Env.Free(m, F)
	a = m.M
C:
	m.Env.Free(m, h)
	a = m.M
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, D)
	a = m.M
	return
A:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == 0 {
		goto a
	}
	A = 8
	goto c
y:
	q = i ^ -2147483648
	goto z
w:
	if j == 0 {
		goto b
	}
	u = 4
	goto x
u:
	t = j ^ -2147483648
	goto v
}
func Fn3281(m *base.Module, l0 int32) {
	a := m.M
	var a1, b, D, ae, a2, a3, af, a4, a5, ag, a6, ah, a7, t, k, l int32
	var ai, E, n, c, aj, ak, F, al, d, a8, am, a9, an, o, G, u int32
	var ba, f, H, ao, I, ap, bb, aq, J, K, bc, bd, be, bf, bg, bh int32
	var ar, p, v, L, as, at, N, au, O, av, P, aw, ax, ay, az, w int32
	var i, aA, Q, x, aB, aC, aD, aE, aF, aG, q, R, y, bi, g, S int32
	var aH, T, aI, bj, aJ, U, V, bk, bl, bm, bn, bo, bp, r, z, W int32
	var aK, aL, X, aM, Y, aN, Z, aO, aP, aQ, aR, A, j, aS, aa, B int32
	var aT, aU, aV, aW, aX, aY, s, C, aZ, e, h, ab, a0, bq, br int32
	var ac, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ad, bC int64
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(D) < 8 {
		goto a
	}
	switch D + -8 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(a3) < 7 {
		goto a
	}
	t = ae
c:
	k = m.Env.Malloc(m, int32(8))
	a = m.M
	if k == 0 {
		goto j
	}
	l = m.Env.Malloc(m, int32(24))
	a = m.M
	if l == 0 {
		goto k
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	E = ai
	n = k
l:
	c = E + -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aj = c << 3
	ak = n + aj
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if 8 <= uint32(F) {
		goto m
	}
	ab = c
	a0 = n
n:
	Fn3206(m, b+24)
	a = m.M
	if ab == 0 {
		goto o
	}
	E = ab
	n = a0
	goto l
a:
	m.G0 = b + 32
	return
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if a7 == 0 {
		goto a
	}
	t = ah
	goto c
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a6 != 0 {
		t = ag
		goto c
	}
	goto a
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(a5) < 7 {
		goto a
	}
	t = af
	goto c
o:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bq == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, br)
	a = m.M
	goto a
j:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2748(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	switch F + -8 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	am = m.Env.Malloc(m, int32(24))
	a = m.M
	if am != 0 {
		s = am
		C = a8
		goto d
	}
	Fn2748(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	ab = e
	a0 = h
	goto n
d:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(s))) = ad
	bC = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ+aj))) = bC
	e = E
	h = aZ
	goto b
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(q) <= uint32(al-c) {
		goto s
	}
	y = b + 12
	bi = m.G0
	g = bi - 16
	m.G0 = g
	S = q + c
	if uint32(q) <= uint32(S) {
		goto t
	}
	aH = 0
	Fn257(m, aH, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(o) <= uint32(al-c) {
		goto u
	}
	u = b + 12
	ba = m.G0
	f = ba - 16
	m.G0 = f
	H = o + c
	if uint32(o) <= uint32(H) {
		goto v
	}
	ao = 0
	Fn257(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	an = m.Env.Malloc(m, int32(24))
	a = m.M
	if an != 0 {
		s = an
		C = a9
		goto d
	}
	Fn2748(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 3
	as = o << (uint(L) % 32)
	at = as + -8
	N = (int32(uint32(at)>>(uint(L)%32)) + 1) & L
	if N != 0 {
		goto w
	}
	az = G
	w = v
x:
	if uint32(at) < 24 {
		e = w
		h = p
		goto b
	}
	i = az
	aA = w
	Q = w << 3
y:
	x = p + Q
	bt = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bt
	aB = 8
	bu = *(*int64)(unsafe.Add(a, uint32(i+aB)))
	*(*int64)(unsafe.Add(a, uint32(x+aB))) = bu
	aC = 16
	bv = *(*int64)(unsafe.Add(a, uint32(i+aC)))
	*(*int64)(unsafe.Add(a, uint32(x+aC))) = bv
	aD = 24
	bw = *(*int64)(unsafe.Add(a, uint32(i+aD)))
	*(*int64)(unsafe.Add(a, uint32(x+aD))) = bw
	aE = 32
	aF = aA + 4
	aG = i + aE
	if aG != G+as {
		i = aG
		aA = aF
		Q = Q + aE
		goto y
	}
	e = aF
	h = p
	goto b
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o == 0 {
		e = c
		h = ar
		goto b
	}
	p = ar
	v = c
	goto e
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = bg
	v = bh
	goto e
v:
	I = 4
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = ap << 1
	if uint32(H) < uint32(aq) {
		goto A
	}
	J = H
B:
	if uint32(J) < uint32(I) {
		goto C
	}
	K = J
D:
	Fn3691(m, f+I, ap, bb, K, 4, 8)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bc != 1 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = aq
	goto B
C:
	K = I
	goto D
E:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bf
	m.G0 = f + 16
	goto z
w:
	au = 3
	O = G
	av = N << (uint(au) % 32)
	P = p + v<<(uint(au)%32)
F:
	bs = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(P))) = bs
	aw = 8
	ax = O + aw
	ay = av + -8
	if ay != 0 {
		O = ax
		av = ay
		P = P + aw
		goto F
	}
	az = ax
	w = v + N
	goto x
f:
	W = 3
	aK = q << (uint(W) % 32)
	aL = aK + -8
	X = (int32(uint32(aL)>>(uint(W)%32)) + 1) & W
	if X != 0 {
		goto G
	}
	aR = R
	A = z
H:
	if uint32(aL) < 24 {
		e = A
		h = r
		goto b
	}
	j = aR
	aS = A
	aa = A << 3
I:
	B = r + aa
	by = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(B))) = by
	aT = 8
	bz = *(*int64)(unsafe.Add(a, uint32(j+aT)))
	*(*int64)(unsafe.Add(a, uint32(B+aT))) = bz
	aU = 16
	bA = *(*int64)(unsafe.Add(a, uint32(j+aU)))
	*(*int64)(unsafe.Add(a, uint32(B+aU))) = bA
	aV = 24
	bB = *(*int64)(unsafe.Add(a, uint32(j+aV)))
	*(*int64)(unsafe.Add(a, uint32(B+aV))) = bB
	aW = 32
	aX = aS + 4
	aY = j + aW
	if aY != R+aK {
		j = aY
		aS = aX
		aa = aa + aW
		goto I
	}
	e = aX
	h = r
	goto b
s:
	if q == 0 {
		e = c
		h = n
		goto b
	}
	r = n
	z = c
	goto f
J:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = bp
	z = bo
	goto f
t:
	T = 4
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = aI << 1
	if uint32(S) < uint32(aJ) {
		goto K
	}
	U = S
L:
	if uint32(U) < uint32(T) {
		goto M
	}
	V = U
N:
	Fn3691(m, g+T, aI, bj, V, 4, 8)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bk != 1 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	U = aJ
	goto L
M:
	V = T
	goto N
O:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bn
	m.G0 = g + 16
	goto J
G:
	aM = 3
	Y = R
	aN = X << (uint(aM) % 32)
	Z = r + z<<(uint(aM)%32)
P:
	bx = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bx
	aO = 8
	aP = Y + aO
	aQ = aN + -8
	if aQ != 0 {
		Y = aP
		aN = aQ
		Z = Z + aO
		goto P
	}
	aR = aP
	A = z + X
	goto H
}
func Fn3384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, d, ai, s, aj, c, A, t, B, C, ak, al, am, an, D int32
	var ao, ap, aq, ar, E, f, as, u, F, h, G, at, k, v, H, au int32
	var av, I, l, J, aw, ax, K, ay, az, aA, aB, L, aC, aD, aE, N int32
	var aF, aG, aH, aI, g, aJ, w, O, i, P, aK, n, x, Q, aL, aM int32
	var aN, R, o, S, aO, aP, T, aQ, aR, aS, aT, U, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, p, V, y, bo, W, bp int32
	var bq, X, j, q, z, Y, Z, aa, br, bs, bt, bu, bv, bw, e, ab int32
	var ac, ad, ae, bx, af, by, ag, r int64
	ah = m.G0
	b = ah - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ai {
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
	}
	s = d + 4
	aj = m.G0
	c = aj - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t == B {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	C = m.G2
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(C+39)<<(uint(ac)%64) | base.I64_extend_i32_u(c+4)
	ad = base.I64_extend_i32_u(C+370) << (uint(ac) % 64)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad | base.I64_extend_i32_u(c+3)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad | base.I64_extend_i32_u(c+2)
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = Fn306(m, al, am, ak+2284, c+8)
	a = m.M
	E = an
n:
	m.G0 = c + 32
	e = E
a:
	m.G0 = b + 64
	return e
b:
	ab = m.G1
	Fn217(m, ab+202154, 35, ab+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bo = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, p, bn+209392, 6)
	a = m.M
	if bo != 0 {
		e = 1
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = m.G2
	X = 0
	j = W
	q = X
	z = X
c:
	if j == W+bp<<2 {
		goto q
	}
	Y = q + 1
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = j + 4
	if Z == 0 {
		j = aa
		q = Y
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(q&255)*1103806595072 | base.I64_extend_i32_u(Z)
	if z == 0 {
		goto d
	}
	br = m.G1
	bs = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, p, br+208740, 2)
	a = m.M
	if bs == 0 {
		goto d
	}
r:
	e = 1
	goto a
l:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(bi+39)<<32 | base.I64_extend_i32_u(b+56)
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = Fn306(m, bk, bl, bj+32985, b+16)
	a = m.M
	e = bm
	goto a
k:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, bc+209398, 4)
	a = m.M
	e = bg
	goto a
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	a7 = m.G2
	r = base.I64_extend_i32_u(a7+39) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r | base.I64_extend_i32_u(b+52)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = Fn306(m, a9, ba, a8+2243, b+16)
	a = m.M
	e = bb
	goto a
i:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aY = m.G2
	ag = base.I64_extend_i32_u(aY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag | base.I64_extend_i32_u(b+52)
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = Fn306(m, a0, a1, aZ+33442, b+16)
	a = m.M
	e = a2
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 178956971 <= uint32(g) {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = g * 12
	if w != 0 {
		goto s
	}
	i = 4
	P = 0
t:
	if g != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
v:
	if P == 0 {
		goto w
	}
	m.Env.Free(m, i)
	a = m.M
w:
	aQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aQ+33)<<32 | base.I64_extend_i32_u(b+16)
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = Fn306(m, aS, aT, aR+32854, b+56)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aU == 0 {
		e = U
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, aV)
	a = m.M
	e = U
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + 8
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	N = m.G2
	af = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(N+39)<<(uint(af)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(N+378)<<(uint(af)%64) | base.I64_extend_i32_u(b+52)
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = Fn306(m, aG, aH, aF+2287, b+16)
	a = m.M
	e = aI
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 178956971 <= uint32(f) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = f * 12
	if u != 0 {
		goto x
	}
	h = 4
	G = 0
y:
	if f != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
A:
	if G == 0 {
		goto B
	}
	m.Env.Free(m, h)
	a = m.M
B:
	ay = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(ay+33)<<32 | base.I64_extend_i32_u(b+16)
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = Fn306(m, aA, aB, az+32907, b+56)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC == 0 {
		e = L
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, aD)
	a = m.M
	e = L
	goto a
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	D = m.G2
	ae = 32
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(D+39)<<(uint(ae)%64) | base.I64_extend_i32_u(c+4)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(D+370)<<(uint(ae)%64) | base.I64_extend_i32_u(c+3)
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = Fn306(m, ap, aq, ao+2287, c+8)
	a = m.M
	E = ar
	goto n
x:
	F = m.Env.Malloc(m, u)
	a = m.M
	if F == 0 {
		goto o
	}
	h = F
	G = f
	goto y
z:
	at = m.G2
	k = h
	v = as
	H = f
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(at+377)<<32 | base.I64_extend_i32_u(b+52)
	au = m.G1
	Fn214(m, b+16, au+3861, b+56)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = av
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = bx
	I = H + -1
	if I != 0 {
		k = k + 12
		v = v + 8
		H = I
		goto C
	}
	Fn3387(m, b+16, h, f)
	a = m.M
	l = h
	J = f
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw == 0 {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.Env.Free(m, ax)
	a = m.M
E:
	K = J + -1
	if K != 0 {
		l = l + 12
		J = K
		goto D
	}
	goto A
s:
	O = m.Env.Malloc(m, w)
	a = m.M
	if O == 0 {
		goto p
	}
	i = O
	P = g
	goto t
u:
	aK = m.G2
	n = i
	x = aJ
	Q = g
F:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aK+39)<<32 | base.I64_extend_i32_u(b+52)
	aM = m.G1
	Fn214(m, b+16, aM+3861, b+56)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aN
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = by
	R = Q + -1
	if R != 0 {
		n = n + 12
		x = x + 4
		Q = R
		goto F
	}
	Fn3387(m, b+16, i, g)
	a = m.M
	o = i
	S = g
G:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if aO == 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	m.Env.Free(m, aP)
	a = m.M
H:
	T = S + -1
	if T != 0 {
		o = o + 12
		S = T
		goto G
	}
	goto v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(bq+379)<<32 | base.I64_extend_i32_u(b+56)
	bv = m.G1
	bw = Fn306(m, p, V, bv+3861, b+16)
	a = m.M
	if bw != 0 {
		goto r
	}
	j = aa
	q = Y
	z = z + 1
	goto c
q:
	bt = m.G1
	bu = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, p, bt+209296, 1)
	a = m.M
	e = bu
	goto a
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, aT, b, aU, d, aV, e, aq, Q, w, R, ar, aW, o, as, at int32
	var j, S, aX, aY, aZ, a0, au, h, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, k, av, aw, ax, x, ay, p, f, y, l, q, T int32
	var U, V, i, W, z, X, az, Y, Z, aa, ab, aA, aB, ac, A, B int32
	var C, D, E, F, r, G, bd, be, bf, bg, aC, aD, bh, bi, bj, bk int32
	var bl, bm, aE, bn, bo, bp, H, bq, c, br, bs, bt, bu, bv, bw, bx int32
	var s, by, bz, ad, bA, aF, bB, bC, bD, bE, ae, aG, af, bF, bG, bH int32
	var aH, bI, bJ, bK, bL, bM, bN, bO, bP, n int32
	var I, aI, ag, aJ, aK, aL, ah, aM, J, g, ai, aj, aN, t, ak, K int64
	var al, u, am, an, v, L, N, aO, O, aP, aQ, P, aR, ao, aS int64
	ap = 0
	aT = m.G0
	b = aT - 48
	m.G0 = b
	aU = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aV = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, aU+209476, 14)
	a = m.M
	if aV != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	Q = int32(uint32(e) >> (uint(aq) % 32))
	if Q == 0 {
		goto e
	}
	w = m.G2
	I = 32
	aI = base.I64_extend_i32_u(b + 40)
	ag = base.I64_extend_i32_u(w+39)<<(uint(I)%64) | aI
	aJ = base.I64_extend_i32_u(w+370) << (uint(I) % 64)
	aK = aJ | base.I64_extend_i32_u(b+15)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	o = 0
	as = ap
	at = ap
	aL = 0
l:
	j = o << (uint(aq&31) % 32)
	S = int32(int64(aW) + int64(j))
	if uint32(e) <= uint32(S) {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(ar+S<<3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	if o != 0 {
		goto n
	}
	aX = m.G1
	aY = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, aX+209490, 2)
	a = m.M
	if aY == 0 {
		goto c
	}
a:
	n = 1
b:
	m.G0 = b + 48
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	aS = ao | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	bI = m.G1
	bJ = Fn306(m, l1, l2, bI+38909, b+16)
	a = m.M
	if bJ != 0 {
		n = s
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	bM = m.G1
	bN = Fn306(m, l1, l2, bM+38888, b+16)
	a = m.M
	if bN != 0 {
		n = s
		goto b
	}
	bO = m.G1
	bP = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, bO+209069, 2)
	a = m.M
	n = bP
	goto b
e:
	s = 1
	by = m.G1
	bz = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, by+209068, s)
	a = m.M
	if bz != 0 {
		n = s
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ad != 0 {
		goto o
	}
	bA = m.G2
	ao = base.I64_extend_i32_u(bA+39) << 32
	goto d
p:
	bp = m.G1
	H = bp + 530616
	bq = m.G0
	c = bq - 32
	m.G0 = c
	if uint32(e) < uint32(j) {
		goto q
	}
	if uint32(e) < uint32(k) {
		goto r
	}
	br = m.G2
	O = base.I64_extend_i32_u(br+32) << 32
	if uint32(j) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	bs = m.G1
	Fn217(m, bs+1206, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	a7 = m.G1
	a8 = Fn306(m, l1, l2, a7+474075, b+16)
	a = m.M
	if a8 != 0 {
		goto a
	}
	if ah == -4398046511104 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(w+382)<<(uint(I)%64) | base.I64_extend_i32_u(b)
	a9 = m.G1
	ba = Fn306(m, l1, l2, a9+33201, b+16)
	a = m.M
	if ba != 0 {
		goto a
	}
t:
	bb = m.G1
	bc = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, bb+209496, 2)
	a = m.M
	if bc != 0 {
		goto a
	}
	k = int32(int64(R) + int64(j))
	if uint32(k) < uint32(R) {
		goto f
	}
	if uint32(e) < uint32(k) {
		goto f
	}
	av = o + 1
	aw = 3
	ax = ar + j<<(uint(aw)%32)
	x = ax + R<<(uint(aw)%32)
	ay = 0
	p = ax
	f = ay
	J = 0
	y = ay
	l = as
	q = at
	g = aL
g:
	if p != x {
		goto u
	}
	ac = f
	u = g
	am = J
	A = l
	B = q
	an = g
h:
	if am != 1 {
		goto i
	}
	if uint64(u) <= 8796093022207 {
		goto i
	}
	v = u
	C = x
	D = ac
	L = 0
	E = A
	F = A
	r = B
	G = B
	N = u
j:
	if y != 0 {
		goto v
	}
w:
	aC = base.I32_wrap_i64(int64(uint64(v) >> 43))
	aD = 255
	if E&aD == r&aD {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ | base.I64_extend_i32_u(b+14)
	bh = m.G1
	bi = Fn306(m, l1, l2, bh+2284, b+16)
	a = m.M
	if bi == 0 {
		goto k
	}
	goto a
n:
	if 18446739675663040511 < uint64(ah) {
		goto y
	}
	a3 = m.G1
	a4 = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, a3+209494, 2)
	a = m.M
	if a4 != 0 {
		goto a
	}
	goto c
m:
	aZ = m.G1
	a0 = m.G0
	au = 32
	h = a0 - au
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	a1 = m.G2
	aM = base.I64_extend_i32_u(a1+au) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aM | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aM | base.I64_extend_i32_u(h+12)
	a2 = m.G1
	Fn217(m, a2+1375, h+16, aZ+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a5 = m.G1
	a6 = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, a5+209492, 2)
	a = m.M
	if a6 != 0 {
		goto a
	}
	goto c
f:
	goto p
v:
	bf = m.G1
	bg = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, bf+208740, 2)
	a = m.M
	if bg != 0 {
		goto a
	}
	goto w
i:
	bd = m.G1
	be = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, bd+209068, 1)
	a = m.M
	if be != 0 {
		goto a
	}
	if av != Q {
		o = av
		as = l
		at = q
		aL = an
		goto l
	}
	goto e
u:
	T = f + 1
	U = p + 8
	ai = *(*int64)(unsafe.Add(a, uint32(p)))
	if J == 1 {
		goto z
	}
A:
	aj = ai
	V = f
B:
	aN = 1
	if U != x {
		goto C
	}
	ac = T
	u = aj
	am = aN
	A = V
	B = f
	an = g
	goto h
D:
	v = g
	C = U
	D = T
	L = 1
	E = l
	F = f
	r = q
	G = f
	N = ai
	goto j
z:
	if g == ai {
		aj = g
		V = l
		goto B
	}
	if 8796093022207 < uint64(g) {
		goto D
	}
	goto A
C:
	W = T
	ak = aj
	X = U
	Y = f
	aa = V
	i = W
	t = ak
	z = X
	az = Y
	Z = aa
E:
	K = *(*int64)(unsafe.Add(a, uint32(z)))
	if t == K {
		al = t
		ab = Z
		goto F
	}
	if 8796093022207 < uint64(t) {
		goto G
	}
	al = K
	ab = i
F:
	aA = i + 1
	aB = z + 8
	if aB != x {
		W = aA
		ak = al
		X = aB
		Y = i
		aa = ab
		i = W
		t = ak
		z = X
		az = Y
		Z = aa
		goto E
	}
	ac = aA
	u = al
	am = aN
	A = ab
	B = i
	an = K
	goto h
G:
	v = t
	C = z + 8
	D = i + 1
	L = 1
	E = Z
	F = i
	r = az
	G = i
	N = K
	goto j
k:
	if v&4398046511104 == 0 {
		goto H
	}
	bl = m.G1
	bm = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, bl+208742, 5)
	a = m.M
	if bm != 0 {
		goto a
	}
H:
	aE = y + 1
	aO = v & 4398046511103
	if aO == 0 {
		p = C
		f = D
		J = L
		y = aE
		l = F
		q = G
		g = N
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(w+381)<<(uint(I)%64) | aI
	bn = m.G1
	bo = Fn306(m, l1, l2, bn+33201, b+16)
	a = m.M
	if bo == 0 {
		p = C
		f = D
		J = L
		y = aE
		l = F
		q = G
		g = N
		goto g
	}
	goto a
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	bj = m.G1
	bk = Fn306(m, l1, l2, bj+2287, b+16)
	a = m.M
	if bk != 0 {
		goto a
	}
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	bx = m.G1
	Fn217(m, bx+1881, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	bv = m.G2
	aQ = base.I64_extend_i32_u(bv+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ | base.I64_extend_i32_u(c+8)
	bw = m.G1
	Fn217(m, bw+1881, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	bt = m.G2
	aP = base.I64_extend_i32_u(bt+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aP | base.I64_extend_i32_u(c+8)
	bu = m.G1
	Fn217(m, bu+1824, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = m.G2
	P = base.I64_extend_i32_u(bC+39) << 32
	aR = P | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	bD = m.G1
	bE = Fn306(m, l1, l2, bD+38977, b+16)
	a = m.M
	if bE != 0 {
		n = s
		goto b
	}
	if ad == 1 {
		ao = P
		goto d
	}
	ae = aF + 4
	aG = ad<<2 + -4
	af = 0
I:
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P | base.I64_extend_i32_u(b)
	bG = m.G1
	bH = Fn306(m, l1, l2, bG+38994, b+16)
	a = m.M
	if bH != 0 {
		goto a
	}
	aH = aG + -4
	if aH == 0 {
		ao = P
		goto d
	}
	ae = ae + 4
	aG = aH
	af = af + 1
	goto I
}
func Fn3447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, x, r, aj, ak, al, y, am, z, p, c, d int32
	var l, A, an, ao, s, B, C, D, E, F, n, ap, t, G, H, aq int32
	var ar, as, o, I, at, J, K, au, av, L, N, O, u, P, aw, q int32
	var ax, ay, v, Q, az, e, aA, aB, R, aC, aD, S, aE, aF, aG, aH int32
	var T, U, V, aI, f, aJ, aK, aL, aM, W, aN, g, aO, X, aP, h int32
	var aQ, aR, aS, aT, Y, aU, i, aV, w, Z, aW, j, aX, aa, ab, ac int32
	var aY, k, aZ int32
	var a0, a1, a2, a3, a4, a5, ad, ae int64
	af = m.G0
	b = af - 64
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag == 0 {
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ah == 1 {
		goto i
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0^2|a1 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ai == 2 {
		goto j
	}
	Fn3332(m, b, l1, l2+216, l3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 2 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 2 <= uint32(aj) {
		goto l
	}
	m.Env.Free(m, r)
	a = m.M
d:
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
a:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aa = m.G2
	ab = 32
	ae = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(aa+ab)<<(uint(ae)%64) | base.I64_extend_i32_u(b+60)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aa+358)<<(uint(ae)%64) | base.I64_extend_i32_u(b+28)
	ac = m.G1
	aY = m.G0
	k = aY - ab
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac + 1606
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ac + 526796
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(c) < uint32(w) {
		goto b
	}
	if uint32(w+1) < uint32(d) {
		goto b
	}
	Z = m.G1
	aW = m.G0
	j = aW - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z + 208036
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Z + 530824
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aT+369)<<32 | base.I64_extend_i32_u(b+28)
	Y = m.G1
	aU = m.G0
	i = aU - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y + 3000
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Y + 534108
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aR = m.G1
	aS = m.G1
	Fn296(m, aS+76355, 43, aR+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	X = m.G1
	aP = m.G0
	h = aP - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X + 206688
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X + 527552
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aM = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aM+369)<<32 | base.I64_extend_i32_u(b+60)
	W = m.G1
	aN = m.G0
	g = aN - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W + 3000
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W + 534108
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aK = m.G1
	aL = m.G1
	Fn296(m, aL+76355, 43, aK+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	T = m.G2
	U = 32
	ad = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(T+U)<<(uint(ad)%64) | base.I64_extend_i32_u(b+60)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(T+358)<<(uint(ad)%64) | base.I64_extend_i32_u(b+28)
	V = m.G1
	aI = m.G0
	f = aI - U
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V + 1606
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V + 526796
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aG = m.G1
	aH = m.G1
	Fn296(m, aH+76355, 43, aG+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aE = m.G1
	aF = m.G1
	Fn296(m, aF+76355, 43, aE+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G1
	Fn217(m, S+211340, 81, S+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	am = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = al + (am+-1)&-8 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	A = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, z, p, c, d, l)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an != 1 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ao&1 == 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(c) < uint32(s) {
		goto b
	}
	if uint32(s+1) < uint32(d) {
		goto b
	}
	B = m.G1
	Fn217(m, B+211340, 81, B+530856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto a
t:
	if t&1 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aB == 2 {
		goto n
	}
	Fn3332(m, b, l1, l2+216, l3)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 2 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3336(m, aC)
	a = m.M
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
v:
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if uint32(c) < uint32(l) {
		goto e
	}
	if uint32(l+1) < uint32(o) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	I = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	at = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if at == I {
		goto q
	}
	J = l2 + 216
	K = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K)+354)))
	if au != 1 {
		L = 0
		goto w
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K)+355)))
	L = av
w:
	Fn3162(m, b+40, l1, J, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 2 {
		q = N
		goto x
	}
	if O != 1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L&1 == 0 {
		v = u
		goto g
	}
	Fn3161(m, b+28, b, N, u, u, l1, J)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P != 2 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = aw
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 2 <= uint32(ax) {
		goto p
	}
	m.Env.Free(m, q)
	a = m.M
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
	goto a
z:
	ar = m.G1
	as = m.G1
	Fn296(m, as+76355, 43, ar+530808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
s:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3^2|a4 == 0 {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	D = 0
	E = d
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(c) < uint32(n) {
		goto b
	}
	if uint32(n+1) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ap == 2 {
		goto r
	}
	Fn3330(m, b+40, l1+656, l2+408, b, D)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G == 2 {
		goto t
	}
	if G&1 != 0 {
		goto v
	}
	if uint32(l) <= uint32(E) {
		goto c
	}
	if F == -1 {
		goto z
	}
	H = F + 1
	m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, z, p, c, H, l)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 0 {
		D = n
		E = H
		goto A
	}
	goto c
f:
	Q = m.G1
	az = m.G0
	e = az - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 207
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 209530
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q + 533628
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if uint32(v) < uint32(o) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
y:
	if P == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = ay
	goto g
u:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto a
}
func Fn3791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bW, b, d, bX, f, bY, c, bZ, y, K, aj, b0, p, b1, V, L int32
	var b2, aR, ak, b3, aS, b4, aT, b5, g, b6, aU, b7, b8, b9, ca, z int32
	var aV, A, aW, al, cb, aX, cc, cd, aY, aZ, am, a0, an, q, ao, ce int32
	var cf, cg, ch, ci, cj, ck, W, cl, cm, cn, co, j, X, a1, cp, cq int32
	var cr, B, N, ap, cs, r, ct, Y, O, cu, a2, aq, cv, a3, cw, a4 int32
	var cx, Z, cy, cz, C, P, ar, cA, s, cB, aa, Q, cC, a5, as, cD int32
	var a6, cE, a7, cF, ab, cG, cH, D, R, at, cI, t, cJ, ac, S, cK int32
	var a8, au, cL, a9, cM, ba, cN, e, cO, cP, bb, E, cQ, ad, bc, cR int32
	var x, av, bd, be, cS, bf, bg, aw, ax, cT, cU, cV, cW, cX, k, ay int32
	var bh, cY, bi, bj, cZ, c0, c1, bk, F, bl, G, bm, az, c2, bn, c3 int32
	var c4, bo, bp, aA, bq, aB, u, aC, c5, br, c6, ae, c7, c8, c9, da int32
	var db, dc, H, T, aD, dd, v, de, af, U, df, bs, aE, dg, bt, dh int32
	var bu, di, h, dj, bv, dk, dl, dm, dn, bw, I, bx, J, by, aF, do int32
	var bz, dp, dq, bA, bB, aG, bC, aH, w, aI, dr, bD, ds, ag, dt, du int32
	var i, aJ, bE, bF, bG, o, l, aK, aL, aM, dv, aN, bH, dw, aO, dx int32
	var bI, bJ, dy, bK, bL, dz, bM, bN, dA, bO, bP, dB, bQ, bR, dC, bS int32
	var bT, dD, bU, n, dE, ah, aP, dF, ai, aQ, dG int32
	var dH, dI, dJ, dK, dL, dM, bV, dN, dO, dP, dQ, dR, dS int64
	bW = m.G0
	b = bW - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bX != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	f = d + 80
	bY = *(*int32)(unsafe.Add(a, uint32(d)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bY == c {
		goto L
	}
M:
	bZ = m.G0
	y = bZ - 16
	m.G0 = y
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	if p == 0 {
		goto j
	}
	if uint32(p) < uint32(K) {
		goto N
	}
	if p == K {
		goto j
	}
O:
	b6 = m.G1
	Fn258(m, aj, K, p, K, b6+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aJ == 0 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if aJ != 1 {
		goto Q
	}
	switch bF + -43 {
	case 0, 2:
		goto a
	default:
	}
Q:
	bG = base.B2i32(bF == 43)
	o = bE + bG
	l = aJ - bG
	if uint32(l) < 9 {
		goto R
	}
	aK = l
	aL = o
	aM = 0
S:
	if aK == 0 {
		n = aM
		goto c
	}
	bV = base.I64_extend_i32_u(aM) * 10
	if base.I32_wrap_i64(int64(uint64(bV)>>32)) != 0 {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aN = dv + -48
	if 9 < uint32(aN) {
		goto a
	}
	bH = aN + base.I32_wrap_i64(bV)
	if uint32(aN) <= uint32(bH) {
		aK = aK + -1
		aL = aL + 1
		aM = bH
		goto S
	}
a:
	if c != 0 {
		goto T
	}
	aQ = 1
z:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
A:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dG + 1
	m.G0 = b + 48
	return
B:
	cr = m.G0
	B = cr - 16
	m.G0 = B
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(cs)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	if r == 0 {
		goto k
	}
	if uint32(r) < uint32(N) {
		goto U
	}
	if r == N {
		goto k
	}
V:
	cy = m.G1
	Fn258(m, ap, N, r, N, cy+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dK
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	i = a1
	goto b
d:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	dI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	j = l1 + 4
	if cn == c {
		a1 = j
		goto C
	}
	X = d + 68
	goto B
K:
	cj = m.G1
	ck = m.G0
	W = ck - 16
	m.G0 = W
	cl = m.G2
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(cl+69)<<32 | base.I64_extend_i32_u(W+15)
	cm = m.G1
	Fn217(m, cm+3861, W, cj+535772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	dH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	a1 = l1 + 4
	goto C
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aV == A {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+88))
	al = *(*int32)(unsafe.Add(a, uint32(z)+84))
	cb = Fn3196(m, l1)
	a = m.M
	if cb != 10 {
		goto W
	}
	if al == -1 {
		goto X
	}
	aX = 1
	aY = aX
	aZ = al + aX
Y:
	am = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(am) {
		goto Z
	}
	an = 1
D:
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = aZ
	q = an + aV
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = q
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto l
	}
	if uint32(q) < uint32(A) {
		goto aa
	}
	if q == A {
		goto l
	}
ab:
	cg = m.G1
	Fn258(m, ao, A, q, A, cg+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if uint32(g+-9) < 5 {
		goto e
	}
	if g == 32 {
		goto e
	}
	if uint32(g) < 133 {
		goto d
	}
	aU = int32(uint32(g) >> 8)
	switch aU + -22 {
	case 0:
		goto ad
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto ae
	case 26:
		goto af
	default:
	}
	if aU != 0 {
		goto d
	}
	b9 = m.G1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+462338+g&255))))
	if ca&1 == 0 {
		goto d
	}
	goto e
j:
	if p == K {
		goto ag
	}
	V = aj + p
	L = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if L <= -1 {
		goto ah
	}
	g = L & 255
m:
	m.G0 = y + 16
	goto ac
N:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aj+p))))
	if b1 < -64 {
		goto O
	}
	goto j
ai:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	g = aS<<6 | b5&63 | ak<<18&1835008
	goto m
ag:
	b4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(b4+32)<<32 | base.I64_extend_i32_u(y+4)
	aT = m.G1
	Fn217(m, aT+1099, y+8, aT+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	aR = b2 & 63
	ak = L & 31
	if !(4294967263 < uint32(L)) {
		g = ak<<6 | aR
		goto m
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	aS = aR<<6 | b3&63
	if 4294967280 <= uint32(L) {
		goto ai
	}
	g = aS | ak<<12
	goto m
ae:
	b7 = m.G1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+462338+g&255))))
	if b8&2 == 0 {
		goto d
	}
	goto e
af:
	if g != 12288 {
		goto d
	}
	goto e
ad:
	if g != 5760 {
		goto d
	}
	goto e
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if ch != c {
		goto M
	}
	goto d
g:
	goto aj
X:
	cd = m.G1
	Fn247(m, cd+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if aW != -1 {
		aY = aW + 1
		aZ = al
		goto Y
	}
	cc = m.G1
	Fn247(m, cc+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if !(2048 <= uint32(am)) {
		an = 2
		goto D
	}
	if uint32(am) < 65536 {
		goto ak
	}
	a0 = 4
al:
	an = a0
	goto D
ak:
	a0 = 3
	goto al
l:
	if q == A {
		goto g
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ao+q))))
	if -1 < cf {
		goto g
	}
	goto g
aa:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ao+q))))
	if ce < -64 {
		goto ab
	}
	goto l
n:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	dL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dM
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	if c9 == c {
		i = j
		goto b
	}
am:
	dc = m.G0
	H = dc - 16
	m.G0 = H
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(dd)+80))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	if v == 0 {
		goto o
	}
	if uint32(v) < uint32(T) {
		goto an
	}
	if v == T {
		goto o
	}
ao:
	dj = m.G1
	Fn258(m, aD, T, v, T, dj+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	goto n
aq:
	if uint32(Z) <= 47 {
		goto n
	}
	cz = m.G0
	C = cz - 16
	m.G0 = C
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(cA)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	if s == 0 {
		goto p
	}
	if uint32(s) < uint32(P) {
		goto ar
	}
	if s == P {
		goto p
	}
as:
	cG = m.G1
	Fn258(m, ar, P, s, P, cG+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if r == N {
		goto at
	}
	Y = ap + r
	O = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if O <= -1 {
		goto au
	}
	Z = O & 255
q:
	m.G0 = B + 16
	goto aq
U:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ap+r))))
	if ct < -64 {
		goto V
	}
	goto k
av:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	Z = a3<<6 | cx&63 | aq<<18&1835008
	goto q
at:
	cw = m.G2
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(cw+32)<<32 | base.I64_extend_i32_u(B+4)
	a4 = m.G1
	Fn217(m, a4+1099, B+8, a4+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	a2 = cu & 63
	aq = O & 31
	if !(4294967263 < uint32(O)) {
		Z = aq<<6 | a2
		goto q
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	a3 = a2<<6 | cv&63
	if 4294967280 <= uint32(O) {
		goto av
	}
	Z = a3 | aq<<12
	goto q
aw:
	if 57 < uint32(ab) {
		goto n
	}
	cH = m.G0
	D = cH - 16
	m.G0 = D
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(cI)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	if t == 0 {
		goto r
	}
	if uint32(t) < uint32(R) {
		goto ax
	}
	if t == R {
		goto r
	}
ay:
	cO = m.G1
	Fn258(m, at, R, t, R, cO+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if s == P {
		goto az
	}
	aa = ar + s
	Q = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if Q <= -1 {
		goto aA
	}
	ab = Q & 255
s:
	m.G0 = C + 16
	goto aw
ar:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(ar+s))))
	if cB < -64 {
		goto as
	}
	goto p
aB:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	ab = a6<<6 | cF&63 | as<<18&1835008
	goto s
az:
	cE = m.G2
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(cE+32)<<32 | base.I64_extend_i32_u(C+4)
	a7 = m.G1
	Fn217(m, a7+1099, C+8, a7+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	a5 = cC & 63
	as = Q & 31
	if !(4294967263 < uint32(Q)) {
		ab = as<<6 | a5
		goto s
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	a6 = a5<<6 | cD&63
	if 4294967280 <= uint32(Q) {
		goto aB
	}
	ab = a6 | as<<12
	goto s
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(E) <= uint32(cQ-ad) {
		goto E
	}
	bc = 1
	cR = m.G0
	x = cR - 16
	m.G0 = x
	av = E + ad
	if uint32(E) <= uint32(av) {
		goto aC
	}
	bd = 0
	Fn257(m, bd, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if 2048 <= uint32(e) {
		goto aE
	}
	E = 2
	goto t
aF:
	cP = base.B2i32(uint32(e) < 128)
	if cP == 0 {
		goto aD
	}
	E = 1
	goto t
r:
	if t == R {
		goto aG
	}
	ac = at + t
	S = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if S <= -1 {
		goto aH
	}
	e = S & 255
u:
	m.G0 = D + 16
	goto aF
ax:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(at+t))))
	if cJ < -64 {
		goto ay
	}
	goto r
aI:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	e = a9<<6 | cN&63 | au<<18&1835008
	goto u
aG:
	cM = m.G2
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(cM+32)<<32 | base.I64_extend_i32_u(D+4)
	ba = m.G1
	Fn217(m, ba+1099, D+8, ba+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	a8 = cK & 63
	au = S & 31
	if !(4294967263 < uint32(S)) {
		e = au<<6 | a8
		goto u
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	a9 = a8<<6 | cL&63
	if 4294967280 <= uint32(S) {
		goto aI
	}
	e = a9 | au<<12
	goto u
aE:
	if uint32(e) < 65536 {
		goto aJ
	}
	bb = 4
aK:
	E = bb
	goto t
aJ:
	bb = 3
	goto aK
E:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	k = cX + ad
	if uint32(e) < 128 {
		goto aL
	}
	ay = e&63 | -128
	bh = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(ay)
	cY = bh | 192
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cY)
v:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = E + ad
	bk = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(F)+80))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl == G {
		ae = bk
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+88))
	az = *(*int32)(unsafe.Add(a, uint32(F)+84))
	c2 = Fn3196(m, l1)
	a = m.M
	if c2 != 10 {
		goto aN
	}
	if az == -1 {
		goto aO
	}
	bn = 1
	bo = bn
	bp = az + bn
aP:
	aA = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aA) {
		goto aQ
	}
	aB = 1
F:
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = bo
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = bp
	u = aB + bl
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = u
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto w
	}
	if uint32(u) < uint32(G) {
		goto aR
	}
	if u == G {
		goto w
	}
aS:
	c7 = m.G1
	Fn258(m, aC, G, u, G, c7+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	goto E
aC:
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bf = 8
	bg = be << 1
	if uint32(av) < uint32(bg) {
		goto aU
	}
	aw = av
aV:
	if uint32(aw) < uint32(bf) {
		goto aW
	}
	ax = aw
aX:
	Fn3691(m, x+4, be, cS, ax, bc, bc)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cT != 1 {
		goto aY
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, cU, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aw = bg
	goto aV
aW:
	ax = bf
	goto aX
aY:
	cW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cW
	m.G0 = x + 16
	goto aT
aL:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(e)
	goto v
aM:
	bi = int32(uint32(e) >> 12)
	bj = bh&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ay)
		*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(bj)
		cZ = bi | 224
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cZ)
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bj)
	c0 = bi&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(c0)
	c1 = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c1)
	goto v
G:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 != c {
		goto B
	}
	goto ap
aZ:
	if ae == 0 {
		goto G
	}
	Fn3195(m, l1)
	a = m.M
	goto G
h:
	goto aZ
aO:
	c4 = m.G1
	Fn247(m, c4+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if bm != -1 {
		bo = bm + 1
		bp = az
		goto aP
	}
	c3 = m.G1
	Fn247(m, c3+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if !(2048 <= uint32(aA)) {
		aB = 2
		goto F
	}
	if uint32(aA) < 65536 {
		goto a0
	}
	bq = 4
a1:
	aB = bq
	goto F
a0:
	bq = 3
	goto a1
w:
	if u == G {
		ae = bk
		goto h
	}
	br = 1
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(aC+u))))
	if -1 < c6 {
		ae = br
		goto h
	}
	ae = br
	goto h
aR:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(aC+u))))
	if c5 < -64 {
		goto aS
	}
	goto w
a2:
	i = j
	goto b
f:
	bw = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(I)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == J {
		ag = bw
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(I)+84))
	do = Fn3196(m, l1)
	a = m.M
	if do != 10 {
		goto a3
	}
	if aF == -1 {
		goto a4
	}
	bz = 1
	bA = bz
	bB = aF + bz
a5:
	aG = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aG) {
		goto a6
	}
	aH = 1
H:
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = bB
	w = aH + bx
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = w
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 0 {
		goto x
	}
	if uint32(w) < uint32(J) {
		goto a7
	}
	if w == J {
		goto x
	}
a8:
	dt = m.G1
	Fn258(m, aI, J, w, J, dt+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if uint32(h+-9) < 5 {
		goto f
	}
	if h == 32 {
		goto f
	}
	if uint32(h) < 133 {
		i = j
		goto b
	}
	bv = int32(uint32(h) >> 8)
	switch bv + -22 {
	case 0:
		goto ba
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		i = j
		goto b
	case 10:
		goto bb
	case 26:
		goto bc
	default:
	}
	if bv != 0 {
		i = j
		goto b
	}
	dk = m.G1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+462338+h&255))))
	if dl&1 == 0 {
		i = j
		goto b
	}
	goto f
o:
	if v == T {
		goto bd
	}
	af = aD + v
	U = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if U <= -1 {
		goto be
	}
	h = U & 255
y:
	m.G0 = H + 16
	goto a9
an:
	de = int32(*(*int8)(unsafe.Add(a, uint32(aD+v))))
	if de < -64 {
		goto ao
	}
	goto o
bf:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	h = bt<<6 | di&63 | aE<<18&1835008
	goto y
bd:
	dh = m.G2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(dh+32)<<32 | base.I64_extend_i32_u(H+4)
	bu = m.G1
	Fn217(m, bu+1099, H+8, bu+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bs = df & 63
	aE = U & 31
	if !(4294967263 < uint32(U)) {
		h = aE<<6 | bs
		goto y
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bt = bs<<6 | dg&63
	if 4294967280 <= uint32(U) {
		goto bf
	}
	h = bt | aE<<12
	goto y
bb:
	dm = m.G1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+462338+h&255))))
	if dn&2 == 0 {
		i = j
		goto b
	}
	goto f
bc:
	if h != 12288 {
		i = j
		goto b
	}
	goto f
ba:
	if h != 5760 {
		i = j
		goto b
	}
	goto f
I:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if du != c {
		goto am
	}
	goto a2
bg:
	if ag == 0 {
		goto I
	}
	Fn3195(m, l1)
	a = m.M
	goto I
i:
	goto bg
a4:
	dq = m.G1
	Fn247(m, dq+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if by != -1 {
		bA = by + 1
		bB = aF
		goto a5
	}
	dp = m.G1
	Fn247(m, dp+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	if !(2048 <= uint32(aG)) {
		aH = 2
		goto H
	}
	if uint32(aG) < 65536 {
		goto bh
	}
	bC = 4
bi:
	aH = bC
	goto H
bh:
	bC = 3
	goto bi
x:
	if w == J {
		ag = bw
		goto i
	}
	bD = 1
	ds = int32(*(*int8)(unsafe.Add(a, uint32(aI+w))))
	if -1 < ds {
		ag = bD
		goto i
	}
	ag = bD
	goto i
a7:
	dr = int32(*(*int8)(unsafe.Add(a, uint32(aI+w))))
	if dr < -64 {
		goto a8
	}
	goto x
bj:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if c != 0 {
		goto bk
	}
	aP = 1
J:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dP
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto A
R:
	if l == 0 {
		n = 0
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aO = dw + -48
	if 9 < uint32(aO) {
		goto a
	}
	if l == 1 {
		n = aO
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bI = dx + -48
	if 9 < uint32(bI) {
		goto a
	}
	bJ = bI + aO*10
	if l == 2 {
		n = bJ
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bK = dy + -48
	if 9 < uint32(bK) {
		goto a
	}
	bL = bK + bJ*10
	if l == 3 {
		n = bL
		goto c
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	bM = dz + -48
	if 9 < uint32(bM) {
		goto a
	}
	bN = bM + bL*10
	if l == 4 {
		n = bN
		goto c
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	bO = dA + -48
	if 9 < uint32(bO) {
		goto a
	}
	bP = bO + bN*10
	if l == 5 {
		n = bP
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	bQ = dB + -48
	if 9 < uint32(bQ) {
		goto a
	}
	bR = bQ + bP*10
	if l == 6 {
		n = bR
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	bS = dC + -48
	if 9 < uint32(bS) {
		goto a
	}
	bT = bS + bR*10
	if l == 7 {
		n = bT
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	bU = dD + -48
	if 9 < uint32(bU) {
		goto a
	}
	n = bU + bT*10
	goto c
bl:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = m.Env.Malloc(m, c)
	a = m.M
	if ah == 0 {
		goto bl
	}
	if c == 0 {
		aP = ah
		goto J
	}
	base.MemoryCopy(m, ah, dE, c)
	aP = ah
	goto J
T:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = m.Env.Malloc(m, c)
	a = m.M
	if ai == 0 {
		goto bj
	}
	if c == 0 {
		aQ = ai
		goto z
	}
	base.MemoryCopy(m, ai, dF, c)
	aQ = ai
	goto z
}
