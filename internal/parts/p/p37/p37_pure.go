//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p36"
	"unsafe"
)

func Fn269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bt, E, G, Q, c, D, an, ao, T, ap, aq, F, f, bu, H, ar int32
	var U, V, as, at, au, av, W, X, aw, ax, ay, az, Y, aA, Z, aa int32
	var aB, aC, bv, R, aD, ab, aE, aF, ac, aG, b, aH, ad, ae, aI, af int32
	var aJ, aK, aL, aM, aN, g, ag, bw, aO, ah, ai, I, aP, aj, ak, aQ int32
	var aR, bx, J, aS, by, aT, al, aU, aV, aW, aX, K, aY, bz, j, bA int32
	var h, aZ, a0, a1, a2, a3, a4, a5, a6, bB, L, am, bC, a7, a8, S int64
	var bD, N, k, l, n, o, p, q, r, s, d, t, bE, a9, bF, ba int64
	var bb, bG, bH, bc, bd, be, bf, bg, bh, bi, bI, i, bj, bk, bl, bm int64
	var bn, bo, bp, O, bJ, P, u, v, w, x, y, z, A, B, e, C int64
	var bK, bq, bL, br, bs, bM, bN, bO, bP int64
	bt = m.G0
	E = bt - 16
	m.G0 = E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = G + 1
	if Q == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = c + 1
	an = int32(uint32(D) >> 3)
	ao = an * 7
	if uint32(c) < 8 {
		goto e
	}
	T = ao
f:
	if uint32(Q) <= uint32(int32(uint32(T)>>1)) {
		goto g
	}
	ap = T + 1
	if uint32(ap) < uint32(Q) {
		goto h
	}
	aq = ap
i:
	Fn293(m, E, 8, aq)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		K = F
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto j
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	a6 = -1
	bB = *(*int64)(unsafe.Add(a, uint32(H)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = G
	U = 0
	V = H
	am = (bB ^ a6) & -9187201950435737472
k:
	if am != 0 {
		X = U
		aw = V
		S = am
		goto l
	}
	as = U
	at = V
m:
	au = 8
	av = as + au
	W = at + au
	bC = *(*int64)(unsafe.Add(a, uint32(W)))
	a7 = -9187201950435737472
	a8 = bC & a7
	if a8 == a7 {
		as = av
		at = W
		goto m
	}
	X = av
	aw = W
	S = a8 ^ -9187201950435737472
l:
	ax = 3
	ay = int32(uint32(base.I32_wrap_i64(base.I64_ctz(S)))>>(uint(ax)%32)) + X
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(H-ay<<(uint(ax)%32)+-8))))
	N = L ^ bD
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	s = (N<<(uint(k)%64) | N&l<<(uint(n)%64) | (N&o<<(uint(p)%64) | N&q<<(uint(r)%64)) | (int64(uint64(L)>>(uint(r)%64))&q | int64(uint64(L)>>(uint(p)%64))&o | (int64(uint64(L)>>(uint(n)%64))&l | int64(uint64(L)>>(uint(k)%64))))) * -6364136223846793006
	d = s<<(uint(k)%64) | s&l<<(uint(n)%64) | (s&o<<(uint(p)%64) | s&q<<(uint(r)%64)) | (int64(uint64(s)>>(uint(r)%64))&q | int64(uint64(s)>>(uint(p)%64))&o | (int64(uint64(s)>>(uint(n)%64))&l | int64(uint64(s)>>(uint(k)%64)))) ^ N*3278503208170049880
	t = (d<<(uint(k)%64) | d&l<<(uint(n)%64) | (d&o<<(uint(p)%64) | d&q<<(uint(r)%64)) | (int64(uint64(d)>>(uint(r)%64))&q | int64(uint64(d)>>(uint(p)%64))&o | (int64(uint64(d)>>(uint(n)%64))&l | int64(uint64(d)>>(uint(k)%64))))) * (h ^ a6)
	az = base.I32_wrap_i64(base.I64_rotl(t<<(uint(k)%64)|t&l<<(uint(n)%64)|(t&o<<(uint(p)%64)|t&q<<(uint(r)%64))|(int64(uint64(t)>>(uint(r)%64))&q|int64(uint64(t)>>(uint(p)%64))&o|(int64(uint64(t)>>(uint(n)%64))&l|int64(uint64(t)>>(uint(k)%64))))^d*(h<<(uint(aZ)%64)|h&a0<<(uint(a1)%64)|(h&a2<<(uint(a3)%64)|h&a4<<(uint(a5)%64))|(int64(uint64(h)>>(uint(a5)%64))&a4|int64(uint64(h)>>(uint(a3)%64))&a2|(int64(uint64(h)>>(uint(a1)%64))&a0|int64(uint64(h)>>(uint(aZ)%64))))), d))
	Y = F & az
	bE = *(*int64)(unsafe.Add(a, uint32(f+Y)))
	a9 = bE & -9187201950435737472
	if a9 != 0 {
		bb = a9
		aB = Y
		goto n
	}
	aA = Y
	Z = 8
o:
	aa = (aA + Z) & F
	bF = *(*int64)(unsafe.Add(a, uint32(f+aa)))
	ba = bF & -9187201950435737472
	if ba == 0 {
		aA = aa
		Z = Z + 8
		goto o
	}
	bb = ba
	aB = aa
n:
	aC = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bb)))>>3) + aB) & F
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f+aC))))
	if bv < 0 {
		R = aC
		goto p
	}
	bG = *(*int64)(unsafe.Add(a, uint32(f)))
	R = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG&-9187201950435737472))) >> 3)
p:
	aD = int32(uint32(az) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+R))) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(f+(R+-8)&F+8))) = uint8(aD)
	ab = -1
	aE = 3
	bH = *(*int64)(unsafe.Add(a, uint32(H+(ay^ab)<<(uint(aE)%32))))
	*(*int64)(unsafe.Add(a, uint32(f+(R^ab)<<(uint(aE)%32)))) = bH
	aF = ar + ab
	if aF != 0 {
		ar = aF
		U = X
		V = aw
		am = (S + -1) & S
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bu - G
	ac = -1
	if c == 0 {
		K = ac
		goto a
	}
	aG = (c<<3 + 15) & -8
	if c+aG == -9 {
		K = ac
		goto a
	}
	m.Env.Free(m, H-aG)
	a = m.M
	K = ac
a:
	m.G0 = E + 16
	return K
d:
	aY = m.G1
	bz = m.G0
	j = bz - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY + 86859
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aY + 523016
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if D != 0 {
		goto q
	}
	aX = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX - G
	K = -1
	goto a
e:
	T = c
	goto f
h:
	aq = Q
	goto i
q:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = 0
	ad = an + base.B2i32(D&7 != aH)
	if ad == 1 {
		aM = aH
		goto s
	}
	ae = 0
	aI = ad & 1073741822
t:
	af = b + ae
	bc = *(*int64)(unsafe.Add(a, uint32(af)))
	bd = -1
	be = 7
	bf = 72340172838076673
	bg = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(af))) = int64(uint64(bc^bd)>>(uint(be)%64))&bf + (bc | bg)
	aJ = af + 8
	bh = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = int64(uint64(bh^bd)>>(uint(be)%64))&bf + (bh | bg)
	aK = ae + 16
	aL = aI + -2
	if aL != 0 {
		ae = aK
		aI = aL
		goto t
	}
	if ad&1 == 0 {
		goto u
	}
	aM = aK
s:
	aN = b + aM
	bi = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = int64(uint64(bi^-1)>>7)&72340172838076673 + (bi | 9187201950435737471)
u:
	if uint32(D) < 8 {
		goto v
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+D))) = bI
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	bj = 56
	bk = 65280
	bl = 40
	bm = 16711680
	bn = 24
	bo = 4278190080
	bp = 8
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = 0
w:
	ag = b + g
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bw != 128 {
		goto c
	}
	aO = 3
	ah = b + (g^-1)<<(uint(aO)%32)
x:
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(b-g<<(uint(aO)%32)+-8))))
	P = O ^ bJ
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	B = (P<<(uint(u)%64) | P&v<<(uint(w)%64) | (P&x<<(uint(y)%64) | P&z<<(uint(A)%64)) | (int64(uint64(O)>>(uint(A)%64))&z | int64(uint64(O)>>(uint(y)%64))&x | (int64(uint64(O)>>(uint(w)%64))&v | int64(uint64(O)>>(uint(u)%64))))) * -6364136223846793006
	e = B<<(uint(u)%64) | B&v<<(uint(w)%64) | (B&x<<(uint(y)%64) | B&z<<(uint(A)%64)) | (int64(uint64(B)>>(uint(A)%64))&z | int64(uint64(B)>>(uint(y)%64))&x | (int64(uint64(B)>>(uint(w)%64))&v | int64(uint64(B)>>(uint(u)%64)))) ^ P*3278503208170049880
	C = (e<<(uint(u)%64) | e&v<<(uint(w)%64) | (e&x<<(uint(y)%64) | e&z<<(uint(A)%64)) | (int64(uint64(e)>>(uint(A)%64))&z | int64(uint64(e)>>(uint(y)%64))&x | (int64(uint64(e)>>(uint(w)%64))&v | int64(uint64(e)>>(uint(u)%64))))) * (i ^ -1)
	ai = base.I32_wrap_i64(base.I64_rotl(C<<(uint(u)%64)|C&v<<(uint(w)%64)|(C&x<<(uint(y)%64)|C&z<<(uint(A)%64))|(int64(uint64(C)>>(uint(A)%64))&z|int64(uint64(C)>>(uint(y)%64))&x|(int64(uint64(C)>>(uint(w)%64))&v|int64(uint64(C)>>(uint(u)%64))))^e*(i<<(uint(bj)%64)|i&bk<<(uint(bl)%64)|(i&bm<<(uint(bn)%64)|i&bo<<(uint(bp)%64))|(int64(uint64(i)>>(uint(bp)%64))&bo|int64(uint64(i)>>(uint(bn)%64))&bm|(int64(uint64(i)>>(uint(bl)%64))&bk|int64(uint64(i)>>(uint(bj)%64))))), e))
	I = c & ai
	bK = *(*int64)(unsafe.Add(a, uint32(b+I)))
	bq = bK & -9187201950435737472
	if bq != 0 {
		aQ = I
		bs = bq
		goto y
	}
	aP = I
	aj = 8
z:
	ak = (aP + aj) & c
	bL = *(*int64)(unsafe.Add(a, uint32(b+ak)))
	br = bL & -9187201950435737472
	if br == 0 {
		aP = ak
		aj = aj + 8
		goto z
	}
	aQ = ak
	bs = br
y:
	aR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bs)))>>3) + aQ) & c
	bx = int32(*(*int8)(unsafe.Add(a, uint32(b+aR))))
	if bx < 0 {
		J = aR
		goto A
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	J = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bM&-9187201950435737472))) >> 3)
A:
	if uint32((J-I^(g-I))&c) < 8 {
		goto B
	}
	aS = b + J
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = int32(uint32(ai) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(b+(J+-8)&c+8))) = uint8(aT)
	al = b + (J^-1)<<3
	if by != 255 {
		goto C
	}
	aU = 255
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aU)
	bN = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(al))) = bN
c:
	if g != c {
		g = g + 1
		goto w
	}
	if uint32(c) < 8 {
		goto D
	}
	aW = ao
E:
	aX = aW
	goto r
v:
	if D == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, b, D)
	goto b
B:
	aV = int32(uint32(ai) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aV)
	goto c
C:
	bO = *(*int64)(unsafe.Add(a, uint32(ah)))
	bP = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = bP
	*(*int64)(unsafe.Add(a, uint32(al))) = bO
	goto x
D:
	aW = c
	goto E
}
func Fn447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bM, b, bN, bO, L, bP, q, bQ, bR, bS, bT, bU, f, bV, bW, bX int32
	var bY, ax, N, w, bZ, b0, b1, b2, b3, O, P, r, b4, b5, Q, b6 int32
	var e, ay, az, b7, b8, x, b9, ca, cb, cc, cd, y, aA, ce, aB, c int32
	var cf, z, n, cg, R, aC, ch, aD, aE, aF, aG, h, i, aH, aI, aJ int32
	var aK, aL, o, s, A, aM, aN, B, aO, aP, aQ, aR, aS, S, T, j int32
	var p, aT, aU, ci, C, cj, aV, aW, ck, U, D, V, aX, aY, aZ, W int32
	var E, a0, cl, a1, F, a2, cm, a3, d, cn, X, a4, co, a5, G, Y int32
	var a6, Z, H, cp, k, aa, a7, cq, a8, ab, cr, cs, ct, cu, cv, cw int32
	var ac, a9, ba, cx, bb, cy, bc, I, ad, bd, ae, J, cz, l, af, be int32
	var cA, bf, ag, cB, cC, cD, cE, cF, cG, ah, bg, ai, cH, aj, bh, bi int32
	var ak, al, g, bj, am, bk, bl, bm, bn, an, t, bo, bp, bq, br, bs int32
	var bt, bu, u, bv, bw, bx int32
	var cI, cJ, cK, cL, by, cM, cN, cO, cP, cQ, cR, cS, cT, v, ao, bz int64
	var cU, bA, cV, bB, cW, ap, cX, cY, bC, aq, K, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, ar, bD, c8, c9, as, bE, da, db, at, bF, au, bG int64
	var bH, bI, av, bJ, bK, aw, bL, dc int64
	_ = cj
	bM = m.G0
	b = bM - 176
	m.G0 = b
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	L = bO & 16777216
	if L != 0 {
		f = l1
		goto g
	}
	bP = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < q {
		goto d
	}
	bQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(bQ))) = q + 1
	if q == 1073741823 {
		goto d
	}
	bR = m.G30
	*(*int32)(unsafe.Add(a, uint32(bR))) = q
	if q != 0 {
		goto d
	}
	bS = m.G30
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
d:
	Fn457(m, b+104, l1)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bT == 0 {
		goto o
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 176
	return
g:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[0])))
	if bW == 2 {
		goto p
	}
	Fn458(m)
	a = m.M
p:
	bX = m.G1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[1]))))
	if bY != 0 {
		goto q
	}
	ax = 0
	N = m.Env.PyLong_AsNativeBytes(m, f, ax, ax, int32(1))
	a = m.M
	if -1 < N {
		goto r
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto s
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2])))
	if b1 == 2 {
		goto t
	}
	Fn187(m, b+175)
	a = m.M
t:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[3])))
	if b0 != b3 {
		goto u
	}
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = bU
	goto g
h:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
b:
	bv = 4
	Fn3112(m, l0+bv, u, b+bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if L != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto a
	}
	goto h
c:
	if L != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu == 0 {
		goto h
	}
	goto a
i:
	if ao&255 == 0 {
		goto v
	}
	bs = 0
w:
	Fn3112(m, l0+4, bs, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.Env.PyLong_FreeExport(m, b+80)
	a = m.M
	goto c
j:
	if uint32(i) <= uint32(g) {
		br = g
		goto x
	}
	bI = cU<<(uint(bH)%64) | bG
	bj = (i - g) & 3
	if bj != 0 {
		goto y
	}
	an = g
	bK = bI
z:
	if 4294967292 < uint32(g-i) {
		goto A
	}
	t = h + an<<2
	bo = an
	aw = bK
B:
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(aw)
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(t+8))) = bL
	bp = 4
	dc = int64(uint64(aw) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(t+bp))) = uint32(dc)
	bq = bo + bp
	if i != bq {
		t = t + 16
		bo = bq
		aw = bL
		goto B
	}
A:
	br = i
x:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	goto i
e:
	g = al
	bG = au
	bH = base.I64_extend_i32_u(ak)
	goto j
C:
	*(*uint32)(unsafe.Add(a, uint32(h+p<<2))) = uint32(at)
	ak = j + -2
	al = p + 1
	au = int64(uint64(at) >> 32)
	goto e
k:
	ak = bh | 30
	al = bi
	au = bF
	goto e
D:
	if R&1 != 0 {
		ak = j
		al = p
		au = K
		goto e
	}
	db = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	at = db<<(uint(base.I64_extend_i32_u(j))%64) | K
	if 1 < uint32(j) {
		goto C
	}
	bh = j
	bi = p
	bF = at
	goto k
E:
	if -1 < v {
		goto F
	}
	a4 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	c7 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c7
	a5 = 0
	G = 1
	Y = a5
	a6 = 4
	ar = 0 - v
	Z = a5
G:
	if G+-1 != Z {
		ac = a6
		a9 = Z
		goto l
	}
	H = b + 144
	cp = m.G0
	k = cp - 16
	m.G0 = k
	aa = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	cq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a8 = a7 << 1
	if uint32(aa) < uint32(a8) {
		goto H
	}
	ab = aa
I:
	Fn2992(m, k+aa, a7, cq, ab)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cr != 1 {
		goto J
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, cs, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	X = b + 32
	c4 = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	goto c
u:
	F = b + 24
	a2 = 0
	cm = m.G0
	a3 = 48
	d = cm - a3
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a2)
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cn)
	Fn3039(m, d+36, d+47)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = c2
	m.G0 = d + a3
	goto m
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = m.Env.PyLong_AsNativeBytes(m, f, C, P&2147483644, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	aV = 2
	aW = C + r<<(uint(aV)%32)
	ck = *(*int32)(unsafe.Add(a, uint32(aW+-4)))
	if -1 < ck {
		u = aV
		goto b
	}
	U = 0
	D = C
	V = r << 2
L:
	if V == 0 {
		u = U
		goto b
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aX - aY
	aZ = V + -4
	W = D + 4
	if aY == aX {
		D = W
		V = aZ
		goto L
	}
	if W == aW {
		u = U
		goto b
	}
	E = W
	a0 = aZ
M:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cl ^ -1
	a1 = a0 + -4
	if a1 != 0 {
		E = E + 4
		a0 = a1
		goto M
	}
	u = U
	goto b
N:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aU == 0 {
		goto O
	}
	Fn194(m, aU, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b8 = m.Env.PyLong_Export(m, f, b+56)
	a = m.M
	if -1 < b8 {
		goto P
	}
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto Q
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[2])))
	if cb == 2 {
		goto R
	}
	Fn187(m, b+175)
	a = m.M
R:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	if ca == cd {
		goto S
	}
	y = b + 112
	aA = 0
	ce = m.G0
	aB = 48
	c = ce - aB
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aA)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cf)
	Fn3039(m, c+36, c+47)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = cP
	m.G0 = c + aB
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = b + 112
	cQ = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	goto c
U:
	O = 4
	P = N + 3
	r = int32(uint32(P) >> 2)
	Fn3040(m, b+104, 0, O, r, O, O)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b4 == 1 {
		goto N
	}
	if -1 < P {
		goto K
	}
	b5 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(b5)
	Q = m.G1
	b6 = m.G0
	e = b6 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 475994
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 525556
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 104
	ay = m.G2
	by = 32
	az = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(ay+28)<<(uint(by)%64) | base.I64_extend_i32_u(e+az)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ay+az)<<(uint(by)%64) | base.I64_extend_i32_u(e)
	b7 = m.G1
	Fn217(m, b7+3518, e+16, Q+525572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn189(m, b+24)
	a = m.M
	goto m
r:
	if N != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	u = 2
	goto b
S:
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto E
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	bz = int64(uint64(ao) >> 32)
	if bz != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 17179869184
	goto i
Q:
	Fn189(m, b+112)
	a = m.M
	goto T
V:
	R = base.I32_wrap_i64(bz)
	aC = R + -1
	ch = *(*int32)(unsafe.Add(a, uint32(n+aC<<2)))
	aD = aC*30 - base.I32_clz(ch)
	if aD == -32 {
		h = 4
		i = 0
		goto W
	}
	aE = int32(uint32(aD+31)>>5) + 1
	aF = aE << 2
	aG = m.Env.Malloc(m, aF)
	a = m.M
	if aG == 0 {
		goto X
	}
	h = aG
	i = aE
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	aH = R << 2
	aI = aH + -4
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(n+aI))))
	if aI != 0 {
		goto Y
	}
	bA = 0
	g = 0
	bG = bA
	bH = bA
	goto j
X:
	Fn194(m, 4, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aJ = aH + -8
	if aJ == 0 {
		cV = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
		aK = 0
		bh = aK
		bi = aK
		bF = cV
		goto k
	}
	aL = 0
	o = n
	s = aL
	A = aL
	bB = 0
	aM = (int32(uint32(aJ)>>2) + 1) & 2147483646
Z:
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	ap = cW<<(uint(base.I64_extend_i32_u(s))%64) | bB
	if 1 < uint32(s) {
		goto aa
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(o)+4)))
	aN = s | 30
	aR = o + 8
	aS = aN
	S = A
	aq = cX<<(uint(base.I64_extend_i32_u(aN))%64) | ap
ab:
	*(*uint32)(unsafe.Add(a, uint32(h+S<<2))) = uint32(aq)
	T = aR
	j = aS + -2
	p = S + 1
	K = int64(uint64(aq) >> 32)
ac:
	aT = aM + -2
	if aT == 0 {
		goto D
	}
	o = T
	s = j
	A = p
	bB = K
	aM = aT
	goto Z
aa:
	*(*uint32)(unsafe.Add(a, uint32(h+A<<2))) = uint32(ap)
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(o)+4)))
	B = s + -2
	bC = cY<<(uint(base.I64_extend_i32_u(B))%64) | int64(uint64(ap)>>32)
	aO = o + 8
	aP = 1
	aQ = A + aP
	if uint32(aP) < uint32(B) {
		aR = aO
		aS = B
		S = aQ
		aq = bC
		goto ab
	}
	T = aO
	j = B | 30
	p = aQ
	K = bC
	goto ac
O:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cH
	da = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	goto c
F:
	if v != 0 {
		goto ad
	}
	ba = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	c8 = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	ai = 1
	goto f
ae:
	ai = 0
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(ac+Y))) = base.I32_wrap_i64(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	bD = int64(uint64(ar) >> 32)
	if bD != 0 {
		G = G + 1
		Y = Y + 4
		a6 = ac
		ar = bD
		Z = a9
		goto G
	}
	goto ae
af:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ac = cv
	a9 = cw
	goto l
H:
	ab = a8
	goto I
J:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cu
	m.G0 = k + 16
	goto af
ad:
	bb = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cy
	c9 = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	bc = 0
	I = 1
	ad = bc
	bd = 4
	as = v
	ae = bc
ag:
	if I+-1 != ae {
		ah = bd
		bg = ae
		goto n
	}
	J = b + 144
	cz = m.G0
	l = cz - 16
	m.G0 = l
	af = 4
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bf = be << 1
	if uint32(af) < uint32(bf) {
		goto ah
	}
	ag = af
ai:
	Fn2992(m, l+af, be, cA, ag)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cB != 1 {
		goto aj
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cC, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ai = 2
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(ah+ad))) = base.I32_wrap_i64(as)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	bE = int64(uint64(as) >> 32)
	if base.B2i32(bE == 0) == 0 {
		I = I + 1
		ad = ad + 4
		bd = ah
		as = bE
		ae = bg
		goto ag
	}
	goto ak
al:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ah = cF
	bg = cG
	goto n
ah:
	ag = bf
	goto ai
aj:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cE
	m.G0 = l + 16
	goto al
y:
	am = h + g<<2
	bk = g
	av = bI
	bl = bj
am:
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(av)
	bJ = int64(uint64(av) >> 32)
	bm = bk + 1
	bn = bl + -1
	if bn != 0 {
		am = am + 4
		bk = bm
		av = bJ
		bl = bn
		goto am
	}
	an = bm
	bK = bJ
	goto z
v:
	bs = 2
	goto w
}
func Fn1030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, e, aq, ar, as, at, au, av, aw, G, ax, H, d, z, h int32
	var ay, r, A, az, aA, aB, aC, aD, l, aE, aF, j, n, s, B, t int32
	var o, aG, aH, aI, I, aJ, u, J, K, aK, L, aL, p, aM, N, v int32
	var O, aN, aO, C, aP, f, P, Q, aQ, aR, R, S, T, aS, aT, aU int32
	var D, U, aV, aW, g, E, w, aX, aY, aZ, a0, a1, x, V, a2, W int32
	var c, a3, X, Y, Z, aa, a4, a5, a6, a7, q, a8, a9, y, ab, ac int32
	var ad, ba, ae, af, bb, ag, ah, bc, k, F, ai, bd, be, bf, aj, ak int32
	var al, am, an, i int32
	var bg, bh, bi, bj, bk, bl, bm, ao, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5 int64
	ap = m.G0
	b = ap - 256
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+17)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z != -2147483588 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto s
	}
	A = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
t:
	aC = m.G1
	Fn1031(m, b+208, d, aC+204889, 4, b+32)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if bh != 1 {
		goto u
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
b:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	b1 = *(*int64)(unsafe.Add(a, uint32(e)))
	if b1 == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bc == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+32))
	F = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if F == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai == 0 {
		goto w
	}
	m.T0[ai].(func(*base.Module, int32))(m, F)
	a = m.M
w:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bd == 0 {
		goto a
	}
	m.Env.Free(m, F)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b5
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		i = al
		goto c
	}
	an = m.G15
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	i = an
c:
	m.G0 = b + 256
	return i
d:
	E = m.Env.PyDict_SetItem(m, d, l, g)
	a = m.M
	if -1 < E {
		goto i
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto x
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	if aZ == 2 {
		goto y
	}
	Fn187(m, b+255)
	a = m.M
y:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	if aY == a1 {
		goto z
	}
	x = b + 216
	V = 0
	a2 = m.G0
	W = 48
	c = a2 - W
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(V)
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a3)
	Fn3039(m, c+36, c+47)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bq
	m.G0 = c + W
	br = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
i:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if E < 0 {
		goto l
	}
A:
	Fn1000(m, b+88, l1, au)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto B
	}
	q = b + 88
C:
	bA = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	goto b
D:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	if aT == 2 {
		goto E
	}
	Fn1032(m, b+255)
	a = m.M
E:
	aU = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[9])))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		g = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[9])))
	g = aW
	goto d
p:
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741824 <= S {
		i = R
		goto c
	}
	T = m.G15
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	i = T
	goto c
q:
	aR = m.G1
	Fn167(m, aR+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	C = m.G1
	aP = m.G0
	f = aP - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 461977
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C + 495508
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 255
	P = m.G2
	ao = 32
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(P+28)<<(uint(ao)%64) | base.I64_extend_i32_u(f+Q)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(P+Q)<<(uint(ao)%64) | base.I64_extend_i32_u(f)
	aQ = m.G1
	Fn217(m, aQ+3518, f+16, C+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 132
	aA = Fn1001(m, z, b+48)
	a = m.M
	if aA != 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	bg = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	goto t
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = m.Env.Malloc(m, h)
	a = m.M
	if r == 0 {
		goto F
	}
	if h == 0 {
		A = r
		goto g
	}
	base.MemoryCopy(m, r, ay, h)
	A = r
	goto g
u:
	aD = m.G1
	l = m.Env.PyUnicode_FromStringAndSize(m, aD+42325, int32(3))
	a = m.M
	if l == 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aE == -1 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	n = m.Env.PyTuple_New(m, j)
	a = m.M
	if n == 0 {
		goto I
	}
	if j == 0 {
		g = n
		goto d
	}
	s = j << 4
	B = n + 16
	t = 0
J:
	if s == 0 {
		goto K
	}
	o = aF + s
	aG = *(*int32)(unsafe.Add(a, uint32(o+-16)))
	switch aG {
	default:
	case 1:
		goto L
	case 2:
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o+-8)))
	aI = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	I = m.Env.PyUnicode_FromStringAndSize(m, aH, aI)
	a = m.M
	if I != 0 {
		v = I
		goto e
	}
	aJ = m.G1
	Fn167(m, aJ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aO = m.G1
	Fn167(m, aO+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aN = m.G1
	Fn167(m, aN+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	O = t + 1
	if j != O {
		s = s + -16
		B = B + 4
		t = O
		goto J
	}
	g = n
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t
	if j == t {
		g = n
		goto d
	}
	L = m.G1
	aL = m.G0
	p = aL - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 48
	aM = m.G1
	N = aM + 595240
	Fn784(m, 0, p+8, N, p+12, N, L+41505, 223, L+517124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bm = *(*int64)(unsafe.Add(a, uint32(o+-8)))
	K = m.Env.PyLong_FromLongLong(m, bm)
	a = m.M
	if K != 0 {
		v = K
		goto e
	}
	aK = m.G1
	Fn167(m, aK+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	u = *(*int32)(unsafe.Add(a, uint32(o+-12)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= J {
		v = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	v = u
	goto e
z:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn189(m, b+144)
	a = m.M
	goto i
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	goto b
k:
	if -1 < E {
		goto A
	}
	goto l
N:
	if as&1 == 0 {
		goto m
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	y = Fn357(m, a8+42331, 5)
	a = m.M
	ab = m.Env.PyDict_SetItem(m, d, y, a9)
	a = m.M
	if -1 < ab {
		goto n
	}
	Fn286(m, b+208)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if bE != 1 {
		goto O
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
n:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if -1 < ab {
		goto m
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	goto b
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	bz = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	a6 = m.G1
	Fn1031(m, b+208, d, a6+42328, 3, b+48)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a7 == 0 {
		goto N
	}
	q = b + 208
	goto C
m:
	if aw&1 == 0 {
		goto f
	}
	Fn1033(m, b+208, l1)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ba != 1 {
		goto P
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	goto b
O:
	Fn189(m, b+176)
	a = m.M
	goto n
f:
	if H == 0 {
		i = d
		goto c
	}
	if z == -2147483588 {
		i = d
		goto c
	}
	af = b + 48
	Fn1002(m, af, l1, H, ax)
	a = m.M
	bb = m.G1
	Fn1031(m, b+208, d, bb+42339, 3, af)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if bW != 1 {
		i = d
		goto c
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	goto b
P:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ae == 0 {
		goto f
	}
	Fn1034(m, b+208, d, ae)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if bR != 1 {
		goto f
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	goto b
v:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	if !(0 < bf) {
		Fn224(m, k)
		a = m.M
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a5, b, z, a6, a7, a8, U, V, a9, e, W, A, X, Y, Z, ba int32
	var B, aa, ab, bb, o, C, D, ac, ad, p, ae, af, l, E, ag, bc int32
	var F, ah, ai, G, aj, bd, H, ak, al, be, q, am, an, bf, h, I int32
	var ao, J, ap, bg, aq, K, L, bh, bi, bj, bk, bl, N, ar, bm, r int32
	var as, at, bn, bo, c, f, i, bp, bq, au, s, av, aw, ax, t, ay int32
	var O, az, P, Q, aA, br, aB, aC, R, bs, bt, bu, aD, bv, bw, bx int32
	var by, bz, bA, aE, u, aF, aG, aH, aI, j, aJ, bB, n, bC, v, bD int32
	var k, S, aK, bE, aL, T, bF, bG, bH, bI, aM, w, aN, bJ, aO, x int32
	var aP, aQ, bK, bL, bM, aR, aS, bN, bO, bP, bQ, aT, y, aU, aV, aW int32
	var bR, bS, bT, d, bU, aX, bV, aY, aZ, a0, bW, bX, a1, g, bY, bZ int32
	var a2, a3 int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, a4 int64
	a5 = m.G0
	b = a5 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	z = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = b0
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if a6 != 2 {
		goto j
	}
	U = z + 507844
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1092(m, b+40, V, U)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 1 {
		goto l
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 160
	return
j:
	a7 = m.G1
	a8 = Fn272(m, a7+507840, b+120)
	a = m.M
	U = a8
	goto k
m:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
n:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	X = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 96
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if uint32(A) < uint32(Y) {
		goto o
	}
	Z = Y
p:
	if Z == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ba)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ab = Fn1124(m, b+120, B)
	a = m.M
	if ab != 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = bb
t:
	C = 4
	D = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac <= 1073741823 {
		goto u
	}
	c = 0
	f = C
	i = D
c:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if b8 != 1 {
		goto v
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	bp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto w
	}
	au = c
	s = f
x:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto y
	}
	Fn489(m, s)
	a = m.M
y:
	ax = au + -1
	if ax != 0 {
		au = ax
		s = s + 4
		goto x
	}
w:
	if i == 0 {
		goto z
	}
	m.Env.Free(m, f)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bq
	cc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto a
	}
d:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
s:
	p = m.Env.Malloc(m, int32(16))
	a = m.M
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	af = 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b7
	l = ae
	E = af
	ag = p
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if uint32(ai) < uint32(ah) {
		goto B
	}
	aj = ah
C:
	if uint32(aj) <= uint32(G) {
		r = F
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bd+G<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G + 1
	al = Fn1124(m, b+144, H)
	a = m.M
	if al == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l != be {
		N = ag
		goto f
	}
	q = b + 108
	am = 1
	an = 4
	bf = m.G0
	h = bf - 16
	m.G0 = h
	I = am + l
	if uint32(am) <= uint32(I) {
		goto F
	}
	ao = 0
	Fn257(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = e
	goto t
o:
	Z = A
	goto p
u:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		c = 0
		f = C
		i = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = 0
	f = C
	i = D
	goto c
e:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = l
	f = bo
	i = bn
	goto c
E:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = bm
	goto e
B:
	aj = ai
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(N+E))) = al
	ar = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	l = ar
	E = E + 4
	ag = N
	goto A
G:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	N = bl
	goto f
F:
	J = 4
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = ap << 1
	if uint32(I) < uint32(aq) {
		goto H
	}
	K = I
I:
	if uint32(K) < uint32(J) {
		goto J
	}
	L = K
K:
	Fn259(m, h+J, ap, bg, L, an, an)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bh != 1 {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	K = aq
	goto I
J:
	L = J
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bk
	m.G0 = h + 16
	goto G
v:
	t = c << 3
	if 2147483645 <= uint32(t) {
		goto M
	}
	if t != 0 {
		goto N
	}
	O = 4
	az = 0
O:
	if c == 0 {
		goto P
	}
	P = O
	Q = f
	aA = c
Q:
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = 8
	Fn1055(m, b, br+aB)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(P))) = cf
	aC = aA + -1
	if aC != 0 {
		P = P + aB
		Q = Q + 4
		aA = aC
		goto Q
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	R = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cg
	bs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if bs != 2 {
		goto R
	}
	aD = R + 507860
S:
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	Fn1125(m, b+40, V, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bw != 1 {
		goto T
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cj
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bz == 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.Env.Free(m, bA)
	a = m.M
U:
	if c == 0 {
		goto V
	}
	aE = c
	u = f
W:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + -1
	if aG != 1 {
		goto X
	}
	Fn489(m, u)
	a = m.M
X:
	aH = aE + -1
	if aH != 0 {
		aE = aH
		u = u + 4
		goto W
	}
V:
	if i == 0 {
		goto b
	}
	m.Env.Free(m, f)
	a = m.M
	goto b
Y:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bW = m.G1
	bX = m.G0
	a1 = 32
	g = bX - a1
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	bY = m.G2
	a4 = base.I64_extend_i32_u(bY+a1) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a4 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a4 | base.I64_extend_i32_u(g+8)
	bZ = m.G1
	Fn217(m, bZ+33259, g+16, bW+515260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn194(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a0 = m.G1
	Fn217(m, a0+202154, 35, a0+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ay = m.Env.Malloc(m, t)
	a = m.M
	if ay == 0 {
		goto aa
	}
	O = ay
	az = c
	goto O
R:
	bt = m.G1
	bu = Fn272(m, bt+507856, b+120)
	a = m.M
	aD = bu
	goto S
T:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aJ != 0 {
		goto ab
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aO = j
	x = bB
ac:
	aP = b + 40
	aQ = m.G1
	Fn997(m, aP, x, aO, aQ+208740, 2)
	a = m.M
	bK = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(bK+33)<<32 | base.I64_extend_i32_u(aP)
	Fn214(m, b+120, aQ+30583, b+144)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bL == 0 {
		goto ad
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.Env.Free(m, bM)
	a = m.M
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn1104(m, b+40, l1)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bO != 1 {
		goto ae
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cm
	bP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	if c == 0 {
		goto af
	}
	aT = c
	y = f
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + -1
	if aV != 1 {
		goto ah
	}
	Fn489(m, y)
	a = m.M
ah:
	aW = aT + -1
	if aW != 0 {
		aT = aW
		y = y + 4
		goto ag
	}
af:
	if i == 0 {
		goto ai
	}
	m.Env.Free(m, f)
	a = m.M
ai:
	if aR == 0 {
		goto aj
	}
	m.Env.Free(m, aS)
	a = m.M
aj:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bR == 0 {
		goto b
	}
	m.Env.Free(m, x)
	a = m.M
	goto b
ab:
	n = aI + 1
	if uint32(j) < uint32(n) {
		goto Z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j != bC {
		goto h
	}
	v = b + 84
	bD = m.G0
	k = bD - 16
	m.G0 = k
	S = 4
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = aK << 1
	if uint32(S) < uint32(aL) {
		goto ak
	}
	T = S
al:
	Fn2967(m, k+S, aK, bE, T, 4, 8)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bF != 1 {
		goto am
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bG, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w = aM + n<<3
	if uint32(j) <= uint32(n) {
		goto i
	}
	aN = (j - n) << 3
	if aN == 0 {
		goto i
	}
	base.MemoryCopy(m, w+8, w, aN)
i:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 3
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ + 40340
	aO = j + 1
	x = aM
	goto ac
ak:
	T = aL
	goto al
am:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bI
	m.G0 = k + 16
	goto h
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	bU = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bV == aX {
		goto an
	}
	m.Env.Free(m, x)
	a = m.M
an:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bs, E, G, Q, c, D, an, ao, T, ap, aq, F, f, bt, H, ar int32
	var U, V, as, at, au, av, W, X, aw, ax, ay, Y, az, Z, aa, aA int32
	var aB, bu, R, aC, ab, aD, bv, aE, ac, aF, b, aG, ad, ae, aH, af int32
	var aI, aJ, aK, aL, aM, g, ag, bw, aN, ah, ai, I, aO, aj, ak, aP int32
	var aQ, bx, J, aR, by, aS, al, aT, bz, bA, bB, aU, aV, aW, K, aX int32
	var bC, j, bD int32
	var h, aY, aZ, a0, a1, a2, a3, a4, a5, bE, L, am, bF, a6, a7, S int64
	var bG, N, k, l, n, o, p, q, r, s, d, t, bH, a8, bI, a9 int64
	var ba, bJ, bb, bc, bd, be, bf, bg, bh, bK, i, bi, bj, bk, bl, bm int64
	var bn, bo, O, bL, P, u, v, w, x, y, z, A, B, e, C, bM int64
	var bp, bN, bq, br, bO int64
	bs = m.G0
	E = bs - 16
	m.G0 = E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = G + 1
	if Q == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = c + 1
	an = int32(uint32(D) >> 3)
	ao = an * 7
	if uint32(c) < 8 {
		goto e
	}
	T = ao
f:
	if uint32(Q) <= uint32(int32(uint32(T)>>1)) {
		goto g
	}
	ap = T + 1
	if uint32(ap) < uint32(Q) {
		goto h
	}
	aq = ap
i:
	Fn293(m, E, 4, aq)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		K = F
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto j
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	aY = 56
	aZ = 65280
	a0 = 40
	a1 = 16711680
	a2 = 24
	a3 = 4278190080
	a4 = 8
	a5 = -1
	bE = *(*int64)(unsafe.Add(a, uint32(H)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = G
	U = 0
	V = H
	am = (bE ^ a5) & -9187201950435737472
k:
	if am != 0 {
		X = U
		aw = V
		S = am
		goto l
	}
	as = U
	at = V
m:
	au = 8
	av = as + au
	W = at + au
	bF = *(*int64)(unsafe.Add(a, uint32(W)))
	a6 = -9187201950435737472
	a7 = bF & a6
	if a7 == a6 {
		as = av
		at = W
		goto m
	}
	X = av
	aw = W
	S = a7 ^ -9187201950435737472
l:
	ax = int32(uint32(base.I32_wrap_i64(base.I64_ctz(S)))>>3) + X
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(H-ax<<2+-4))))
	N = L ^ bG
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	s = (N<<(uint(k)%64) | N&l<<(uint(n)%64) | (N&o<<(uint(p)%64) | N&q<<(uint(r)%64)) | (int64(uint64(L)>>(uint(r)%64))&q | int64(uint64(L)>>(uint(p)%64))&o | (int64(uint64(L)>>(uint(n)%64))&l | int64(uint64(L)>>(uint(k)%64))))) * -6364136223846793006
	d = s<<(uint(k)%64) | s&l<<(uint(n)%64) | (s&o<<(uint(p)%64) | s&q<<(uint(r)%64)) | (int64(uint64(s)>>(uint(r)%64))&q | int64(uint64(s)>>(uint(p)%64))&o | (int64(uint64(s)>>(uint(n)%64))&l | int64(uint64(s)>>(uint(k)%64)))) ^ N*3278503208170049880
	t = (d<<(uint(k)%64) | d&l<<(uint(n)%64) | (d&o<<(uint(p)%64) | d&q<<(uint(r)%64)) | (int64(uint64(d)>>(uint(r)%64))&q | int64(uint64(d)>>(uint(p)%64))&o | (int64(uint64(d)>>(uint(n)%64))&l | int64(uint64(d)>>(uint(k)%64))))) * (h ^ a5)
	ay = base.I32_wrap_i64(base.I64_rotl(t<<(uint(k)%64)|t&l<<(uint(n)%64)|(t&o<<(uint(p)%64)|t&q<<(uint(r)%64))|(int64(uint64(t)>>(uint(r)%64))&q|int64(uint64(t)>>(uint(p)%64))&o|(int64(uint64(t)>>(uint(n)%64))&l|int64(uint64(t)>>(uint(k)%64))))^d*(h<<(uint(aY)%64)|h&aZ<<(uint(a0)%64)|(h&a1<<(uint(a2)%64)|h&a3<<(uint(a4)%64))|(int64(uint64(h)>>(uint(a4)%64))&a3|int64(uint64(h)>>(uint(a2)%64))&a1|(int64(uint64(h)>>(uint(a0)%64))&aZ|int64(uint64(h)>>(uint(aY)%64))))), d))
	Y = F & ay
	bH = *(*int64)(unsafe.Add(a, uint32(f+Y)))
	a8 = bH & -9187201950435737472
	if a8 != 0 {
		ba = a8
		aA = Y
		goto n
	}
	az = Y
	Z = 8
o:
	aa = (az + Z) & F
	bI = *(*int64)(unsafe.Add(a, uint32(f+aa)))
	a9 = bI & -9187201950435737472
	if a9 == 0 {
		az = aa
		Z = Z + 8
		goto o
	}
	ba = a9
	aA = aa
n:
	aB = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ba)))>>3) + aA) & F
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f+aB))))
	if bu < 0 {
		R = aB
		goto p
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(f)))
	R = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bJ&-9187201950435737472))) >> 3)
p:
	aC = int32(uint32(ay) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+R))) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(f+(R+-8)&F+8))) = uint8(aC)
	ab = -1
	aD = 2
	bv = *(*int32)(unsafe.Add(a, uint32(H+(ax^ab)<<(uint(aD)%32))))
	*(*int32)(unsafe.Add(a, uint32(f+(R^ab)<<(uint(aD)%32)))) = bv
	aE = ar + ab
	if aE != 0 {
		ar = aE
		U = X
		V = aw
		am = (S + -1) & S
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt - G
	ac = -1
	if c == 0 {
		K = ac
		goto a
	}
	aF = (c<<2 + 11) & -8
	if c+aF == -9 {
		K = ac
		goto a
	}
	m.Env.Free(m, H-aF)
	a = m.M
	K = ac
a:
	m.G0 = E + 16
	return K
d:
	aX = m.G1
	bC = m.G0
	j = bC - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aX + 86859
	bD = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aX + 523016
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if D != 0 {
		goto q
	}
	aW = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW - G
	K = -1
	goto a
e:
	T = c
	goto f
h:
	aq = Q
	goto i
q:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 0
	ad = an + base.B2i32(D&7 != aG)
	if ad == 1 {
		aL = aG
		goto s
	}
	ae = 0
	aH = ad & 1073741822
t:
	af = b + ae
	bb = *(*int64)(unsafe.Add(a, uint32(af)))
	bc = -1
	bd = 7
	be = 72340172838076673
	bf = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(af))) = int64(uint64(bb^bc)>>(uint(bd)%64))&be + (bb | bf)
	aI = af + 8
	bg = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = int64(uint64(bg^bc)>>(uint(bd)%64))&be + (bg | bf)
	aJ = ae + 16
	aK = aH + -2
	if aK != 0 {
		ae = aJ
		aH = aK
		goto t
	}
	if ad&1 == 0 {
		goto u
	}
	aL = aJ
s:
	aM = b + aL
	bh = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = int64(uint64(bh^-1)>>7)&72340172838076673 + (bh | 9187201950435737471)
u:
	if uint32(D) < 8 {
		goto v
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+D))) = bK
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	bi = 56
	bj = 65280
	bk = 40
	bl = 16711680
	bm = 24
	bn = 4278190080
	bo = 8
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = 0
w:
	ag = b + g
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bw != 128 {
		goto c
	}
	aN = 2
	ah = b + (g^-1)<<(uint(aN)%32)
x:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(b-g<<(uint(aN)%32)+-4))))
	P = O ^ bL
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	B = (P<<(uint(u)%64) | P&v<<(uint(w)%64) | (P&x<<(uint(y)%64) | P&z<<(uint(A)%64)) | (int64(uint64(O)>>(uint(A)%64))&z | int64(uint64(O)>>(uint(y)%64))&x | (int64(uint64(O)>>(uint(w)%64))&v | int64(uint64(O)>>(uint(u)%64))))) * -6364136223846793006
	e = B<<(uint(u)%64) | B&v<<(uint(w)%64) | (B&x<<(uint(y)%64) | B&z<<(uint(A)%64)) | (int64(uint64(B)>>(uint(A)%64))&z | int64(uint64(B)>>(uint(y)%64))&x | (int64(uint64(B)>>(uint(w)%64))&v | int64(uint64(B)>>(uint(u)%64)))) ^ P*3278503208170049880
	C = (e<<(uint(u)%64) | e&v<<(uint(w)%64) | (e&x<<(uint(y)%64) | e&z<<(uint(A)%64)) | (int64(uint64(e)>>(uint(A)%64))&z | int64(uint64(e)>>(uint(y)%64))&x | (int64(uint64(e)>>(uint(w)%64))&v | int64(uint64(e)>>(uint(u)%64))))) * (i ^ -1)
	ai = base.I32_wrap_i64(base.I64_rotl(C<<(uint(u)%64)|C&v<<(uint(w)%64)|(C&x<<(uint(y)%64)|C&z<<(uint(A)%64))|(int64(uint64(C)>>(uint(A)%64))&z|int64(uint64(C)>>(uint(y)%64))&x|(int64(uint64(C)>>(uint(w)%64))&v|int64(uint64(C)>>(uint(u)%64))))^e*(i<<(uint(bi)%64)|i&bj<<(uint(bk)%64)|(i&bl<<(uint(bm)%64)|i&bn<<(uint(bo)%64))|(int64(uint64(i)>>(uint(bo)%64))&bn|int64(uint64(i)>>(uint(bm)%64))&bl|(int64(uint64(i)>>(uint(bk)%64))&bj|int64(uint64(i)>>(uint(bi)%64))))), e))
	I = c & ai
	bM = *(*int64)(unsafe.Add(a, uint32(b+I)))
	bp = bM & -9187201950435737472
	if bp != 0 {
		aP = I
		br = bp
		goto y
	}
	aO = I
	aj = 8
z:
	ak = (aO + aj) & c
	bN = *(*int64)(unsafe.Add(a, uint32(b+ak)))
	bq = bN & -9187201950435737472
	if bq == 0 {
		aO = ak
		aj = aj + 8
		goto z
	}
	aP = ak
	br = bq
y:
	aQ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(br)))>>3) + aP) & c
	bx = int32(*(*int8)(unsafe.Add(a, uint32(b+aQ))))
	if bx < 0 {
		J = aQ
		goto A
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	J = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bO&-9187201950435737472))) >> 3)
A:
	if uint32((J-I^(g-I))&c) < 8 {
		goto B
	}
	aR = b + J
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = int32(uint32(ai) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(b+(J+-8)&c+8))) = uint8(aS)
	al = b + (J^-1)<<2
	if by != 255 {
		goto C
	}
	aT = 255
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aT)
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bz
c:
	if g != c {
		g = g + 1
		goto w
	}
	if uint32(c) < 8 {
		goto D
	}
	aV = ao
E:
	aW = aV
	goto r
v:
	if D == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, b, D)
	goto b
B:
	aU = int32(uint32(ai) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aU)
	goto c
C:
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	*(*int32)(unsafe.Add(a, uint32(al))) = bA
	goto x
D:
	aV = c
	goto E
}
func Fn1146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dG, b, bg, bu, d, y, cf, bv, cg, V, dH, ch, ci, cj, W, ck int32
	var bV, bW, bw, cl, cm, dI, z, dJ, i, X, cn, bh, co, bX, bY, cp int32
	var cq, cr, cs, bZ, b0, ct, cu, cv, e, A, cw, cx, bx, cy, cz, cA int32
	var cB, b1, cC, b2, b3, cD, cE, dK, by, cF, bz, cG, cH, dL, cI, cJ int32
	var c, cK, b4, b5, cL, b6, cM, cN, cO, cP, cQ, B, cR, b7, dM, C int32
	var cS, f, D, cT, cU, bA, cV, cW, cX, b8, bi, cY, b9, ca, cZ, c0 int32
	var dN, bj, c1, dO, c2, c3, cb, bB, dP, dQ, dR, c4, dS, dT, c5, dU int32
	var c6, c7, dV, c8, dW, E, dX, c9, dY, F, dZ int32
	var da, d0, d1, d2, d3, db, cc, d4, dc, dd, bC, cd, de, df, d5, d6 int64
	var d7, d8, bD, bE, bk, bl, Y, Z, aa, ab, ac, ad, ae, bm, bn, G int64
	var d9, ea, eb, j, af, ag, ah, ai, aj, ak, al, ec, ed, k, H, ee int64
	var dg, ef, l, am, an, ao, ap, aq, ar, as, dh, eg, n, I, di, dj int64
	var eh, o, at, au, av, aw, ax, ay, az, ei, p, J, dk, T, bo, bF int64
	var bG, bH, bI, bJ, bK, bL, K, q, aA, aB, aC, aD, aE, aF, aG, g int64
	var L, ej, dl, ek, dm, dn, el, em, do, dp, dq, dr, ds, dt, du, en int64
	var eo, ep, eq, dv, ce, dw, dx, er, es, et, eu, bM, bN, bp, bq, aH int64
	var aI, aJ, aK, aL, aM, aN, br, bs, N, ev, ew, ex, r, aO, aP, aQ int64
	var aR, aS, aT, aU, ey, ez, s, O, eA, dy, eB, t, aV, aW, aX, aY int64
	var aZ, a0, a1, dz, eC, u, P, dA, dB, eD, v, a2, a3, a4, a5, a6 int64
	var a7, a8, eE, w, Q, dC, U, bt, bO, bP, bQ, bR, bS, bT, bU, R int64
	var x, a9, ba, bb, bc, bd, be, bf, h, S, eF, dD, eG, dE, dF, eH int64
	var eI int64
	dG = m.G0
	b = dG - 32
	m.G0 = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = bg + 1
	if bu == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = d + 1
	cf = int32(uint32(y) >> 3)
	if uint32(d) < 8 {
		goto l
	}
	bv = cf * 7
m:
	if uint32(bu) <= uint32(int32(uint32(bv)>>1)) {
		goto n
	}
	cg = bv + 1
	if uint32(cg) < uint32(bu) {
		goto o
	}
	V = cg
p:
	if uint32(V) < 15 {
		goto q
	}
	if 536870911 < uint32(V) {
		goto r
	}
	dH = base.I32_div_u_s(V<<3, int32(7))
	W = int32(1) << (uint(32-base.I32_clz(dH+-1)) % 32)
s:
	da = base.I64_extend_i32_u(W) * 12
	if base.I32_wrap_i64(int64(uint64(da)>>32)) != 0 {
		goto a
	}
	ck = base.I32_wrap_i64(da)
	if 4294967288 < uint32(ck) {
		goto a
	}
	bV = (ck + 4) & -8
	bW = W + 8
	bw = bV + bW
	if uint32(bw) < uint32(bV) {
		goto a
	}
	if 2147483640 < uint32(bw) {
		goto a
	}
	cl = m.Env.Malloc(m, bw)
	a = m.M
	if cl != 0 {
		goto t
	}
	Fn2748(m, bw, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c9 = m.G1
	dY = m.G0
	F = dY - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c9 + 86859
	dZ = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+28)) = uint16(dZ)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = c9 + 523016
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = F + 12
	Fn2772(m, F+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c8 = m.G1
	dW = m.G0
	E = dW - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c8 + 86859
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+28)) = uint16(dX)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = c8 + 523016
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = E + 12
	Fn2772(m, E+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return -1
n:
	if y == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = 0
	b4 = cf + base.B2i32(y&7 != cK)
	if b4 == 1 {
		cP = cK
		goto u
	}
	b5 = 0
	cL = b4 & 1073741822
v:
	b6 = c + b5
	do = *(*int64)(unsafe.Add(a, uint32(b6)))
	dp = -1
	dq = 7
	dr = 72340172838076673
	ds = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b6))) = int64(uint64(do^dp)>>(uint(dq)%64))&dr + (do | ds)
	cM = b6 + 8
	dt = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(cM))) = int64(uint64(dt^dp)>>(uint(dq)%64))&dr + (dt | ds)
	cN = b5 + 16
	cO = cL + -2
	if cO != 0 {
		b5 = cN
		cL = cO
		goto v
	}
	if b4&1 == 0 {
		goto w
	}
	cP = cN
u:
	cQ = c + cP
	du = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = int64(uint64(du^-1)>>7)&72340172838076673 + (du | 9187201950435737471)
w:
	if uint32(y) < 8 {
		goto x
	}
	en = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+y))) = en
g:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = 0
y:
	cR = B + 1
	b7 = c + B
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if dM != 128 {
		goto c
	}
	C = c + cR*-12
	cS = c + (0-B)*12
z:
	f = *(*int32)(unsafe.Add(a, uint32(cS+-4)))
	D = *(*int32)(unsafe.Add(a, uint32(cS+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	ce = (dv + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto A
	}
	if 1 < uint32(f) {
		goto B
	}
	dw = 0
	if f != 1 {
		bM = dw
		bN = dw
		goto d
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(D))))
	bM = dx
	bN = dx
d:
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	bq = bp ^ bM
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bs = br ^ bN
	N = (bq<<(uint(aH)%64) | bq&aI<<(uint(aJ)%64) | (bq&aK<<(uint(aL)%64) | bq&aM<<(uint(aN)%64)) | (int64(uint64(bp)>>(uint(aN)%64))&aM | int64(uint64(bp)>>(uint(aL)%64))&aK | (int64(uint64(bp)>>(uint(aJ)%64))&aI | int64(uint64(bp)>>(uint(aH)%64))))) * (bs ^ -1)
	ev = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(N<<(uint(aH)%64)|N&aI<<(uint(aJ)%64)|(N&aK<<(uint(aL)%64)|N&aM<<(uint(aN)%64))|(int64(uint64(N)>>(uint(aN)%64))&aM|int64(uint64(N)>>(uint(aL)%64))&aK|(int64(uint64(N)>>(uint(aJ)%64))&aI|int64(uint64(N)>>(uint(aH)%64))))^(ev+ce)^(bs<<(uint(aH)%64)|bs&aI<<(uint(aJ)%64)|(bs&aK<<(uint(aL)%64)|bs&aM<<(uint(aN)%64))|(int64(uint64(br)>>(uint(aN)%64))&aM|int64(uint64(br)>>(uint(aL)%64))&aK|(int64(uint64(br)>>(uint(aJ)%64))&aI|int64(uint64(br)>>(uint(aH)%64)))))*bq, int64(23))
h:
	bt = U ^ 255
	bO = 56
	bP = 65280
	bQ = 40
	bR = 16711680
	bS = 24
	bT = 4278190080
	bU = 8
	R = (bt<<(uint(bO)%64) | bt&bP<<(uint(bQ)%64) | (bt&bR<<(uint(bS)%64) | bt&bT<<(uint(bU)%64)) | (int64(uint64(U)>>(uint(bU)%64))&bT | int64(uint64(U)>>(uint(bS)%64))&bR | (int64(uint64(U)>>(uint(bQ)%64))&bP | int64(uint64(U)>>(uint(bO)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R<<(uint(bO)%64) | R&bP<<(uint(bQ)%64) | (R&bR<<(uint(bS)%64) | R&bT<<(uint(bU)%64)) | (int64(uint64(R)>>(uint(bU)%64))&bT | int64(uint64(R)>>(uint(bS)%64))&bR | (int64(uint64(R)>>(uint(bQ)%64))&bP | int64(uint64(R)>>(uint(bO)%64)))) ^ bt*3278503208170049880
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a9 = 56
	ba = 65280
	bb = 40
	bc = 16711680
	bd = 24
	be = 4278190080
	bf = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	S = (h<<(uint(a9)%64) | h&ba<<(uint(bb)%64) | (h&bc<<(uint(bd)%64) | h&be<<(uint(bf)%64)) | (int64(uint64(h)>>(uint(bf)%64))&be | int64(uint64(h)>>(uint(bd)%64))&bc | (int64(uint64(h)>>(uint(bb)%64))&ba | int64(uint64(h)>>(uint(a9)%64))))) * (x ^ -1)
	b8 = base.I32_wrap_i64(base.I64_rotl((x<<(uint(a9)%64)|x&ba<<(uint(bb)%64)|(x&bc<<(uint(bd)%64)|x&be<<(uint(bf)%64))|(int64(uint64(x)>>(uint(bf)%64))&be|int64(uint64(x)>>(uint(bd)%64))&bc|(int64(uint64(x)>>(uint(bb)%64))&ba|int64(uint64(x)>>(uint(a9)%64)))))*h^(S<<(uint(a9)%64)|S&ba<<(uint(bb)%64)|(S&bc<<(uint(bd)%64)|S&be<<(uint(bf)%64))|(int64(uint64(S)>>(uint(bf)%64))&be|int64(uint64(S)>>(uint(bd)%64))&bc|(int64(uint64(S)>>(uint(bb)%64))&ba|int64(uint64(S)>>(uint(a9)%64))))), h))
	bi = d & b8
	eF = *(*int64)(unsafe.Add(a, uint32(c+bi)))
	dD = eF & -9187201950435737472
	if dD != 0 {
		dF = dD
		cZ = bi
		goto C
	}
	cY = bi
	b9 = 8
D:
	ca = (cY + b9) & d
	eG = *(*int64)(unsafe.Add(a, uint32(c+ca)))
	dE = eG & -9187201950435737472
	if dE == 0 {
		cY = ca
		b9 = b9 + 8
		goto D
	}
	dF = dE
	cZ = ca
C:
	c0 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dF)))>>3) + cZ) & d
	dN = int32(*(*int8)(unsafe.Add(a, uint32(c+c0))))
	if dN < 0 {
		bj = c0
		goto E
	}
	eH = *(*int64)(unsafe.Add(a, uint32(c)))
	bj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eH&-9187201950435737472))) >> 3)
E:
	if uint32((bj-bi^(B-bi))&d) < 8 {
		goto i
	}
	c1 = c + bj
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c2 = int32(uint32(b8) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(c+(bj+-8)&d+8))) = uint8(c2)
	c3 = -12
	cb = c + bj*c3
	bB = cb + c3
	if dO == 255 {
		goto F
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	*(*int32)(unsafe.Add(a, uint32(bB))) = dP
	dR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c4 = cb + -8
	dS = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(c4))) = dR
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c5 = cb + -4
	dU = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(c5))) = dT
	goto z
l:
	bv = d
	goto m
t:
	i = cl + bV
	if bW == 0 {
		goto G
	}
	base.MemoryFill(m, i, int32(255), bW)
G:
	X = W + -1
	if uint32(W) < 9 {
		goto H
	}
	cn = int32(uint32(W)>>3) * 7
I:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		goto J
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(bh)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	co = bg
	bX = 0
	bY = bh
	cc = (d0 ^ -1) & -9187201950435737472
K:
	if cc != 0 {
		b0 = bX
		ct = bY
		bC = cc
		goto L
	}
	cp = bX
	cq = bY
M:
	cr = 8
	cs = cp + cr
	bZ = cq + cr
	d4 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	dc = -9187201950435737472
	dd = d4 & dc
	if dd == dc {
		cp = cs
		cq = bZ
		goto M
	}
	b0 = cs
	ct = bZ
	bC = dd ^ -9187201950435737472
L:
	cu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bC)))>>3) + b0
	cv = bh + (0-cu)*12
	e = *(*int32)(unsafe.Add(a, uint32(cv+-4)))
	A = *(*int32)(unsafe.Add(a, uint32(cv+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	cd = (db + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto N
	}
	if 1 < uint32(e) {
		goto O
	}
	de = 0
	if e != 1 {
		bD = de
		bE = de
		goto e
	}
	df = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bD = df
	bE = df
e:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = bk ^ bD
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bn = bm ^ bE
	G = (bl<<(uint(Y)%64) | bl&Z<<(uint(aa)%64) | (bl&ab<<(uint(ac)%64) | bl&ad<<(uint(ae)%64)) | (int64(uint64(bk)>>(uint(ae)%64))&ad | int64(uint64(bk)>>(uint(ac)%64))&ab | (int64(uint64(bk)>>(uint(aa)%64))&Z | int64(uint64(bk)>>(uint(Y)%64))))) * (bn ^ -1)
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(G<<(uint(Y)%64)|G&Z<<(uint(aa)%64)|(G&ab<<(uint(ac)%64)|G&ad<<(uint(ae)%64))|(int64(uint64(G)>>(uint(ae)%64))&ad|int64(uint64(G)>>(uint(ac)%64))&ab|(int64(uint64(G)>>(uint(aa)%64))&Z|int64(uint64(G)>>(uint(Y)%64))))^(d9+cd)^(bn<<(uint(Y)%64)|bn&Z<<(uint(aa)%64)|(bn&ab<<(uint(ac)%64)|bn&ad<<(uint(ae)%64))|(int64(uint64(bm)>>(uint(ae)%64))&ad|int64(uint64(bm)>>(uint(ac)%64))&ab|(int64(uint64(bm)>>(uint(aa)%64))&Z|int64(uint64(bm)>>(uint(Y)%64)))))*bl, int64(23))
j:
	bo = T ^ 255
	bF = 56
	bG = 65280
	bH = 40
	bI = 16711680
	bJ = 24
	bK = 4278190080
	bL = 8
	K = (bo<<(uint(bF)%64) | bo&bG<<(uint(bH)%64) | (bo&bI<<(uint(bJ)%64) | bo&bK<<(uint(bL)%64)) | (int64(uint64(T)>>(uint(bL)%64))&bK | int64(uint64(T)>>(uint(bJ)%64))&bI | (int64(uint64(T)>>(uint(bH)%64))&bG | int64(uint64(T)>>(uint(bF)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K<<(uint(bF)%64) | K&bG<<(uint(bH)%64) | (K&bI<<(uint(bJ)%64) | K&bK<<(uint(bL)%64)) | (int64(uint64(K)>>(uint(bL)%64))&bK | int64(uint64(K)>>(uint(bJ)%64))&bI | (int64(uint64(K)>>(uint(bH)%64))&bG | int64(uint64(K)>>(uint(bF)%64)))) ^ bo*3278503208170049880
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = (g<<(uint(aA)%64) | g&aB<<(uint(aC)%64) | (g&aD<<(uint(aE)%64) | g&aF<<(uint(aG)%64)) | (int64(uint64(g)>>(uint(aG)%64))&aF | int64(uint64(g)>>(uint(aE)%64))&aD | (int64(uint64(g)>>(uint(aC)%64))&aB | int64(uint64(g)>>(uint(aA)%64))))) * (q ^ -1)
	cB = base.I32_wrap_i64(base.I64_rotl((q<<(uint(aA)%64)|q&aB<<(uint(aC)%64)|(q&aD<<(uint(aE)%64)|q&aF<<(uint(aG)%64))|(int64(uint64(q)>>(uint(aG)%64))&aF|int64(uint64(q)>>(uint(aE)%64))&aD|(int64(uint64(q)>>(uint(aC)%64))&aB|int64(uint64(q)>>(uint(aA)%64)))))*g^(L<<(uint(aA)%64)|L&aB<<(uint(aC)%64)|(L&aD<<(uint(aE)%64)|L&aF<<(uint(aG)%64))|(int64(uint64(L)>>(uint(aG)%64))&aF|int64(uint64(L)>>(uint(aE)%64))&aD|(int64(uint64(L)>>(uint(aC)%64))&aB|int64(uint64(L)>>(uint(aA)%64))))), g))
	b1 = X & cB
	ej = *(*int64)(unsafe.Add(a, uint32(i+b1)))
	dl = ej & -9187201950435737472
	if dl != 0 {
		dn = dl
		cD = b1
		goto P
	}
	cC = b1
	b2 = 8
Q:
	b3 = (cC + b2) & X
	ek = *(*int64)(unsafe.Add(a, uint32(i+b3)))
	dm = ek & -9187201950435737472
	if dm == 0 {
		cC = b3
		b2 = b2 + 8
		goto Q
	}
	dn = dm
	cD = b3
P:
	cE = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dn)))>>3) + cD) & X
	dK = int32(*(*int8)(unsafe.Add(a, uint32(i+cE))))
	if dK < 0 {
		by = cE
		goto R
	}
	el = *(*int64)(unsafe.Add(a, uint32(i)))
	by = int32(uint32(base.I32_wrap_i64(base.I64_ctz(el&-9187201950435737472))) >> 3)
R:
	cF = int32(uint32(cB) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+by))) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(i+(by+-8)&X+8))) = uint8(cF)
	bz = -12
	cG = i + by*bz + bz
	cH = bh + cu*bz + bz
	dL = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = dL
	em = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = em
	cI = co + -1
	if cI != 0 {
		co = cI
		bX = b0
		bY = ct
		cc = (bC + -1) & bC
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cn - bg
	if d == 0 {
		goto b
	}
	cJ = (y*12 + 4) & -8
	if d+cJ == -9 {
		goto b
	}
	m.Env.Free(m, bh-cJ)
	a = m.M
	goto b
r:
	cm = m.G1
	dI = m.G0
	z = dI - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cm + 86859
	dJ = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+28)) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cm + 523016
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = z + 12
	Fn2772(m, z+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = 4
	ci = 8
	if uint32(V) < uint32(ch) {
		goto S
	}
	cj = V&ci + ci
T:
	W = cj
	goto s
o:
	V = bu
	goto p
S:
	cj = ch
	goto T
H:
	cn = X
	goto I
N:
	if 16 < uint32(e) {
		goto U
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)))
	eb = *(*int64)(unsafe.Add(a, uint32(A)))
	j = ea ^ eb
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	ec = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(A+e+-8)))
	k = ec ^ ed
	H = (j<<(uint(af)%64) | j&ag<<(uint(ah)%64) | (j&ai<<(uint(aj)%64) | j&ak<<(uint(al)%64)) | (int64(uint64(j)>>(uint(al)%64))&ak | int64(uint64(j)>>(uint(aj)%64))&ai | (int64(uint64(j)>>(uint(ah)%64))&ag | int64(uint64(j)>>(uint(af)%64))))) * (k ^ -1)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(H<<(uint(af)%64)|H&ag<<(uint(ah)%64)|(H&ai<<(uint(aj)%64)|H&ak<<(uint(al)%64))|(int64(uint64(H)>>(uint(al)%64))&ak|int64(uint64(H)>>(uint(aj)%64))&ai|(int64(uint64(H)>>(uint(ah)%64))&ag|int64(uint64(H)>>(uint(af)%64))))^(ee+cd)^(k<<(uint(af)%64)|k&ag<<(uint(ah)%64)|(k&ai<<(uint(aj)%64)|k&ak<<(uint(al)%64))|(int64(uint64(k)>>(uint(al)%64))&ak|int64(uint64(k)>>(uint(aj)%64))&ai|(int64(uint64(k)>>(uint(ah)%64))&ag|int64(uint64(k)>>(uint(af)%64)))))*j, int64(23))
	goto j
O:
	cw = A + e
	if !(3 < uint32(e)) {
		d5 = int64(*(*uint8)(unsafe.Add(a, uint32(cw+-1))))
		d6 = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bD = d6
		bE = d5
		goto e
	}
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(cw+-4))))
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bD = d8
	bE = d7
	goto e
U:
	dg = *(*int64)(unsafe.Add(a, uint32(b)))
	cx = A + e + -16
	ef = *(*int64)(unsafe.Add(a, uint32(cx)))
	l = dg ^ ef
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	dh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	n = dh ^ eg
	I = (l<<(uint(am)%64) | l&an<<(uint(ao)%64) | (l&ap<<(uint(aq)%64) | l&ar<<(uint(as)%64)) | (int64(uint64(l)>>(uint(as)%64))&ar | int64(uint64(l)>>(uint(aq)%64))&ap | (int64(uint64(l)>>(uint(ao)%64))&an | int64(uint64(l)>>(uint(am)%64))))) * (n ^ -1)
	di = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bx = A
	cy = e
	dj = base.I64_rotl(I<<(uint(am)%64)|I&an<<(uint(ao)%64)|(I&ap<<(uint(aq)%64)|I&ar<<(uint(as)%64))|(int64(uint64(I)>>(uint(as)%64))&ar|int64(uint64(I)>>(uint(aq)%64))&ap|(int64(uint64(I)>>(uint(ao)%64))&an|int64(uint64(I)>>(uint(am)%64))))^(di+cd)^(n<<(uint(am)%64)|n&an<<(uint(ao)%64)|(n&ap<<(uint(aq)%64)|n&ar<<(uint(as)%64))|(int64(uint64(n)>>(uint(as)%64))&ar|int64(uint64(n)>>(uint(aq)%64))&ap|(int64(uint64(n)>>(uint(ao)%64))&an|int64(uint64(n)>>(uint(am)%64)))))*l, int64(23))
V:
	eh = *(*int64)(unsafe.Add(a, uint32(bx)))
	o = dg ^ eh
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	ei = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	p = dh ^ ei
	J = (o<<(uint(at)%64) | o&au<<(uint(av)%64) | (o&aw<<(uint(ax)%64) | o&ay<<(uint(az)%64)) | (int64(uint64(o)>>(uint(az)%64))&ay | int64(uint64(o)>>(uint(ax)%64))&aw | (int64(uint64(o)>>(uint(av)%64))&au | int64(uint64(o)>>(uint(at)%64))))) * (p ^ -1)
	dk = base.I64_rotl(J<<(uint(at)%64)|J&au<<(uint(av)%64)|(J&aw<<(uint(ax)%64)|J&ay<<(uint(az)%64))|(int64(uint64(J)>>(uint(az)%64))&ay|int64(uint64(J)>>(uint(ax)%64))&aw|(int64(uint64(J)>>(uint(av)%64))&au|int64(uint64(J)>>(uint(at)%64))))^(dj+di)^(p<<(uint(at)%64)|p&au<<(uint(av)%64)|(p&aw<<(uint(ax)%64)|p&ay<<(uint(az)%64))|(int64(uint64(p)>>(uint(az)%64))&ay|int64(uint64(p)>>(uint(ax)%64))&aw|(int64(uint64(p)>>(uint(av)%64))&au|int64(uint64(p)>>(uint(at)%64)))))*o, int64(23))
	cz = 16
	cA = cy + -16
	if uint32(cz) < uint32(cA) {
		bx = bx + cz
		cy = cA
		dj = dk
		goto V
	}
	T = dk
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv - bg
	goto b
x:
	if y == 0 {
		goto g
	}
	base.MemoryCopy(m, c+8, c, y)
	goto g
c:
	if B != d {
		B = cR
		goto y
	}
	goto f
F:
	c7 = 255
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(c+(B+-8)&d+8))) = uint8(c7)
	dV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = dV
	eI = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = eI
	goto c
i:
	c6 = int32(uint32(b8) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(c+(B+-8)&d+8))) = uint8(c6)
	goto c
A:
	if 16 < uint32(f) {
		goto W
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)))
	ex = *(*int64)(unsafe.Add(a, uint32(D)))
	r = ew ^ ex
	aO = 56
	aP = 65280
	aQ = 40
	aR = 16711680
	aS = 24
	aT = 4278190080
	aU = 8
	ey = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(D+f+-8)))
	s = ey ^ ez
	O = (r<<(uint(aO)%64) | r&aP<<(uint(aQ)%64) | (r&aR<<(uint(aS)%64) | r&aT<<(uint(aU)%64)) | (int64(uint64(r)>>(uint(aU)%64))&aT | int64(uint64(r)>>(uint(aS)%64))&aR | (int64(uint64(r)>>(uint(aQ)%64))&aP | int64(uint64(r)>>(uint(aO)%64))))) * (s ^ -1)
	eA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(O<<(uint(aO)%64)|O&aP<<(uint(aQ)%64)|(O&aR<<(uint(aS)%64)|O&aT<<(uint(aU)%64))|(int64(uint64(O)>>(uint(aU)%64))&aT|int64(uint64(O)>>(uint(aS)%64))&aR|(int64(uint64(O)>>(uint(aQ)%64))&aP|int64(uint64(O)>>(uint(aO)%64))))^(eA+ce)^(s<<(uint(aO)%64)|s&aP<<(uint(aQ)%64)|(s&aR<<(uint(aS)%64)|s&aT<<(uint(aU)%64))|(int64(uint64(s)>>(uint(aU)%64))&aT|int64(uint64(s)>>(uint(aS)%64))&aR|(int64(uint64(s)>>(uint(aQ)%64))&aP|int64(uint64(s)>>(uint(aO)%64)))))*r, int64(23))
	goto h
B:
	cT = D + f
	if !(3 < uint32(f)) {
		er = int64(*(*uint8)(unsafe.Add(a, uint32(cT+-1))))
		es = int64(*(*uint16)(unsafe.Add(a, uint32(D))))
		bM = es
		bN = er
		goto d
	}
	et = int64(*(*uint32)(unsafe.Add(a, uint32(cT+-4))))
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	bM = eu
	bN = et
	goto d
W:
	dy = *(*int64)(unsafe.Add(a, uint32(b)))
	cU = D + f + -16
	eB = *(*int64)(unsafe.Add(a, uint32(cU)))
	t = dy ^ eB
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	dz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	u = dz ^ eC
	P = (t<<(uint(aV)%64) | t&aW<<(uint(aX)%64) | (t&aY<<(uint(aZ)%64) | t&a0<<(uint(a1)%64)) | (int64(uint64(t)>>(uint(a1)%64))&a0 | int64(uint64(t)>>(uint(aZ)%64))&aY | (int64(uint64(t)>>(uint(aX)%64))&aW | int64(uint64(t)>>(uint(aV)%64))))) * (u ^ -1)
	dA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bA = D
	cV = f
	dB = base.I64_rotl(P<<(uint(aV)%64)|P&aW<<(uint(aX)%64)|(P&aY<<(uint(aZ)%64)|P&a0<<(uint(a1)%64))|(int64(uint64(P)>>(uint(a1)%64))&a0|int64(uint64(P)>>(uint(aZ)%64))&aY|(int64(uint64(P)>>(uint(aX)%64))&aW|int64(uint64(P)>>(uint(aV)%64))))^(dA+ce)^(u<<(uint(aV)%64)|u&aW<<(uint(aX)%64)|(u&aY<<(uint(aZ)%64)|u&a0<<(uint(a1)%64))|(int64(uint64(u)>>(uint(a1)%64))&a0|int64(uint64(u)>>(uint(aZ)%64))&aY|(int64(uint64(u)>>(uint(aX)%64))&aW|int64(uint64(u)>>(uint(aV)%64)))))*t, int64(23))
X:
	eD = *(*int64)(unsafe.Add(a, uint32(bA)))
	v = dy ^ eD
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	eE = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	w = dz ^ eE
	Q = (v<<(uint(a2)%64) | v&a3<<(uint(a4)%64) | (v&a5<<(uint(a6)%64) | v&a7<<(uint(a8)%64)) | (int64(uint64(v)>>(uint(a8)%64))&a7 | int64(uint64(v)>>(uint(a6)%64))&a5 | (int64(uint64(v)>>(uint(a4)%64))&a3 | int64(uint64(v)>>(uint(a2)%64))))) * (w ^ -1)
	dC = base.I64_rotl(Q<<(uint(a2)%64)|Q&a3<<(uint(a4)%64)|(Q&a5<<(uint(a6)%64)|Q&a7<<(uint(a8)%64))|(int64(uint64(Q)>>(uint(a8)%64))&a7|int64(uint64(Q)>>(uint(a6)%64))&a5|(int64(uint64(Q)>>(uint(a4)%64))&a3|int64(uint64(Q)>>(uint(a2)%64))))^(dB+dA)^(w<<(uint(a2)%64)|w&a3<<(uint(a4)%64)|(w&a5<<(uint(a6)%64)|w&a7<<(uint(a8)%64))|(int64(uint64(w)>>(uint(a8)%64))&a7|int64(uint64(w)>>(uint(a6)%64))&a5|(int64(uint64(w)>>(uint(a4)%64))&a3|int64(uint64(w)>>(uint(a2)%64)))))*v, int64(23))
	cW = 16
	cX = cV + -16
	if uint32(cW) < uint32(cX) {
		bA = bA + cW
		cV = cX
		dB = dC
		goto X
	}
	U = dC
	goto h
	goto i
}
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, b, a4, A, p, a5, n, B, Q, R, a6, S, T, C, D, a7 int32
	var a8, a9, ba, bb, E, bc, bd, be, bf, U, bg, j, q, bh, g, r int32
	var s, F, V, W, bi, G, bj, bk, c, X, e, Y, H, bl, bm, bn int32
	var Z, bo, f, t, bp, bq, br, bs, bt, u, aa, bu, ab, d, bv, bw int32
	var ac, ad, ae, af, ag, ah, bx, ai, by, bz, bA, bB, aj, bC, bD, bE int32
	var h, ak, al, am, an, ao, ap, bF, bG, bH, aq, ar, as, at, bI, I int32
	var au, av, aw, i, bJ, J, v, bK, o, K, ax, ay, bL, az, aA, L int32
	var N, bM, bN, bO, bP, bQ, O, bR, bS, bT, bU, aB, bV, aC, bW, bX int32
	var aD, bY, bZ, w, x, aE, aF, aG, aH, aI, aJ, aK, aL, y, z, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, b0, b1, b2, aU, b3, aV, b4, k, b5 int32
	var aW, P, aX, aY, aZ, b6, l, b7 int32
	var a0, a1, a2, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	a3 = m.G0
	b = a3 - 240
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 != A {
		E = A
		goto i
	}
	p = 1
	a5 = m.G0
	n = a5 - 16
	m.G0 = n
	B = p + A
	if uint32(p) <= uint32(B) {
		goto x
	}
	Q = 0
	Fn257(m, Q, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bd = 123
	*(*uint8)(unsafe.Add(a, uint32(bc+E))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = E + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	be = m.G1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[15]))))
	if bf == 3 {
		goto y
	}
	Fn406(m)
	a = m.M
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	U = base.I32_wrap_i64(a2)
	bg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if base.I32_wrap_i64(a1) != bg {
		goto c
	}
	j = b + 52
	q = b + 128
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = b + 88
	r = b + 200
	s = b + 92
	F = U
	V = base.I32_wrap_i64(a0)
	W = bh
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bi == -1 {
		goto z
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = G
	bj = m.Env.PyDict_Next(m, F, b+8|4, b+80, b+192)
	a = m.M
	if bj == G {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
C:
	H = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = b8
	bl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bl != 2 {
		goto D
	}
	Z = H + 499336
E:
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = m.Env.PyObject_GetAttr(m, e, bo)
	a = m.M
	if f != 0 {
		goto F
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto G
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	if br == 2 {
		goto H
	}
	Fn187(m, b+239)
	a = m.M
H:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	if bq == bt {
		goto I
	}
	u = b + 128
	aa = 0
	bu = m.G0
	ab = 48
	d = bu - ab
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aa)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bv)
	Fn3039(m, d+36, d+47)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = cc
	m.G0 = d + ab
J:
	cd = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cg
d:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	cq = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cs
	bF = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bH
	ct = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cv
	Fn626(m, l0, b+192)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	m.G0 = b + 240
	return
K:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = bb
	goto i
x:
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	S = 8
	T = R << 1
	if uint32(B) < uint32(T) {
		goto L
	}
	C = B
M:
	if uint32(C) < uint32(S) {
		goto N
	}
	D = C
O:
	Fn259(m, n+4, R, a6, D, p, p)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a7 != 1 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	C = T
	goto M
N:
	D = S
	goto O
P:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ba
	m.G0 = n + 16
	goto K
c:
	aZ = m.G1
	b6 = m.G0
	l = b6 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aZ + 50908
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aZ + 495620
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aW = m.G1
	Fn217(m, aW+211340, 81, aW+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aV = m.G1
	b4 = m.G0
	k = b4 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aV + 50868
	b5 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aV + 495604
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if b2 == b3 {
		F = aU
		V = b1
		W = b0
		goto j
	}
	goto c
R:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aB
	z = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aC
	if z == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	if y == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
b:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
S:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bT != 1 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bV
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bU
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[18])))
	aD = bX + 8
	Fn1236(m, b+192, b, b+36, aD, b+160, aD, l2)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bY == -1 {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bZ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	w = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aB
	x = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aC
	if x == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if w == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Fn455(m, b+40)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw&1 != 0 {
		goto Q
	}
	if aw&65280 == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bJ != J {
		O = J
		goto r
	}
	v = 1
	bK = m.G0
	o = bK - 16
	m.G0 = o
	K = v + J
	if uint32(v) <= uint32(K) {
		goto T
	}
	ax = 0
	Fn257(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bm = m.G1
	bn = Fn272(m, bm+499332, b+192)
	a = m.M
	Z = bn
	goto E
U:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	Fn454(m, b+192, b+36, l2)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bI != 1 {
		goto S
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	Fn626(m, l0, b+80)
	a = m.M
	goto b
F:
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if f == bw {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bx == by {
		F = ai
		goto j
	}
	goto c
G:
	Fn189(m, b+128)
	a = m.M
	goto J
V:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+87)))
	if bA&16 != 0 {
		goto W
	}
	bB = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aj {
		goto X
	}
	bC = m.G6
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj + 1
X:
	bD = m.G6
	Fn274(m, g, c, bD)
	a = m.M
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
W:
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	h = m.Env.PyObject_GetAttr(m, bE, c)
	a = m.M
	if h != 0 {
		goto U
	}
	Fn286(m, b+192)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if ch != 1 {
		goto Z
	}
	ci = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
aa:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(g))) = cp
	goto Y
Z:
	Fn189(m, b+160)
	a = m.M
	goto aa
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O + 1
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = 125
	*(*uint8)(unsafe.Add(a, uint32(bR+O))) = uint8(bS)
	goto q
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = bQ
	goto r
T:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = 8
	aA = ay << 1
	if uint32(K) < uint32(aA) {
		goto ac
	}
	L = K
ad:
	if uint32(L) < uint32(az) {
		goto ae
	}
	N = L
af:
	Fn259(m, o+4, ay, bL, N, v, v)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bM != 1 {
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bN, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	L = aA
	goto ad
ae:
	N = az
	goto af
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bP
	m.G0 = o + 16
	goto ab
}
func Fn1238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, b, a4, A, p, a5, n, B, Q, R, a6, S, T, C, D, a7 int32
	var a8, a9, ba, bb, E, bc, bd, be, bf, U, bg, j, q, bh, g, r int32
	var s, F, V, W, bi, G, bj, bk, c, X, e, Y, H, bl, bm, bn int32
	var Z, bo, f, t, bp, bq, br, bs, bt, u, aa, bu, ab, d, bv, bw int32
	var ac, ad, ae, af, ag, ah, bx, ai, by, bz, bA, bB, aj, bC, bD, bE int32
	var h, ak, al, am, an, ao, ap, bF, bG, bH, aq, ar, as, at, bI, I int32
	var au, av, aw, i, bJ, J, v, bK, o, K, ax, ay, bL, az, aA, L int32
	var N, bM, bN, bO, bP, bQ, O, bR, bS, bT, bU, aB, bV, aC, bW, bX int32
	var aD, bY, bZ, w, x, aE, aF, aG, aH, aI, aJ, aK, aL, y, z, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, b0, b1, b2, aU, b3, aV, b4, k, b5 int32
	var aW, P, aX, aY, aZ, b6, l, b7 int32
	var a0, a1, a2, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	a3 = m.G0
	b = a3 - 240
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 != A {
		E = A
		goto i
	}
	p = 1
	a5 = m.G0
	n = a5 - 16
	m.G0 = n
	B = p + A
	if uint32(p) <= uint32(B) {
		goto x
	}
	Q = 0
	Fn257(m, Q, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bd = 123
	*(*uint8)(unsafe.Add(a, uint32(bc+E))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = E + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	be = m.G1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[15]))))
	if bf == 3 {
		goto y
	}
	Fn406(m)
	a = m.M
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	U = base.I32_wrap_i64(a2)
	bg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if base.I32_wrap_i64(a1) != bg {
		goto c
	}
	j = b + 52
	q = b + 128
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = b + 88
	r = b + 200
	s = b + 92
	F = U
	V = base.I32_wrap_i64(a0)
	W = bh
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bi == -1 {
		goto z
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = G
	bj = m.Env.PyDict_Next(m, F, b+8|4, b+80, b+192)
	a = m.M
	if bj == G {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
C:
	H = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = b8
	bl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bl != 2 {
		goto D
	}
	Z = H + 499336
E:
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = m.Env.PyObject_GetAttr(m, e, bo)
	a = m.M
	if f != 0 {
		goto F
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto G
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	if br == 2 {
		goto H
	}
	Fn187(m, b+239)
	a = m.M
H:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	if bq == bt {
		goto I
	}
	u = b + 128
	aa = 0
	bu = m.G0
	ab = 48
	d = bu - ab
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aa)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bv)
	Fn3039(m, d+36, d+47)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = cc
	m.G0 = d + ab
J:
	cd = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cg
d:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	cq = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cs
	bF = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bH
	ct = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cv
	Fn626(m, l0, b+192)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	m.G0 = b + 240
	return
K:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = bb
	goto i
x:
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	S = 8
	T = R << 1
	if uint32(B) < uint32(T) {
		goto L
	}
	C = B
M:
	if uint32(C) < uint32(S) {
		goto N
	}
	D = C
O:
	Fn259(m, n+4, R, a6, D, p, p)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a7 != 1 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	C = T
	goto M
N:
	D = S
	goto O
P:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ba
	m.G0 = n + 16
	goto K
c:
	aZ = m.G1
	b6 = m.G0
	l = b6 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aZ + 50908
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aZ + 495620
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aW = m.G1
	Fn217(m, aW+211340, 81, aW+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aV = m.G1
	b4 = m.G0
	k = b4 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aV + 50868
	b5 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aV + 495604
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if b2 == b3 {
		F = aU
		V = b1
		W = b0
		goto j
	}
	goto c
R:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aB
	z = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aC
	if z == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	if y == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
b:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
S:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bT != 1 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bV
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bU
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[18])))
	aD = bX + 8
	Fn1243(m, b+192, b, b+36, aD, b+160, aD, l2)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bY == -1 {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bZ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	w = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aB
	x = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aC
	if x == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if w == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Fn455(m, b+40)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw&1 != 0 {
		goto Q
	}
	if aw&65280 == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bJ != J {
		O = J
		goto r
	}
	v = 1
	bK = m.G0
	o = bK - 16
	m.G0 = o
	K = v + J
	if uint32(v) <= uint32(K) {
		goto T
	}
	ax = 0
	Fn257(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bm = m.G1
	bn = Fn272(m, bm+499332, b+192)
	a = m.M
	Z = bn
	goto E
U:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	Fn454(m, b+192, b+36, l2)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bI != 1 {
		goto S
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	Fn626(m, l0, b+80)
	a = m.M
	goto b
F:
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if f == bw {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bx == by {
		F = ai
		goto j
	}
	goto c
G:
	Fn189(m, b+128)
	a = m.M
	goto J
V:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+87)))
	if bA&16 != 0 {
		goto W
	}
	bB = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aj {
		goto X
	}
	bC = m.G6
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj + 1
X:
	bD = m.G6
	Fn274(m, g, c, bD)
	a = m.M
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
W:
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	h = m.Env.PyObject_GetAttr(m, bE, c)
	a = m.M
	if h != 0 {
		goto U
	}
	Fn286(m, b+192)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if ch != 1 {
		goto Z
	}
	ci = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
aa:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(g))) = cp
	goto Y
Z:
	Fn189(m, b+160)
	a = m.M
	goto aa
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O + 1
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = 125
	*(*uint8)(unsafe.Add(a, uint32(bR+O))) = uint8(bS)
	goto q
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = bQ
	goto r
T:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = 8
	aA = ay << 1
	if uint32(K) < uint32(aA) {
		goto ac
	}
	L = K
ad:
	if uint32(L) < uint32(az) {
		goto ae
	}
	N = L
af:
	Fn259(m, o+4, ay, bL, N, v, v)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bM != 1 {
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bN, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	L = aA
	goto ad
ae:
	N = az
	goto af
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bP
	m.G0 = o + 16
	goto ab
}
func Fn1333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var du, b, bf, bu, f, R, cb, cc, bR, cd, ce, W, k, dv, dw, bg int32
	var cf, bS, bT, cg, ch, ci, cj, bU, bV, ck, cl, cm, g, B, cn, co int32
	var bv, cp, cq, cr, cs, bW, ct, bX, bY, cu, cv, dx, bw, cw, bZ, cx int32
	var S, T, cy, cz, b0, cA, e, cB, b1, b2, cC, b3, cD, cE, cF, cG int32
	var cH, l, b4, dy, cI, c, cJ, h, C, cK, cL, bx, cM, cN, cO, b5 int32
	var bh, cP, b6, b7, cQ, cR, dz, bi, cS, dA, cT, d, cU, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, cV, cW, cX, bj, cY, dV, D, dW int32
	var dX, dY, dZ, d0, cZ, b8, d1, c0, c1, by, b9, c2, c3, d2, d3, d4 int64
	var d5, bz, bA, bk, bl, X, Y, Z, aa, ab, ac, ad, bm, bn, E, d6 int64
	var d7, d8, n, ae, af, ag, ah, ai, aj, ak, d9, ea, o, F, eb, c4 int64
	var ec, p, al, am, an, ao, ap, aq, ar, c5, ed, q, G, c6, c7, ee int64
	var r, as, at, au, av, aw, ax, ay, ef, s, H, c8, U, bo, bB, bC int64
	var bD, bE, bF, bG, bH, I, t, az, aA, aB, aC, aD, aE, aF, i, J int64
	var eg, c9, eh, da, db, ei, ej, ek, el, em, en, eo, ep, dc, dd, de int64
	var df, dg, dh, di, eq, er, es, et, dj, ca, dk, dl, eu, ev, ew, ex int64
	var bI, bJ, bp, bq, aG, aH, aI, aJ, aK, aL, aM, br, bs, K, ey, ez int64
	var eA, u, aN, aO, aP, aQ, aR, aS, aT, eB, eC, v, L, eD, dm, eE int64
	var w, aU, aV, aW, aX, aY, aZ, a0, dn, eF, x, N, do, dp, eG, y int64
	var a1, a2, a3, a4, a5, a6, a7, eH, z, O, dq, V, bt, bK, bL, bM int64
	var bN, bO, bP, bQ, P, A, a8, a9, ba, bb, bc, bd, be, j, Q, eI int64
	var dr, eJ, ds, dt, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	du = m.G0
	b = du - 32
	m.G0 = b
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = bf + 1
	if bu == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = f + 1
	cb = int32(uint32(R) >> 3)
	cc = cb * 7
	if uint32(f) < 8 {
		goto i
	}
	bR = cc
j:
	if uint32(bu) <= uint32(int32(uint32(bR)>>1)) {
		goto k
	}
	cd = bR + 1
	if uint32(cd) < uint32(bu) {
		goto l
	}
	ce = cd
m:
	Fn293(m, b, 56, ce)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		bj = W
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = dw
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv - bf
	b0 = -1
	if f == 0 {
		bj = b0
		goto a
	}
	cA = (f*56 + 63) & -8
	if f+cA == -9 {
		bj = b0
		goto a
	}
	m.Env.Free(m, cz-cA)
	a = m.M
	bj = b0
a:
	m.G0 = b + 32
	return bj
h:
	cY = m.G1
	dV = m.G0
	D = dV - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cY + 86859
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(dW)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cY + 523016
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if R != 0 {
		goto p
	}
	cX = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX - bf
	bj = -1
	goto a
i:
	bR = f
	goto j
l:
	ce = bu
	goto m
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int64)(unsafe.Add(a, uint32(bg)))
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cf = bf
	bS = 0
	bT = bg
	b8 = (dX ^ -1) & -9187201950435737472
r:
	if b8 != 0 {
		bV = bS
		ck = bT
		by = b8
		goto s
	}
	cg = bS
	ch = bT
t:
	ci = 8
	cj = cg + ci
	bU = ch + ci
	d1 = *(*int64)(unsafe.Add(a, uint32(bU)))
	c0 = -9187201950435737472
	c1 = d1 & c0
	if c1 == c0 {
		cg = cj
		ch = bU
		goto t
	}
	bV = cj
	ck = bU
	by = c1 ^ -9187201950435737472
s:
	cl = int32(uint32(base.I32_wrap_i64(base.I64_ctz(by)))>>3) + bV
	cm = bg + (0-cl)*56
	g = *(*int32)(unsafe.Add(a, uint32(cm+-48)))
	B = *(*int32)(unsafe.Add(a, uint32(cm+-52)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	*(*int64)(unsafe.Add(a, uint32(b))) = dZ
	b9 = (cZ + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto u
	}
	if 1 < uint32(g) {
		goto v
	}
	c2 = 0
	if g != 1 {
		bz = c2
		bA = c2
		goto b
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bz = c3
	bA = c3
b:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = bk ^ bz
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bn = bm ^ bA
	E = (bl<<(uint(X)%64) | bl&Y<<(uint(Z)%64) | (bl&aa<<(uint(ab)%64) | bl&ac<<(uint(ad)%64)) | (int64(uint64(bk)>>(uint(ad)%64))&ac | int64(uint64(bk)>>(uint(ab)%64))&aa | (int64(uint64(bk)>>(uint(Z)%64))&Y | int64(uint64(bk)>>(uint(X)%64))))) * (bn ^ -1)
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(E<<(uint(X)%64)|E&Y<<(uint(Z)%64)|(E&aa<<(uint(ab)%64)|E&ac<<(uint(ad)%64))|(int64(uint64(E)>>(uint(ad)%64))&ac|int64(uint64(E)>>(uint(ab)%64))&aa|(int64(uint64(E)>>(uint(Z)%64))&Y|int64(uint64(E)>>(uint(X)%64))))^(d6+b9)^(bn<<(uint(X)%64)|bn&Y<<(uint(Z)%64)|(bn&aa<<(uint(ab)%64)|bn&ac<<(uint(ad)%64))|(int64(uint64(bm)>>(uint(ad)%64))&ac|int64(uint64(bm)>>(uint(ab)%64))&aa|(int64(uint64(bm)>>(uint(Z)%64))&Y|int64(uint64(bm)>>(uint(X)%64)))))*bl, int64(23))
d:
	bo = U ^ 255
	bB = 56
	bC = 65280
	bD = 40
	bE = 16711680
	bF = 24
	bG = 4278190080
	bH = 8
	I = (bo<<(uint(bB)%64) | bo&bC<<(uint(bD)%64) | (bo&bE<<(uint(bF)%64) | bo&bG<<(uint(bH)%64)) | (int64(uint64(U)>>(uint(bH)%64))&bG | int64(uint64(U)>>(uint(bF)%64))&bE | (int64(uint64(U)>>(uint(bD)%64))&bC | int64(uint64(U)>>(uint(bB)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bB)%64) | I&bC<<(uint(bD)%64) | (I&bE<<(uint(bF)%64) | I&bG<<(uint(bH)%64)) | (int64(uint64(I)>>(uint(bH)%64))&bG | int64(uint64(I)>>(uint(bF)%64))&bE | (int64(uint64(I)>>(uint(bD)%64))&bC | int64(uint64(I)>>(uint(bB)%64)))) ^ bo*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	az = 56
	aA = 65280
	aB = 40
	aC = 16711680
	aD = 24
	aE = 4278190080
	aF = 8
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (i<<(uint(az)%64) | i&aA<<(uint(aB)%64) | (i&aC<<(uint(aD)%64) | i&aE<<(uint(aF)%64)) | (int64(uint64(i)>>(uint(aF)%64))&aE | int64(uint64(i)>>(uint(aD)%64))&aC | (int64(uint64(i)>>(uint(aB)%64))&aA | int64(uint64(i)>>(uint(az)%64))))) * (t ^ -1)
	cs = base.I32_wrap_i64(base.I64_rotl((t<<(uint(az)%64)|t&aA<<(uint(aB)%64)|(t&aC<<(uint(aD)%64)|t&aE<<(uint(aF)%64))|(int64(uint64(t)>>(uint(aF)%64))&aE|int64(uint64(t)>>(uint(aD)%64))&aC|(int64(uint64(t)>>(uint(aB)%64))&aA|int64(uint64(t)>>(uint(az)%64)))))*i^(J<<(uint(az)%64)|J&aA<<(uint(aB)%64)|(J&aC<<(uint(aD)%64)|J&aE<<(uint(aF)%64))|(int64(uint64(J)>>(uint(aF)%64))&aE|int64(uint64(J)>>(uint(aD)%64))&aC|(int64(uint64(J)>>(uint(aB)%64))&aA|int64(uint64(J)>>(uint(az)%64))))), i))
	bW = W & cs
	eg = *(*int64)(unsafe.Add(a, uint32(k+bW)))
	c9 = eg & -9187201950435737472
	if c9 != 0 {
		cu = bW
		db = c9
		goto w
	}
	ct = bW
	bX = 8
x:
	bY = (ct + bX) & W
	eh = *(*int64)(unsafe.Add(a, uint32(k+bY)))
	da = eh & -9187201950435737472
	if da == 0 {
		ct = bY
		bX = bX + 8
		goto x
	}
	cu = bY
	db = da
w:
	cv = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(db)))>>3) + cu) & W
	dx = int32(*(*int8)(unsafe.Add(a, uint32(k+cv))))
	if dx < 0 {
		bw = cv
		goto y
	}
	ei = *(*int64)(unsafe.Add(a, uint32(k)))
	bw = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ei&-9187201950435737472))) >> 3)
y:
	cw = int32(uint32(cs) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bw))) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(k+(bw+-8)&W+8))) = uint8(cw)
	bZ = -1
	cx = 56
	S = k + (bw^bZ)*cx
	T = bg + (cl^bZ)*cx
	ej = *(*int64)(unsafe.Add(a, uint32(T)+48))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(T)+40))
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(T)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = el
	em = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S))) = ep
	cy = cf + bZ
	if cy != 0 {
		cf = cy
		bS = bV
		bT = ck
		b8 = (by + -1) & by
		goto r
	}
	cz = bg
	goto o
u:
	if 16 < uint32(g) {
		goto z
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)))
	d8 = *(*int64)(unsafe.Add(a, uint32(B)))
	n = d7 ^ d8
	ae = 56
	af = 65280
	ag = 40
	ah = 16711680
	ai = 24
	aj = 4278190080
	ak = 8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = d9 ^ ea
	F = (n<<(uint(ae)%64) | n&af<<(uint(ag)%64) | (n&ah<<(uint(ai)%64) | n&aj<<(uint(ak)%64)) | (int64(uint64(n)>>(uint(ak)%64))&aj | int64(uint64(n)>>(uint(ai)%64))&ah | (int64(uint64(n)>>(uint(ag)%64))&af | int64(uint64(n)>>(uint(ae)%64))))) * (o ^ -1)
	eb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(F<<(uint(ae)%64)|F&af<<(uint(ag)%64)|(F&ah<<(uint(ai)%64)|F&aj<<(uint(ak)%64))|(int64(uint64(F)>>(uint(ak)%64))&aj|int64(uint64(F)>>(uint(ai)%64))&ah|(int64(uint64(F)>>(uint(ag)%64))&af|int64(uint64(F)>>(uint(ae)%64))))^(eb+b9)^(o<<(uint(ae)%64)|o&af<<(uint(ag)%64)|(o&ah<<(uint(ai)%64)|o&aj<<(uint(ak)%64))|(int64(uint64(o)>>(uint(ak)%64))&aj|int64(uint64(o)>>(uint(ai)%64))&ah|(int64(uint64(o)>>(uint(ag)%64))&af|int64(uint64(o)>>(uint(ae)%64)))))*n, int64(23))
	goto d
v:
	cn = B + g
	if !(3 < uint32(g)) {
		d2 = int64(*(*uint8)(unsafe.Add(a, uint32(cn+-1))))
		d3 = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bz = d3
		bA = d2
		goto b
	}
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(cn+-4))))
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bz = d5
	bA = d4
	goto b
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)))
	co = B + g + -16
	ec = *(*int64)(unsafe.Add(a, uint32(co)))
	p = c4 ^ ec
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(co)+8))
	q = c5 ^ ed
	G = (p<<(uint(al)%64) | p&am<<(uint(an)%64) | (p&ao<<(uint(ap)%64) | p&aq<<(uint(ar)%64)) | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))&ao | (int64(uint64(p)>>(uint(an)%64))&am | int64(uint64(p)>>(uint(al)%64))))) * (q ^ -1)
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bv = B
	cp = g
	c7 = base.I64_rotl(G<<(uint(al)%64)|G&am<<(uint(an)%64)|(G&ao<<(uint(ap)%64)|G&aq<<(uint(ar)%64))|(int64(uint64(G)>>(uint(ar)%64))&aq|int64(uint64(G)>>(uint(ap)%64))&ao|(int64(uint64(G)>>(uint(an)%64))&am|int64(uint64(G)>>(uint(al)%64))))^(c6+b9)^(q<<(uint(al)%64)|q&am<<(uint(an)%64)|(q&ao<<(uint(ap)%64)|q&aq<<(uint(ar)%64))|(int64(uint64(q)>>(uint(ar)%64))&aq|int64(uint64(q)>>(uint(ap)%64))&ao|(int64(uint64(q)>>(uint(an)%64))&am|int64(uint64(q)>>(uint(al)%64)))))*p, int64(23))
A:
	ee = *(*int64)(unsafe.Add(a, uint32(bv)))
	r = c4 ^ ee
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	ef = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	s = c5 ^ ef
	H = (r<<(uint(as)%64) | r&at<<(uint(au)%64) | (r&av<<(uint(aw)%64) | r&ax<<(uint(ay)%64)) | (int64(uint64(r)>>(uint(ay)%64))&ax | int64(uint64(r)>>(uint(aw)%64))&av | (int64(uint64(r)>>(uint(au)%64))&at | int64(uint64(r)>>(uint(as)%64))))) * (s ^ -1)
	c8 = base.I64_rotl(H<<(uint(as)%64)|H&at<<(uint(au)%64)|(H&av<<(uint(aw)%64)|H&ax<<(uint(ay)%64))|(int64(uint64(H)>>(uint(ay)%64))&ax|int64(uint64(H)>>(uint(aw)%64))&av|(int64(uint64(H)>>(uint(au)%64))&at|int64(uint64(H)>>(uint(as)%64))))^(c7+c6)^(s<<(uint(as)%64)|s&at<<(uint(au)%64)|(s&av<<(uint(aw)%64)|s&ax<<(uint(ay)%64))|(int64(uint64(s)>>(uint(ay)%64))&ax|int64(uint64(s)>>(uint(aw)%64))&av|(int64(uint64(s)>>(uint(au)%64))&at|int64(uint64(s)>>(uint(as)%64)))))*r, int64(23))
	cq = 16
	cr = cp + -16
	if uint32(cq) < uint32(cr) {
		bv = bv + cq
		cp = cr
		c7 = c8
		goto A
	}
	U = c8
	goto d
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = 0
	b1 = cb + base.B2i32(R&7 != cB)
	if b1 == 1 {
		cG = cB
		goto B
	}
	b2 = 0
	cC = b1 & 1073741822
C:
	b3 = e + b2
	dc = *(*int64)(unsafe.Add(a, uint32(b3)))
	dd = -1
	de = 7
	df = 72340172838076673
	dg = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b3))) = int64(uint64(dc^dd)>>(uint(de)%64))&df + (dc | dg)
	cD = b3 + 8
	dh = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = int64(uint64(dh^dd)>>(uint(de)%64))&df + (dh | dg)
	cE = b2 + 16
	cF = cC + -2
	if cF != 0 {
		b2 = cE
		cC = cF
		goto C
	}
	if b1&1 == 0 {
		goto D
	}
	cG = cE
B:
	cH = e + cG
	di = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = int64(uint64(di^-1)>>7)&72340172838076673 + (di | 9187201950435737471)
D:
	if uint32(R) < 8 {
		goto E
	}
	eq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+R))) = eq
e:
	er = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	es = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	et = *(*int64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = 0
F:
	b4 = e + l
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if dy != 128 {
		goto f
	}
	cI = 56
	c = e + (l^-1)*cI
	cJ = e + (0-l)*cI
G:
	h = *(*int32)(unsafe.Add(a, uint32(cJ+-48)))
	C = *(*int32)(unsafe.Add(a, uint32(cJ+-52)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = er
	*(*int64)(unsafe.Add(a, uint32(b))) = es
	ca = (dj + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto H
	}
	if 1 < uint32(h) {
		goto I
	}
	dk = 0
	if h != 1 {
		bI = dk
		bJ = dk
		goto c
	}
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bI = dl
	bJ = dl
c:
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	bq = bp ^ bI
	aG = 56
	aH = 65280
	aI = 40
	aJ = 16711680
	aK = 24
	aL = 4278190080
	aM = 8
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bs = br ^ bJ
	K = (bq<<(uint(aG)%64) | bq&aH<<(uint(aI)%64) | (bq&aJ<<(uint(aK)%64) | bq&aL<<(uint(aM)%64)) | (int64(uint64(bp)>>(uint(aM)%64))&aL | int64(uint64(bp)>>(uint(aK)%64))&aJ | (int64(uint64(bp)>>(uint(aI)%64))&aH | int64(uint64(bp)>>(uint(aG)%64))))) * (bs ^ -1)
	ey = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(K<<(uint(aG)%64)|K&aH<<(uint(aI)%64)|(K&aJ<<(uint(aK)%64)|K&aL<<(uint(aM)%64))|(int64(uint64(K)>>(uint(aM)%64))&aL|int64(uint64(K)>>(uint(aK)%64))&aJ|(int64(uint64(K)>>(uint(aI)%64))&aH|int64(uint64(K)>>(uint(aG)%64))))^(ey+ca)^(bs<<(uint(aG)%64)|bs&aH<<(uint(aI)%64)|(bs&aJ<<(uint(aK)%64)|bs&aL<<(uint(aM)%64))|(int64(uint64(br)>>(uint(aM)%64))&aL|int64(uint64(br)>>(uint(aK)%64))&aJ|(int64(uint64(br)>>(uint(aI)%64))&aH|int64(uint64(br)>>(uint(aG)%64)))))*bq, int64(23))
g:
	bt = V ^ 255
	bK = 56
	bL = 65280
	bM = 40
	bN = 16711680
	bO = 24
	bP = 4278190080
	bQ = 8
	P = (bt<<(uint(bK)%64) | bt&bL<<(uint(bM)%64) | (bt&bN<<(uint(bO)%64) | bt&bP<<(uint(bQ)%64)) | (int64(uint64(V)>>(uint(bQ)%64))&bP | int64(uint64(V)>>(uint(bO)%64))&bN | (int64(uint64(V)>>(uint(bM)%64))&bL | int64(uint64(V)>>(uint(bK)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bK)%64) | P&bL<<(uint(bM)%64) | (P&bN<<(uint(bO)%64) | P&bP<<(uint(bQ)%64)) | (int64(uint64(P)>>(uint(bQ)%64))&bP | int64(uint64(P)>>(uint(bO)%64))&bN | (int64(uint64(P)>>(uint(bM)%64))&bL | int64(uint64(P)>>(uint(bK)%64)))) ^ bt*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a8 = 56
	a9 = 65280
	ba = 40
	bb = 16711680
	bc = 24
	bd = 4278190080
	be = 8
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (j<<(uint(a8)%64) | j&a9<<(uint(ba)%64) | (j&bb<<(uint(bc)%64) | j&bd<<(uint(be)%64)) | (int64(uint64(j)>>(uint(be)%64))&bd | int64(uint64(j)>>(uint(bc)%64))&bb | (int64(uint64(j)>>(uint(ba)%64))&a9 | int64(uint64(j)>>(uint(a8)%64))))) * (A ^ -1)
	b5 = base.I32_wrap_i64(base.I64_rotl((A<<(uint(a8)%64)|A&a9<<(uint(ba)%64)|(A&bb<<(uint(bc)%64)|A&bd<<(uint(be)%64))|(int64(uint64(A)>>(uint(be)%64))&bd|int64(uint64(A)>>(uint(bc)%64))&bb|(int64(uint64(A)>>(uint(ba)%64))&a9|int64(uint64(A)>>(uint(a8)%64)))))*j^(Q<<(uint(a8)%64)|Q&a9<<(uint(ba)%64)|(Q&bb<<(uint(bc)%64)|Q&bd<<(uint(be)%64))|(int64(uint64(Q)>>(uint(be)%64))&bd|int64(uint64(Q)>>(uint(bc)%64))&bb|(int64(uint64(Q)>>(uint(ba)%64))&a9|int64(uint64(Q)>>(uint(a8)%64))))), j))
	bh = f & b5
	eI = *(*int64)(unsafe.Add(a, uint32(e+bh)))
	dr = eI & -9187201950435737472
	if dr != 0 {
		cQ = bh
		dt = dr
		goto J
	}
	cP = bh
	b6 = 8
K:
	b7 = (cP + b6) & f
	eJ = *(*int64)(unsafe.Add(a, uint32(e+b7)))
	ds = eJ & -9187201950435737472
	if ds == 0 {
		cP = b7
		b6 = b6 + 8
		goto K
	}
	cQ = b7
	dt = ds
J:
	cR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dt)))>>3) + cQ) & f
	dz = int32(*(*int8)(unsafe.Add(a, uint32(e+cR))))
	if dz < 0 {
		bi = cR
		goto L
	}
	eK = *(*int64)(unsafe.Add(a, uint32(e)))
	bi = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eK&-9187201950435737472))) >> 3)
L:
	if uint32((bi-bh^(l-bh))&f) < 8 {
		goto M
	}
	cS = e + bi
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = int32(uint32(b5) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(e+(bi+-8)&f+8))) = uint8(cT)
	d = e + (bi^-1)*56
	if dA != 255 {
		goto N
	}
	cU = 255
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(cU)
	eL = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eR
f:
	if l != f {
		l = l + 1
		goto F
	}
	if uint32(f) < 8 {
		goto O
	}
	cW = cc
P:
	cX = cW
	goto q
E:
	if R == 0 {
		goto e
	}
	base.MemoryCopy(m, e+8, e, R)
	goto e
M:
	cV = int32(uint32(b5) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(cV)
	goto f
H:
	if 16 < uint32(h) {
		goto Q
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)))
	eA = *(*int64)(unsafe.Add(a, uint32(C)))
	u = ez ^ eA
	aN = 56
	aO = 65280
	aP = 40
	aQ = 16711680
	aR = 24
	aS = 4278190080
	aT = 8
	eB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = eB ^ eC
	L = (u<<(uint(aN)%64) | u&aO<<(uint(aP)%64) | (u&aQ<<(uint(aR)%64) | u&aS<<(uint(aT)%64)) | (int64(uint64(u)>>(uint(aT)%64))&aS | int64(uint64(u)>>(uint(aR)%64))&aQ | (int64(uint64(u)>>(uint(aP)%64))&aO | int64(uint64(u)>>(uint(aN)%64))))) * (v ^ -1)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(L<<(uint(aN)%64)|L&aO<<(uint(aP)%64)|(L&aQ<<(uint(aR)%64)|L&aS<<(uint(aT)%64))|(int64(uint64(L)>>(uint(aT)%64))&aS|int64(uint64(L)>>(uint(aR)%64))&aQ|(int64(uint64(L)>>(uint(aP)%64))&aO|int64(uint64(L)>>(uint(aN)%64))))^(eD+ca)^(v<<(uint(aN)%64)|v&aO<<(uint(aP)%64)|(v&aQ<<(uint(aR)%64)|v&aS<<(uint(aT)%64))|(int64(uint64(v)>>(uint(aT)%64))&aS|int64(uint64(v)>>(uint(aR)%64))&aQ|(int64(uint64(v)>>(uint(aP)%64))&aO|int64(uint64(v)>>(uint(aN)%64)))))*u, int64(23))
	goto g
I:
	cK = C + h
	if !(3 < uint32(h)) {
		eu = int64(*(*uint8)(unsafe.Add(a, uint32(cK+-1))))
		ev = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bI = ev
		bJ = eu
		goto c
	}
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(cK+-4))))
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bI = ex
	bJ = ew
	goto c
Q:
	dm = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = C + h + -16
	eE = *(*int64)(unsafe.Add(a, uint32(cL)))
	w = dm ^ eE
	aU = 56
	aV = 65280
	aW = 40
	aX = 16711680
	aY = 24
	aZ = 4278190080
	a0 = 8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	x = dn ^ eF
	N = (w<<(uint(aU)%64) | w&aV<<(uint(aW)%64) | (w&aX<<(uint(aY)%64) | w&aZ<<(uint(a0)%64)) | (int64(uint64(w)>>(uint(a0)%64))&aZ | int64(uint64(w)>>(uint(aY)%64))&aX | (int64(uint64(w)>>(uint(aW)%64))&aV | int64(uint64(w)>>(uint(aU)%64))))) * (x ^ -1)
	do = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bx = C
	cM = h
	dp = base.I64_rotl(N<<(uint(aU)%64)|N&aV<<(uint(aW)%64)|(N&aX<<(uint(aY)%64)|N&aZ<<(uint(a0)%64))|(int64(uint64(N)>>(uint(a0)%64))&aZ|int64(uint64(N)>>(uint(aY)%64))&aX|(int64(uint64(N)>>(uint(aW)%64))&aV|int64(uint64(N)>>(uint(aU)%64))))^(do+ca)^(x<<(uint(aU)%64)|x&aV<<(uint(aW)%64)|(x&aX<<(uint(aY)%64)|x&aZ<<(uint(a0)%64))|(int64(uint64(x)>>(uint(a0)%64))&aZ|int64(uint64(x)>>(uint(aY)%64))&aX|(int64(uint64(x)>>(uint(aW)%64))&aV|int64(uint64(x)>>(uint(aU)%64)))))*w, int64(23))
R:
	eG = *(*int64)(unsafe.Add(a, uint32(bx)))
	y = dm ^ eG
	a1 = 56
	a2 = 65280
	a3 = 40
	a4 = 16711680
	a5 = 24
	a6 = 4278190080
	a7 = 8
	eH = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	z = dn ^ eH
	O = (y<<(uint(a1)%64) | y&a2<<(uint(a3)%64) | (y&a4<<(uint(a5)%64) | y&a6<<(uint(a7)%64)) | (int64(uint64(y)>>(uint(a7)%64))&a6 | int64(uint64(y)>>(uint(a5)%64))&a4 | (int64(uint64(y)>>(uint(a3)%64))&a2 | int64(uint64(y)>>(uint(a1)%64))))) * (z ^ -1)
	dq = base.I64_rotl(O<<(uint(a1)%64)|O&a2<<(uint(a3)%64)|(O&a4<<(uint(a5)%64)|O&a6<<(uint(a7)%64))|(int64(uint64(O)>>(uint(a7)%64))&a6|int64(uint64(O)>>(uint(a5)%64))&a4|(int64(uint64(O)>>(uint(a3)%64))&a2|int64(uint64(O)>>(uint(a1)%64))))^(dp+do)^(z<<(uint(a1)%64)|z&a2<<(uint(a3)%64)|(z&a4<<(uint(a5)%64)|z&a6<<(uint(a7)%64))|(int64(uint64(z)>>(uint(a7)%64))&a6|int64(uint64(z)>>(uint(a5)%64))&a4|(int64(uint64(z)>>(uint(a3)%64))&a2|int64(uint64(z)>>(uint(a1)%64)))))*y, int64(23))
	cN = 16
	cO = cM + -16
	if uint32(cN) < uint32(cO) {
		bx = bx + cN
		cM = cO
		dp = dq
		goto R
	}
	V = dq
	goto g
N:
	eS = *(*int64)(unsafe.Add(a, uint32(d)))
	eT = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eT
	*(*int64)(unsafe.Add(a, uint32(c))) = eS
	eU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	eV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eV
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eU
	dB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dB
	dD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dD
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dG
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dF
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dH
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dJ
	dL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dM
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dL
	dN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dO
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dN
	dP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dP
	dR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dR
	dT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dU
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dT
	goto G
O:
	cW = f
	goto P
}
func Fn1429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, d, w, ad, x, y, ae, af, ag, ah, z, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, k, av, g, aw, A, ax, B, C int32
	var D, s, ay, az, aA, aB, aC, aD, E, F, aE, aF, G, l, aG, h int32
	var aH, H, aI, I, J, K, t, aJ, aK, aL, aM, aN, aO, L, N, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, O, bb, bc, P, bd, be, bf, Q, R, bg, i int32
	var bh, S, e, bi, j, bj, p, T, u, bk, U, bl, V, W, f, bm int32
	var v, X, bn, bo, bp, bq, Y, br, bs, bt, q, r, Z, aa, ab, n int32
	var o, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, b, c int32
	ac = m.G0
	d = ac - 32
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = m.G1
	x = 12
	if 2 < w {
		goto j
	}
	y = 44
k:
	switch y {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 27, 28, 29, 30, 31, 33, 52, 54, 57, 62:
		goto n
	case 5:
		b = ad + 53094
		c = x
		goto a
	case 6:
		goto o
	case 7, 8, 32, 47, 48, 53:
		goto e
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 19:
		goto z
	case 20, 22, 23, 24, 25, 45, 55:
		goto A
	case 21:
		goto B
	case 26:
		goto C
	case 34:
		goto D
	case 35, 36, 37, 38:
		goto E
	case 39:
		goto F
	case 40:
		goto G
	case 41:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 44:
		goto K
	case 46:
		goto L
	case 49:
		goto M
	case 50:
		goto N
	case 51:
		goto O
	case 56:
		goto P
	case 58:
		goto Q
	case 59:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 63:
		goto U
	case 64:
		goto V
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af != -1 {
		goto e
	}
	b = ae + 53013
	c = 10
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.G0 = d + 32
	return
e:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = bF
	c = bE
	goto a
V:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+60))
	Fn1429(m, d+24, bB+8)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = bD
	c = bC
	goto a
U:
	bz = m.G1
	b = bz + 53006
	c = 7
	goto a
n:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = by
	c = bx
	goto a
T:
	Q = d + 16
	R = l1 + 4
	bg = m.G0
	i = bg - 32
	m.G0 = i
	bh = m.G1
	S = 3
	e = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if e != -1 {
		goto W
	}
	n = bh + 40340
	o = S
b:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	m.G0 = i + 32
	bv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = bw
	c = bv
	goto a
S:
	bf = m.G1
	b = bf + 43161
	c = 4
	goto a
R:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+80))
	be = *(*int32)(unsafe.Add(a, uint32(P)+76))
	b = be
	c = bd
	goto a
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(O)+80))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+76))
	b = bc
	c = bb
	goto a
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b = ba
	c = a9
	goto a
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = a8
	c = a7
	goto a
O:
	a6 = m.G1
	b = a6 + 54169
	c = x
	goto a
N:
	a5 = m.G1
	b = a5 + 205566
	c = 9
	goto a
M:
	a4 = m.G1
	b = a4 + 53075
	c = 8
	goto a
L:
	a3 = m.G1
	b = a3 + 52862
	c = 9
	goto a
K:
	a2 = m.G1
	b = a2 + 52854
	c = 8
	goto a
J:
	a1 = m.G1
	b = a1 + 51170
	c = 4
	goto a
I:
	a0 = m.G1
	b = a0 + 52871
	c = 4
	goto a
H:
	aZ = m.G1
	b = aZ + 62570
	c = 17
	goto a
G:
	aY = m.G1
	b = aY + 461677
	c = 5
	goto a
F:
	aX = m.G1
	b = aX + 225600
	c = 3
	goto a
E:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = aW
	c = aV
	goto a
D:
	aU = m.G1
	b = aU + 52993
	c = 8
	goto a
C:
	aT = m.G1
	b = aT + 203212
	c = 4
	goto a
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b = aS
	c = aR
	goto a
z:
	G = d + 8
	l = l1 + 4
	aG = m.G0
	h = aG - 16
	m.G0 = h
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	if aH == 3 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if H != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	aI = m.G1
	I = aI + 225600
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	t = I
Y:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	aL = m.G1
	if (aJ^11822|(aK^46))&65535 != 0 {
		goto f
	}
	L = aL + 66905
	N = 10
Z:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(G))) = L
	m.G0 = h + 16
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = aQ
	c = aP
	goto a
y:
	k = l1 + 4
	av = m.G0
	g = av - 16
	m.G0 = g
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if aw == 3 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if A != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	ax = m.G1
	B = ax + 225600
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	s = B
ab:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	aA = m.G1
	if (ay^11822|(az^46))&65535 != 0 {
		goto g
	}
	E = aA + 66896
	F = 9
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	m.G0 = g + 16
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	b = aF
	c = aE
	goto a
x:
	au = m.G1
	b = au + 52843
	c = 8
	goto a
w:
	at = m.G1
	b = at + 203044
	c = 7
	goto a
v:
	as = m.G1
	b = as + 63666
	c = 17
	goto a
u:
	ar = m.G1
	b = ar + 203292
	c = 5
	goto a
t:
	aq = m.G1
	b = aq + 205062
	c = 4
	goto a
s:
	ap = m.G1
	b = ap + 63600
	c = 15
	goto a
r:
	ao = m.G1
	b = ao + 203457
	c = 3
	goto a
q:
	an = m.G1
	b = an + 62672
	c = 15
	goto a
p:
	am = m.G1
	b = am + 52851
	c = 3
	goto a
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b = al
	c = ak
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+80))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+76))
	b = aj
	c = ai
	goto a
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	b = ah
	c = ag
	goto a
j:
	y = w + -3
	goto k
d:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+24))
	E = aD
	F = aC
	goto ac
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if aB == 3 {
		goto d
	}
	Fn1686(m, l1+24, g+8)
	a = m.M
	goto d
aa:
	Fn1429(m, g, A+8)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	if C != 3 {
		goto g
	}
	s = D
	goto ab
c:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+24))
	L = aO
	N = aN
	goto Z
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	if aM == 3 {
		goto c
	}
	Fn1687(m, l1+24, h+8)
	a = m.M
	goto c
X:
	Fn1429(m, h, H+8)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	if J != 3 {
		goto f
	}
	t = K
	goto Y
ad:
	bu = m.G1
	Fn552(m, bu+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	j = bi
ae:
	bj = m.G1
	if j != 0 {
		goto af
	}
	n = bj + 40340
	o = S
	goto b
ag:
	u = 3
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if bk == u {
		goto ah
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + -1
	bl = m.G1
	V = bl + 40340
	if U == 1 {
		aa = V
		ab = u
		goto h
	}
	n = V
	o = u
	goto b
af:
	if j <= -1 {
		goto ad
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == j {
		goto ai
	}
	T = p
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if p != j {
		j = p
		goto ae
	}
	goto ag
ai:
	T = j + 1
	goto aj
h:
	Fn1378(m, e)
	a = m.M
	n = aa
	o = ab
	goto b
ah:
	W = 3
	f = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if bm == W {
		goto ak
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if v != 0 {
		goto al
	}
	X = 1
am:
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(X)
	bn = m.G1
	if v == 0 {
		goto an
	}
	q = bn + 40340
	r = W
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + -1
	if Z != 1 {
		n = q
		o = r
		goto b
	}
	aa = q
	ab = r
	goto h
an:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if bq == 3 {
		goto ao
	}
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f + Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e + Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 31
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 12
	Fn1688(m, f+20, i+24)
	a = m.M
ao:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = bt
	r = bs
	goto i
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = bp
	r = bo
	goto i
al:
	X = v
	goto am
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, x, ar, as, at, G, f, H, au, I, y, av, aw, ax, ay int32
	var z, A, az, aA, aB, J, aC, B, aD, aE, aF, K, aG, C, D, aH int32
	var aI, aJ, L, aK, n, N, O, P, d, o, aL, g, aM, aN, Q, aO int32
	var aP, e, aQ, R, S, p, aR, T, U, aS, aT, h, aU, c, E, aV int32
	var aW, aX, V, aY, W, aZ, X, a0, a1, a2, q, Y, Z, aa, a3, a4 int32
	var r, a5, i, a6, a7, ab, a8, ac, s, a9, j, ba, bb, ad, bc, ae int32
	var t, bd, k, be, bf, af, bg, ag, u, bh, l, bi, bj, ah, bk, ai int32
	var bl, bm, F, aj, ak, al, bn, bo, am, an int32
	var bp, bq, br, bs, bt, bu, ao, v, bv, bw, bx, by, ap, w, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu int64
	aq = m.G0
	b = aq - 336
	m.G0 = b
	x = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bp
	ar = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 335
	if ar != 2 {
		goto g
	}
	G = x + 506284
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn973(m, b+8, f, H)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if au != 1 {
		goto i
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
j:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 336
	return
g:
	as = m.G1
	at = Fn272(m, as+506280, b+8)
	a = m.M
	G = at
	goto h
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if I != 2 {
		y = I
		goto k
	}
	if l2 != 0 {
		goto l
	}
	y = 2
k:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+169)) = uint8(y)
	z = y
m:
	A = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bu
	az = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if az != 2 {
		goto n
	}
	J = A + 506412
o:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn1724(m, b+8, f, aC)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bv != 1 {
		goto p
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+168, aw, H)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if ax != 0 {
		goto j
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+169)))
	z = ay
	goto m
n:
	aA = m.G1
	aB = Fn272(m, aA+506408, b+128)
	a = m.M
	J = aB
	goto o
p:
	B = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = by
	aD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if aD != 2 {
		goto q
	}
	K = B + 506300
r:
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn1724(m, b+8, f, aG)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bz != 1 {
		goto s
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
q:
	aE = m.G1
	aF = Fn272(m, aE+506296, b+128)
	a = m.M
	K = aF
	goto r
s:
	if z&255 == 2 {
		goto t
	}
	C = z
u:
	if w|v == 0 {
		goto v
	}
	if C&1 != 0 {
		goto w
	}
v:
	D = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bC
	aH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if aH != 2 {
		goto x
	}
	L = D + 506316
y:
	Fn1725(m, b+8, f, L)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 0 {
		goto z
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	C = 0
	goto u
b:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	if 0 < bo {
		goto A
	}
	Fn224(m, d)
	a = m.M
	goto a
c:
	F = Fn289(m, 4, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 52
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 50008
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj + 493680
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto b
B:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto d
	}
	o = m.G1
	aL = m.G0
	g = aL - 16
	m.G0 = g
	bH = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bH
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 15
	if aM != 2 {
		goto C
	}
	Q = o + 506332
D:
	m.G0 = g + 16
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn1726(m, b+8, d, aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		goto E
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
w:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 67
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 59928
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P + 493680
	goto a
x:
	aI = m.G1
	aJ = Fn272(m, aI+506312, b+128)
	a = m.M
	L = aJ
	goto y
d:
	h = b + 288
	aU = m.G0
	c = aU - 96
	m.G0 = c
	E = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bU
	aV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if aV != 2 {
		goto F
	}
	V = E + 502540
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn973(m, c+48, aY, W)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aZ != 1 {
		goto H
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bY
I:
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b2
	aa = 1
J:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aa)
	m.G0 = c + 96
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if a3 == 0 {
		goto K
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if d == 0 {
		goto a
	}
	goto b
C:
	aN = Fn272(m, o+506328, g)
	a = m.M
	Q = aN
	goto D
E:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn605(m, b+208, e)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if aQ != 1 {
		goto L
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
L:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if aR != 0 {
		goto M
	}
	if 1073741823 < p {
		goto c
	}
	T = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
M:
	if 1073741823 < p {
		goto e
	}
	U = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	Fn1727(m, b+248, d)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if aS != 0 {
		bQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
		bR = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
		bS = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if aT == 0 {
		goto c
	}
	goto d
F:
	aW = m.G1
	aX = Fn272(m, aW+502536, c+48)
	a = m.M
	V = aX
	goto G
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if X != 2 {
		q = X
		goto f
	}
	if l2 == 0 {
		q = 2
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, c+8, a0, W)
	a = m.M
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1 != 0 {
		goto I
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	q = a2
f:
	Y = 0
	if q&255 == 2 {
		goto N
	}
	Z = q
O:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(Z)
	aa = Y
	goto J
N:
	Z = Y
	goto O
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	r = m.G1
	a5 = m.G0
	i = a5 - 16
	m.G0 = i
	b7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = b7
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 15
	if a6 != 2 {
		goto P
	}
	ab = r + 506348
Q:
	m.G0 = i + 16
	Fn1725(m, b+128, f, ab)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a8 != 1 {
		goto R
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn985(m, b+112)
	a = m.M
	goto a
P:
	a7 = Fn272(m, r+506344, i)
	a = m.M
	ab = a7
	goto Q
R:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	s = m.G1
	a9 = m.G0
	j = a9 - 16
	m.G0 = j
	cc = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cc
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 15
	if ba != 2 {
		goto S
	}
	ad = s + 506364
T:
	m.G0 = j + 16
	Fn1725(m, b+128, f, ad)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bc != 1 {
		goto U
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn985(m, b+116)
	a = m.M
	Fn985(m, b+112)
	a = m.M
	goto a
S:
	bb = Fn272(m, s+506360, j)
	a = m.M
	ad = bb
	goto T
U:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	t = m.G1
	bd = m.G0
	k = bd - 16
	m.G0 = k
	ch = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = ch
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 15
	if be != 2 {
		goto V
	}
	af = t + 506380
W:
	m.G0 = k + 16
	Fn1725(m, b+128, f, af)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg != 1 {
		goto X
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn985(m, b+120)
	a = m.M
	Fn985(m, b+116)
	a = m.M
	Fn985(m, b+112)
	a = m.M
	goto a
V:
	bf = Fn272(m, t+506376, k)
	a = m.M
	af = bf
	goto W
X:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	u = m.G1
	bh = m.G0
	l = bh - 16
	m.G0 = l
	cm = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = cm
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 15
	if bi != 2 {
		goto Y
	}
	ah = u + 506396
Z:
	m.G0 = l + 16
	Fn1725(m, b+128, f, ah)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bk != 1 {
		goto aa
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn985(m, b+124)
	a = m.M
	Fn985(m, b+120)
	a = m.M
	Fn985(m, b+116)
	a = m.M
	Fn985(m, b+112)
	a = m.M
	goto a
Y:
	bj = Fn272(m, u+506392, l)
	a = m.M
	ah = bj
	goto Z
aa:
	if v == 0 {
		goto ab
	}
	ai = 1
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(a4)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19
	bm = Fn1054(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	goto a
ab:
	ai = base.I32_wrap_i64(w)
	goto ac
A:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, x, N, aV, aW, O, P, aX, e, y, aY, Q, z, R, aZ int32
	var c, A, S, l, a0, a1, a2, T, a3, a4, B, n, a5, U, V, a6 int32
	var C, a7, a8, a9, W, ba, X, D, bb, Y, Z, aa, ab, bc, o, d int32
	var h, bd, ac, j, be, k, ad, f, p, E, ae, F, G, af, ag, ah int32
	var ai, bf, q, aj, ak, al, bg, am, bh, H, an, bi, ao, ap, bj, r int32
	var aq, bk, bl, ar, as, bm, bn, at, I, J, bo, s, bp, au, av, aw int32
	var bq, br, ax, bs, bt, K, ay, az, aA, t, aB, g, bu, i, u, bv int32
	var aC, aD, aE, v, aF, aG, aH, aI, aJ, aK, aL, bw, bx, aM, aN, L int32
	var by, bz, bA, aO, bB, w, aP, aQ int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aR int64
	var bR, aS, aT, bS, bT, bU, bV, bW, bX, bY int64
	aU = m.G0
	b = aU - 80
	m.G0 = b
	x = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bC
	N = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if N != 2 {
		goto j
	}
	O = x + 504780
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1092(m, b+16, P, O)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aX != 1 {
		goto l
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
j:
	aV = m.G1
	aW = Fn272(m, aV+504776, b+56)
	a = m.M
	O = aW
	goto k
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		goto d
	}
	aY = m.G2
	Q = N
	z = 0
	R = 0
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aZ+z<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		l = A
		goto n
	}
	S = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	l = S
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+87)))
	if a1&32 != 0 {
		goto o
	}
	a2 = m.G14
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		B = l
		goto p
	}
	a3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	B = a4
p:
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
q:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto r
	}
	a5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a6 + 526564
b:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bt
s:
	if 1073741823 < K {
		goto c
	}
	ay = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	L = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bU
	by = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if by != 2 {
		goto t
	}
	aO = L + 504796
u:
	Fn1114(m, b+16, P, aO)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bB == 0 {
		goto v
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
w:
	bw = m.G1
	bx = m.G1
	Fn217(m, bx+69374, 41, bw+497560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + -1
	if aF != 1 {
		goto z
	}
	Fn501(m, d)
	a = m.M
z:
	if g == -1 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aG + -1
	if aG != 1 {
		goto f
	}
	m.Env.Free(m, g)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + -1
	if aH != 1 {
		goto A
	}
	Fn502(m, v)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(y) < uint32(aK) {
		goto B
	}
	aL = aK
C:
	if uint32(aB) < uint32(aL) {
		Q = g
		z = aB
		R = v
		goto m
	}
	goto d
D:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = z + 1
	g = *(*int32)(unsafe.Add(a, uint32(t)))
E:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = bu
F:
	if i == -1 {
		goto E
	}
	if i < 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bv = base.B2i32(u == i)
	if u == i {
		goto G
	}
	aC = u
H:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	if bv == 0 {
		i = u
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + 1
	if -1 < aE {
		goto y
	}
	goto D
I:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2748(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2748(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2748(m, 20, 4)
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
o:
	if 1073741823 < l {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
M:
	C = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bH
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if a7 != 2 {
		goto N
	}
	W = C + 504812
O:
	Fn1093(m, b+16, c, W)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ba != 1 {
		goto P
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto c
	}
	D = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		K = D
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
N:
	a8 = m.G1
	a9 = Fn272(m, a8+504808, b+56)
	a = m.M
	W = a9
	goto O
P:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	Fn1428(m, b+16, b+12, l2, l3)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bc != 1 {
		goto Q
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if Z == 0 {
		goto b
	}
	m.Env.Free(m, Y)
	a = m.M
	goto b
Q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = m.Env.Malloc(m, int32(20))
	a = m.M
	if d == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn1123(m, b+16, l3, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = m.Env.Malloc(m, int32(16))
	a = m.M
	if j == 0 {
		goto K
	}
	be = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	k = m.Env.Malloc(m, int32(28))
	a = m.M
	if k == 0 {
		goto J
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = p & ac
	bQ = *(*int64)(unsafe.Add(a, uint32(f+E)))
	aR = bQ & -9187201950435737472
	if aR != 0 {
		aT = aR
		af = E
		goto S
	}
	ae = E
	F = 8
T:
	G = (ae + F) & p
	bR = *(*int64)(unsafe.Add(a, uint32(f+G)))
	aS = bR & -9187201950435737472
	if aS == 0 {
		ae = G
		F = F + 8
		goto T
	}
	aT = aS
	af = G
S:
	ag = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aT)))>>3) + af) & p
	ah = int32(*(*int8)(unsafe.Add(a, uint32(f+ag))))
	if ah < 0 {
		q = ag
		aj = ah
		goto U
	}
	bS = *(*int64)(unsafe.Add(a, uint32(f)))
	ai = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bS&-9187201950435737472))) >> 3)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f+ai))))
	q = ai
	aj = bf
U:
	ak = int32(uint32(ac) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(ak)
	al = -8
	*(*uint8)(unsafe.Add(a, uint32(f+(q+al)&p+8))) = uint8(ak)
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bg - aj&am
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bh + am
	H = f + (0-q)*12
	*(*int32)(unsafe.Add(a, uint32(H+-4))) = k
	an = H + al
	*(*int32)(unsafe.Add(a, uint32(an))) = j
	*(*int32)(unsafe.Add(a, uint32(H+-12))) = bd
	t = an
	goto h
R:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = bi + -8
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+12)))
	if bj != 3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	J = o
W:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aY+133)<<32 | base.I64_extend_i32_u(b+68)
	bo = m.G1
	Fn214(m, b+16, bo+30134, b+56)
	a = m.M
	s = m.Env.Malloc(m, int32(12))
	a = m.M
	if s == 0 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bp
	bT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = bT
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = au + -1
	if au != 1 {
		goto X
	}
	Fn1374(m, b+72)
	a = m.M
X:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto Y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn501(m, bq)
	a = m.M
Y:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q & -256
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bs + 493616
	goto b
V:
	r = ap + 8
	aq = b + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	switch bk + -2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(bl)
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = as
	if ar == as {
		goto ab
	}
	bm = 3
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
aa:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if I == 0 {
		t = ao
		goto h
	}
	J = I
	goto W
Z:
	at = m.G1
	Fn217(m, at+204526, 113, at+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bn = m.G1
	Fn247(m, bn+494736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aC = i + 1
	goto H
B:
	aL = y
	goto C
t:
	bz = m.G1
	bA = Fn272(m, bz+504792, b+56)
	a = m.M
	aO = bA
	goto u
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	Fn1428(m, l0, b+72, l2, l3)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
}
func Fn1683(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, f, p, g, h, i, e, q, r, s, t, d, u, c int32
	var v, j, w, x, y, z, A, B, C, k, l int32
	var D int64
	n = m.G0
	b = n - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if o == 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = m.G1
	g = p + 225600
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = g
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	s = m.G1
	if (q^11822|(r^46))&65535 != 0 {
		goto b
	}
	k = s + 66896
	l = 9
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 16
	return
a:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = C
	l = B
	goto e
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if t == 3 {
		goto a
	}
	d = l1 + 20
	u = m.G0
	c = u - 32
	m.G0 = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch v + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(w)
	x = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(x+8)<<32 | base.I64_extend_i32_u(b+8)
	y = m.G1
	Fn214(m, c+12, y+30457, c+24)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	D = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	A = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(A)
g:
	m.G0 = c + 32
	goto a
c:
	Fn1429(m, b, f+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if h != 3 {
		goto b
	}
	e = i
	goto d
f:
	j = m.G1
	Fn217(m, j+204526, 113, j+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1684(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, f, p, g, h, i, e, q, r, s, t, d, u, c int32
	var v, j, w, x, y, z, A, B, C, k, l int32
	var D int64
	n = m.G0
	b = n - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if o == 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = m.G1
	g = p + 225600
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = g
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	s = m.G1
	if (q^11822|(r^46))&65535 != 0 {
		goto b
	}
	k = s + 66905
	l = 10
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 16
	return
a:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = C
	l = B
	goto e
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if t == 3 {
		goto a
	}
	d = l1 + 20
	u = m.G0
	c = u - 32
	m.G0 = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch v + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(w)
	x = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(x+8)<<32 | base.I64_extend_i32_u(b+8)
	y = m.G1
	Fn214(m, c+12, y+30572, c+24)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	D = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	A = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(A)
g:
	m.G0 = c + 32
	goto a
c:
	Fn1429(m, b, f+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if h != 3 {
		goto b
	}
	e = i
	goto d
f:
	j = m.G1
	Fn217(m, j+204526, 113, j+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, d, y, n, b, z, e, A, h, o, k, B, p, C, q, r int32
	var c, D, l, s, E, F, G, H, t, I, J, K, i, j, u, v int32
	var w, f, g, L, N int32
	x = m.G0
	d = x - 32
	m.G0 = d
	y = m.G1
	n = 3
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != -1 {
		goto d
	}
	f = y + 40340
	g = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = d + 32
	return
e:
	L = m.G1
	N = m.G1
	Fn217(m, N+69374, 41, L+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	e = z
f:
	A = m.G1
	if e != 0 {
		goto g
	}
	f = A + 40340
	g = n
	goto a
h:
	k = 3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if B == k {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p + -1
	C = m.G1
	q = C + 40340
	if p == 1 {
		v = q
		w = k
		goto b
	}
	f = q
	g = k
	goto a
g:
	if e <= -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == e {
		goto j
	}
	o = h
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if h != e {
		e = h
		goto f
	}
	goto h
j:
	o = e + 1
	goto k
b:
	Fn1378(m, b)
	a = m.M
	f = v
	g = w
	goto a
i:
	r = 3
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if D == r {
		goto l
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l != 0 {
		goto m
	}
	s = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(s)
	E = m.G1
	if l == 0 {
		goto o
	}
	i = E + 40340
	j = r
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u + -1
	if u != 1 {
		f = i
		g = j
		goto a
	}
	v = i
	w = j
	goto b
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if H == 3 {
		goto p
	}
	t = 8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 31
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 12
	Fn1688(m, c+20, d+24)
	a = m.M
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = K
	j = J
	goto c
l:
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = G
	j = F
	goto c
m:
	s = l
	goto n
}
func Fn1688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, i, p, f, j, k, g, l, q, c, r, e, h, s, t int32
	var u, n, v, b, w int32
	o = m.G0
	d = o - 16
	m.G0 = d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(i) < 2 {
		goto c
	}
	switch i + -2 {
	default:
	case 1:
		goto a
	}
	n = m.G1
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 204526
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = m.G1
	u = m.G1
	Fn296(m, u+76355, 43, t+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return
c:
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if j == k {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = 8
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn1429(m, d+l, q+l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto f
	}
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	s = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = m.Env.Malloc(m, c)
	a = m.M
	if e == 0 {
		goto d
	}
	if c == 0 {
		h = e
		goto b
	}
	base.MemoryCopy(m, e, r, c)
	h = e
	goto b
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, aN, aO, i, aP, aQ, aR, j, u, c, v, aS, aT, aU int32
	var p, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, q, aV, aW, aX, aY, aZ, ak, al int32
	var g, a0, r, am, a1, an, d, a2, a3, h, s, ao, a4, a5, a6, ap int32
	var aq, a7, ar, a8, as, a9, ba, bb, k, bc, bd, be, bf, bg, at, bh int32
	var au, bi, l, bj, bk, bl, av, aw, e, ax, ay, n, f, az, aA, o int32
	var bm, bn, bo, bp, bq, br, bs, bt, t, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, aB, aC, aD, aE, aF, bH, aG, aH, aI, aJ int64
	var aK int64
	var bI float64
	aL = m.G0
	b = aL - 176
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = m.G18
	if aM == aN {
		goto h
	}
	aO = m.G18
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i {
		goto e
	}
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(aP))) = i + 1
	if i == 1073741823 {
		goto e
	}
	aQ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i
	if i != 0 {
		goto e
	}
	aR = m.G18
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
e:
	if l2 != 0 {
		goto f
	}
	j = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn1798(m, b, l1, b+120)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v == -1 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
	br = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
c:
	m.G0 = b + 176
	return
f:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < az {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = az + 1
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	aA = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	bH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bH
	o = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
i:
	if c == 0 {
		goto l
	}
	switch u + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
a:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ax {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + 1
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	ay = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bG
	n = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
h:
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aU = m.G19
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(base.B2i32(l1 == aU))
	goto c
t:
	bI = *(*float64)(unsafe.Add(a, uint32(b)+8))
	Fn1799(m, b+120, l1, bI)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bd != -1 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bg = Fn1800(m, b+128)
	a = m.M
	at = bg & 255
	if at == 2 {
		goto v
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bh)
	av = -1
	aw = at
w:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	Fn1801(m, bf, be)
	a = m.M
	Fn633(m, b)
	a = m.M
	goto c
g:
	as = b + 40
	a9 = m.G1
	Fn1267(m, as, a9+41168, l1)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	k = as | 5
	by = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = bB
	bc = *(*int32)(unsafe.Add(a, uint32(k)+31))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bc
	goto c
x:
	if 1 < uint64(t) {
		goto g
	}
	switch base.I32_wrap_i64(t) {
	default:
		ar = 0
	case 1:
		goto y
	}
z:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
A:
	r = b + 128
	am = 0
	a1 = m.G0
	an = 48
	d = a1 - an
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(am)
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a2)
	Fn3039(m, d+36, d+47)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = bx
	m.G0 = d + an
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+152))
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if s == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao == 0 {
		goto C
	}
	m.T0[ao].(func(*base.Module, int32))(m, s)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a4 == 0 {
		goto d
	}
	m.Env.Free(m, s)
	a = m.M
d:
	Fn353(m, b, l1)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a7 == 0 {
		goto t
	}
	Fn633(m, b)
	a = m.M
	goto f
b:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
D:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ak+-65)&255) < 26 {
		goto E
	}
	al = 0
F:
	if (al|ak)&255 != 111 {
		goto a
	}
	g = z
	goto b
l:
	t = m.Env.PyLong_AsLongLong(m, l1)
	a = m.M
	if t != -1 {
		goto x
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto g
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	if aX == 2 {
		goto G
	}
	Fn187(m, b+175)
	a = m.M
G:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	if aW != aZ {
		goto A
	}
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((ac+-65)&255) < 26 {
		goto H
	}
	ad = 0
I:
	if (ad|ac)&255 != 116 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ae+-65)&255) < 26 {
		goto J
	}
	af = 0
K:
	if (af|ae)&255 != 114 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((ag+-65)&255) < 26 {
		goto L
	}
	ah = 0
M:
	if (ah|ag)&255 != 117 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((ai+-65)&255) < 26 {
		goto N
	}
	aj = 0
O:
	if (aj|ai)&255 != 101 {
		goto a
	}
	g = 1
	goto b
P:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((Y+-65)&255) < 26 {
		goto Q
	}
	Z = 0
R:
	if (Z|Y)&255 != 101 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((aa+-65)&255) < 26 {
		goto S
	}
	ab = 0
T:
	if (ab|aa)&255 != 115 {
		goto a
	}
	g = 1
	goto b
U:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((W+-65)&255) < 26 {
		goto V
	}
	X = 0
W:
	if (X|W)&255 != 110 {
		goto a
	}
	g = 1
	goto b
X:
	V = 1
	if p == 49 {
		g = V
		goto b
	}
	switch y + -116 {
	case 0, 5:
		g = V
		goto b
	default:
		goto a
	}
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((J+-65)&255) < 26 {
		goto Y
	}
	K = 0
Z:
	if (K|J)&255 != 102 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((L+-65)&255) < 26 {
		goto aa
	}
	N = 0
ab:
	if (N|L)&255 != 97 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((O+-65)&255) < 26 {
		goto ac
	}
	P = 0
ad:
	if (P|O)&255 != 108 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((Q+-65)&255) < 26 {
		goto ae
	}
	R = 0
af:
	if (R|Q)&255 != 115 {
		goto a
	}
	S = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((T+-65)&255) < 26 {
		goto ag
	}
	U = S
ah:
	if (U|T)&255 != 101 {
		goto a
	}
	g = S
	goto b
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((C+-65)&255) < 26 {
		goto ai
	}
	D = 0
aj:
	switch (D|C)&255 + -111 {
	case 0:
		goto ak
	default:
		goto a
	case 10:
		goto P
	}
n:
	z = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((A+-65)&255) < 26 {
		goto al
	}
	B = z
am:
	switch (B|A)&255 + -110 {
	case 0:
		goto D
	case 1:
		goto U
	default:
		goto a
	}
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 48 {
		g = 0
		goto b
	}
	w = 0
	if uint32((p+-65)&255) < 26 {
		goto an
	}
	x = w
ao:
	y = x | p
	switch y + -102 {
	case 0, 8:
		g = w
		goto b
	default:
		goto X
	}
an:
	x = 32
	goto ao
al:
	B = 32
	goto am
ak:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((E+-65)&255) < 26 {
		goto ap
	}
	F = 0
aq:
	if (F|E)&255 != 102 {
		goto a
	}
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((H+-65)&255) < 26 {
		goto ar
	}
	I = G
as:
	if (I|H)&255 == 102 {
		g = G
		goto b
	}
	goto a
ai:
	D = 32
	goto aj
ap:
	F = 32
	goto aq
ar:
	I = 32
	goto as
Y:
	K = 32
	goto Z
aa:
	N = 32
	goto ab
ac:
	P = 32
	goto ad
ae:
	R = 32
	goto af
ag:
	U = 32
	goto ah
V:
	X = 32
	goto W
Q:
	Z = 32
	goto R
S:
	ab = 32
	goto T
H:
	ad = 32
	goto I
J:
	af = 32
	goto K
L:
	ah = 32
	goto M
N:
	aj = 32
	goto O
E:
	al = 32
	goto F
B:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[10])))
	if !(0 < a6) {
		Fn224(m, h)
		a = m.M
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
y:
	ar = 1
	goto z
u:
	Fn1802(m, b+120)
	a = m.M
	Fn633(m, b)
	a = m.M
	goto f
v:
	au = b + 80
	bi = m.G1
	Fn1267(m, au, bi+41168, l1)
	a = m.M
	l = au | 5
	bC = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = bF
	bj = *(*int32)(unsafe.Add(a, uint32(l)+31))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	av = bl
	aw = bk
	goto w
r:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, as, at, C, D, E, au, l, av, h, aw, ax, ay int32
	var az, aA, n, aB, i, aC, aD, aE, o, aF, aG, aH, aI, aJ, F, G int32
	var H, aK, aL, aM, aN, aO, aP, p, I, aQ, J, c, aR, q, f, x int32
	var K, aS, aT, aU, L, N, aV, aW, g, y, O, aX, e, P, Q, aY int32
	var R, S, T, aZ, a0, a1, U, V, r, W, s, X, Y, Z, z, a2 int32
	var t, A, B, aa, a3, ab, a4, a5, a6, a7, d, ac, ad, j int32
	var a8, k, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, ae, bl int64
	var bm, af, u, ag, ah, bn, bo, bp, ai, aj, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ak int64
	var al, am, an, ao int64
	var v, w, bL float64
	ap = m.G0
	b = ap - 192
	m.G0 = b
	Fn385(m, b+136, l1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aq != 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+153)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(at)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	D = 2
	if C == D {
		goto n
	}
	E = 1
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(E)
b:
	m.G0 = b + 192
	return
m:
	Fn538(m, b+136)
	a = m.M
	if l2 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if l&268435456 != 0 {
		goto p
	}
	av = m.G6
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= h {
		n = l
		goto e
	}
	aw = m.G6
	*(*int32)(unsafe.Add(a, uint32(aw))) = h + 1
	if h == 1073741823 {
		n = l
		goto e
	}
	ax = m.G6
	*(*int32)(unsafe.Add(a, uint32(ax))) = h
	if h != 0 {
		n = l
		goto e
	}
	ay = m.G6
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	n = aA
e:
	if n&134217728 != 0 {
		goto q
	}
	aB = m.G25
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= i {
		goto f
	}
	aC = m.G25
	*(*int32)(unsafe.Add(a, uint32(aC))) = i + 1
	if i == 1073741823 {
		goto f
	}
	aD = m.G25
	*(*int32)(unsafe.Add(a, uint32(aD))) = i
	if i != 0 {
		goto f
	}
	aE = m.G25
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
f:
	k = m.Env.PyLong_AsLongLong(m, l1)
	a = m.M
	if k != -1 {
		goto i
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto i
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	if aH == 2 {
		goto r
	}
	Fn187(m, b+191)
	a = m.M
r:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	if aG != aJ {
		goto s
	}
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = D
	goto o
a:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	bK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bK
	j = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
g:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bJ
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 == -1 {
		goto g
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto b
j:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bC
	Fn633(m, b+96)
	a = m.M
	goto g
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_ne(v, v) != 0 {
		goto x
	}
	w = base.F64_abs(v)
	r = base.I32_trunc_sat_f64_u(base.F64_div(w, float64(86400)))
	bq = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(w), int64(86400))
	W = base.I32_wrap_i64(bq)
	bL = m.Env.Round(m, base.F64_mul(base.F64_sub(w, base.F64_trunc(w)), float64(1e+06)))
	a = m.M
	s = base.I32_trunc_sat_f64_u(bL)
	if uint32(s) < 1000000 {
		t = r
		A = s
		B = W
		goto h
	}
	X = 1000000
	Y = base.I32_div_u_s(s, X)
	Z = s - Y*X
	z = Y + W
	if uint32(z) < 86400 {
		t = r
		A = Z
		B = z
		goto h
	}
	if r != -1 {
		goto y
	}
	aa = 34
z:
	Fn1774(m, b+96, l1, aa)
	a = m.M
A:
	br = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == -1 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a4
	bt = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	Fn633(m, b+40)
	a = m.M
	goto b
B:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	if 0 < a1 {
		goto C
	}
	Fn224(m, g)
	a = m.M
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	af = k >> 63
	u = k ^ af - af
	if 371085174374399 < uint64(u) {
		goto D
	}
	if 86399999999999 < uint64(u) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(base.B2i32(-1 < k))
	ag = 86400
	ah = base.I64_div_u_s(u, ag)
	bn = u - ah*ag
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = base.I32_wrap_i64(ah) & 2147483647
	goto j
s:
	p = b + 144
	I = 0
	aQ = m.G0
	J = 48
	c = aQ - J
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(I)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aR)
	Fn3039(m, c+36, c+47)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = bj
	m.G0 = c + J
	q = b + 144
	bk = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	ae = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	bl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	if base.I32_wrap_i64(ae) == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K == 0 {
		goto G
	}
	m.T0[K].(func(*base.Module, int32))(m, x)
	a = m.M
G:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aS == 0 {
		goto c
	}
	m.Env.Free(m, x)
	a = m.M
c:
	Fn353(m, b+40, l1)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O == 0 {
		goto H
	}
	m.T0[O].(func(*base.Module, int32))(m, y)
	a = m.M
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aX == 0 {
		goto a
	}
	m.Env.Free(m, y)
	a = m.M
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1773(m, b+136, l1+16, aN, l3)
	a = m.M
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if aO != 2 {
		goto I
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	Fn1774(m, b, l1, aP)
	a = m.M
	goto d
p:
	Fn1265(m, b+136, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H != -1 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+172))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
		a9 = *(*int64)(unsafe.Add(a, uint32(b)+164))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(b)+156))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(b)+148))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bb
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
		goto b
	}
	Fn1773(m, b+136, G, F, l3)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if aL == 2 {
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
		Fn1774(m, b, l1, aM)
		a = m.M
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto d
I:
	be = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto d
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[10])))
	if !(0 < aU) {
		Fn224(m, f)
		a = m.M
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
l:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bp
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ
	ai = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto b
E:
	Fn1774(m, b+136, l1, 36)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if S == -1 {
		goto j
	}
	T = S
	goto l
D:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + 1
J:
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 41
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aY + 62040
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	T = 0
	goto l
C:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
k:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bA
	Fn633(m, b+40)
	a = m.M
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	a5 = base.F64_ge(v, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	bx = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	goto k
x:
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 24
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -2147483566
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3 + 41362
	Fn1267(m, b+96, b+136, l1)
	a = m.M
	goto A
h:
	if uint32(t) <= 999999999 {
		goto K
	}
	aa = 36
	goto z
y:
	a2 = base.I32_rem_u_s(z, int32(86400))
	t = r + 1
	A = Z
	B = a2
	goto h
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, c, ay, az, aA, aB, aC, aD, t, n, aE, aF, aG, u, o int32
	var v, w, aH, p, aI, aJ, aK, K, aL, k, x, aM, q, aN, aO, aP int32
	var aQ, y, aR, aS, aT, l, B, L, aU, N, aV, O, aW, P, Q, R int32
	var aX, aY, e, S, T, r, aZ, a0, U, V, a1, z, a2, d, W, a3 int32
	var a4, a5, C, X, D, A, a6, Y, Z, aa, a7, ab, ac, a8, a9, j int32
	var ad, ae, ba, bb, bc, bd, E, F, be, g, af, bf, G, H, bg, h int32
	var ag, bh, I, J, bi, i, ah, bj, bk, bl, bm, f, ai, aj, s int32
	var bn, bo, bp, bq, ak, al, am, an, ao, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, ap, bM int64
	var bN, bO, bP, aq, bQ, bR, bS, bT, ar, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, as, at, au, av, aw int64
	var b2 float64
	ax = m.G0
	b = ax - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn450(m, b+88)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if az == 1 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if ay == aB {
		goto l
	}
	Fn450(m, b+88)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 1 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	t = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = n + 1
	if n == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	aE = Fn338(m, c)
	a = m.M
	if aE != 0 {
		goto n
	}
	Fn450(m, b+88)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == 1 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	u = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if l2 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if w&268435456 != 0 {
		goto p
	}
	aH = m.G6
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= p {
		k = v
		x = w
		goto g
	}
	aI = m.G6
	*(*int32)(unsafe.Add(a, uint32(aI))) = p + 1
	if p == 1073741823 {
		k = v
		x = w
		goto g
	}
	aJ = m.G6
	*(*int32)(unsafe.Add(a, uint32(aJ))) = p
	if p != 0 {
		k = v
		x = w
		goto g
	}
	aK = m.G6
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(K)+84))
	k = K
	x = aL
g:
	if x&134217728 != 0 {
		goto q
	}
	aM = m.G25
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741824 <= q {
		y = k
		goto h
	}
	aN = m.G25
	*(*int32)(unsafe.Add(a, uint32(aN))) = q + 1
	if q == 1073741823 {
		y = k
		goto h
	}
	aO = m.G25
	*(*int32)(unsafe.Add(a, uint32(aO))) = q
	if q != 0 {
		y = k
		goto h
	}
	aP = m.G25
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = aQ
h:
	aR = m.G18
	if y == aR {
		goto r
	}
	Fn1779(m, b+88, c)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aT == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == 0 {
		goto u
	}
	m.T0[L].(func(*base.Module, int32))(m, B)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aU == 0 {
		goto a
	}
	m.Env.Free(m, B)
	a = m.M
a:
	Fn353(m, b+88, c)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 == 0 {
		goto v
	}
	Fn633(m, b+88)
	a = m.M
	z = b + 140
	a2 = m.G0
	d = a2 - 80
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = Fn339(m, W)
	a = m.M
	if a3 != 0 {
		goto w
	}
	Fn450(m, d+8)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 1 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
y:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(z))) = W
z:
	m.G0 = d + 80
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
C:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b1
	s = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 160
	return
i:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bl
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b0
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
j:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto b
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bk == -1 {
		goto i
	}
	goto j
D:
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
o:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	I = m.G1
	J = 8
	bi = m.G0
	i = bi - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 206064
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I + 525636
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + J
	ah = m.G2
	ar = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(ah+28)<<(uint(ar)%64) | base.I64_extend_i32_u(i+J)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(ah+J)<<(uint(ar)%64) | base.I64_extend_i32_u(i)
	bj = m.G1
	Fn217(m, bj+3518, i+16, I+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	G = m.G1
	H = 8
	bg = m.G0
	h = bg - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 206064
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G + 525636
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + H
	ag = m.G2
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(ag+28)<<(uint(aq)%64) | base.I64_extend_i32_u(h+H)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(ag+H)<<(uint(aq)%64) | base.I64_extend_i32_u(h)
	bh = m.G1
	Fn217(m, bh+3518, h+16, G+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	E = m.G1
	F = 8
	be = m.G0
	g = be - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 206064
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + 525636
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + F
	af = m.G2
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(af+28)<<(uint(ap)%64) | base.I64_extend_i32_u(g+F)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(af+F)<<(uint(ap)%64) | base.I64_extend_i32_u(g)
	bf = m.G1
	Fn217(m, bf+3518, g+16, E+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1783(m, b+48, A)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bb != 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	by = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bF
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bc
	goto b
v:
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	Fn1782(m, b+8, c, b2, l4)
	a = m.M
	Fn633(m, b+88)
	a = m.M
	goto c
s:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aa = 0
	Fn1781(m, b+140, bv, aa, l4, 1, aa)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a7 != 2 {
		goto G
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	ac = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ac+597872+ab<<2)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(ac+490356)))))
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
H:
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	goto c
t:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[10])))
	if 0 < a0 {
		goto I
	}
	Fn224(m, l)
	a = m.M
	goto a
r:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	T = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	bq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bq
	r = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	goto j
q:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn1780(m, b+8, c, c+16, aY, l3, l4)
	a = m.M
	goto c
p:
	Fn1265(m, b+88, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == -1 {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX
	bn = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
L:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
M:
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
K:
	Fn1780(m, b+8, c, Q, P, l3, l4)
	a = m.M
	goto c
I:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
x:
	br = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bu
	D = m.G1
	Fn223(m, D+206064, 33, d+48, D+525636, D+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l1
	goto z
G:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	bw = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto c
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd
	bG = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bH
	goto i
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bs, G, K, Q, c, F, al, am, T, an, ao, H, f, bt, L, ap int32
	var U, V, aq, ar, as, at, W, X, au, av, aw, Y, ax, Z, aa, ay int32
	var az, bu, R, aA, ab, aB, aC, aD, aE, ac, aF, b, aG, ad, ae, aH int32
	var af, aI, aJ, aK, aL, aM, g, ag, bv, aN, I, ah, N, aO, ai, aj int32
	var aP, aQ, bw, O, aR, bx, aS, J, aT, aU, aV, aW, P, aX, by, l int32
	var bz int32
	var h, aY, aZ, a0, a1, a2, a3, a4, a5, bA, bB, ak, bC, a6, a7, S int64
	var bD, i, n, o, p, q, r, s, t, u, d, v, bE, a8, bF, a9 int64
	var ba, bG, bH, bI, bb, bc, bd, be, bf, bg, bh, bJ, j, bi, bj, bk int64
	var bl, bm, bn, bo, bK, bL, k, w, x, y, z, A, B, C, D, e int64
	var E, bM, bp, bN, bq, br, bO, bP, bQ, bR, bS, bT, bU int64
	bs = m.G0
	G = bs - 16
	m.G0 = G
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = K + 1
	if Q == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = c + 1
	al = int32(uint32(F) >> 3)
	am = al * 7
	if uint32(c) < 8 {
		goto e
	}
	T = am
f:
	if uint32(Q) <= uint32(int32(uint32(T)>>1)) {
		goto g
	}
	an = T + 1
	if uint32(an) < uint32(Q) {
		goto h
	}
	ao = an
i:
	Fn293(m, G, 16, ao)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f == 0 {
		P = H
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto j
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	aY = 56
	aZ = 65280
	a0 = 40
	a1 = 16711680
	a2 = 24
	a3 = 4278190080
	a4 = 8
	a5 = -1
	bA = *(*int64)(unsafe.Add(a, uint32(L)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = K
	U = 0
	V = L
	ak = (bA ^ a5) & -9187201950435737472
k:
	if ak != 0 {
		X = U
		au = V
		S = ak
		goto l
	}
	aq = U
	ar = V
m:
	as = 8
	at = aq + as
	W = ar + as
	bC = *(*int64)(unsafe.Add(a, uint32(W)))
	a6 = -9187201950435737472
	a7 = bC & a6
	if a7 == a6 {
		aq = at
		ar = W
		goto m
	}
	X = at
	au = W
	S = a7 ^ -9187201950435737472
l:
	av = int32(uint32(base.I32_wrap_i64(base.I64_ctz(S)))>>3) + X
	bD = *(*int64)(unsafe.Add(a, uint32(L-av<<4+-16)))
	i = bB ^ bD
	n = 56
	o = 65280
	p = 40
	q = 16711680
	r = 24
	s = 4278190080
	t = 8
	u = (i<<(uint(n)%64) | i&o<<(uint(p)%64) | (i&q<<(uint(r)%64) | i&s<<(uint(t)%64)) | (int64(uint64(i)>>(uint(t)%64))&s | int64(uint64(i)>>(uint(r)%64))&q | (int64(uint64(i)>>(uint(p)%64))&o | int64(uint64(i)>>(uint(n)%64))))) * -6364136223846793006
	d = u<<(uint(n)%64) | u&o<<(uint(p)%64) | (u&q<<(uint(r)%64) | u&s<<(uint(t)%64)) | (int64(uint64(u)>>(uint(t)%64))&s | int64(uint64(u)>>(uint(r)%64))&q | (int64(uint64(u)>>(uint(p)%64))&o | int64(uint64(u)>>(uint(n)%64)))) ^ i*3278503208170049880
	v = (d<<(uint(n)%64) | d&o<<(uint(p)%64) | (d&q<<(uint(r)%64) | d&s<<(uint(t)%64)) | (int64(uint64(d)>>(uint(t)%64))&s | int64(uint64(d)>>(uint(r)%64))&q | (int64(uint64(d)>>(uint(p)%64))&o | int64(uint64(d)>>(uint(n)%64))))) * (h ^ a5)
	aw = base.I32_wrap_i64(base.I64_rotl(v<<(uint(n)%64)|v&o<<(uint(p)%64)|(v&q<<(uint(r)%64)|v&s<<(uint(t)%64))|(int64(uint64(v)>>(uint(t)%64))&s|int64(uint64(v)>>(uint(r)%64))&q|(int64(uint64(v)>>(uint(p)%64))&o|int64(uint64(v)>>(uint(n)%64))))^d*(h<<(uint(aY)%64)|h&aZ<<(uint(a0)%64)|(h&a1<<(uint(a2)%64)|h&a3<<(uint(a4)%64))|(int64(uint64(h)>>(uint(a4)%64))&a3|int64(uint64(h)>>(uint(a2)%64))&a1|(int64(uint64(h)>>(uint(a0)%64))&aZ|int64(uint64(h)>>(uint(aY)%64))))), d))
	Y = H & aw
	bE = *(*int64)(unsafe.Add(a, uint32(f+Y)))
	a8 = bE & -9187201950435737472
	if a8 != 0 {
		ba = a8
		ay = Y
		goto n
	}
	ax = Y
	Z = 8
o:
	aa = (ax + Z) & H
	bF = *(*int64)(unsafe.Add(a, uint32(f+aa)))
	a9 = bF & -9187201950435737472
	if a9 == 0 {
		ax = aa
		Z = Z + 8
		goto o
	}
	ba = a9
	ay = aa
n:
	az = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ba)))>>3) + ay) & H
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f+az))))
	if bu < 0 {
		R = az
		goto p
	}
	bG = *(*int64)(unsafe.Add(a, uint32(f)))
	R = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG&-9187201950435737472))) >> 3)
p:
	aA = int32(uint32(aw) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+R))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(f+(R+-8)&H+8))) = uint8(aA)
	ab = -1
	aB = 4
	aC = f + (R^ab)<<(uint(aB)%32)
	aD = L + (av^ab)<<(uint(aB)%32)
	bH = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bI
	aE = ap + ab
	if aE != 0 {
		ap = aE
		U = X
		V = au
		ak = (S + -1) & S
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt - K
	ac = -1
	if c == 0 {
		P = ac
		goto a
	}
	aF = (c<<4 + 23) & -16
	if c+aF == -9 {
		P = ac
		goto a
	}
	m.Env.Free(m, L-aF)
	a = m.M
	P = ac
a:
	m.G0 = G + 16
	return P
d:
	aX = m.G1
	by = m.G0
	l = by - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aX + 86859
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aX + 523016
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if F != 0 {
		goto q
	}
	aW = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW - K
	P = -1
	goto a
e:
	T = c
	goto f
h:
	ao = Q
	goto i
q:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 0
	ad = al + base.B2i32(F&7 != aG)
	if ad == 1 {
		aL = aG
		goto s
	}
	ae = 0
	aH = ad & 1073741822
t:
	af = b + ae
	bb = *(*int64)(unsafe.Add(a, uint32(af)))
	bc = -1
	bd = 7
	be = 72340172838076673
	bf = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(af))) = int64(uint64(bb^bc)>>(uint(bd)%64))&be + (bb | bf)
	aI = af + 8
	bg = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = int64(uint64(bg^bc)>>(uint(bd)%64))&be + (bg | bf)
	aJ = ae + 16
	aK = aH + -2
	if aK != 0 {
		ae = aJ
		aH = aK
		goto t
	}
	if ad&1 == 0 {
		goto u
	}
	aL = aJ
s:
	aM = b + aL
	bh = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = int64(uint64(bh^-1)>>7)&72340172838076673 + (bh | 9187201950435737471)
u:
	if uint32(F) < 8 {
		goto v
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+F))) = bJ
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	bi = 56
	bj = 65280
	bk = 40
	bl = 16711680
	bm = 24
	bn = 4278190080
	bo = 8
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = 0
w:
	ag = b + g
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bv != 128 {
		goto c
	}
	aN = 4
	I = b + (g^-1)<<(uint(aN)%32)
x:
	bL = *(*int64)(unsafe.Add(a, uint32(b-g<<(uint(aN)%32)+-16)))
	k = bK ^ bL
	w = 56
	x = 65280
	y = 40
	z = 16711680
	A = 24
	B = 4278190080
	C = 8
	D = (k<<(uint(w)%64) | k&x<<(uint(y)%64) | (k&z<<(uint(A)%64) | k&B<<(uint(C)%64)) | (int64(uint64(k)>>(uint(C)%64))&B | int64(uint64(k)>>(uint(A)%64))&z | (int64(uint64(k)>>(uint(y)%64))&x | int64(uint64(k)>>(uint(w)%64))))) * -6364136223846793006
	e = D<<(uint(w)%64) | D&x<<(uint(y)%64) | (D&z<<(uint(A)%64) | D&B<<(uint(C)%64)) | (int64(uint64(D)>>(uint(C)%64))&B | int64(uint64(D)>>(uint(A)%64))&z | (int64(uint64(D)>>(uint(y)%64))&x | int64(uint64(D)>>(uint(w)%64)))) ^ k*3278503208170049880
	E = (e<<(uint(w)%64) | e&x<<(uint(y)%64) | (e&z<<(uint(A)%64) | e&B<<(uint(C)%64)) | (int64(uint64(e)>>(uint(C)%64))&B | int64(uint64(e)>>(uint(A)%64))&z | (int64(uint64(e)>>(uint(y)%64))&x | int64(uint64(e)>>(uint(w)%64))))) * (j ^ -1)
	ah = base.I32_wrap_i64(base.I64_rotl(E<<(uint(w)%64)|E&x<<(uint(y)%64)|(E&z<<(uint(A)%64)|E&B<<(uint(C)%64))|(int64(uint64(E)>>(uint(C)%64))&B|int64(uint64(E)>>(uint(A)%64))&z|(int64(uint64(E)>>(uint(y)%64))&x|int64(uint64(E)>>(uint(w)%64))))^e*(j<<(uint(bi)%64)|j&bj<<(uint(bk)%64)|(j&bl<<(uint(bm)%64)|j&bn<<(uint(bo)%64))|(int64(uint64(j)>>(uint(bo)%64))&bn|int64(uint64(j)>>(uint(bm)%64))&bl|(int64(uint64(j)>>(uint(bk)%64))&bj|int64(uint64(j)>>(uint(bi)%64))))), e))
	N = c & ah
	bM = *(*int64)(unsafe.Add(a, uint32(b+N)))
	bp = bM & -9187201950435737472
	if bp != 0 {
		aP = N
		br = bp
		goto y
	}
	aO = N
	ai = 8
z:
	aj = (aO + ai) & c
	bN = *(*int64)(unsafe.Add(a, uint32(b+aj)))
	bq = bN & -9187201950435737472
	if bq == 0 {
		aO = aj
		ai = ai + 8
		goto z
	}
	aP = aj
	br = bq
y:
	aQ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(br)))>>3) + aP) & c
	bw = int32(*(*int8)(unsafe.Add(a, uint32(b+aQ))))
	if bw < 0 {
		O = aQ
		goto A
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	O = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bO&-9187201950435737472))) >> 3)
A:
	if uint32((O-N^(g-N))&c) < 8 {
		goto B
	}
	aR = b + O
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = int32(uint32(ah) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(b+(O+-8)&c+8))) = uint8(aS)
	J = b + (O^-1)<<4
	if bx != 255 {
		goto C
	}
	aT = 255
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aT)
	bP = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(J))) = bQ
c:
	if g != c {
		g = g + 1
		goto w
	}
	if uint32(c) < 8 {
		goto D
	}
	aV = am
E:
	aW = aV
	goto r
v:
	if F == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, b, F)
	goto b
B:
	aU = int32(uint32(ah) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aU)
	goto c
C:
	bR = *(*int64)(unsafe.Add(a, uint32(I)))
	bS = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = bS
	*(*int64)(unsafe.Add(a, uint32(J))) = bR
	bT = *(*int64)(unsafe.Add(a, uint32(I)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bT
	goto x
D:
	aV = c
	goto E
}
func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, x, k, al, am, an, ao, ap, y, f, aq, z, g, ar int32
	var as, at, au, av, h, A, aw, B, c, ax, l, ay, az, aA, aB, aC int32
	var C, aD, aE, aF, D, d, E, F, e, G, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, H, I, J, K, L, aO, aP, aQ, aR, aS, n, o, p, q int32
	var r, s, aT, t, i, j, N, O, aU, P, Q, R, S, aV, aW, aX int32
	var u, aY, aZ, a0, a1, v, a2, a3, a4, w, a5, a6, T, U, a7, a8 int32
	var a9, V, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, W, X, Y, Z, aa int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, ab, ac, ad, ae, bZ, b0, b1, b2, af, ag, ah, ai, b3, b4 int64
	var b5, b6 int64
	aj = m.G0
	b = aj - 288
	m.G0 = b
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 5
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k + 43841
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k + 43813
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 287
	if al != 2 {
		goto h
	}
	am = m.G1
	y = am + 604608
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	z = m.Env.PyObject_IsInstance(m, f, aq)
	a = m.M
	if -1 < z {
		goto j
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto k
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	if at == 2 {
		goto l
	}
	Fn187(m, b+287)
	a = m.M
l:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	if as == av {
		goto m
	}
	h = b + 240
	A = 0
	aw = m.G0
	B = 48
	c = aw - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ax)
	Fn3039(m, c+36, c+47)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = bj
	m.G0 = c + B
	bk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
n:
	l = b + 213
	bo = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	ay = *(*int32)(unsafe.Add(a, uint32(l)+15))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	H = az
	I = aC
	J = aA
	K = 1
	L = aB
o:
	n = H
	o = I
	p = J
	q = 1
	r = K
	s = L
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+111))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aT
	bv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = bw
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
a:
	m.G0 = b + 288
	return
c:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch aU {
	default:
	case 1:
		goto p
	case 2:
		P = t
		goto d
	}
e:
	Fn1996(m, b+8, j, i)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S + 8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 42576
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(aW)
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	Fn2021(m, b+232, j, i, b+96)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	aX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	bz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	u = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aY == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aZ
	bC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	goto a
s:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+253))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+261))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	aO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	n = aP
	o = aS
	p = aQ
	q = 1
	r = 4
	s = aR
	goto b
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	br = *(*int64)(unsafe.Add(a, uint32(b)+253))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+261))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	H = aK
	I = aN
	J = aL
	K = 1
	L = aM
	goto o
h:
	an = m.G1
	Fn449(m, b+232, an+604604, b+152)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ao != 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+236))
	y = ap
	goto i
j:
	if z == 1 {
		goto v
	}
	if x == 2 {
		goto w
	}
	C = x
x:
	if C&1 != 0 {
		goto f
	}
	Fn2020(m, b+232, l2)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aD != -1 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	D = 0
	t = D
	i = aE
	j = aF
	N = D
	O = 0
	goto c
k:
	Fn189(m, b+200)
	a = m.M
	goto n
v:
	Fn412(m, b+232, l2)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aG != 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	t = 2
	i = l2
	j = 4
	N = aI
	O = aH
	goto c
f:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	F = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bq
	e = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = F
	G = 1
	n = l1
	o = d
	p = l3
	q = 0
	r = G
	s = G
	goto b
w:
	C = ak
	goto x
y:
	Fn1261(m, b+232)
	a = m.M
	goto f
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(P)
	goto e
p:
	if t != 0 {
		goto e
	}
	P = 0
	goto d
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	bY = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a6 == 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(T) < uint32(U) {
		goto B
	}
A:
	a7 = m.G1
	Fn368(m, b+232, b+136, a7+494448)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a8 == 0 {
		goto C
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ae
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ad
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = ac
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ab
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b2
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a9
	goto a
D:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bX
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto a
r:
	if u != -1 {
		goto E
	}
	w = b + 40
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0 + 42576
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn2022(m, b+232, j, i, b+96)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	bI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	v = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if bL == 1 {
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
		bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bO
		bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bP
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		goto a
	}
	if v != -1 {
		goto D
	}
	w = b + 80
	goto g
E:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bT
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	goto a
C:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn413(m, b+96, bc, N, O)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bd != 1 {
		goto F
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ai
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ah
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = ag
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = af
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b6
	be = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = be
	goto a
B:
	V = b + 232
	ba = m.G1
	Fn655(m, V|4, ba+42576, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483623
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1267(m, l0, V, bb)
	a = m.M
	Fn399(m, b+136)
	a = m.M
	goto a
F:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf
	goto a
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cL, b, aY, aj, H, aZ, a0, u, v, c, w, d, cM, x, y, a1 int32
	var ak, I, a2, cN, a3, p, J, K, a4, al, am, a5, cO, a6, L, a7 int32
	var N, a8, a9, ba, z, O, bb, P, bc, bd, an, be, bf, A, bg, ao int32
	var bh, B, bi, bj, cP, ap, aq, bk, bl, bm, ar, bn, cQ, as, C, g int32
	var cR, D, cS, at, cT, Q, au, bo, bp, bq, R, br, bs, bt, bu, bv int32
	var i, bw, bx, by, bz, bA, bB, bC, bD, cU, E, bE, cV, bF, cW, bG int32
	var cX, cY, cZ, bH, bI, av, bJ, c0, bK, bL, c1, S, c2, F, c3, h int32
	var T, aw, ax, ay, az, aA, aB, c4, U, bM, bN, bO, c5, bP, bQ, bR int32
	var c6, c7, V, c8, aC, aD, W, bS, c9, j, aE, bT, bU, da, bV, bW int32
	var aF, aG, db, dc, dd, de, bX, bY, aH, q, G, bZ, df, dg, dh, e int32
	var b0, b1, di, b2, r, dj, X, Y, b3, dk, k, aI, b4, b5, dl, b6 int32
	var b7, aJ, aK, dm, dn, do, dp, dq, f, aL, b8, dr, b9, ca, ds, dt int32
	var du, cb, dv, dw, cc, s, dx, cd, Z, ce, dy, l, aM, cf, cg, dz int32
	var ch, ci, aN, aO, dA, dB, dC, dD, dE, dF, cj, aa, aP, aQ, dG, dH int32
	var dI, dJ, dK, dL, ck, ab, cl, dM, n, aR, cm, cn, dN, co, cp, aS int32
	var aT, dO, dP, dQ, dR, dS, dT, cq, ac, aU, cr, t, dU, cs, ad, ae int32
	var dV, o, aV, ct, cu, dW, cv, cw, aW, aX, dX, dY, dZ, d0, cx, d1 int32
	var cy, cz, af, ag, d2, cA, cB, cC, cD, d3, cE, ah, cF, ai, d4 int32
	var cG, cH, cI, d5, d6, cJ, cK, d7 int64
	_, _, _ = cS, c2, c8
	cL = m.G0
	b = cL - 560
	m.G0 = b
	if l2 <= -1 {
		goto u
	}
	if l2 == 0 {
		aj = 1
		goto v
	}
	aY = m.Env.Malloc(m, l2)
	a = m.M
	if aY == 0 {
		goto w
	}
	aj = aY
v:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aZ)
	a0 = 46
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	u = b + 72
	v = aj
	c = H
x:
	Fn996(m, b+8, b+28)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto y
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < 4 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if cM != 757952120 {
		goto h
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	y = w + 4
	a1 = d + -4
	ak = x
z:
	if d+ak != 4 {
		goto A
	}
	p = x
	J = a1
	K = y
i:
	a4 = y + p
	al = y
	am = p
B:
	if am == 0 {
		goto C
	}
	a5 = -1
	cO = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if a5 < cO {
		al = al + 1
		am = am + a5
		goto B
	}
a:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if uint32(dI) < 60 {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, dJ)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dK == 0 {
		goto k
	}
	m.Env.Free(m, v)
	a = m.M
k:
	m.G0 = b + 560
	return
y:
	if c == 0 {
		goto D
	}
	af = -1
	ag = v + c
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(ag+af))))
	if af < d2 {
		ai = af
		goto d
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-2))))
	cB = base.I32_extend8_s(cA)
	if cB <= -65 {
		goto E
	}
	ah = cA & 31
F:
	if uint32(ah) < 2 {
		ai = af
		goto d
	}
	if uint32(ah) < 32 {
		ai = -2
		goto d
	}
	if uint32(ah) < 1024 {
		goto G
	}
	cF = -4
H:
	ai = cF
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai + c
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d4
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d7
	goto k
u:
	cz = m.G1
	Fn217(m, cz+202154, 35, cz+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dU != t {
		goto l
	}
	cs = 16
	ad = b + cs
	ae = 1
	dV = m.G0
	o = dV - cs
	m.G0 = o
	aV = ae + t
	if uint32(ae) <= uint32(aV) {
		goto I
	}
	ct = 0
	Fn257(m, ct, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(d) <= uint32(dL-c) {
		goto J
	}
	ck = 16
	ab = b + ck
	cl = 1
	dM = m.G0
	n = dM - ck
	m.G0 = n
	aR = d + c
	if uint32(d) <= uint32(aR) {
		goto K
	}
	cm = 0
	Fn257(m, cm, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a3 = d + I + -4
	if a3 == 0 {
		p = x
		J = a1
		K = y
		goto i
	}
	p = a3
	J = I ^ -1
	K = a2 + 1
	goto i
A:
	I = ak + -1
	a2 = I + (w + d)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cN != 45 {
		ak = I
		goto z
	}
	goto L
C:
	if J == 0 {
		goto b
	}
	a6 = K + J
	L = 72
	a7 = K
	N = 0
	a8 = 128
	a9 = p
M:
	ba = N
	z = 36
	O = a7
	bb = 1
N:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((P+-48)&255) < 10 {
		goto O
	}
	bc = P + -65
	if uint32(bc&255) < 26 {
		an = bc
		goto m
	}
	bd = P + -97
	if 25 < uint32(bd&255) {
		goto a
	}
	an = bd
m:
	be = an & 255
	cG = base.I64_extend_i32_u(bb)
	cH = base.I64_extend_i32_u(be) * cG
	if base.I32_wrap_i64(int64(uint64(cH)>>32)) != 0 {
		goto a
	}
	bf = base.I32_wrap_i64(cH)
	A = bf + ba
	if uint32(A) < uint32(bf) {
		goto a
	}
	if uint32(z) < uint32(L+26) {
		goto P
	}
	bg = 26
Q:
	if uint32(L) < uint32(z) {
		goto R
	}
	ao = 1
S:
	if uint32(be) < uint32(ao) {
		goto T
	}
	cI = cG * base.I64_extend_i32_u(36-ao)
	if base.I32_wrap_i64(int64(uint64(cI)>>32)) != 0 {
		goto a
	}
	bh = O + 1
	if bh == a6 {
		goto a
	}
	ba = A
	z = z + 36
	O = bh
	bb = base.I32_wrap_i64(cI)
	goto N
U:
	dG = m.G1
	dH = m.G1
	Fn217(m, dH+203691, 51, dG+523656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = 4294967296
	c8 = base.B2i32(59 < uint32(V))
	if 59 < uint32(V) {
		goto V
	}
	aC = V
W:
	aD = aC + p
	if aD == 0 {
		goto n
	}
	W = b + 548
	bS = 1
	c9 = m.G0
	j = c9 - 16
	m.G0 = j
	aE = aD + 0
	if uint32(aD) <= uint32(aE) {
		goto X
	}
	bT = 0
	Fn257(m, bT, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+544))
	c2 = base.B2i32(59 < uint32(S))
	if 59 < uint32(S) {
		goto Z
	}
	F = S
aa:
	if uint32(F) < 2 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 59 < uint32(S) {
		goto ab
	}
	h = u
ac:
	if uint32(F) < 21 {
		goto ad
	}
	Fn2594(m, h, F)
	a = m.M
	goto b
T:
	B = a9 + 1
	if B == 0 {
		goto U
	}
	if N != 0 {
		goto ae
	}
	bi = 700
af:
	bj = base.I32_div_u_s(A-N, bi)
	cP = base.I32_div_u_s(bj, B)
	ap = cP + bj
	if uint32(ap) < 456 {
		ar = ap
		bn = 0
		goto ag
	}
	aq = ap
	bk = 0
ah:
	bl = bk + 36
	bm = base.I32_div_u_s(aq, int32(35))
	if 15959 < uint32(aq) {
		aq = bm
		bk = bl
		goto ah
	}
	ar = bm
	bn = bl
ag:
	cQ = base.I32_div_u_s(ar*36&65532, (ar+38)&65535)
	as = base.I32_div_u_s(A, B)
	C = as + a8
	if uint32(C) < uint32(as) {
		goto a
	}
	if uint32(C^55296+-1114112) < 4293855232 {
		goto a
	}
	g = A - as*B
	cR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+544))
	cS = base.B2i32(59 < uint32(D))
	if 59 < uint32(D) {
		goto ai
	}
	at = D
aj:
	if at == 0 {
		E = D
		goto ak
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 59 < uint32(D) {
		goto al
	}
	Q = u
am:
	au = 3
	bo = at << (uint(au) % 32)
	bp = bo + -8
	bq = (int32(uint32(bp)>>(uint(au)%32)) + 1) & au
	if bq == 0 {
		bv = Q
		goto an
	}
	R = Q
	br = bq << 3
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(bs) < uint32(g) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bs + 1
ap:
	bt = R + 8
	bu = br + -8
	if bu != 0 {
		R = bt
		br = bu
		goto ao
	}
	bv = bt
an:
	if uint32(bp) < 24 {
		goto aq
	}
	i = bv
ar:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bw) < uint32(g) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
as:
	bx = i + 8
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(by) < uint32(g) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = by + 1
at:
	bz = i + 16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(bA) < uint32(g) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA + 1
au:
	bB = i + 24
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(bC) < uint32(g) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC + 1
av:
	bD = i + 32
	if bD != Q+bo {
		i = bD
		goto ar
	}
aq:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+544))
	E = cU
ak:
	if uint32(E) < 60 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE != E {
		bF = bE
		goto ax
	}
	Fn2593(m, b+68)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = cV
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = cW + bF<<3
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(bG))) = g
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX + 1
ay:
	bK = 1
	bL = O + bK
	if bL != a6 {
		L = bn + cQ
		a7 = bL
		N = g + bK
		a8 = C
		a9 = B
		goto M
	}
	goto Y
O:
	an = P + -22
	goto m
P:
	bg = 0 - L + z
	goto Q
R:
	ao = bg
	goto S
ae:
	bi = 2
	goto af
ai:
	at = cR
	goto aj
al:
	Q = cT
	goto am
aw:
	if E != 59 {
		bH = E
		bI = u
		av = b + 544
		goto az
	}
	Fn2593(m, b+68)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bH = cY
	bI = cZ
	av = u
az:
	bJ = bI + bH<<3
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c0 + 1
	goto ay
Z:
	F = c1
	goto aa
ab:
	h = c3
	goto ac
ad:
	aw = h
	ay = h + 8
	aA = 0
	T = aw
	ax = ay
	az = aA
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(c4) <= uint32(aB) {
		goto aB
	}
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(T)+12)))
	U = az
aC:
	bM = h + U
	d6 = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(bM+8))) = d6
	if U != 0 {
		goto aD
	}
	bP = h
aE:
	*(*int64)(unsafe.Add(a, uint32(bP))) = d5<<32 | base.I64_extend_i32_u(aB)
aB:
	bQ = 8
	bR = ax + bQ
	if bR != h+F<<3 {
		aw = ax
		ay = bR
		aA = az + bQ
		T = aw
		ax = ay
		az = aA
		goto aA
	}
	goto b
aF:
	bP = bO + 8
	goto aE
aD:
	bN = U + -8
	bO = bN + h
	c5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(aB) < uint32(c5) {
		U = bN
		goto aC
	}
	goto aF
n:
	if 59 < uint32(V) {
		goto aG
	}
	bX = u
aH:
	bY = 0
	aH = bY
	q = y
	G = bY
aI:
	if uint32(aC) <= uint32(G) {
		goto aJ
	}
	bZ = bX + G<<3
	df = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if aH == df {
		goto aK
	}
	if q != a4 {
		goto o
	}
aL:
	goto aL
V:
	aC = c6
	goto W
X:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	da = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bV = 8
	bW = bU << 1
	if uint32(aE) < uint32(bW) {
		goto aM
	}
	aF = aE
aN:
	if uint32(aF) < uint32(bV) {
		goto aO
	}
	aG = aF
aP:
	Fn259(m, j+4, bU, da, aG, bS, bS)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if db != 1 {
		goto aQ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, dc, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aF = bW
	goto aN
aO:
	aG = bV
	goto aP
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = de
	m.G0 = j + 16
	goto n
aG:
	bX = c7
	goto aH
c:
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = r + X
	aH = aH + 1
	q = b0
	G = b1
	goto aI
aR:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	goto c
aS:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+548))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if uint32(dv) < 60 {
		goto aT
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, dw)
	a = m.M
aT:
	if cb == -1 {
		goto j
	}
	cc = base.I32_wrap_i64(cJ)
	cK = int64(uint64(cJ) >> 32)
	s = base.I32_wrap_i64(cK)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(s) <= uint32(dx-c) {
		goto aU
	}
	cd = 16
	Z = b + cd
	ce = 1
	dy = m.G0
	l = dy - cd
	m.G0 = l
	aM = s + c
	if uint32(s) <= uint32(aM) {
		goto aV
	}
	cf = 0
	Fn257(m, cf, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	di = base.B2i32(uint32(e) < 128)
	if di == 0 {
		goto aW
	}
	r = 1
q:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+548))
	X = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if uint32(r) <= uint32(dj-X) {
		goto r
	}
	Y = b + 548
	b3 = 1
	dk = m.G0
	k = dk - 16
	m.G0 = k
	aI = r + X
	if uint32(r) <= uint32(aI) {
		goto aX
	}
	b4 = 0
	Fn257(m, b4, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	e = dh
	b0 = q + 1
	b1 = G
	goto p
aJ:
	if q == a4 {
		goto aS
	}
	goto o
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	e = dg
	b0 = q
	b1 = G + 1
	goto p
aW:
	if !(2048 <= uint32(e)) {
		r = 2
		goto q
	}
	if uint32(e) < 65536 {
		goto aY
	}
	b2 = 4
aZ:
	r = b2
	goto q
aY:
	b2 = 3
	goto aZ
r:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+552))
	f = dq + X
	if uint32(e) < 128 {
		goto aR
	}
	aL = e&63 | -128
	b8 = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto a0
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aL)
	dr = b8 | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dr)
	goto c
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dl = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b6 = 8
	b7 = b5 << 1
	if uint32(aI) < uint32(b7) {
		goto a1
	}
	aJ = aI
a2:
	if uint32(aJ) < uint32(b6) {
		goto a3
	}
	aK = aJ
a4:
	Fn259(m, k+4, b5, dl, aK, b3, b3)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dm != 1 {
		goto a5
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, dn, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	aJ = b7
	goto a2
a3:
	aK = b6
	goto a4
a5:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dp
	m.G0 = k + 16
	goto r
a0:
	b9 = int32(uint32(e) >> 12)
	ca = b8&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aL)
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ca)
		ds = b9 | 224
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ds)
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ca)
	dt = b9&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(dt)
	du = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(du)
	goto c
f:
	aQ = aP + s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	if cb == 0 {
		t = aQ
		goto e
	}
	m.Env.Free(m, cc)
	a = m.M
	t = aQ
	goto e
s:
	if s == 0 {
		aP = aa
		goto f
	}
	base.MemoryCopy(m, cj+aa, cc, s)
	aP = aa
	goto f
aU:
	if cK == 0 {
		aP = c
		goto f
	}
	cj = v
	aa = c
	goto s
a6:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cj = dE
	aa = dF
	goto s
aV:
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	dz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ch = 8
	ci = cg << 1
	if uint32(aM) < uint32(ci) {
		goto a7
	}
	aN = aM
a8:
	if uint32(aN) < uint32(ch) {
		goto a9
	}
	aO = aN
ba:
	Fn259(m, l+4, cg, dz, aO, ce, ce)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dA != 1 {
		goto bb
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, dB, dC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	aN = ci
	goto a8
a9:
	aO = ch
	goto ba
bb:
	dD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dD
	m.G0 = l + 16
	goto a6
g:
	cr = aU + d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	t = cr
	goto e
t:
	if d == 0 {
		aU = ac
		goto g
	}
	base.MemoryCopy(m, cq+ac, w, d)
	aU = ac
	goto g
J:
	if d == 0 {
		aU = c
		goto g
	}
	cq = v
	ac = c
	goto t
bc:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = dS
	ac = dT
	goto t
K:
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	dN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	co = 8
	cp = cn << 1
	if uint32(aR) < uint32(cp) {
		goto bd
	}
	aS = aR
be:
	if uint32(aS) < uint32(co) {
		goto bf
	}
	aT = aS
bg:
	Fn259(m, n+4, cn, dN, aT, cl, cl)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dO != 1 {
		goto bh
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, dP, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	aS = cp
	goto be
bf:
	aT = co
	goto bg
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = dR
	m.G0 = n + 16
	goto bc
l:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d1 = 46
	*(*uint8)(unsafe.Add(a, uint32(cx+t))) = uint8(d1)
	cy = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cy
	v = cx
	c = cy
	goto x
I:
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	dW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cv = 8
	cw = cu << 1
	if uint32(aV) < uint32(cw) {
		goto bi
	}
	aW = aV
bj:
	if uint32(aW) < uint32(cv) {
		goto bk
	}
	aX = aW
bl:
	Fn259(m, o+4, cu, dW, aX, ae, ae)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dX != 1 {
		goto bm
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, dY, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	aW = cw
	goto bj
bk:
	aX = cv
	goto bl
bm:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d0
	m.G0 = o + 16
	goto l
E:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-3))))
	cD = base.I32_extend8_s(cC)
	if cD < -64 {
		goto bn
	}
	cE = cC & 15
bo:
	ah = cE<<6 | cB&63
	goto F
bn:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+-4))))
	cE = d3&7<<6 | cD&63
	goto bo
G:
	cF = -3
	goto H
}
func Fn2625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bd, b, be, V, g, bf, af, bg, l, bh, ag, bi, ah, bj, bk, ai int32
	var n, B, bl, bm, bn, aj, ak, al, bo, am, bp, bq, an, o, C, br int32
	var bs, bt, ao, D, ap, aq, E, ar, as, at, bu, au, bv, bw, p, q int32
	var F, bx, av, h, aw, by, bz, r, G, bA, bB, bC, bD, bE, H, ax int32
	var bF, ay, c, bG, v, az, aA, bH, aB, aC, bI, i, I, bJ, aD, bK int32
	var bL, bM, J, aE, bN, aF, d, bO, aG, bP, w, aH, aI, K, L, bQ int32
	var aJ, bR, bS, bT, W, X, bU, bV, aK, bW, x, N, bX, bY, Y, O int32
	var j, k, bZ, s, P, b0, b1, b2, b3, b4, Q, aL, b5, aM, e, b6 int32
	var y, aN, aO, b7, aP, b8, b9, ca, cb, cc, aQ, cd, z, R, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, ce, Z, cf, a2, aa, a3, cg int32
	var ch, ci, cj, a4, ab, ac, ad, ae, a5, a6, a7, a8, a9, S, T, t int32
	var U, A, ck, cl, ba, cm, u, cn, bb, co, f, bc, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	bd = m.G0
	b = bd - 256
	m.G0 = b
	be = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	if V <= -1 {
		goto l
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = V + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))))
	if bf == 0 {
		goto m
	}
	Fn186(m)
	a = m.M
m:
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	default:
	}
	af = m.G1
	bg = m.G0
	l = bg - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 50060
	bh = m.G2
	ag = 8
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(bh+ag)<<32 | base.I64_extend_i32_u(l)
	bi = m.G1
	Fn217(m, bi+3861, l+ag, af+495588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bc = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[10]))) = cp + -1
	m.G0 = b + 256
	return f
c:
	if T == 0 {
		f = U
		goto a
	}
	if S != 1 {
		goto t
	}
	if A != 0 {
		goto u
	}
	m.Env.PyErr_SetRaisedException(m, t)
	a = m.M
	f = 0
	goto a
g:
	S = a5
	T = a6
	t = a7
	U = a8
	A = a9
	goto c
d:
	S = l0
	T = ab
	t = ac
	U = ad
	A = ae
	goto c
v:
	a4 = m.G38
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1 + 1
	f = a4
	goto a
w:
	cj = m.G1
	Fn167(m, cj+526140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn193(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ci = m.G1
	Fn167(m, ci+526140)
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
	Fn193(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ch = m.G1
	Fn225(m, b+136, ch+41751, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cg = m.G1
	Fn225(m, b+136, cg+41751, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G0
	Z = ce - 16
	m.G0 = Z
	if V != -1 {
		goto E
	}
	cf = m.G2
	a2 = 8
	aa = m.G1
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = base.I64_extend_i32_u(cf+a2)<<32 | base.I64_extend_i32_u(aa+525876)
	Fn217(m, aa+3861, Z+a2, aa+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = m.G38
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 < 1073741824 {
		goto v
	}
	f = a0
	goto a
s:
	aX = m.G38
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741824 <= aY {
		f = aX
		goto a
	}
	aZ = m.G38
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	f = aZ
	goto a
r:
	aU = m.G38
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= aV {
		f = aU
		goto a
	}
	aW = m.G38
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	f = aW
	goto a
o:
	aR = m.G38
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= aS {
		f = aR
		goto a
	}
	aT = m.G38
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	f = aT
	goto a
q:
	if l0 == 0 {
		goto y
	}
	if l1 == 0 {
		goto w
	}
	s = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if s != 0 {
		goto F
	}
	P = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if P == 0 {
		goto G
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[2])))
	if b2 == 2 {
		goto H
	}
	Fn187(m, b+255)
	a = m.M
H:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	if b1 == b4 {
		goto x
	}
	Q = b + 16
	aL = 0
	b5 = m.G0
	aM = 48
	e = b5 - aM
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aL)
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b6)
	Fn3039(m, e+36, e+47)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = cN
	m.G0 = e + aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
I:
	y = b + 16
	cO = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cR
	aP = y
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a5 = ca
	a6 = 1
	a7 = b8
	a8 = aP
	a9 = b9
	goto g
p:
	ah = m.G1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[72]))))
	if bj != 3 {
		goto K
	}
	aj = ah + 509092
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == al {
		goto h
	}
	bo = m.Env.PyType_IsSubtype(m, ak, al)
	a = m.M
	if bo != 0 {
		goto h
	}
	am = m.G1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[72]))))
	if bp != 3 {
		goto M
	}
	ao = am + 509092
N:
	D = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq + 1
P:
	E = m.Env.Malloc(m, int32(8))
	a = m.M
	if E == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = l1
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	as = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at + 526564
	Fn265(m, b+56, at+326931, 5, b+96)
	a = m.M
	bu = m.G38
	au = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= au {
		goto Q
	}
	bv = m.G38
	*(*int32)(unsafe.Add(a, uint32(bv))) = au + 1
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bw == 0 {
		j = D
		k = g
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == 0 {
		goto S
	}
	m.T0[F].(func(*base.Module, int32))(m, q)
	a = m.M
S:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bx == 0 {
		j = q
		k = F
		goto b
	}
	m.Env.Free(m, q)
	a = m.M
	j = q
	k = F
b:
	bZ = m.G38
	ab = 0
	ac = j
	ad = bZ
	ae = k
	goto d
K:
	bk = m.G0
	ai = 16
	n = bk - ai
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B + 511480
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B + 509036
	bl = m.G2
	Fn196(m, b+128, B+509052, bl+1, B+41751, 10, n+4)
	a = m.M
	m.G0 = n + ai
	bm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bm != 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aj = bn
	goto L
R:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[10])))
	if 0 < bY {
		goto T
	}
	Fn224(m, p)
	a = m.M
	j = q
	k = g
	goto b
h:
	av = 12
	h = *(*int32)(unsafe.Add(a, uint32(l1+av)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = m.Env.PyObject_RichCompare(m, by, bz, int32(2))
	a = m.M
	if r != 0 {
		goto U
	}
	G = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if G == 0 {
		goto V
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	if bC == 2 {
		goto W
	}
	Fn187(m, b+255)
	a = m.M
W:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3])))
	if bB == bE {
		goto A
	}
	H = b + 176
	ax = 0
	bF = m.G0
	ay = 48
	c = bF - ay
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ax)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bG)
	Fn3039(m, c+36, c+47)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = ct
	m.G0 = c + ay
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
X:
	v = b + 176
	cu = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	aB = v
Y:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	aJ = aB
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a5 = bT
	a6 = 1
	a7 = bR
	a8 = aJ
	a9 = bS
	goto g
M:
	bq = m.G0
	an = 16
	o = bq - an
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C + 511480
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C + 509036
	br = m.G2
	Fn196(m, b+128, C+509052, br+1, C+41751, 10, o+4)
	a = m.M
	m.G0 = o + an
	bs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bs != 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ao = bt
	goto N
i:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	bV = m.G31
	aK = 0
	bW = m.G19
	if bU != 0 {
		goto aa
	}
	x = bV
ab:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		ab = aK
		ac = N
		ad = x
		ae = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	S = l0
	T = aK
	t = N
	U = x
	A = X
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(W)
	X = h
	goto i
ac:
	W = base.B2i32(h == 0)
	goto e
ad:
	aC = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if bI != 1 {
		W = aC
		goto e
	}
	if aw == 0 {
		goto ac
	}
	if h == 0 {
		W = aC
		goto e
	}
	i = m.Env.PyObject_RichCompare(m, aw, h, int32(2))
	a = m.M
	if i != 0 {
		goto ae
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto af
	}
	bJ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2])))
	if bK == 2 {
		goto ag
	}
	Fn187(m, b+255)
	a = m.M
ag:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	if aD == bM {
		goto z
	}
	J = b + 216
	aE = 0
	bN = m.G0
	aF = 48
	d = bN - aF
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aE)
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bO)
	Fn3039(m, d+36, d+47)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = cF
	m.G0 = d + aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 1
	aG = aD
ah:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(bP)
	w = b + 216
	cG = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	K = w
	L = aG
f:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bQ != 1 {
		X = L
		goto i
	}
	aJ = K
	goto Z
U:
	Fn605(m, b+128, r)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if bH != 1 {
		goto ad
	}
	aB = r
	goto Y
V:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	Fn189(m, b+176)
	a = m.M
	goto X
ae:
	Fn605(m, b+88, i)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		K = i
		L = h
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		K = i
		L = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	K = i
	L = h
	goto f
af:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	Fn189(m, b+216)
	a = m.M
	aG = h
	goto ah
aa:
	x = bW
	goto ab
T:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = Y
		k = g
		goto b
	}
	O = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		j = O
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = O
	k = g
	goto b
ai:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	cc = m.G19
	aQ = 0
	cd = m.G31
	if cb != 0 {
		goto aj
	}
	z = cc
ak:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		ab = aQ
		ac = R
		ad = z
		ae = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	S = l0
	T = aQ
	t = R
	U = z
	A = g
	goto c
F:
	Fn605(m, b+128, s)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if b7 == 0 {
		goto ai
	}
	aP = s
	goto J
G:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn189(m, b+16)
	a = m.M
	goto I
aj:
	z = cd
	goto ak
E:
	a3 = m.G1
	Fn217(m, a3+205496, 125, a3+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ba = m.G1
	cm = m.G0
	u = cm - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(u))) = ba + 205295
	cn = m.G2
	bb = 8
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(cn+bb)<<32 | base.I64_extend_i32_u(u)
	co = m.G1
	Fn217(m, co+3861, u+bb, ba+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ck = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	Fn190(m, A, ck, cl)
	a = m.M
	f = 0
	goto a
}
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bt, b, v, av, S, T, aw, B, ax, bu, C, w, ay, g, bv, D int32
	var bw, bx, by, bz, bA, U, E, az, bB, c, bC, bD, bE, aA, aB, bF int32
	var V, aC, bG, F, bH, aD, aE, aF, bI, bJ, aG, aH, aI, G, bK, W int32
	var aJ, bL, H, bM, aK, aL, aM, bN, bO, bP, q, aN, aO, h, aP, l int32
	var r, s, X, Y, Z, aa, aQ, aR, e, ab, aS, ac, ad, aT, I, J int32
	var K, ae, aU, af, bQ, L, aV, aW, ag, aX, bR, ah, bS, bT, ai, aj int32
	var aY, bU, aZ, a0, a1, a2, bV, bW, a3, bX, a4, x, bY, bZ, a5, N int32
	var b0, b1, b2, b3, b4, O, a6, b5, a7, d, b6, n, o, a8, a9, i int32
	var ba, p, t, u, ak, al, am, an, bb, bc, bd, be, b7, ao, b8, y int32
	var b9, bf, ap, ca, z, cb, bg, aq, cc, A, cd, bh, ce, cf, f, ar int32
	var bi, as, at, bj, P, Q, R, au, bk, bl, cg, bm int32
	var ch, ci, cj, ck, j, cl, cm, cn, co, cp, bn, bo, bp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, k, cy, cz, cA, cB, cC, bq, br, bs, cD, cE int64
	var cF, cG int64
	bt = m.G0
	b = bt - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	S = av * 12
	T = v + S
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if av == 0 {
		G = v
		goto l
	}
	ax = b + 48
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 0
q:
	w = v + C
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == 0 {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bv = m.Env.PyObject_SetAttrString(m, bu, ay, g)
	a = m.M
	if -1 < bv {
		goto s
	}
	D = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if D == 0 {
		goto t
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[2])))
	if by == 2 {
		goto u
	}
	Fn187(m, b+127)
	a = m.M
u:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	if bx == bA {
		goto v
	}
	U = 48
	E = b + U
	az = 0
	bB = m.G0
	c = bB - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(az)
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bC)
	Fn3039(m, c+36, c+47)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = ck
	m.G0 = c + U
w:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	if 0 < bE {
		goto x
	}
	Fn224(m, g)
	a = m.M
e:
	if T == w+12 {
		goto y
	}
	bF = base.I32_div_u_s(S-C+-12, int32(12))
	V = w + 20
	aC = bF
z:
	bG = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(V)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[10])))
	if 0 < bH {
		goto A
	}
	Fn224(m, F)
	a = m.M
f:
	aF = aC + -1
	if aF != 0 {
		V = V + 12
		aC = aF
		goto z
	}
y:
	if aw == 0 {
		n = ax
		goto g
	}
	m.Env.Free(m, v)
	a = m.M
	n = ax
g:
	cu = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(a8)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(a9)
	if a8 == a9 {
		goto B
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if i == 0 {
		goto c
	}
	ba = i & 3
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(i) < 4 {
		al = 0
		goto m
	}
	t = 0
	u = p
C:
	cy = *(*int64)(unsafe.Add(a, uint32(u)))
	if cy == k {
		f = t
		goto d
	}
	cz = *(*int64)(unsafe.Add(a, uint32(u+8)))
	if cz != k {
		goto D
	}
	f = t + 1
d:
	ar = f + 1
	if uint32(ar) < uint32(i) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
c:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cg)
	cD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	bm = 1
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bm
	m.G0 = b + 128
	return
G:
	f = t + 2
	goto d
H:
	f = t + 3
	goto d
I:
	ce = m.G1
	cf = m.G1
	Fn296(m, cf+76355, 43, ce+525404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aq = m.G1
	cc = m.G0
	A = cc - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aq + 39091
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 126
	cd = m.G1
	bh = cd + 595224
	Fn784(m, 0, A+8, bh, A+12, bh, aq+474870, 65, aq+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn193(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ap = m.G1
	ca = m.G0
	z = ca - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ap + 39091
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 126
	cb = m.G1
	bg = cb + 595224
	Fn784(m, 0, z+8, bg, z+12, bg, ap+474870, 65, ap+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ao = m.G1
	b8 = m.G0
	y = b8 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ao + 39091
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 126
	b9 = m.G1
	bf = b9 + 595224
	Fn784(m, 0, y+8, bf, y+12, bf, ao+474870, 65, ao+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b7 != 3 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	bm = 0
	goto F
M:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
h:
	if aw == 0 {
		goto N
	}
	m.Env.Free(m, v)
	a = m.M
N:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+36)))
	if bN == 0 {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	bP = m.Env.PyType_Freeze(m, bO)
	a = m.M
	if bP <= -1 {
		goto P
	}
O:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(aN)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aO)
	if aN == aO {
		goto L
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h == 0 {
		goto i
	}
	aP = h & 3
	l = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(h) < 4 {
		Y = 0
		goto Q
	}
	r = 0
	s = l
R:
	cl = *(*int64)(unsafe.Add(a, uint32(s)))
	if cl == j {
		e = r
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(s+8)))
	if cm == j {
		goto S
	}
	cn = *(*int64)(unsafe.Add(a, uint32(s+16)))
	if cn == j {
		goto T
	}
	co = *(*int64)(unsafe.Add(a, uint32(s+24)))
	if co == j {
		goto U
	}
	X = r + 4
	if h&268435452 != X {
		r = X
		s = s + 32
		goto R
	}
	if aP == 0 {
		goto i
	}
	Y = X
Q:
	Z = Y
	aa = l + Y<<3
	aQ = aP
V:
	cp = *(*int64)(unsafe.Add(a, uint32(aa)))
	if cp == j {
		e = Z
		goto b
	}
	aR = aQ + -1
	if aR != 0 {
		Z = Z + 1
		aa = aa + 8
		aQ = aR
		goto V
	}
i:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bQ)
	L = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(aV)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aW)
	if aV == aW {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= aX {
		ah = ag
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX + 1
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = bR
W:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bT == 3 {
		x = ah
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 40
	ai = l1 + 4
	aj = b + 80
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if uint32(aY) < 2 {
		goto X
	}
	switch aY + -2 {
	default:
	case 1:
		goto o
	}
	a3 = m.G1
	Fn217(m, a3+204526, 113, a3+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bK = base.I32_div_u_s(T-G, int32(12))
	if T == G {
		goto h
	}
	W = G + 8
	aJ = bK
Y:
	bL = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(W)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	if 0 < bM {
		goto Z
	}
	Fn224(m, H)
	a = m.M
j:
	aM = aJ + -1
	if aM != 0 {
		W = W + 12
		aJ = aM
		goto Y
	}
	goto h
v:
	Fn193(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[10])))
	if 0 < bJ {
		goto aa
	}
	Fn224(m, g)
	a = m.M
k:
	aI = C + 12
	if S != aI {
		C = aI
		goto q
	}
	goto h
t:
	Fn189(m, b+48)
	a = m.M
	goto w
r:
	G = w + 12
	goto l
x:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
A:
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto j
P:
	a5 = b + 88
	N = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if N == 0 {
		goto ab
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[2])))
	if b2 == 2 {
		goto ac
	}
	Fn187(m, b+127)
	a = m.M
ac:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	if b1 == b4 {
		goto J
	}
	O = b + 88
	a6 = 0
	b5 = m.G0
	a7 = 48
	d = b5 - a7
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a6)
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b6)
	Fn3039(m, d+36, d+47)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = ct
	m.G0 = d + a7
	n = a5
	goto g
b:
	ab = e + 1
	if uint32(ab) < uint32(h) {
		goto ad
	}
	af = e
p:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = af
	goto i
U:
	e = r + 3
	goto b
T:
	e = r + 2
	goto b
S:
	e = r + 1
	goto b
ad:
	if (e-h)&1 == 0 {
		goto ae
	}
	ac = ab
	ad = e
af:
	if h+-2 == e {
		af = ad
		goto p
	}
	aT = h - ac
	I = l + ac<<3
	J = ad
ag:
	bo = *(*int64)(unsafe.Add(a, uint32(I)))
	if bo == j {
		K = J
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(l+J<<3))) = bo
	K = J + 1
ah:
	bp = *(*int64)(unsafe.Add(a, uint32(I+8)))
	if bp == j {
		ae = K
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(l+K<<3))) = bp
	ae = K + 1
ai:
	aU = aT + -2
	if aU != 0 {
		aT = aU
		I = I + 16
		J = ae
		goto ag
	}
	af = ae
	goto p
ae:
	bn = *(*int64)(unsafe.Add(a, uint32(l+ab<<3)))
	if bn == j {
		aS = e
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(l+e<<3))) = bn
	aS = e + 1
aj:
	ac = e + 2
	ad = aS
	goto af
n:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[10])))
	if 0 < bZ {
		goto M
	}
	Fn224(m, x)
	a = m.M
	goto a
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a4 == 0 {
		goto a
	}
	x = a4
	goto n
o:
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a2
	bX = 3
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bX)
	goto o
X:
	bU = 2
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bU)
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0
	if aZ == a0 {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	if a2 != 0 {
		goto al
	}
	bV = m.G1
	Fn247(m, bV+525716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bW = m.G1
	Fn247(m, bW+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn189(m, b+88)
	a = m.M
	n = a5
	goto g
m:
	am = al
	an = p + al<<3
	bb = ba
an:
	cC = *(*int64)(unsafe.Add(a, uint32(an)))
	if cC == k {
		f = am
		goto d
	}
	bc = bb + -1
	if bc != 0 {
		am = am + 1
		an = an + 8
		bb = bc
		goto an
	}
	goto c
ao:
	if ba == 0 {
		goto c
	}
	al = ak
	goto m
D:
	cA = *(*int64)(unsafe.Add(a, uint32(u+16)))
	if cA == k {
		goto G
	}
	cB = *(*int64)(unsafe.Add(a, uint32(u+24)))
	if cB == k {
		goto H
	}
	ak = t + 4
	if i&268435452 != ak {
		t = ak
		u = u + 32
		goto C
	}
	goto ao
E:
	if (f-i)&1 == 0 {
		goto ap
	}
	as = ar
	at = f
aq:
	if i+-2 == f {
		bl = at
		goto ar
	}
	bj = i - as
	P = p + as<<3
	Q = at
as:
	br = *(*int64)(unsafe.Add(a, uint32(P)))
	if br == k {
		R = Q
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(p+Q<<3))) = br
	R = Q + 1
at:
	bs = *(*int64)(unsafe.Add(a, uint32(P+8)))
	if bs == k {
		au = R
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(p+R<<3))) = bs
	au = R + 1
au:
	bk = bj + -2
	if bk != 0 {
		bj = bk
		P = P + 16
		Q = au
		goto as
	}
	bl = au
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bl
	goto c
ap:
	bq = *(*int64)(unsafe.Add(a, uint32(p+ar<<3)))
	if bq == k {
		bi = f
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(p+f<<3))) = bq
	bi = f + 1
av:
	as = f + 2
	at = bi
	goto aq
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b0, b, b1, s, E, ak, b2, g, b3, T, F, b4, aR, al, b5, aS int32
	var b6, aT, b7, G, b8, c, b9, am, U, aU, d, t, V, W, an, aV int32
	var ca, cb, u, H, ao, cc, h, cd, X, I, ce, aW, ap, cf, aX, cg int32
	var aY, ch, v, ci, aZ, Y, a0, a1, cj, ck, w, J, aq, cl, i, cm int32
	var Z, K, cn, a2, ar, co, a3, cp, a4, cq, L, cr, a5, cs, n, ct int32
	var aa, as, cu, a6, cv, a7, cw, cx, cy, cz, cA, a8, a9, ba, e, at int32
	var cB, cC, cD, cE, cF, cG, cH, cI, bb, bc, cJ, x, cK, bd, cL, cM int32
	var ab, cN, cO, cP, cQ, cR, cS, be, bf, cT, cU, y, N, au, cV, j int32
	var cW, ac, O, cX, bg, av, cY, bh, cZ, bi, c0, z, c1, bj, ad, bk int32
	var bl, c2, c3, A, P, aw, c4, k, c5, ae, Q, c6, bm, ax, c7, bn int32
	var c8, bo, c9, R, da, bp, db, o, dc, af, ay, dd, bq, de, br, df int32
	var dg, dh, di, az, bs, bt, aA, aB, bu, S, ag, bv, bw, bx, by, dj int32
	var dk, B, bz, C, bA, aC, dl, bB, dm, dn, bC, bD, aD, bE, aE, l int32
	var aF, do, dp, dq, dr, ds, bF, dt, du, dv, ah, dw, p, aG, bG, dx int32
	var bH, aH, dy, dz, dA, dB, dC, bI, bJ, bK, dD, dE, bL, q, dF, D int32
	var aI, aJ, dG, dH, aK, dI, dJ, bM, bN, bO, aL, aM, bP, ai, bQ, bR int32
	var f, dK, aN, dL, aj, dM, r, aO, bS, dN, bT, aP, dO, dP, dQ, dR int32
	var dS, dT, bU, bV, dU, dV, bW, bX, bY, aQ, bZ, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL int64
	b0 = m.G0
	b = b0 - 320
	m.G0 = b
	b1 = m.G0
	s = b1 - 16
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b2)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	if g == 0 {
		goto b
	}
	if uint32(g) < uint32(E) {
		goto B
	}
	if g == E {
		goto b
	}
C:
	b8 = m.G1
	Fn258(m, ak, E, g, E, b8+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	if G != 41 {
		goto E
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b9 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if am == 0 {
		goto r
	}
	U = am + -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = aU + U*112
	t = d + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aV + 2 {
	case 0:
		goto r
	case 1:
		goto G
	default:
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d0
	cw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	d1 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	cx = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+108)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d6
	aA = cy
	aB = U
	bu = cz
	S = d
	ag = -1
	bv = V
	bw = W
	bx = aV
	by = an
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(bu)
	en = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = en
	dj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	eo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	dk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+80))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz == C {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+84))
	dl = Fn3196(m, l1)
	a = m.M
	if dl != 10 {
		goto I
	}
	if aC == -1 {
		goto J
	}
	bB = 1
	bC = bB
	bD = aC + bB
K:
	aD = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aD) {
		goto L
	}
	aE = 1
s:
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = bC
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = bD
	l = aE + bz
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = l
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto c
	}
	if uint32(l) < uint32(C) {
		goto M
	}
	if l == C {
		goto c
	}
N:
	dq = m.G1
	Fn258(m, aF, C, l, C, dq+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if g == E {
		goto O
	}
	T = ak + g
	F = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if F <= -1 {
		goto P
	}
	G = F & 255
d:
	m.G0 = s + 16
	goto D
B:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(ak+g))))
	if b3 < -64 {
		goto C
	}
	goto b
Q:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	G = aS<<6 | b7&63 | al<<18&1835008
	goto d
O:
	b6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(b6+32)<<32 | base.I64_extend_i32_u(s+4)
	aT = m.G1
	Fn217(m, aT+1099, s+8, aT+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	aR = b4 & 63
	al = F & 31
	if !(4294967263 < uint32(F)) {
		G = al<<6 | aR
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	aS = aR<<6 | b5&63
	if 4294967280 <= uint32(F) {
		goto Q
	}
	G = aS | al<<12
	goto d
e:
	m.G0 = b + 320
	return
f:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dV + 1
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bX == 0 {
		goto R
	}
	bY = bX
	aQ = bW
S:
	Fn3206(m, aQ)
	a = m.M
	bZ = bY + -1
	if bZ != 0 {
		bY = bZ
		aQ = aQ + 8
		goto S
	}
R:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dW == 0 {
		goto e
	}
	m.Env.Free(m, bW)
	a = m.M
	goto e
t:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cU = m.G0
	y = cU - 16
	m.G0 = y
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(cV)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	if j == 0 {
		goto g
	}
	if uint32(j) < uint32(N) {
		goto T
	}
	if j == N {
		goto g
	}
U:
	c1 = m.G1
	Fn258(m, au, N, j, N, c1+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	be = -2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bf = be
	goto t
W:
	Fn194(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cR = m.G1
	cS = m.G1
	Fn296(m, cS+76355, 43, cR+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cP = m.G1
	cQ = m.G1
	Fn296(m, cQ+76355, 43, cP+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cL = m.G1
	cM = m.G0
	ab = cM - 16
	m.G0 = ab
	cN = m.G2
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_extend_i32_u(cN+69)<<32 | base.I64_extend_i32_u(ab+15)
	cO = m.G1
	Fn217(m, cO+3861, ab, cL+535452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bb = m.G1
	bc = 0
	cJ = m.G0
	x = cJ - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bb + 211496
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 40
	cK = m.G1
	bd = cK + 534508
	Fn784(m, bc, x+8, bd, x+12, bd, bc, x, bb+535468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d7 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	if U == 0 {
		goto V
	}
	a8 = -2
	a9 = am + a8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a9
	ba = 112
	e = aU + a9*ba
	base.MemoryCopy(m, b+40, e, ba)
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(a8) <= uint32(at) {
		bf = at
		goto t
	}
	ea = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	cB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	ec = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(e)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(e)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eg
	cC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
	eh = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ek
	cH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	aA = cH
	aB = W
	bu = cI
	S = V
	ag = an
	bv = cD
	bw = cE
	bx = at
	by = cF
	goto H
r:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cb = m.G0
	u = cb - 16
	m.G0 = u
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(cc)+80))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	if h == 0 {
		goto h
	}
	if uint32(h) < uint32(H) {
		goto Z
	}
	if h == H {
		goto h
	}
aa:
	ci = m.G1
	Fn258(m, ao, H, h, H, ci+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a0 = Y + ca
	if uint32(a0) < uint32(Y) {
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if a1 == -1 {
		goto X
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ck = m.G0
	w = ck - 16
	m.G0 = w
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(cl)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	if i == 0 {
		goto j
	}
	if uint32(i) < uint32(J) {
		goto ab
	}
	if i == J {
		goto j
	}
ac:
	cr = m.G1
	Fn258(m, aq, J, i, J, cr+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if 2048 <= uint32(v) {
		goto ae
	}
	Y = 2
	goto i
af:
	if 128 <= uint32(v) {
		goto ad
	}
	Y = 1
	goto i
h:
	if h == H {
		goto ag
	}
	X = ao + h
	I = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if I <= -1 {
		goto ah
	}
	v = I & 255
k:
	m.G0 = u + 16
	goto af
Z:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(ao+h))))
	if cd < -64 {
		goto aa
	}
	goto h
ai:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	v = aX<<6 | ch&63 | ap<<18&1835008
	goto k
ag:
	cg = m.G2
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(cg+32)<<32 | base.I64_extend_i32_u(u+4)
	aY = m.G1
	Fn217(m, aY+1099, u+8, aY+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	aW = ce & 63
	ap = I & 31
	if !(4294967263 < uint32(I)) {
		v = ap<<6 | aW
		goto k
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	aX = aW<<6 | cf&63
	if 4294967280 <= uint32(I) {
		goto ai
	}
	v = aX | ap<<12
	goto k
ae:
	if uint32(v) < 65536 {
		goto aj
	}
	aZ = 4
ak:
	Y = aZ
	goto i
aj:
	aZ = 3
	goto ak
al:
	a5 = c + 80
	cs = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	dX = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		as = 1
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.Env.Malloc(m, n)
	a = m.M
	if aa == 0 {
		goto W
	}
	if n == 0 {
		as = aa
		goto u
	}
	base.MemoryCopy(m, aa, ct, n)
	as = aa
u:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cu
	dY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dY
	a6 = 1
	cv = base.B2i32(L == 10)
	if L == 10 {
		goto am
	}
	a7 = a1 + a6
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cj + cv
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	goto f
j:
	if i == J {
		goto ao
	}
	Z = aq + i
	K = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if K <= -1 {
		goto ap
	}
	L = K & 255
l:
	m.G0 = w + 16
	goto al
ab:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(aq+i))))
	if cm < -64 {
		goto ac
	}
	goto j
aq:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	L = a3<<6 | cq&63 | ar<<18&1835008
	goto l
ao:
	cp = m.G2
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(cp+32)<<32 | base.I64_extend_i32_u(w+4)
	a4 = m.G1
	Fn217(m, a4+1099, w+8, a4+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	a2 = cn & 63
	ar = K & 31
	if !(4294967263 < uint32(K)) {
		L = ar<<6 | a2
		goto l
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	a3 = a2<<6 | co&63
	if 4294967280 <= uint32(K) {
		goto aq
	}
	L = a3 | ar<<12
	goto l
am:
	a7 = a6
	goto an
m:
	bk = ad + cT
	if uint32(bk) < uint32(ad) {
		goto ar
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bl == -1 {
		goto as
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	c3 = m.G0
	A = c3 - 16
	m.G0 = A
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(c4)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	if k == 0 {
		goto n
	}
	if uint32(k) < uint32(P) {
		goto at
	}
	if k == P {
		goto n
	}
au:
	da = m.G1
	Fn258(m, aw, P, k, P, da+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if 2048 <= uint32(z) {
		goto aw
	}
	ad = 2
	goto m
ax:
	if 128 <= uint32(z) {
		goto av
	}
	ad = 1
	goto m
g:
	if j == N {
		goto ay
	}
	ac = au + j
	O = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if O <= -1 {
		goto az
	}
	z = O & 255
o:
	m.G0 = y + 16
	goto ax
T:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(au+j))))
	if cW < -64 {
		goto U
	}
	goto g
aA:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	z = bh<<6 | c0&63 | av<<18&1835008
	goto o
ay:
	cZ = m.G2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(cZ+32)<<32 | base.I64_extend_i32_u(y+4)
	bi = m.G1
	Fn217(m, bi+1099, y+8, bi+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	bg = cX & 63
	av = O & 31
	if !(4294967263 < uint32(O)) {
		z = av<<6 | bg
		goto o
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	bh = bg<<6 | cY&63
	if 4294967280 <= uint32(O) {
		goto aA
	}
	z = bh | av<<12
	goto o
aw:
	if uint32(z) < 65536 {
		goto aB
	}
	bj = 4
aC:
	ad = bj
	goto m
aB:
	bj = 3
	goto aC
v:
	if V == 0 {
		goto aD
	}
	az = W
	bs = V
aE:
	Fn3206(m, az)
	a = m.M
	bt = bs + -1
	if bt != 0 {
		az = az + 8
		bs = bt
		goto aE
	}
aD:
	if an == 0 {
		goto f
	}
	m.Env.Free(m, W)
	a = m.M
	goto f
aF:
	Fn194(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dh = m.G1
	di = m.G1
	Fn296(m, di+76355, 43, dh+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	df = m.G1
	dg = m.G1
	Fn296(m, dg+76355, 43, df+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	bp = c + 80
	db = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = db
	el = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = el
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		ay = 1
		goto w
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.Env.Malloc(m, o)
	a = m.M
	if af == 0 {
		goto aF
	}
	if o == 0 {
		ay = af
		goto w
	}
	base.MemoryCopy(m, af, dc, o)
	ay = af
w:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dd
	em = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = em
	bq = 1
	de = base.B2i32(R == 10)
	if R == 10 {
		goto aH
	}
	br = bl + bq
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c2 + de
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	if bf != -1 {
		goto v
	}
	Fn3766(m, b+40)
	a = m.M
	goto v
n:
	if k == P {
		goto aJ
	}
	ae = aw + k
	Q = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if Q <= -1 {
		goto aK
	}
	R = Q & 255
p:
	m.G0 = A + 16
	goto aG
at:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(aw+k))))
	if c5 < -64 {
		goto au
	}
	goto n
aL:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	R = bn<<6 | c9&63 | ax<<18&1835008
	goto p
aJ:
	c8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(c8+32)<<32 | base.I64_extend_i32_u(A+4)
	bo = m.G1
	Fn217(m, bo+1099, A+8, bo+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	bm = c6 & 63
	ax = Q & 31
	if !(4294967263 < uint32(Q)) {
		R = ax<<6 | bm
		goto p
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	bn = bm<<6 | c7&63
	if 4294967280 <= uint32(Q) {
		goto aL
	}
	R = bn | ax<<12
	goto p
aH:
	br = bq
	goto aI
aM:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dr
	eq = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = eq
	if ag == -1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aB
	er = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = er
	ds = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ds
	bF = l2 + 24
	es = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = es
	dt = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
	Fn3772(m, b+8, l2)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != ag {
		bI = aB
		goto x
	}
	ah = b + 212
	dw = m.G0
	p = dw - 16
	m.G0 = p
	aG = 4
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	dx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bH = bG << 1
	if uint32(aG) < uint32(bH) {
		goto aO
	}
	aH = aG
aP:
	Fn3691(m, p+aG, bG, dx, aH, 4, 8)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dy != 1 {
		goto aQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, dz, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto aM
J:
	dn = m.G1
	Fn247(m, dn+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if bA != -1 {
		bC = bA + 1
		bD = aC
		goto K
	}
	dm = m.G1
	Fn247(m, dm+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if !(2048 <= uint32(aD)) {
		aE = 2
		goto s
	}
	if uint32(aD) < 65536 {
		goto aR
	}
	bE = 4
aS:
	aE = bE
	goto s
aR:
	bE = 3
	goto aS
c:
	if l == C {
		goto a
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint32(aF+l))))
	if -1 < dp {
		goto a
	}
	goto a
M:
	do = int32(*(*int8)(unsafe.Add(a, uint32(aF+l))))
	if do < -64 {
		goto N
	}
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bR
	Fn3206(m, aA)
	a = m.M
	m.Env.Free(m, aA)
	a = m.M
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto aT
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = dK
	eA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f))) = eE
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ai
	eF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = eH
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aN != dL {
		goto z
	}
	aj = b + 40
	dM = m.G0
	r = dM - 16
	m.G0 = r
	aO = 4
	bS = *(*int32)(unsafe.Add(a, uint32(aj)))
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bT = bS << 1
	if uint32(aO) < uint32(bT) {
		goto aU
	}
	aP = aO
aV:
	Fn3691(m, r+aO, bS, dN, aP, 4, 8)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dO != 1 {
		goto aW
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, dP, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bP = m.Env.Malloc(m, int32(8))
	a = m.M
	if bP != 0 {
		ai = bP
		bQ = aL
		bR = aM
		goto y
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.Env.Free(m, bM)
	a = m.M
	aL = bN
	aM = bO
	goto q
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dI = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	bM = aK
	bN = dJ
	bO = dI
	goto A
aY:
	Fn2748(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn2748(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	D = m.Env.Malloc(m, int32(24))
	a = m.M
	if D == 0 {
		goto aY
	}
	aI = b + 224
	ex = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ez
	aJ = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dG == aJ {
		aL = aJ
		aM = D
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bM = dH
	bN = aJ
	bO = D
	goto A
a2:
	q = m.Env.Malloc(m, int32(36))
	a = m.M
	if q == 0 {
		goto aZ
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = dF
	et = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(q))) = ew
	aL = 10
	aM = q
	goto q
aN:
	Fn3772(m, b, l2)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = m.Env.Malloc(m, int32(8))
	a = m.M
	if bL == 0 {
		goto a0
	}
	ai = bL
	bQ = dE
	bR = dD
	goto y
x:
	bJ = bI + S<<3
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dv
	bK = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bK
	switch bK {
	case 0:
		goto a1
	case 1:
		goto aX
	default:
		goto a2
	}
a3:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bI = dC
	goto x
aO:
	aH = bH
	goto aP
aQ:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = dB
	m.G0 = p + 16
	goto a3
aT:
	Fn2748(m, 72, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eK
	dS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = dT + aN<<3
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bU))) = 9
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + bV
	eL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eL
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU + bV
	goto e
aU:
	aP = bT
	goto aV
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dR
	m.G0 = r + 16
	goto z
}
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, aU, b, aV, aW, aX, j, S, T, k, U, o, aY, p, V, W int32
	var X, f, z, Y, q, d, Z, aa, ab, g, A, B, C, ac, ad, ae int32
	var r, s, t, D, E, F, af, u, ag, G, ah, v, ai, H, l, w int32
	var aj, ak, I, al, aZ, a0, am, c, e, an, ao, ap, a1, aq, a2, ar int32
	var a3, as, a4, at, a5, au, a6, av, aw, a7, a8, n, a9, ax, ay, az int32
	var aA, J, aB, ba, aC, aD, K, aE, bb, x, bc, aF, aG, bd, L, be int32
	var bf, bg, bh, N, O, aH, bi, bj, aI, aJ, aK, aL, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, aM, bu, aN int32
	var bv, bw, bx, by, y, aO, aP, bz, bA, aQ, aR, bB, bC, bD, bE, bF int64
	var bG, bH, P, Q, R, aS, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, h, ca, cb, cc, cd, aT, ce, cf, cg, ch, ci, cj, ck, cl int64
	i = 0
	aU = m.G0
	b = aU - 848
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV&1 == i {
		goto j
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
k:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+313)))
	if aW&819 == 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	if aX == 1 {
		goto l
	}
	j = 128
m:
	S = b + 528 + int32(uint32(j&128)>>3)
	aO = *(*int64)(unsafe.Add(a, uint32(S)))
	aP = *(*int64)(unsafe.Add(a, uint32(S)+8))
	T = j & 126
	m.Env.X__lshrti3(m, b+144, aO, aP, T)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if bz&1 == 0 {
		goto b
	}
	if j&255 == 254 {
		goto n
	}
	m.Env.X__lshrti3(m, b+128, aO, aP, T|1)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if base.B2i32(bA&1 == 0) == 0 {
		j = j + 2
		goto m
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 177
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + 208108
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 43
o:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN + -1
	if aN != 1 {
		goto c
	}
	Fn3263(m, l2)
	a = m.M
c:
	m.G0 = b + 848
	return
j:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	goto k
a:
	P = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+90))))
	if aY == 0 {
		goto p
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bO = *(*int64)(unsafe.Add(a, uint32(b+176)))
	bP = *(*int64)(unsafe.Add(a, uint32(b+184)))
	if bM|bN|(bO|bP) == 0 {
		ai = i
		goto d
	}
	p = 0
	V = i
q:
	W = 256
	if uint32(W) < uint32(p) {
		goto r
	}
	X = W
s:
	f = p + 1
t:
	if 0-X+f == 1 {
		ai = V
		goto d
	}
	z = f + -1
	Y = b + 160 + int32(uint32(z)>>3)&536870896
	bQ = *(*int64)(unsafe.Add(a, uint32(Y)))
	bR = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	m.Env.X__lshrti3(m, b+80, bQ, bR, z&127)
	a = m.M
	q = f + 1
	bS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if bS&1 == 0 {
		f = q
		goto t
	}
	d = f + 0
	Z = 255
	if uint32(f+-1) <= 254 {
		goto u
	}
	D = d
	E = Z
	F = d
e:
	af = f + -2
	m.Env.X__ashlti3(m, b+32, int64(1), int64(0), af&127)
	a = m.M
	u = b + 192 + int32(uint32(af&128)>>3)
	bZ = *(*int64)(unsafe.Add(a, uint32(u)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(u))) = bZ | b0
	b1 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b1 | b2
	ag = D
	G = E
	ah = F
v:
	m.Env.X__ashlti3(m, b+16, int64(1), int64(0), G&127)
	a = m.M
	v = b + 192 + int32(uint32(G&128)>>3)
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = b3 | b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b6 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = b5 | b6
	p = ag
	V = ah
	goto q
n:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 0 <= bH {
		goto b
	}
	goto a
l:
	k = 128
w:
	aQ = 1
	aR = 0
	U = k & 126
	m.Env.X__ashlti3(m, b+112, aQ, aR, U)
	a = m.M
	m.Env.X__ashlti3(m, b+96, aQ, aR, U|1)
	a = m.M
	o = b + 528 + int32(uint32(k)>>3)&16
	bB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bD = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bB | (bC | bD)
	bE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bE | (bF | bG)
	if k&255 != 254 {
		k = k + 2
		goto w
	}
	goto a
f:
	aL = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+90))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bn&aL == 0 {
		aT = 0
		goto x
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cd
	aT = 1
x:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+92)))
	aM = 256
	base.MemoryCopy(m, l0+96, b+560, aM)
	base.MemoryCopy(m, l0+352, b+272, aM)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = 32 - base.I32_clz(aw+aL)
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = l2
	*(*uint16)(unsafe.Add(a, uint32(l0)+92)) = uint16(bt)
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(l0)+90)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aE
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aI
	ce = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+632)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+624)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+616)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+608)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cl
	goto c
g:
	aI = av
	aJ = i
	aK = i
	goto f
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+527)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	if a7&1 == 0 {
		ay = 24
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+348))
	ax = 24
	ay = a9*ax + ax
z:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+336))
	Fn3183(m, n+8)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + -1
	if aB != 1 {
		goto A
	}
	Fn1416(m, J, aA)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+348))
	m.G0 = n + 16
	aC = 1
	aD = az*5 + ba<<2 + 9
	K = int32(int64(int32(20)<<(uint(32-base.I32_clz(aw&255+aC))%32))+int64(az*12)) + ay + aA*3 + aD + aD<<(uint(aC)%32) + 100
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aE != 1 {
		x = 2097152
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	x = bb
B:
	if uint32(K) <= uint32(x) {
		aF = x
		goto C
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	if bc != 1 {
		goto D
	}
	aF = K
C:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+352)))
	base.MemoryFill(m, b+560, int32(0), int32(256))
	bd = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+573)) = uint8(bd)
	h = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	L = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+616)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(b)+625)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+633)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+641)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+649)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(b)+657)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+665)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+673)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+681)) = uint16(L)
	be = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+570)) = uint8(be)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+655)) = uint8(bf)
	switch aG + -10 {
	case 0, 3:
		goto E
	default:
	}
	bg = 5
	*(*uint8)(unsafe.Add(a, uint32(b+560+aG))) = uint8(bg)
E:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if N == 255 {
		goto g
	}
	if N == 2 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
	if aH <= -1 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aI = O
	aJ = bj
	aK = bi
	goto f
p:
	am = 0
	base.MemoryFill(m, b+272, am, int32(256))
	c = am
F:
	e = b + 272 + c
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	an = 7
	ao = c + an
	*(*uint8)(unsafe.Add(a, uint32(e+an))) = uint8(ao)
	ap = 6
	a1 = c + ap
	*(*uint8)(unsafe.Add(a, uint32(e+ap))) = uint8(a1)
	aq = 5
	a2 = c + aq
	*(*uint8)(unsafe.Add(a, uint32(e+aq))) = uint8(a2)
	ar = 4
	a3 = c + ar
	*(*uint8)(unsafe.Add(a, uint32(e+ar))) = uint8(a3)
	as = 3
	a4 = c + as
	*(*uint8)(unsafe.Add(a, uint32(e+as))) = uint8(a4)
	at = 2
	a5 = c + at
	*(*uint8)(unsafe.Add(a, uint32(e+at))) = uint8(a5)
	au = 1
	a6 = c + au
	*(*uint8)(unsafe.Add(a, uint32(e+au))) = uint8(a6)
	if ao != 255 {
		c = c + 8
		goto F
	}
	av = i
	goto h
d:
	H = 0
	base.MemoryFill(m, b+272, H, int32(256))
	l = H
	w = H
G:
	aj = b + 192 + int32(uint32(l)>>3)&16
	b7 = *(*int64)(unsafe.Add(a, uint32(aj)))
	b8 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	m.Env.X__lshrti3(m, b, b7, b8, l&127)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)))
	if b9&1 == 0 {
		I = w
		goto H
	}
	ak = 255
	if w&ak == ak {
		goto I
	}
	I = w + 1
H:
	*(*uint8)(unsafe.Add(a, uint32(b+273+l))) = uint8(I)
	al = l + 1
	if al != 255 {
		l = al
		w = I
		goto G
	}
	av = ai
	goto h
r:
	X = p
	goto s
u:
	aa = b + 160 + int32(uint32(d)>>3)&536870896
	bT = *(*int64)(unsafe.Add(a, uint32(aa)))
	bU = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	m.Env.X__lshrti3(m, b+64, bT, bU, d&127)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if base.B2i32(bV&1 == 0) == 0 {
		goto J
	}
	r = d
	s = z
	t = d
i:
	if q == 2 {
		ag = r
		G = s
		ah = t
		goto v
	}
	D = r
	E = s
	F = t
	goto e
J:
	ab = 256
	if q == ab {
		D = ab
		E = Z
		F = d
		goto e
	}
	A = q
	C = d
	g = A
	B = C
K:
	ac = b + 160 + int32(uint32(g)>>3)&536870896
	bW = *(*int64)(unsafe.Add(a, uint32(ac)))
	bX = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	m.Env.X__lshrti3(m, b+48, bW, bX, g&127)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if base.B2i32(bY&1 == 0) == 0 {
		goto L
	}
	r = g
	s = B
	t = B
	goto i
M:
	r = ad
	s = 255
	t = g
	goto i
L:
	ad = 256
	ae = g + 1
	if ae != ad {
		A = ae
		C = g
		g = A
		B = C
		goto K
	}
	goto M
I:
	aZ = m.G1
	a0 = m.G1
	Fn296(m, a0+76355, 43, aZ+531336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 41
	goto o
}
func Fn3331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, ch, b, p, aQ, ci, cj, ck, cl, Q, cm, cn, aR, co, J, aj int32
	var ak, al, cp, cq, cr, aS, aT, am, cs, l, aU, aV, ct, K, aW, cu int32
	var cv, an, cw, cx, ao, q, n, cy, cz, aX, r, cA, cB, R, cC, cD int32
	var ap, cE, cF, cG, cH, o, aq, L, S, T, cI, cJ, aY, s, cK, cL int32
	var aZ, cM, ar, a0, cN, a1, cO, cP, t, a2, a3, cQ, as, a4, cR, a5 int32
	var i, a6, cS, E, cT, U, a7, V, cU, W, cV, c, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, a8, u, c5, c6, a9, ba, c7, c8, bb, v, c9 int32
	var da, bc, db, dc, bd, w, dd, de, be, at, df, au, dg, f, dh, di int32
	var dj, dk, dl, dm, X, Y, Z, bf, dn, bg, do, x, dp, bh, N, av int32
	var aw, ax, dq, bi, ay, bj, dr, bk, bl, ds, dt, bm, az, bn, du, aA int32
	var dv, aB, bo, dw, bp, bq, dx, dy, br, aa, bs, aC, bt, dz, dA, dB int32
	var aD, bu, dC, bv, j, bw, dD, F, bx, aE, dE, aF, dF, g, dG, dH int32
	var dI, dJ, dK, dL, ab, dM, ac, dN, d, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, by, y, dX, dY, ad, dZ, aG, bz, d0, d1, d2, aH, bA, d3 int32
	var bB, k, bC, d4, bD, d5, d6, bE, z, d7, d8, G, bF, aI, d9, aJ int32
	var ea, h, eb, ec, ed, ee, ef, eg, ae, eh, af, ei, e, ej, ek, el int32
	var em, en, eo, ep, eq, er, bG, A, es, et, aK, bH, eu, aL, aM, bI int32
	var bJ, ev, aN, aO, aP, H, O, P, bK, bL, ew, ex, bM, B, ey, ez int32
	var eA, eB, bN, C, eC, eD, bO, eE, eF, bP, D, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, bQ, bR, eP, bS, ag, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, ah, b4, b5, b6, b7, b8, b9, ca, ai int64
	var cb, cc, cd, ce, cf, cg int64
	I = 0
	ch = m.G0
	b = ch - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if p == I {
		goto k
	}
	aQ = p + -1
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(aQ) < uint32(ci) {
		goto l
	}
k:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = cj
	aj = ck
	ak = 2
m:
	al = ak & 255
	switch aj {
	default:
		K = al
	case 1:
		goto n
	case 2:
		goto o
	}
f:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(aW) <= uint32(K) {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+K<<2)))
	an = cv
q:
	if -1 < an {
		ao = an
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	Fn3163(m, b+48, b+56, aj, J, ak)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cw != -1 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = cx
r:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(p) < uint32(n) {
		goto s
	}
	bh = p
	N = ao
	av = 0
	aw = I
	ax = I
t:
	if uint32(n) < uint32(q) {
		goto u
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	bi = dq + 1
	ay = bi + N&134217727
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bj) <= uint32(ay) {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(dr+ay<<2)))
	if bk <= -1 {
		goto w
	}
	bm = 0
	az = bk
x:
	if bm&1 == 0 {
		goto y
	}
	bn = m.Env.Malloc(m, int32(12))
	a = m.M
	if bn != 0 {
		aK = bn
		bH = q
		goto g
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bO = 0
	eE = m.G1
	eF = m.G0
	bP = 32
	D = eF - bP
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bO
	eG = m.G2
	cg = base.I64_extend_i32_u(eG+bP) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cg | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cg | base.I64_extend_i32_u(D+12)
	eH = m.G1
	Fn217(m, eH+1375, D+16, eE+527388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eA = m.G1
	eB = m.G0
	bN = 32
	C = eB - bN
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aB
	eC = m.G2
	cf = base.I64_extend_i32_u(eC+bN) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cf | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cf | base.I64_extend_i32_u(C+12)
	eD = m.G1
	Fn217(m, eD+1375, C+16, eA+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ew = m.G1
	ex = m.G0
	bM = 32
	B = ex - bM
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ay
	ey = m.G2
	ce = base.I64_extend_i32_u(ey+bM) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = ce | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ce | base.I64_extend_i32_u(B+12)
	ez = m.G1
	Fn217(m, ez+1375, B+16, ew+528824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
C:
	dn = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(dn+369)<<32 | base.I64_extend_i32_u(b+48)
	bg = m.G1
	do = m.G0
	x = do - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bg + 3000
	dp = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(dp)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bg + 534108
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn2772(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(q) < uint32(p) {
		goto D
	}
	ap = q
E:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = p
	aq = ao
	L = 0
	S = I
	T = I
F:
	if ap != o {
		goto G
	}
	cI = m.G1
	cJ = m.G0
	aY = 32
	s = cJ - aY
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ap
	cK = m.G2
	bS = base.I64_extend_i32_u(cK+aY) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bS | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bS | base.I64_extend_i32_u(s+12)
	cL = m.G1
	Fn217(m, cL+1375, s+16, cI+532320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eP
	R = Fn3171(m, p, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 2 <= uint32(cC) {
		goto C
	}
	cD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.Env.Free(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cD
	goto a
l:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(cl+aQ))))
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l3)))
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	eJ = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	eK = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	eL = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if eI|eJ|(eK|eL) == 0 {
		goto H
	}
	aR = l1 + 608 + int32(uint32(Q)>>3)&16
	eM = *(*int64)(unsafe.Add(a, uint32(aR)))
	eN = *(*int64)(unsafe.Add(a, uint32(aR+8)))
	m.Env.X__lshrti3(m, b+32, eM, eN, Q&127)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if eO&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(Q)
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
		goto c
	}
H:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q)+96)))
	J = cm
	aj = cn
	ak = co
	goto m
p:
	cy = m.G1
	cz = m.G0
	aX = 32
	r = cz - aX
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	cA = m.G2
	bR = base.I64_extend_i32_u(cA+aX) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bR | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bR | base.I64_extend_i32_u(r+12)
	cB = m.G1
	Fn217(m, cB+1375, r+16, cy+530632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if cp == 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	goto c
n:
	K = al + 6
	goto f
I:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+348))
	if !(uint32(cr) <= uint32(J)) {
		K = J*6 + al + 12
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	aT = int32(1) << (uint(aS) % 32)
	if !(27 <= uint32(aS&31)) {
		an = int32(int64(aT) | int64(int32(1073741824)))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aT)
	am = m.G1
	cs = m.G0
	l = cs - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(l))) = am + 475994
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = am + 530280
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 56
	aU = m.G2
	bQ = 32
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(aU+28)<<(uint(bQ)%64) | base.I64_extend_i32_u(l+aV)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(aU+aV)<<(uint(bQ)%64) | base.I64_extend_i32_u(l)
	ct = m.G1
	Fn217(m, ct+3518, l+16, am+530648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ap = p
	goto E
J:
	bh = n
	N = t
	av = X
	aw = Y
	ax = Z
	goto t
G:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cH+o))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+352+aZ))))
	ar = aq&134217727 + cM
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(a0) <= uint32(ar) {
		goto K
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	a1 = *(*int32)(unsafe.Add(a, uint32(cN+ar<<2)))
	if a1 <= -1 {
		goto L
	}
	t = a1
	a2 = 0
M:
	if a2&1 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
d:
	bf = o + 1
	if n != bf {
		o = bf
		aq = t
		L = X
		S = Y
		T = Z
		goto F
	}
	goto J
O:
	be = 0
	at = 4
	df = m.G1
	au = df + 532768
	dg = m.G0
	f = dg - 32
	m.G0 = f
	if uint32(E) < uint32(be) {
		goto P
	}
	if uint32(E) < uint32(at) {
		goto Q
	}
	dh = m.G2
	bY = base.I64_extend_i32_u(dh+32) << 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bY | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bY | base.I64_extend_i32_u(f+8)
	dm = m.G1
	Fn217(m, dm+1881, f+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bc = 0
	db = m.G1
	dc = m.G0
	bd = 32
	w = dc - bd
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bc
	dd = m.G2
	bX = base.I64_extend_i32_u(dd+bd) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bX | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bX | base.I64_extend_i32_u(w+12)
	de = m.G1
	Fn217(m, de+1375, w+16, db+527388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c7 = m.G1
	c8 = m.G0
	bb = 32
	v = c8 - bb
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ar
	c9 = m.G2
	bW = base.I64_extend_i32_u(c9+bb) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bW | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bW | base.I64_extend_i32_u(v+12)
	da = m.G1
	Fn217(m, da+1375, v+16, c7+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	Fn3166(m, b+24, b+56, aq, aZ<<8)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = cO
	a2 = cP
	goto M
N:
	if uint32(t) <= 134217727 {
		X = L
		Y = S
		Z = T
		goto d
	}
	if t&134217728 != 0 {
		goto S
	}
	if t&1073741824 != 0 {
		goto T
	}
	if t&536870912 == 0 {
		X = L
		Y = S
		Z = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L ^ a9
	if L&a9 != 0 {
		goto V
	}
	ba = o
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	goto a
S:
	a3 = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(cG)+348))
	if cQ == 1 {
		U = a3
		goto h
	}
	as = int32(uint32(t&134217727) >> (uint(cE&31) % 32))
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(a4) <= uint32(as) {
		goto X
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	a5 = cR + as<<3
	i = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if i == 0 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if cS&2 == 0 {
		U = a3
		goto h
	}
	if uint32(i) < 13 {
		goto Y
	}
	E = i + -13
	if uint32(E) <= 3 {
		goto O
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+21))
	U = cT
h:
	a7 = 1
	if cF&a7 != 0 {
		goto U
	}
	X = a7
	Y = U
	Z = o
	goto d
X:
	c3 = m.G1
	c4 = m.G0
	a8 = 32
	u = c4 - a8
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = as
	c5 = m.G2
	bV = base.I64_extend_i32_u(c5+a8) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bV | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bV | base.I64_extend_i32_u(u+12)
	c6 = m.G1
	Fn217(m, c6+1375, u+16, c3+528808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	V = 13
	cU = m.G1
	W = cU + 531032
	cV = m.G0
	c = cV - 32
	m.G0 = c
	if uint32(i) < uint32(V) {
		goto Z
	}
	if uint32(i) < uint32(i) {
		goto aa
	}
	cW = m.G2
	ag = base.I64_extend_i32_u(cW+32) << 32
	if uint32(V) <= uint32(i) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+8)
	cX = m.G1
	Fn217(m, cX+1206, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+8)
	c2 = m.G1
	Fn217(m, c2+1881, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	c0 = m.G2
	bU = base.I64_extend_i32_u(c0+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU | base.I64_extend_i32_u(c+8)
	c1 = m.G1
	Fn217(m, c1+1881, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	cY = m.G2
	bT = base.I64_extend_i32_u(cY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bT | base.I64_extend_i32_u(c+8)
	cZ = m.G1
	Fn217(m, cZ+1824, c+16, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ba = S
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	dk = m.G2
	b0 = base.I64_extend_i32_u(dk+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b0 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b0 | base.I64_extend_i32_u(f+8)
	dl = m.G1
	Fn217(m, dl+1881, f+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	di = m.G2
	bZ = base.I64_extend_i32_u(di+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bZ | base.I64_extend_i32_u(f+8)
	dj = m.G1
	Fn217(m, dj+1824, f+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H ^ bK
	if H&bK != 0 {
		goto ac
	}
	bL = bh
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL
	goto a
e:
	H = aO
	O = aP
	P = aN
	goto b
i:
	ev = *(*int32)(unsafe.Add(a, uint32(bI)+21))
	aN = bJ
	aO = 1
	aP = ev
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aM
	m.Env.Free(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	goto a
g:
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(eu)
	aL = aK
	aM = bH
	goto j
ae:
	if aa&134217728 != 0 {
		goto af
	}
	if aa&536870912 == 0 {
		H = av
		O = aw
		P = ax
		goto b
	}
	ad = m.Env.Malloc(m, int32(12))
	a = m.M
	if ad == 0 {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(ad)+1)) = uint8(aA)
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(dZ)
	aL = ad
	aM = n
	goto j
y:
	if az&134217728 == 0 {
		H = av
		O = aw
		P = ax
		goto b
	}
	aC = 1
	bt = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+348))
	if dA == aC {
		aN = q
		aO = aC
		aP = bt
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	aD = int32(uint32(az&134217727) >> (uint(dB) % 32))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bu) <= uint32(aD) {
		goto ag
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bv = dC + aD<<3
	j = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if j == 0 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if dD&2 == 0 {
		aN = q
		aO = aC
		aP = bt
		goto e
	}
	if uint32(j) < 13 {
		goto ah
	}
	F = j + -13
	if 3 < uint32(F) {
		bI = bw
		bJ = q
		goto i
	}
	bx = 0
	aE = 4
	dE = m.G1
	aF = dE + 532768
	dF = m.G0
	g = dF - 32
	m.G0 = g
	if uint32(F) < uint32(bx) {
		goto ai
	}
	if uint32(F) < uint32(aE) {
		goto aj
	}
	dG = m.G2
	b1 = base.I64_extend_i32_u(dG+32) << 32
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b1 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b1 | base.I64_extend_i32_u(g+8)
	dL = m.G1
	Fn217(m, dL+1881, g+16, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(du+n))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aA)+352)))
	aB = N&134217727 + dv
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bo) <= uint32(aB) {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bp = *(*int32)(unsafe.Add(a, uint32(dw+aB<<2)))
	if bp <= -1 {
		goto ak
	}
	br = 0
	aa = bp
al:
	if br&1 == 0 {
		goto ae
	}
	bs = m.Env.Malloc(m, int32(12))
	a = m.M
	if bs != 0 {
		aK = bs
		bH = n
		goto g
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	bl = 16
	Fn3166(m, b+bl, b+56, N, bi<<(uint(bl)%32)|1)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = dt
	az = ds
	goto x
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	bq = 8
	Fn3166(m, b+bq, b+56, N, aA<<(uint(bq)%32))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	br = dy
	aa = dx
	goto al
ag:
	dV = m.G1
	dW = m.G0
	by = 32
	y = dW - by
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aD
	dX = m.G2
	b6 = base.I64_extend_i32_u(dX+by) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = b6 | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = b6 | base.I64_extend_i32_u(y+12)
	dY = m.G1
	Fn217(m, dY+1375, y+16, dV+528808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ab = 13
	dM = m.G1
	ac = dM + 531032
	dN = m.G0
	d = dN - 32
	m.G0 = d
	if uint32(j) < uint32(ab) {
		goto am
	}
	if uint32(j) < uint32(j) {
		goto an
	}
	dO = m.G2
	ah = base.I64_extend_i32_u(dO+32) << 32
	if uint32(ab) <= uint32(j) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah | base.I64_extend_i32_u(d+8)
	dP = m.G1
	Fn217(m, dP+1206, d+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	dJ = m.G2
	b3 = base.I64_extend_i32_u(dJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b3 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b3 | base.I64_extend_i32_u(g+8)
	dK = m.G1
	Fn217(m, dK+1881, g+16, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	dH = m.G2
	b2 = base.I64_extend_i32_u(dH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b2 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b2 | base.I64_extend_i32_u(g+8)
	dI = m.G1
	Fn217(m, dI+1824, g+16, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah | base.I64_extend_i32_u(d+8)
	dU = m.G1
	Fn217(m, dU+1881, d+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	dS = m.G2
	b5 = base.I64_extend_i32_u(dS+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b5 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b5 | base.I64_extend_i32_u(d+8)
	dT = m.G1
	Fn217(m, dT+1881, d+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	dQ = m.G2
	b4 = base.I64_extend_i32_u(dQ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b4 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b4 | base.I64_extend_i32_u(d+8)
	dR = m.G1
	Fn217(m, dR+1824, d+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aG = 1
	bz = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+348))
	if d1 == aG {
		H = aG
		O = bz
		P = n
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	aH = int32(uint32(aa&134217727) >> (uint(d2) % 32))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bA) <= uint32(aH) {
		goto ap
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bB = d3 + aH<<3
	k = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if k == 0 {
		goto aq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+8)))
	if d4&2 != 0 {
		goto ar
	}
	H = aG
	O = bz
	P = n
	goto b
ap:
	eq = m.G1
	er = m.G0
	bG = 32
	A = er - bG
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	es = m.G2
	cd = base.I64_extend_i32_u(es+bG) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cd | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cd | base.I64_extend_i32_u(A+12)
	et = m.G1
	Fn217(m, et+1375, A+16, eq+528808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if uint32(k) < 13 {
		goto as
	}
	G = k + -13
	if 3 < uint32(G) {
		bI = bC
		bJ = n
		goto i
	}
	bF = 0
	aI = 4
	d9 = m.G1
	aJ = d9 + 532768
	ea = m.G0
	h = ea - 32
	m.G0 = h
	if uint32(G) < uint32(bF) {
		goto at
	}
	if uint32(G) < uint32(aI) {
		goto au
	}
	eb = m.G2
	b8 = base.I64_extend_i32_u(eb+32) << 32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b8 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b8 | base.I64_extend_i32_u(h+8)
	eg = m.G1
	Fn217(m, eg+1881, h+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bD = 0
	d5 = m.G1
	d6 = m.G0
	bE = 32
	z = d6 - bE
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bD
	d7 = m.G2
	b7 = base.I64_extend_i32_u(d7+bE) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b7 | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b7 | base.I64_extend_i32_u(z+12)
	d8 = m.G1
	Fn217(m, d8+1375, z+16, d5+527388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ae = 13
	eh = m.G1
	af = eh + 531032
	ei = m.G0
	e = ei - 32
	m.G0 = e
	if uint32(k) < uint32(ae) {
		goto av
	}
	if uint32(k) < uint32(k) {
		goto aw
	}
	ej = m.G2
	ai = base.I64_extend_i32_u(ej+32) << 32
	if uint32(ae) <= uint32(k) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+8)
	ek = m.G1
	Fn217(m, ek+1206, e+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	ee = m.G2
	ca = base.I64_extend_i32_u(ee+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ca | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ca | base.I64_extend_i32_u(h+8)
	ef = m.G1
	Fn217(m, ef+1881, h+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	ec = m.G2
	b9 = base.I64_extend_i32_u(ec+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b9 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b9 | base.I64_extend_i32_u(h+8)
	ed = m.G1
	Fn217(m, ed+1824, h+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+8)
	ep = m.G1
	Fn217(m, ep+1881, e+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	en = m.G2
	cc = base.I64_extend_i32_u(en+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cc | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cc | base.I64_extend_i32_u(e+8)
	eo = m.G1
	Fn217(m, eo+1881, e+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	el = m.G2
	cb = base.I64_extend_i32_u(el+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cb | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cb | base.I64_extend_i32_u(e+8)
	em = m.G1
	Fn217(m, em+1824, e+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bL = O
	goto ad
}
func Fn3462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, j, y, z, A, B, C, D, E, F, G, H, I, J, h int32
	var d, n, f, K, L, N, O, P, Q, R, S, o, p, T, U, V int32
	var W, X, Y, Z, k, aa, ab, ac, ad, q, r, ae, af, ag, ah, ai int32
	var aj, ak, al, i, e, s, g, am, an, ao, ap, aq, ar, as, at, t int32
	var u, au, av, aw, ax, ay, az, aA, l, aB, aC, aD, aE, v, w, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, b int32
	x = m.G0
	c = x - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch y {
	default:
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = *(*int32)(unsafe.Add(a, uint32(B)+12))
		D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+210219, 20)
		a = m.M
		b = D
	case 1:
		E = m.G1
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		H = *(*int32)(unsafe.Add(a, uint32(G)+12))
		I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+210239, 22)
		a = m.M
		b = I
	case 2:
		J = m.G1
		h = 1
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(n)+12))
		K = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, J+210261, 17)
		a = m.M
		if K != 0 {
			b = h
		} else {
			L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if L&128 != 0 {
				Y = m.G1
				Z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, Y+75296, 3)
				a = m.M
				if Z != 0 {
					b = h
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(c))) = d
					k = 1
					*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
					aa = m.G1
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
					ab = Fn840(m, c, aa+210278, 3)
					a = m.M
					if ab != 0 {
						b = k
					} else {
						ac = m.G1
						ad = Fn840(m, c, ac+209496, 2)
						a = m.M
						if ad != 0 {
							b = k
						} else {
							q = m.G1
							r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							ae = *(*int32)(unsafe.Add(a, uint32(q+603548+r<<2)))
							af = int32(*(*uint8)(unsafe.Add(a, uint32(q+491952+r))))
							ag = Fn840(m, c, ae, af)
							a = m.M
							if ag != 0 {
								b = k
							} else {
								ah = m.G1
								ai = Fn840(m, c, ah+75299, 2)
								a = m.M
								if ai == 0 {
									aj = m.G1
									ak = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, aj+208778, 1)
									a = m.M
									b = ak
								} else {
									b = 1
								}
							}
						}
					}
				}
			} else {
				N = m.G1
				O = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, N+75293, 3)
				a = m.M
				if O != 0 {
					b = h
				} else {
					P = m.G1
					Q = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, P+210278, 3)
					a = m.M
					if Q != 0 {
						b = h
					} else {
						R = m.G1
						S = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, R+209496, 2)
						a = m.M
						if S != 0 {
							b = h
						} else {
							o = m.G1
							p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							T = *(*int32)(unsafe.Add(a, uint32(o+603536+p<<2)))
							U = int32(*(*uint8)(unsafe.Add(a, uint32(o+491948+p))))
							V = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, T, U)
							a = m.M
							if V != 0 {
								b = h
							} else {
								W = m.G1
								X = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, W+75474, 2)
								a = m.M
								b = X
							}
						}
					}
				}
			}
		}
	case 3:
		al = m.G1
		i = 1
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = *(*int32)(unsafe.Add(a, uint32(s)+12))
		am = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, al+210281, 22)
		a = m.M
		if am != 0 {
			b = i
		} else {
			an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if an&128 != 0 {
				az = m.G1
				aA = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, az+75296, 3)
				a = m.M
				if aA != 0 {
					b = i
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(l)
					aB = m.G1
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
					aC = Fn840(m, c, aB+210278, 3)
					a = m.M
					if aC != 0 {
						b = l
					} else {
						aD = m.G1
						aE = Fn840(m, c, aD+209496, 2)
						a = m.M
						if aE != 0 {
							b = l
						} else {
							v = m.G1
							w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							aF = *(*int32)(unsafe.Add(a, uint32(v+603572+w<<2)))
							aG = int32(*(*uint8)(unsafe.Add(a, uint32(v+491960+w))))
							aH = Fn840(m, c, aF, aG)
							a = m.M
							if aH != 0 {
								b = l
							} else {
								aI = m.G1
								aJ = Fn840(m, c, aI+75299, 2)
								a = m.M
								if aJ == 0 {
									aK = m.G1
									aL = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, aK+208778, 1)
									a = m.M
									b = aL
								} else {
									b = 1
								}
							}
						}
					}
				}
			} else {
				ao = m.G1
				ap = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, ao+75293, 3)
				a = m.M
				if ap != 0 {
					b = i
				} else {
					aq = m.G1
					ar = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, aq+210278, 3)
					a = m.M
					if ar != 0 {
						b = i
					} else {
						as = m.G1
						at = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, as+209496, 2)
						a = m.M
						if at != 0 {
							b = i
						} else {
							t = m.G1
							u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
							au = *(*int32)(unsafe.Add(a, uint32(t+603560+u<<2)))
							av = int32(*(*uint8)(unsafe.Add(a, uint32(t+491956+u))))
							aw = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, au, av)
							a = m.M
							if aw != 0 {
								b = i
							} else {
								ax = m.G1
								ay = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, e, ax+75474, 2)
								a = m.M
								b = ay
							}
						}
					}
				}
			}
		}
	case 4:
		aM = m.G1
		aN = *(*int32)(unsafe.Add(a, uint32(l1)))
		aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
		aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, aM+210303, 16)
		a = m.M
		b = aQ
	}
	m.G0 = c + 16
	return b
}
func Fn3790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, b, d, aI, t, aJ, F, S, u, T, U, aK, V, W, aL, aM int32
	var aN, aO, X, aP, Y, aQ, aR, Z, aS, aa, ab, aT, c, aU, i, o int32
	var G, aV, f, aW, v, p, aX, ac, H, aY, ad, aZ, ae, a0, w, a1 int32
	var a2, a3, af, j, ag, k, ah, I, a4, ai, a5, a6, aj, ak, J, al int32
	var K, g, L, a7, am, a8, x, a9, ba, e, bb, y, bc, N, an, z int32
	var ao, ap, bd, aq, ar, be, bf, bg, bh, as, bi, at, bj, bk, au, bl int32
	var av, aw, l, ax, ay, A, bm, bn, O, bo, P, az, bp, bq, br, Q int32
	var aA, bs, bt, bu, bv, q, r, s, n, h, aB, B, bw, bx, C, R int32
	var aC, by, bz, aD, D, aE, bA, bB, bC, aF, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, aG, E, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de int64
	_, _ = aN, bg
	aH = m.G0
	b = aH - 320
	m.G0 = b
	d = b + 200
	aI = Fn3196(m, l1)
	a = m.M
	if aI != 92 {
		goto p
	}
	Fn3198(m, d, l1)
	a = m.M
q:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	Z = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Z == -1 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 320
	return
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+80))
	F = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(F) {
		goto s
	}
	u = 1
i:
	T = u + aJ
	if uint32(T) < uint32(u) {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if U == -1 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)+84))
	V = Fn3196(m, l1)
	a = m.M
	W = t + 80
	aL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL
	bE = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bE
	aM = Fn3196(m, l1)
	a = m.M
	aN = Fn3197(m, l1)
	a = m.M
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aO)
	X = 1
	aP = base.B2i32(V == 10)
	if V == 10 {
		goto v
	}
	Y = U + X
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aK + aP
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(d))) = -9223372023969873921
	goto q
s:
	if !(2048 <= uint32(F)) {
		u = 2
		goto i
	}
	if uint32(F) < 65536 {
		goto x
	}
	S = 4
y:
	u = S
	goto i
x:
	S = 3
	goto y
u:
	aR = m.G1
	Fn247(m, aR+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = m.G1
	Fn247(m, aQ+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = X
	goto w
r:
	aa = b + 120
	bT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	Fn3195(m, l1)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == c {
		goto z
	}
	aU = m.G0
	i = aU - 16
	m.G0 = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(aV)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	if f == 0 {
		goto d
	}
	if uint32(f) < uint32(o) {
		goto A
	}
	if f == o {
		goto d
	}
B:
	a1 = m.G1
	Fn258(m, G, o, f, o, a1+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 2147483649 < uint32(D) {
		goto a
	}
	if D < 0 {
		goto C
	}
	aE = 2
D:
	switch aE {
	case 0:
		goto a
	case 1:
		goto E
	default:
	}
	if D == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m.Env.Free(m, bA)
	a = m.M
F:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB == 0 {
		goto a
	}
	aF = b + 128
G:
	bD = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.Free(m, bD)
	a = m.M
	goto a
j:
	m.Env.Free(m, aD)
	a = m.M
	goto a
H:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	by = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = db
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bz
	dc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	goto a
f:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+140))
	E = *(*int64)(unsafe.Add(a, uint32(b)+132))
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 2147483649 < uint32(h) {
		goto J
	}
	aB = 4
K:
	switch aB {
	case 0:
		goto L
	default:
	case 3:
		goto M
	case 4:
		goto N
	}
	if c != 0 {
		goto O
	}
	R = 1
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	if 2147483649 < uint32(h) {
		goto a
	}
	if h < 0 {
		goto P
	}
	aC = 2
Q:
	switch aC {
	case 0:
		goto a
	case 1:
		goto R
	default:
	}
	if h == 0 {
		goto S
	}
	m.Env.Free(m, n)
	a = m.M
S:
	if r == 0 {
		goto a
	}
	aD = q
	goto j
T:
	e = b + 200
	bb = Fn3196(m, l1)
	a = m.M
	if bb != 92 {
		goto U
	}
	Fn3198(m, e, l1)
	a = m.M
V:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	au = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if au == -1 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	co = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
z:
	Fn3789(m, b+200, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cf
	goto e
X:
	if w != 45 {
		goto f
	}
	a2 = Fn3797(m, l1)
	a = m.M
	if a2 == 93 {
		goto f
	}
	a3 = Fn3797(m, l1)
	a = m.M
	if a3 == 45 {
		goto f
	}
	af = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+80))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == k {
		x = af
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+88))
	I = *(*int32)(unsafe.Add(a, uint32(j)+84))
	a4 = Fn3196(m, l1)
	a = m.M
	if a4 != 10 {
		goto Y
	}
	if I == -1 {
		goto Z
	}
	ai = 1
	aj = ai
	ak = I + ai
aa:
	J = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(J) {
		goto ab
	}
	K = 1
l:
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = ak
	g = K + ag
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = g
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto g
	}
	if uint32(g) < uint32(k) {
		goto ac
	}
	if g == k {
		goto g
	}
ad:
	a9 = m.G1
	Fn258(m, L, k, g, k, a9+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f == o {
		goto ae
	}
	v = G + f
	p = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if p <= -1 {
		goto af
	}
	w = p & 255
h:
	m.G0 = i + 16
	goto X
A:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(G+f))))
	if aW < -64 {
		goto B
	}
	goto d
ag:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	w = ad<<6 | a0&63 | H<<18&1835008
	goto h
ae:
	aZ = m.G2
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(aZ+32)<<32 | base.I64_extend_i32_u(i+4)
	ae = m.G1
	Fn217(m, ae+1099, i+8, ae+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	ac = aX & 63
	H = p & 31
	if !(4294967263 < uint32(p)) {
		w = H<<6 | ac
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	ad = ac<<6 | aY&63
	if 4294967280 <= uint32(p) {
		goto ag
	}
	w = ad | H<<12
	goto h
m:
	Fn3789(m, b+200, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b7
	goto e
ah:
	if x == 0 {
		goto m
	}
	Fn3195(m, l1)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	if ba != c {
		goto T
	}
	goto m
b:
	goto ah
Z:
	a6 = m.G1
	Fn247(m, a6+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ah != -1 {
		aj = ah + 1
		ak = I
		goto aa
	}
	a5 = m.G1
	Fn247(m, a5+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if !(2048 <= uint32(J)) {
		K = 2
		goto l
	}
	if uint32(J) < 65536 {
		goto ai
	}
	al = 4
aj:
	K = al
	goto l
ai:
	al = 3
	goto aj
g:
	if g == k {
		x = af
		goto b
	}
	am = 1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(L+g))))
	if -1 < a8 {
		x = am
		goto b
	}
	x = am
	goto b
ac:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(L+g))))
	if a7 < -64 {
		goto ad
	}
	goto g
U:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(y)+80))
	N = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(N) {
		goto ak
	}
	z = 1
n:
	ao = z + bc
	if uint32(ao) < uint32(z) {
		goto al
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if ap == -1 {
		goto am
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)+84))
	aq = Fn3196(m, l1)
	a = m.M
	ar = y + 80
	be = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = be
	cg = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = cg
	bf = Fn3196(m, l1)
	a = m.M
	bg = Fn3197(m, l1)
	a = m.M
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bh)
	as = 1
	bi = base.B2i32(aq == 10)
	if aq == 10 {
		goto an
	}
	at = ap + as
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bd + bi
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(e))) = -9223372023969873921
	goto V
ak:
	if !(2048 <= uint32(N)) {
		z = 2
		goto n
	}
	if uint32(N) < 65536 {
		goto ap
	}
	an = 4
aq:
	z = an
	goto n
ap:
	an = 3
	goto aq
am:
	bk = m.G1
	Fn247(m, bk+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bj = m.G1
	Fn247(m, bj+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	at = as
	goto ao
W:
	cv = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 2147483649 < uint32(av) {
		goto ar
	}
	aw = 4
as:
	switch aw {
	default:
		l = aa
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 2147483649 < uint32(ax) {
		goto ax
	}
	ay = 4
ay:
	switch ay {
	default:
		A = b + 272
	case 1, 2, 3:
		goto az
	case 4:
		goto aA
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	cC = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn3798(m, b+200, b+112, O, c)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	bo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bo
	P = *(*int32)(unsafe.Add(a, uint32(b)+204))
	az = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if az == -1 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bp
	cH = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cJ
	bq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bq
	cK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn3799(m, b+264)
	a = m.M
	goto a
aw:
	l = b + 140
	goto c
av:
	l = b + 112 | 4
	goto c
au:
	l = b + 112 | 4
	goto c
at:
	l = b + 112 | 4
	goto c
ar:
	aw = av + 2147483646
	goto as
aA:
	A = b + 292
	goto o
az:
	A = b + 268
	goto o
ax:
	ay = ax + 2147483646
	goto ay
aB:
	Fn3798(m, b+200, b+264, O, c)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	br = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aA != -1 {
		bs = *(*int32)(unsafe.Add(a, uint32(b)+260))
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bs
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+252))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(b)+244))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(b)+236))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cS
		bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bt
		cT = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cV
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	if uint32(P) <= uint32(Q) {
		goto I
	}
	Fn3776(m, b+200, O, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	bv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bv
	goto a
O:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = m.Env.Malloc(m, c)
	a = m.M
	if C == 0 {
		goto H
	}
	if c == 0 {
		R = C
		goto k
	}
	base.MemoryCopy(m, C, bx, c)
	R = C
	goto k
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114116
	B = b + 140
	c3 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c5
	bw = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bw
	goto a
M:
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(aG)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114117
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114113
	goto a
J:
	aB = h + 2147483646
	goto K
R:
	if n == 0 {
		goto a
	}
	aD = s
	goto j
P:
	aC = h ^ -2147483648
	goto Q
E:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bC == 0 {
		goto a
	}
	aF = aa
	goto G
C:
	aE = D ^ -2147483648
	goto D
}
func Fn3801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dX, b, dY, D, ae, a9, dZ, g, d0, aE, af, d1, cb, ba, d2, cc int32
	var d3, cd, d4, ag, d5, e, d6, c, ce, E, cf, F, cg, bb, d7, ch int32
	var d8, d9, ci, cj, bc, ck, bd, h, be, ea, cl, eb, aF, ec, ed, cm int32
	var cn, ee, G, ef, co, cp, d, i, eg, eh, ei, aG, bf, cq, ej, H int32
	var ah, bg, ek, j, el, aH, ai, em, cr, bh, en, cs, eo, ct, ep, aI int32
	var eq, cu, I, cv, J, cw, bi, er, cx, es, et, cy, cz, bj, cA, bk int32
	var k, bl, eu, cB, ev, aJ, ew, ex, ey, ez, eA, aK, bm, cC, cD, cE int32
	var K, eB, L, aj, bn, eC, l, eD, aL, ak, eE, cF, bo, eF, cG, eG int32
	var cH, eH, aM, eI, eJ, eK, N, al, bp, eL, n, eM, aN, am, eN, cI int32
	var bq, eO, cJ, eP, cK, eQ, O, eR, cL, aO, br, cM, eS, eT, P, an int32
	var bs, eU, o, eV, aP, ao, eW, cN, bt, eX, cO, eY, cP, eZ, ap, e0 int32
	var cQ, aQ, e1, bu, cR, e2, aR, e3, z, bv, cS, e4, cT, bw, e5, e6 int32
	var e7, e8, e9, f, fa, bx, Q, cU, R, cV, by, fb, cW, fc, fd, cX int32
	var cY, bz, cZ, bA, p, bB, fe, c0, ff, aS, fg, fh, aT, c1, bC, fi int32
	var S, aq, bD, fj, q, fk, aU, ar, fl, c2, bE, fm, c3, fn, c4, fo int32
	var aV, fp, fq, fr, T, as, bF, fs, r, ft, aW, at, fu, c5, bG, fv int32
	var c6, fw, c7, fx, U, fy, c8, aX, bH, c9, fz, fA, V, au, bI, fB int32
	var s, fC, aY, av, fD, da, bJ, fE, db, fF, dc, fG, aw, fH, fI, dd int32
	var fJ, bK, de, fK, aZ, fL, A, bL, df, fM, dg, bM, fN, fO, fP, fQ int32
	var fR, bN, B, fS, bO, dh, W, di, X, dj, bP, fT, dk, fU, fV, dl int32
	var dm, bQ, dn, bR, t, bS, fW, do, fX, a0, fY, fZ, bT, dp, f0, a1 int32
	var bU, f1, Y, ax, bV, f2, u, f3, a2, ay, f4, dq, bW, f5, dr, f6 int32
	var ds, f7, a3, f8, f9, ga, Z, az, bX, gb, v, gc, a4, aA, gd, dt int32
	var bY, ge, du, gf, dv, gg, aa, gh, dw, a5, bZ, dx, gi, gj, ab, aB int32
	var b0, gk, w, gl, a6, aC, gm, dy, b1, gn, dz, gp, dA, gq, aD, gr int32
	var dB, dC, gs, b2, dD, gt, a7, gu, C, b3, dE, gv, dF, b4, gw, gx int32
	var gy, gz, gA, x, gB, b5, ac, dG, ad, dH, b6, gC, dI, gD, gE, dJ int32
	var dK, b7, dL, b8, y, b9, gF, dM, gG, a8, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, dN, gP, gQ, gR, gS, gT, gU, gV, gW, dO, dP, ca, dQ, dR int32
	var gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, dS, g9, ha, dT, hb int64
	var hc, hd, dU, he, hf, hg, dV, hh, hi, hj, hk, hl, hm, hn, ho, hp int64
	var hq, hr, hs, dW, ht, hu, hv, hw, hx, hy int64
	dX = m.G0
	b = dX - 160
	m.G0 = b
	dY = m.G0
	D = dY - 16
	m.G0 = D
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(dZ)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	if g == 0 {
		goto h
	}
	if uint32(g) < uint32(ae) {
		goto af
	}
	if g == ae {
		goto h
	}
ag:
	d5 = m.G1
	Fn258(m, a9, ae, g, ae, d5+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if ag != 91 {
		goto ai
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	gY = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gY
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d6
	c = e + 80
	ce = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+80))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cf == F {
		aF = ce
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+84))
	d7 = Fn3196(m, l1)
	a = m.M
	if d7 != 10 {
		goto aj
	}
	if bb == -1 {
		goto ak
	}
	ch = 1
	ci = ch
	cj = bb + ch
al:
	bc = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bc) {
		goto am
	}
	bd = 1
M:
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(E)+84)) = cj
	h = bd + cf
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = h
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto i
	}
	if uint32(h) < uint32(F) {
		goto an
	}
	if h == F {
		goto i
	}
ao:
	ec = m.G1
	Fn258(m, be, F, h, F, ec+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if g == ae {
		goto ap
	}
	aE = a9 + g
	af = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if af <= -1 {
		goto aq
	}
	ag = af & 255
j:
	m.G0 = D + 16
	goto ah
af:
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(a9+g))))
	if d0 < -64 {
		goto ag
	}
	goto h
ar:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+3)))
	ag = cc<<6 | d4&63 | ba<<18&1835008
	goto j
ap:
	d3 = m.G2
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(d3+32)<<32 | base.I64_extend_i32_u(D+4)
	cd = m.G1
	Fn217(m, cd+1099, D+8, cd+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	cb = d1 & 63
	ba = af & 31
	if !(4294967263 < uint32(af)) {
		ag = ba<<6 | cb
		goto j
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	cc = cb<<6 | d2&63
	if 4294967280 <= uint32(af) {
		goto ar
	}
	ag = cc | ba<<12
	goto j
a:
	m.G0 = b + 160
	return
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = dP
	dQ = dO
as:
	Fn3767(m, ca)
	a = m.M
	dR = dQ + -1
	if dR != 0 {
		ca = ca + 88
		dQ = dR
		goto as
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gX == 0 {
		goto a
	}
	m.Env.Free(m, dP)
	a = m.M
	goto a
at:
	gV = m.G1
	gW = m.G1
	Fn296(m, gW+76355, 43, gV+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gT = m.G1
	gU = m.G1
	Fn296(m, gU+76355, 43, gT+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	gR = m.G1
	gS = m.G1
	Fn296(m, gS+76355, 43, gR+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gP = m.G1
	gQ = m.G1
	Fn296(m, gQ+76355, 43, gP+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cq = 0
	ej = m.G0
	H = ej - 16
	m.G0 = H
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(ek)+80))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	if j == cq {
		goto k
	}
	if uint32(j) < uint32(ah) {
		goto az
	}
	if j == ah {
		goto k
	}
aA:
	eq = m.G1
	Fn258(m, bg, ah, j, ah, eq+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gZ
	eg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	g0 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g0
	if i != 0 {
		goto aB
	}
	bf = 1
R:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = g3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 21474836478
	goto a
aC:
	Fn3195(m, l1)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cp != d {
		goto ay
	}
	i = cp
	goto Q
ai:
	cm = m.G1
	cn = 0
	ee = m.G0
	G = ee - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cm + 211384
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 24
	ef = m.G1
	co = ef + 534508
	Fn784(m, cn, G+8, co, G+12, co, cn, G, cm+536092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if aF != 0 {
		goto aC
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = ed
	goto Q
b:
	goto aD
ak:
	d9 = m.G1
	Fn247(m, d9+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if cg != -1 {
		ci = cg + 1
		cj = bb
		goto al
	}
	d8 = m.G1
	Fn247(m, d8+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if !(2048 <= uint32(bc)) {
		bd = 2
		goto M
	}
	if uint32(bc) < 65536 {
		goto aE
	}
	ck = 4
aF:
	bd = ck
	goto M
aE:
	ck = 3
	goto aF
i:
	if h == F {
		aF = ce
		goto b
	}
	cl = 1
	eb = int32(*(*int8)(unsafe.Add(a, uint32(be+h))))
	if -1 < eb {
		aF = cl
		goto b
	}
	aF = cl
	goto b
an:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(be+h))))
	if ea < -64 {
		goto ao
	}
	goto i
aB:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = m.Env.Malloc(m, i)
	a = m.M
	if aG == 0 {
		goto ax
	}
	if i == 0 {
		bf = aG
		goto R
	}
	base.MemoryCopy(m, aG, ei, i)
	bf = aG
	goto R
S:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	dS = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cD
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dS
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ha
	K = b + 36
	eB = m.G0
	L = eB - 16
	m.G0 = L
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(eC)+80))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	if l == cE {
		goto l
	}
	if uint32(l) < uint32(aj) {
		goto aG
	}
	if l == aj {
		goto l
	}
aH:
	eI = m.G1
	Fn258(m, bn, aj, l, aj, eI+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if aI != 94 {
		cC = cq
		goto S
	}
	cu = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cv == J {
		aJ = cu
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(I)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(I)+84))
	er = Fn3196(m, l1)
	a = m.M
	if er != 10 {
		goto aJ
	}
	if bi == -1 {
		goto aK
	}
	cx = 1
	cy = cx
	cz = bi + cx
aL:
	bj = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bj) {
		goto aM
	}
	bk = 1
T:
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = cy
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = cz
	k = bk + cv
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = k
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto m
	}
	if uint32(k) < uint32(J) {
		goto aN
	}
	if k == J {
		goto m
	}
aO:
	ew = m.G1
	Fn258(m, bl, J, k, J, ew+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if j == ah {
		goto aP
	}
	aH = bg + j
	ai = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if ai <= -1 {
		goto aQ
	}
	aI = ai & 255
n:
	m.G0 = H + 16
	goto aI
az:
	el = int32(*(*int8)(unsafe.Add(a, uint32(bg+j))))
	if el < -64 {
		goto aA
	}
	goto k
aR:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3)))
	aI = cs<<6 | ep&63 | bh<<18&1835008
	goto n
aP:
	eo = m.G2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(eo+32)<<32 | base.I64_extend_i32_u(H+4)
	ct = m.G1
	Fn217(m, ct+1099, H+8, ct+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	cr = em & 63
	bh = ai & 31
	if !(4294967263 < uint32(ai)) {
		aI = bh<<6 | cr
		goto n
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	cs = cr<<6 | en&63
	if 4294967280 <= uint32(ai) {
		goto aR
	}
	aI = cs | bh<<12
	goto n
U:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g4
	ey = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ez
	g5 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g5
	if d != 0 {
		goto aS
	}
	bm = 1
V:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = g8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 21474836478
	goto a
aT:
	if aJ == 0 {
		goto U
	}
	Fn3195(m, l1)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if ex != d {
		cC = 1
		goto S
	}
	goto U
c:
	goto aT
aK:
	et = m.G1
	Fn247(m, et+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if cw != -1 {
		cy = cw + 1
		cz = bi
		goto aL
	}
	es = m.G1
	Fn247(m, es+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	if !(2048 <= uint32(bj)) {
		bk = 2
		goto T
	}
	if uint32(bj) < 65536 {
		goto aU
	}
	cA = 4
aV:
	bk = cA
	goto T
aU:
	cA = 3
	goto aV
m:
	if k == J {
		aJ = cu
		goto c
	}
	cB = 1
	ev = int32(*(*int8)(unsafe.Add(a, uint32(bl+k))))
	if -1 < ev {
		aJ = cB
		goto c
	}
	aJ = cB
	goto c
aN:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(bl+k))))
	if eu < -64 {
		goto aO
	}
	goto m
aS:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = m.Env.Malloc(m, d)
	a = m.M
	if aK == 0 {
		goto aw
	}
	if d == 0 {
		bm = aK
		goto V
	}
	base.MemoryCopy(m, aK, eA, d)
	bm = aK
	goto V
o:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = gM
	hn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hr
	gN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gO
	hs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = hs
	dW = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dW
	dN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1114119
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(cC)
	ht = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = hy
	goto a
aW:
	f1 = m.G0
	Y = f1 - 16
	m.G0 = Y
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(f2)+80))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = u
	if u == 0 {
		goto p
	}
	if uint32(u) < uint32(ax) {
		goto aX
	}
	if u == ax {
		goto p
	}
aY:
	f8 = m.G1
	Fn258(m, bV, ax, u, ax, f8+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if aM != 45 {
		goto aW
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	eK = m.G0
	N = eK - 16
	m.G0 = N
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(eL)+80))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	if n == 0 {
		goto q
	}
	if uint32(n) < uint32(al) {
		goto a0
	}
	if n == al {
		goto q
	}
a1:
	eR = m.G1
	Fn258(m, bp, al, n, al, eR+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l == aj {
		goto a2
	}
	aL = bn + l
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if ak <= -1 {
		goto a3
	}
	aM = ak & 255
r:
	m.G0 = L + 16
	goto aZ
aG:
	eD = int32(*(*int8)(unsafe.Add(a, uint32(bn+l))))
	if eD < -64 {
		goto aH
	}
	goto l
a4:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+3)))
	aM = cG<<6 | eH&63 | bo<<18&1835008
	goto r
a2:
	eG = m.G2
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(eG+32)<<32 | base.I64_extend_i32_u(L+4)
	cH = m.G1
	Fn217(m, cH+1099, L+8, cH+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	cF = eE & 63
	bo = ak & 31
	if !(4294967263 < uint32(ak)) {
		aM = bo<<6 | cF
		goto r
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	cG = cF<<6 | eF&63
	if 4294967280 <= uint32(ak) {
		goto a4
	}
	aM = cG | bo<<12
	goto r
s:
	br = aO + eJ
	if uint32(br) < uint32(aO) {
		goto P
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if cM == -1 {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eT = m.G0
	P = eT - 16
	m.G0 = P
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(eU)+80))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = o
	if o == 0 {
		goto t
	}
	if uint32(o) < uint32(an) {
		goto a5
	}
	if o == an {
		goto t
	}
a6:
	e0 = m.G1
	Fn258(m, bs, an, o, an, e0+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	if 2048 <= uint32(O) {
		goto a8
	}
	aO = 2
	goto s
a9:
	if 128 <= uint32(O) {
		goto a7
	}
	aO = 1
	goto s
q:
	if n == al {
		goto ba
	}
	aN = bp + n
	am = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if am <= -1 {
		goto bb
	}
	O = am & 255
u:
	m.G0 = N + 16
	goto a9
a0:
	eM = int32(*(*int8)(unsafe.Add(a, uint32(bp+n))))
	if eM < -64 {
		goto a1
	}
	goto q
bc:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	O = cJ<<6 | eQ&63 | bq<<18&1835008
	goto u
ba:
	eP = m.G2
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(eP+32)<<32 | base.I64_extend_i32_u(N+4)
	cK = m.G1
	Fn217(m, cK+1099, N+8, cK+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	cI = eN & 63
	bq = am & 31
	if !(4294967263 < uint32(am)) {
		O = bq<<6 | cI
		goto u
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	cJ = cI<<6 | eO&63
	if 4294967280 <= uint32(am) {
		goto bc
	}
	O = cJ | bq<<12
	goto u
a8:
	if uint32(O) < 65536 {
		goto bd
	}
	cL = 4
be:
	aO = cL
	goto s
bd:
	cL = 3
	goto be
bf:
	dT = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(K))) = dT
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	aQ = 1
	e1 = base.B2i32(ap == 10)
	if ap == 10 {
		goto bg
	}
	bu = cM + aQ
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	cR = eS + e1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e2 != 0 {
		f = 4
		goto W
	}
	aR = b + 24
	e3 = m.G0
	z = e3 - 16
	m.G0 = z
	bv = 4
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cT = cS << 1
	if uint32(bv) < uint32(cT) {
		goto bi
	}
	bw = bv
bj:
	Fn3691(m, z+bv, cS, e4, bw, 4, 88)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if e5 != 1 {
		goto bk
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, e6, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if o == an {
		goto bl
	}
	aP = bs + o
	ao = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if ao <= -1 {
		goto bm
	}
	ap = ao & 255
v:
	m.G0 = P + 16
	goto bf
a5:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(bs+o))))
	if eV < -64 {
		goto a6
	}
	goto t
bn:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+3)))
	ap = cO<<6 | eZ&63 | bt<<18&1835008
	goto v
bl:
	eY = m.G2
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = base.I64_extend_i32_u(eY+32)<<32 | base.I64_extend_i32_u(P+4)
	cP = m.G1
	Fn217(m, cP+1099, P+8, cP+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	cN = eW & 63
	bt = ao & 31
	if !(4294967263 < uint32(ao)) {
		ap = bt<<6 | cN
		goto v
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	cO = cN<<6 | eX&63
	if 4294967280 <= uint32(ao) {
		goto bn
	}
	ap = cO | bt<<12
	goto v
bg:
	bu = aQ
	goto bh
W:
	*(*int64)(unsafe.Add(a, uint32(f))) = 193274642433
	hb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hb
	fa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fa
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cU == R {
		aS = bx
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	by = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	fb = Fn3196(m, l1)
	a = m.M
	if fb != 10 {
		goto bo
	}
	if by == -1 {
		goto bp
	}
	cW = 1
	cX = cW
	cY = by + cW
bq:
	bz = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bz) {
		goto br
	}
	bA = 1
X:
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = cX
	*(*int32)(unsafe.Add(a, uint32(Q)+84)) = cY
	p = bA + cU
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = p
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto w
	}
	if uint32(p) < uint32(R) {
		goto bs
	}
	if p == R {
		goto w
	}
bt:
	fg = m.G1
	Fn258(m, bB, R, p, R, fg+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = e9
	goto W
bi:
	bw = cT
	goto bj
bk:
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bw
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = e8
	m.G0 = z + 16
	goto bu
x:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	dU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp
	if d != 0 {
		goto bv
	}
	bU = 1
Y:
	he = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = hg
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	dO = bT
	goto N
bw:
	if aS == 0 {
		bT = aQ
		goto x
	}
	Fn3195(m, l1)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if fh == d {
		bT = aQ
		goto x
	}
	aT = 1
	c1 = f
	bC = 0
bx:
	fi = m.G0
	S = fi - 16
	m.G0 = S
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(fj)+80))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = q
	if q == 0 {
		goto y
	}
	if uint32(q) < uint32(aq) {
		goto by
	}
	if q == aq {
		goto y
	}
bz:
	fp = m.G1
	Fn258(m, bD, aq, q, aq, fp+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto bw
bp:
	fd = m.G1
	Fn247(m, fd+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if cV != -1 {
		cX = cV + 1
		cY = by
		goto bq
	}
	fc = m.G1
	Fn247(m, fc+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if !(2048 <= uint32(bz)) {
		bA = 2
		goto X
	}
	if uint32(bz) < 65536 {
		goto bA
	}
	cZ = 4
bB:
	bA = cZ
	goto X
bA:
	cZ = 3
	goto bB
w:
	if p == R {
		aS = bx
		goto d
	}
	c0 = 1
	ff = int32(*(*int8)(unsafe.Add(a, uint32(bB+p))))
	if -1 < ff {
		aS = c0
		goto d
	}
	aS = c0
	goto d
bs:
	fe = int32(*(*int8)(unsafe.Add(a, uint32(bB+p))))
	if fe < -64 {
		goto bt
	}
	goto w
bC:
	bT = aT + 1
	goto x
bD:
	if aV != 45 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	fr = m.G0
	T = fr - 16
	m.G0 = T
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(fs)+80))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	if r == 0 {
		goto z
	}
	if uint32(r) < uint32(as) {
		goto bE
	}
	if r == as {
		goto z
	}
bF:
	fy = m.G1
	Fn258(m, bF, as, r, as, fy+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if q == aq {
		goto bG
	}
	aU = bD + q
	ar = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if ar <= -1 {
		goto bH
	}
	aV = ar & 255
A:
	m.G0 = S + 16
	goto bD
by:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(bD+q))))
	if fk < -64 {
		goto bz
	}
	goto y
bI:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+3)))
	aV = c3<<6 | fo&63 | bE<<18&1835008
	goto A
bG:
	fn = m.G2
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = base.I64_extend_i32_u(fn+32)<<32 | base.I64_extend_i32_u(S+4)
	c4 = m.G1
	Fn217(m, c4+1099, S+8, c4+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	c2 = fl & 63
	bE = ar & 31
	if !(4294967263 < uint32(ar)) {
		aV = bE<<6 | c2
		goto A
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	c3 = c2<<6 | fm&63
	if 4294967280 <= uint32(ar) {
		goto bI
	}
	aV = c3 | bE<<12
	goto A
B:
	bH = aX + fq
	if uint32(bH) < uint32(aX) {
		goto P
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if c9 == -1 {
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fA = m.G0
	V = fA - 16
	m.G0 = V
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(fB)+80))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = s
	if s == 0 {
		goto C
	}
	if uint32(s) < uint32(au) {
		goto bJ
	}
	if s == au {
		goto C
	}
bK:
	fH = m.G1
	Fn258(m, bI, au, s, au, fH+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if 2048 <= uint32(U) {
		goto bM
	}
	aX = 2
	goto B
bN:
	if 128 <= uint32(U) {
		goto bL
	}
	aX = 1
	goto B
z:
	if r == as {
		goto bO
	}
	aW = bF + r
	at = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if at <= -1 {
		goto bP
	}
	U = at & 255
D:
	m.G0 = T + 16
	goto bN
bE:
	ft = int32(*(*int8)(unsafe.Add(a, uint32(bF+r))))
	if ft < -64 {
		goto bF
	}
	goto z
bQ:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+3)))
	U = c6<<6 | fx&63 | bG<<18&1835008
	goto D
bO:
	fw = m.G2
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(fw+32)<<32 | base.I64_extend_i32_u(T+4)
	c7 = m.G1
	Fn217(m, c7+1099, T+8, c7+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	c5 = fu & 63
	bG = at & 31
	if !(4294967263 < uint32(at)) {
		U = bG<<6 | c5
		goto D
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	c6 = c5<<6 | fv&63
	if 4294967280 <= uint32(at) {
		goto bQ
	}
	U = c6 | bG<<12
	goto D
bM:
	if uint32(U) < 65536 {
		goto bR
	}
	c8 = 4
bS:
	aX = c8
	goto B
bR:
	c8 = 3
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	fI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fI
	hc = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hc
	dd = 1
	fJ = base.B2i32(aw == 10)
	if aw == 10 {
		goto bU
	}
	bK = c9 + dd
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	de = fz + fJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de
	fK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT != fK {
		bN = c1
		goto Z
	}
	aZ = b + 24
	fL = m.G0
	A = fL - 16
	m.G0 = A
	bL = 4
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	dg = df << 1
	if uint32(bL) < uint32(dg) {
		goto bW
	}
	bM = bL
bX:
	Fn3691(m, A+bL, df, fM, bM, 4, 88)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if fN != 1 {
		goto bY
	}
	fO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn257(m, fO, fP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if s == au {
		goto bZ
	}
	aY = bI + s
	av = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if av <= -1 {
		goto b0
	}
	aw = av & 255
E:
	m.G0 = V + 16
	goto bT
bJ:
	fC = int32(*(*int8)(unsafe.Add(a, uint32(bI+s))))
	if fC < -64 {
		goto bK
	}
	goto C
b1:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+3)))
	aw = db<<6 | fG&63 | bJ<<18&1835008
	goto E
bZ:
	fF = m.G2
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(fF+32)<<32 | base.I64_extend_i32_u(V+4)
	dc = m.G1
	Fn217(m, dc+1099, V+8, dc+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	da = fD & 63
	bJ = av & 31
	if !(4294967263 < uint32(av)) {
		aw = bJ<<6 | da
		goto E
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	db = da<<6 | fE&63
	if 4294967280 <= uint32(av) {
		goto b1
	}
	aw = db | bJ<<12
	goto E
bU:
	bK = dd
	goto bV
Z:
	B = bN + bC
	*(*int64)(unsafe.Add(a, uint32(B+88))) = 193274642433
	hd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(B+96))) = hd
	fS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(B+104))) = fS
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(B+120))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(B+116))) = bK
	*(*int32)(unsafe.Add(a, uint32(B+112))) = de
	*(*int32)(unsafe.Add(a, uint32(B+108))) = bH
	dh = aT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dh
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(W)+80))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if di == X {
		a0 = bO
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(W)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+84))
	fT = Fn3196(m, l1)
	a = m.M
	if fT != 10 {
		goto b2
	}
	if bP == -1 {
		goto b3
	}
	dk = 1
	dl = dk
	dm = bP + dk
b4:
	bQ = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bQ) {
		goto b5
	}
	bR = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = dl
	*(*int32)(unsafe.Add(a, uint32(W)+84)) = dm
	t = bR + di
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = t
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == 0 {
		goto F
	}
	if uint32(t) < uint32(X) {
		goto b6
	}
	if t == X {
		goto F
	}
b7:
	fY = m.G1
	Fn258(m, bS, X, t, X, fY+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = fR
	goto Z
bW:
	bM = dg
	goto bX
bY:
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bM
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = fQ
	m.G0 = A + 16
	goto b8
ab:
	goto bC
b9:
	if a0 == 0 {
		goto ab
	}
	Fn3195(m, l1)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if fZ != d {
		aT = dh
		c1 = bN
		bC = bC + 88
		goto bx
	}
	goto ab
e:
	goto b9
b3:
	fV = m.G1
	Fn247(m, fV+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	if dj != -1 {
		dl = dj + 1
		dm = bP
		goto b4
	}
	fU = m.G1
	Fn247(m, fU+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	if !(2048 <= uint32(bQ)) {
		bR = 2
		goto aa
	}
	if uint32(bQ) < 65536 {
		goto ca
	}
	dn = 4
cb:
	bR = dn
	goto aa
ca:
	dn = 3
	goto cb
F:
	if t == X {
		a0 = bO
		goto e
	}
	do = 1
	fX = int32(*(*int8)(unsafe.Add(a, uint32(bS+t))))
	if -1 < fX {
		a0 = do
		goto e
	}
	a0 = do
	goto e
b6:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(bS+t))))
	if fW < -64 {
		goto b7
	}
	goto F
bv:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = m.Env.Malloc(m, d)
	a = m.M
	if a1 == 0 {
		goto av
	}
	if d == 0 {
		bU = a1
		goto Y
	}
	base.MemoryCopy(m, a1, f0, d)
	bU = a1
	goto Y
cc:
	if a3 != 93 {
		goto o
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ga = m.G0
	Z = ga - 16
	m.G0 = Z
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(gb)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	if v == 0 {
		goto G
	}
	if uint32(v) < uint32(az) {
		goto cd
	}
	if v == az {
		goto G
	}
ce:
	gh = m.G1
	Fn258(m, bX, az, v, az, gh+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if u == ax {
		goto cf
	}
	a2 = bV + u
	ay = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	if ay <= -1 {
		goto cg
	}
	a3 = ay & 255
H:
	m.G0 = Y + 16
	goto cc
aX:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(bV+u))))
	if f3 < -64 {
		goto aY
	}
	goto p
ch:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+3)))
	a3 = dr<<6 | f7&63 | bW<<18&1835008
	goto H
cf:
	f6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = base.I64_extend_i32_u(f6+32)<<32 | base.I64_extend_i32_u(Y+4)
	ds = m.G1
	Fn217(m, ds+1099, Y+8, ds+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	dq = f4 & 63
	bW = ay & 31
	if !(4294967263 < uint32(ay)) {
		a3 = bW<<6 | dq
		goto H
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+2)))
	dr = dq<<6 | f5&63
	if 4294967280 <= uint32(ay) {
		goto ch
	}
	a3 = dr | bW<<12
	goto H
I:
	bZ = a5 + f9
	if uint32(bZ) < uint32(a5) {
		goto au
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if dx == -1 {
		goto at
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)+84))
	gj = m.G0
	ab = gj - 16
	m.G0 = ab
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(gk)+80))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = w
	if w == 0 {
		goto J
	}
	if uint32(w) < uint32(aB) {
		goto ci
	}
	if w == aB {
		goto J
	}
cj:
	gr = m.G1
	Fn258(m, b0, aB, w, aB, gr+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	if 2048 <= uint32(aa) {
		goto cl
	}
	a5 = 2
	goto I
cm:
	if 128 <= uint32(aa) {
		goto ck
	}
	a5 = 1
	goto I
G:
	if v == az {
		goto cn
	}
	a4 = bX + v
	aA = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if aA <= -1 {
		goto co
	}
	aa = aA & 255
K:
	m.G0 = Z + 16
	goto cm
cd:
	gc = int32(*(*int8)(unsafe.Add(a, uint32(bX+v))))
	if gc < -64 {
		goto ce
	}
	goto G
cp:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+3)))
	aa = du<<6 | gg&63 | bY<<18&1835008
	goto K
cn:
	gf = m.G2
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = base.I64_extend_i32_u(gf+32)<<32 | base.I64_extend_i32_u(Z+4)
	dv = m.G1
	Fn217(m, dv+1099, Z+8, dv+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	dt = gd & 63
	bY = aA & 31
	if !(4294967263 < uint32(aA)) {
		aa = bY<<6 | dt
		goto K
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	du = dt<<6 | ge&63
	if 4294967280 <= uint32(aA) {
		goto cp
	}
	aa = du | bY<<12
	goto K
cl:
	if uint32(aa) < 65536 {
		goto cq
	}
	dw = 4
cr:
	a5 = dw
	goto I
cq:
	dw = 3
	goto cr
cs:
	dV = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(K))) = dV
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	dC = 1
	gs = base.B2i32(aD == 10)
	if aD == 10 {
		goto ct
	}
	b2 = dx + dC
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	dD = gi + gs
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dD
	gt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gt != 0 {
		x = 4
		goto ac
	}
	a7 = b + 24
	gu = m.G0
	C = gu - 16
	m.G0 = C
	b3 = 4
	dE = *(*int32)(unsafe.Add(a, uint32(a7)))
	gv = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dF = dE << 1
	if uint32(b3) < uint32(dF) {
		goto cv
	}
	b4 = b3
cw:
	Fn3691(m, C+b3, dE, gv, b4, 4, 88)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if gw != 1 {
		goto cx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, gx, gy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if w == aB {
		goto cy
	}
	a6 = b0 + w
	aC = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if aC <= -1 {
		goto cz
	}
	aD = aC & 255
L:
	m.G0 = ab + 16
	goto cs
ci:
	gl = int32(*(*int8)(unsafe.Add(a, uint32(b0+w))))
	if gl < -64 {
		goto cj
	}
	goto J
cA:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+3)))
	aD = dz<<6 | gq&63 | b1<<18&1835008
	goto L
cy:
	gp = m.G2
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(gp+32)<<32 | base.I64_extend_i32_u(ab+4)
	dA = m.G1
	Fn217(m, dA+1099, ab+8, dA+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	dy = gm & 63
	b1 = aC & 31
	if !(4294967263 < uint32(aC)) {
		aD = b1<<6 | dy
		goto L
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+2)))
	dz = dy<<6 | gn&63
	if 4294967280 <= uint32(aC) {
		goto cA
	}
	aD = dz | b1<<12
	goto L
ct:
	b2 = dC
	goto cu
ac:
	*(*int64)(unsafe.Add(a, uint32(x))) = 399433072641
	hh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = hh
	gB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = gB
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+32)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dG == ad {
		a8 = b5
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	gC = Fn3196(m, l1)
	a = m.M
	if gC != 10 {
		goto cB
	}
	if b6 == -1 {
		goto cC
	}
	dI = 1
	dJ = dI
	dK = b6 + dI
cD:
	b7 = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(b7) {
		goto cE
	}
	b8 = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(ac)+84)) = dK
	y = b8 + dG
	*(*int32)(unsafe.Add(a, uint32(ac)+80)) = y
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto g
	}
	if uint32(y) < uint32(ad) {
		goto cF
	}
	if y == ad {
		goto g
	}
cG:
	gH = m.G1
	Fn258(m, b9, ad, y, ad, gH+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = gA
	goto ac
cv:
	b4 = dF
	goto cw
cx:
	gz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = gz
	m.G0 = C + 16
	goto cH
ae:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hi
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gK
	hj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = hj
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn3776(m, l0+32, gL, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	hk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = hm
	dO = 1
	goto N
cI:
	if a8 == 0 {
		goto ae
	}
	Fn3195(m, l1)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(c)))
	if gI != d {
		goto o
	}
	goto ae
f:
	goto cI
cC:
	gE = m.G1
	Fn247(m, gE+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	if dH != -1 {
		dJ = dH + 1
		dK = b6
		goto cD
	}
	gD = m.G1
	Fn247(m, gD+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	if !(2048 <= uint32(b7)) {
		b8 = 2
		goto ad
	}
	if uint32(b7) < 65536 {
		goto cJ
	}
	dL = 4
cK:
	b8 = dL
	goto ad
cJ:
	dL = 3
	goto cK
g:
	if y == ad {
		a8 = b5
		goto f
	}
	dM = 1
	gG = int32(*(*int8)(unsafe.Add(a, uint32(b9+y))))
	if -1 < gG {
		a8 = dM
		goto f
	}
	a8 = dM
	goto f
cF:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(b9+y))))
	if gF < -64 {
		goto cG
	}
	goto g
	goto g
}
func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, cw, b, d, cx, bi, cy, cz, cA, g, c, cB, x, at, cC, n int32
	var cD, Z, K, cE, bj, au, cF, bk, cG, bl, cH, L, cI, cJ, y, N int32
	var av, cK, o, cL, aa, O, cM, bm, aw, cN, bn, cO, bo, cP, e, cQ int32
	var ab, bp, z, cR, ac, bq, cS, v, ax, br, bs, cT, bt, bu, ay, az int32
	var cU, cV, cW, cX, cY, h, aA, bv, bw, bx, cZ, c0, c1, c2, ad, by int32
	var bz, A, bA, B, bB, aB, c3, bC, c4, c5, bD, bE, aC, bF, aD, p int32
	var aE, c6, bG, c7, ae, c8, c9, bH, da, C, P, aF, db, q, dc, af int32
	var Q, dd, bI, aG, de, bJ, df, bK, dg, R, dh, di, ag, aH, dj, D int32
	var S, aI, dk, r, dl, ah, T, dm, bL, aJ, dn, bM, do, bN, dp, f int32
	var dq, dr, bO, E, ds, ai, bP, dt, w, aK, bQ, bR, du, bS, bT, aL int32
	var aM, dv, dw, dx, dy, dz, i, aN, bU, dA, bV, bW, dB, dC, dD, bX int32
	var dE, dF, aj, dG, dH, dI, dJ, F, U, aO, dK, s, dL, ak, V, dM int32
	var bY, aP, dN, bZ, dO, b0, dP, G, dQ, b1, al, b2, b3, dR, dS, H int32
	var W, aQ, dT, t, dU, am, X, dV, b4, aR, dW, b5, dX, b6, dY, Y int32
	var dZ, d0, d1, an, aS, d2, b7, d3, b8, d4, d5, d6, d7, b9, I, ca int32
	var J, cb, aT, d8, cc, d9, ea, cd, ce, aU, cf, aV, u, aW, eb, cg int32
	var ec, ao, ed, aX, ch, ci, ee, cj, ck, l, j, aY, ap, aZ, a0, aq int32
	var cl, a1, ar, a2, a3, cm, a4, a5, cn, a6, a7, co, cp, a8, a9, cq int32
	var ba, bb, cr, bc, bd, cs, be, bf, k, ct, ef, eg, eh, ei, ej, ek int32
	var as, bg, el int32
	var em, cu, en, eo, ep, eq, er, cv, es, et, eu, ev, ew, ex, ey, ez int64
	bh = l2
	cw = m.G0
	b = cw - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cx != 0 {
		goto L
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	cy = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	em = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	cz = m.G1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+492268+bh&255))))
	g = d + 80
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = m.G0
	x = cB - 16
	m.G0 = x
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(cC)+80))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	if n == bi {
		goto g
	}
	if uint32(n) < uint32(c) {
		goto M
	}
	if n == c {
		goto g
	}
N:
	cI = m.G1
	Fn258(m, at, c, n, c, cI+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	el = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = el + 1
	m.G0 = b + 64
	return
P:
	b9 = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(I)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ca == J {
		ao = b9
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(I)+84))
	d8 = Fn3196(m, l1)
	a = m.M
	if d8 != 10 {
		goto Q
	}
	if aT == -1 {
		goto R
	}
	cc = 1
	cd = cc
	ce = aT + cc
S:
	aU = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aU) {
		goto T
	}
	aV = 1
y:
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = cd
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = ce
	u = aV + ca
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = u
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto h
	}
	if uint32(u) < uint32(J) {
		goto U
	}
	if u == J {
		goto h
	}
V:
	ed = m.G1
	Fn258(m, aW, J, u, J, ed+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	dJ = m.G0
	F = dJ - 16
	m.G0 = F
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(dK)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	if s == 0 {
		goto i
	}
	if uint32(s) < uint32(U) {
		goto W
	}
	if s == U {
		goto i
	}
X:
	dQ = m.G1
	Fn258(m, aO, U, s, U, dQ+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dE = m.G1
	dF = m.G0
	aj = dF - 16
	m.G0 = aj
	dG = m.G2
	*(*int64)(unsafe.Add(a, uint32(aj))) = base.I64_extend_i32_u(dG+69)<<32 | base.I64_extend_i32_u(aj+15)
	dH = m.G1
	Fn217(m, dH+3861, aj, dE+535900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cJ = m.G0
	y = cJ - 16
	m.G0 = y
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(cK)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	if o == 0 {
		goto j
	}
	if uint32(o) < uint32(N) {
		goto Y
	}
	if o == N {
		goto j
	}
Z:
	cQ = m.G1
	Fn258(m, av, N, o, N, cQ+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if uint32(L+-48) < 10 {
		goto A
	}
	switch L + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto A
	default:
		goto z
	}
g:
	if n == c {
		goto ab
	}
	Z = at + n
	K = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if K <= -1 {
		goto ac
	}
	L = K & 255
k:
	m.G0 = x + 16
	goto aa
M:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(at+n))))
	if cD < -64 {
		goto N
	}
	goto g
ad:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	L = bk<<6 | cH&63 | au<<18&1835008
	goto k
ab:
	cG = m.G2
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(cG+32)<<32 | base.I64_extend_i32_u(x+4)
	bl = m.G1
	Fn217(m, bl+1099, x+8, bl+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	bj = cE & 63
	au = K & 31
	if !(4294967263 < uint32(K)) {
		L = au<<6 | bj
		goto k
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	bk = bj<<6 | cF&63
	if 4294967280 <= uint32(K) {
		goto ad
	}
	L = bk | au<<12
	goto k
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if 128 <= uint32(e) {
		goto af
	}
	z = 1
B:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(z) <= uint32(cR-ab) {
		goto C
	}
	ac = d + 68
	bq = 1
	cS = m.G0
	v = cS - 16
	m.G0 = v
	ax = z + ab
	if uint32(z) <= uint32(ax) {
		goto ag
	}
	br = 0
	Fn257(m, br, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if o == N {
		goto ah
	}
	aa = av + o
	O = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if O <= -1 {
		goto ai
	}
	e = O & 255
l:
	m.G0 = y + 16
	goto ae
Y:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(av+o))))
	if cL < -64 {
		goto Z
	}
	goto j
aj:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	e = bn<<6 | cP&63 | aw<<18&1835008
	goto l
ah:
	cO = m.G2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(cO+32)<<32 | base.I64_extend_i32_u(y+4)
	bo = m.G1
	Fn217(m, bo+1099, y+8, bo+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	bm = cM & 63
	aw = O & 31
	if !(4294967263 < uint32(O)) {
		e = aw<<6 | bm
		goto l
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	bn = bm<<6 | cN&63
	if 4294967280 <= uint32(O) {
		goto aj
	}
	e = bn | aw<<12
	goto l
af:
	if !(2048 <= uint32(e)) {
		z = 2
		goto B
	}
	if uint32(e) < 65536 {
		goto ak
	}
	bp = 4
al:
	z = bp
	goto B
ak:
	bp = 3
	goto al
C:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	h = cY + ab
	if uint32(e) < 128 {
		goto am
	}
	aA = e&63 | -128
	bv = int32(uint32(e) >> 6)
	if uint32(e) < 2048 {
		goto an
	}
	bw = int32(uint32(e) >> 12)
	bx = bv&63 | -128
	if uint32(e) < 65536 {
		goto ao
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bx)
	cZ = bw&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cZ)
	c0 = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c0)
m:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = z + ab
	ad = d + 68
	by = cA + -1
ap:
	bz = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+80))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA == B {
		ae = bz
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+84))
	c3 = Fn3196(m, l1)
	a = m.M
	if c3 != 10 {
		goto aq
	}
	if aB == -1 {
		goto ar
	}
	bC = 1
	bD = bC
	bE = aB + bC
as:
	aC = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aC) {
		goto at
	}
	aD = 1
D:
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bD
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = bE
	p = aD + bA
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = p
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto n
	}
	if uint32(p) < uint32(B) {
		goto au
	}
	if p == B {
		goto n
	}
av:
	c8 = m.G1
	Fn258(m, aE, B, p, B, c8+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	goto C
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	cT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bt = 8
	bu = bs << 1
	if uint32(ax) < uint32(bu) {
		goto ax
	}
	ay = ax
ay:
	if uint32(ay) < uint32(bt) {
		goto az
	}
	az = ay
aA:
	Fn3691(m, v+4, bs, cT, az, bq, bq)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cU != 1 {
		goto aB
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, cV, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ay = bu
	goto ay
az:
	az = bt
	goto aA
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = az
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cX
	m.G0 = v + 16
	goto aw
am:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	goto m
an:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aA)
	c2 = bv | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c2)
	goto m
ao:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bx)
	c1 = bw | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c1)
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = E + ai
	bX = by + -1
	if bX == 0 {
		goto P
	}
	by = bX
	goto ap
aC:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	goto f
aD:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dj = m.G0
	D = dj - 16
	m.G0 = D
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(dk)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	if r == 0 {
		goto o
	}
	if uint32(r) < uint32(S) {
		goto aE
	}
	if r == S {
		goto o
	}
aF:
	dq = m.G1
	Fn258(m, aI, S, r, S, dq+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	en = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ep
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto c
aG:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.Env.Malloc(m, c)
	a = m.M
	if ag == 0 {
		goto aD
	}
	if c == 0 {
		aH = ag
		goto p
	}
	base.MemoryCopy(m, ag, di, c)
	aH = ag
	goto p
aH:
	da = m.G0
	C = da - 16
	m.G0 = C
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(db)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	if q == 0 {
		goto q
	}
	if uint32(q) < uint32(P) {
		goto aI
	}
	if q == P {
		goto q
	}
aJ:
	dh = m.G1
	Fn258(m, aF, P, q, P, dh+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	cu = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	if c != 0 {
		goto aG
	}
	aH = 1
	goto p
aK:
	if ae == 0 {
		goto F
	}
	Fn3195(m, l1)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c9 != c {
		goto aH
	}
	goto F
e:
	goto aK
ar:
	c5 = m.G1
	Fn247(m, c5+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if bB != -1 {
		bD = bB + 1
		bE = aB
		goto as
	}
	c4 = m.G1
	Fn247(m, c4+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if !(2048 <= uint32(aC)) {
		aD = 2
		goto D
	}
	if uint32(aC) < 65536 {
		goto aL
	}
	bF = 4
aM:
	aD = bF
	goto D
aL:
	bF = 3
	goto aM
n:
	if p == B {
		ae = bz
		goto e
	}
	bG = 1
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(aE+p))))
	if -1 < c7 {
		ae = bG
		goto e
	}
	ae = bG
	goto e
au:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(aE+p))))
	if c6 < -64 {
		goto av
	}
	goto n
aN:
	if uint32(R+-48) < 10 {
		goto E
	}
	switch R + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto E
	default:
		goto z
	}
q:
	if q == P {
		goto aO
	}
	af = aF + q
	Q = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if Q <= -1 {
		goto aP
	}
	R = Q & 255
r:
	m.G0 = C + 16
	goto aN
aI:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(aF+q))))
	if dc < -64 {
		goto aJ
	}
	goto q
aQ:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	R = bJ<<6 | dg&63 | aG<<18&1835008
	goto r
aO:
	df = m.G2
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(df+32)<<32 | base.I64_extend_i32_u(C+4)
	bK = m.G1
	Fn217(m, bK+1099, C+8, bK+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bI = dd & 63
	aG = Q & 31
	if !(4294967263 < uint32(Q)) {
		R = aG<<6 | bI
		goto r
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bJ = bI<<6 | de&63
	if 4294967280 <= uint32(Q) {
		goto aQ
	}
	R = bJ | aG<<12
	goto r
s:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(E) <= uint32(ds-ai) {
		goto G
	}
	bP = 1
	dt = m.G0
	w = dt - 16
	m.G0 = w
	aK = E + ai
	if uint32(E) <= uint32(aK) {
		goto aR
	}
	bQ = 0
	Fn257(m, bQ, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if 2048 <= uint32(f) {
		goto aT
	}
	E = 2
	goto s
aU:
	dr = base.B2i32(uint32(f) < 128)
	if dr == 0 {
		goto aS
	}
	E = 1
	goto s
o:
	if r == S {
		goto aV
	}
	ah = aI + r
	T = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if T <= -1 {
		goto aW
	}
	f = T & 255
t:
	m.G0 = D + 16
	goto aU
aE:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aI+r))))
	if dl < -64 {
		goto aF
	}
	goto o
aX:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	f = bM<<6 | dp&63 | aJ<<18&1835008
	goto t
aV:
	do = m.G2
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(do+32)<<32 | base.I64_extend_i32_u(D+4)
	bN = m.G1
	Fn217(m, bN+1099, D+8, bN+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	bL = dm & 63
	aJ = T & 31
	if !(4294967263 < uint32(T)) {
		f = aJ<<6 | bL
		goto t
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	bM = bL<<6 | dn&63
	if 4294967280 <= uint32(T) {
		goto aX
	}
	f = bM | aJ<<12
	goto t
aT:
	if uint32(f) < 65536 {
		goto aY
	}
	bO = 4
aZ:
	E = bO
	goto s
aY:
	bO = 3
	goto aZ
G:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	i = dz + ai
	if uint32(f) < 128 {
		goto aC
	}
	aN = f&63 | -128
	bU = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto a0
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aN)
	dA = bU | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dA)
	goto f
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(ad)))
	du = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bS = 8
	bT = bR << 1
	if uint32(aK) < uint32(bT) {
		goto a1
	}
	aL = aK
a2:
	if uint32(aL) < uint32(bS) {
		goto a3
	}
	aM = aL
a4:
	Fn3691(m, w+4, bR, du, aM, bP, bP)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dv != 1 {
		goto a5
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, dw, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	aL = bT
	goto a2
a3:
	aM = bS
	goto a4
a5:
	dy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dy
	m.G0 = w + 16
	goto G
a0:
	bV = int32(uint32(f) >> 12)
	bW = bU&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aN)
		*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bW)
		dB = bV | 224
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dB)
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bW)
	dC = bV&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(dC)
	dD = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dD)
	goto f
u:
	b2 = al + dI
	if uint32(b2) < uint32(al) {
		goto a6
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if b3 == -1 {
		goto a7
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dS = m.G0
	H = dS - 16
	m.G0 = H
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(dT)+80))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	if t == 0 {
		goto v
	}
	if uint32(t) < uint32(W) {
		goto a8
	}
	if t == W {
		goto v
	}
a9:
	dZ = m.G1
	Fn258(m, aQ, W, t, W, dZ+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if 2048 <= uint32(G) {
		goto bb
	}
	al = 2
	goto u
bc:
	if 128 <= uint32(G) {
		goto ba
	}
	al = 1
	goto u
i:
	if s == U {
		goto bd
	}
	ak = aO + s
	V = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if V <= -1 {
		goto be
	}
	G = V & 255
w:
	m.G0 = F + 16
	goto bc
W:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(aO+s))))
	if dL < -64 {
		goto X
	}
	goto i
bf:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+3)))
	G = bZ<<6 | dP&63 | aP<<18&1835008
	goto w
bd:
	dO = m.G2
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(dO+32)<<32 | base.I64_extend_i32_u(F+4)
	b0 = m.G1
	Fn217(m, b0+1099, F+8, b0+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	bY = dM & 63
	aP = V & 31
	if !(4294967263 < uint32(V)) {
		G = aP<<6 | bY
		goto w
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	bZ = bY<<6 | dN&63
	if 4294967280 <= uint32(V) {
		goto bf
	}
	G = bZ | aP<<12
	goto w
bb:
	if uint32(G) < 65536 {
		goto bg
	}
	b1 = 4
bh:
	al = b1
	goto u
bg:
	b1 = 3
	goto bh
bi:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	d6 = m.G1
	d7 = m.G1
	Fn296(m, d7+76355, 43, d6+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	d4 = m.G1
	d5 = m.G1
	Fn296(m, d5+76355, 43, d4+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d0
	eq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eq
	if c == 0 {
		aS = 1
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.Env.Malloc(m, c)
	a = m.M
	if an == 0 {
		goto bi
	}
	if c == 0 {
		aS = an
		goto H
	}
	base.MemoryCopy(m, an, d1, c)
	aS = an
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d2
	er = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = er
	b7 = 1
	d3 = base.B2i32(Y == 10)
	if Y == 10 {
		goto bk
	}
	b8 = b3 + b7
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dR + d3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
	goto c
v:
	if t == W {
		goto bm
	}
	am = aQ + t
	X = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if X <= -1 {
		goto bn
	}
	Y = X & 255
x:
	m.G0 = H + 16
	goto bj
a8:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aQ+t))))
	if dU < -64 {
		goto a9
	}
	goto v
bo:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	Y = b5<<6 | dY&63 | aR<<18&1835008
	goto x
bm:
	dX = m.G2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(dX+32)<<32 | base.I64_extend_i32_u(H+4)
	b6 = m.G1
	Fn217(m, b6+1099, H+8, b6+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	b4 = dV & 63
	aR = X & 31
	if !(4294967263 < uint32(X)) {
		Y = aR<<6 | b4
		goto x
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	b5 = b4<<6 | dW&63
	if 4294967280 <= uint32(X) {
		goto bo
	}
	Y = b5 | aR<<12
	goto x
bk:
	b8 = b7
	goto bl
I:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+76))
	switch ch {
	case 0:
		goto a
	case 1:
		goto bp
	default:
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cj = ee
bq:
	ck = base.B2i32(cj&255 == 43)
	l = aX + ck
	j = ch - ck
	if uint32(j) < 9 {
		goto br
	}
	aY = j
	ap = 0
	aZ = l
bs:
	if aY == 0 {
		k = ap
		goto b
	}
	if 268435455 < uint32(ap) {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 57 < uint32(a0) {
		goto bt
	}
	aq = a0 + -48
bu:
	if 15 < uint32(aq) {
		goto a
	}
	cl = aq + ap<<4
	if uint32(aq) <= uint32(cl) {
		aY = aY + -1
		ap = cl
		aZ = aZ + 1
		goto bs
	}
a:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ei
	ev = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ew
	ej = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	if c != 0 {
		goto bv
	}
	bg = 1
J:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ez
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto c
bw:
	if ao == 0 {
		goto I
	}
	Fn3195(m, l1)
	a = m.M
	goto I
d:
	goto bw
R:
	ea = m.G1
	Fn247(m, ea+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if cb != -1 {
		cd = cb + 1
		ce = aT
		goto S
	}
	d9 = m.G1
	Fn247(m, d9+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if !(2048 <= uint32(aU)) {
		aV = 2
		goto y
	}
	if uint32(aU) < 65536 {
		goto bx
	}
	cf = 4
by:
	aV = cf
	goto y
bx:
	cf = 3
	goto by
h:
	if u == J {
		ao = b9
		goto d
	}
	cg = 1
	ec = int32(*(*int8)(unsafe.Add(a, uint32(aW+u))))
	if -1 < ec {
		ao = cg
		goto d
	}
	ao = cg
	goto d
U:
	eb = int32(*(*int8)(unsafe.Add(a, uint32(aW+u))))
	if eb < -64 {
		goto V
	}
	goto h
bp:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch ci + -43 {
	case 0, 2:
		goto a
	default:
		cj = ci
		goto bq
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ct
	cv = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bh)
	ef = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	es = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = et
	eh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	eu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
b:
	if uint32(k^55296+-1114112) < 4293855232 {
		goto a
	}
	ct = k
	goto K
br:
	if j != 0 {
		goto bz
	}
	ct = 0
	goto K
bt:
	aq = (a0+-65)&-33 + 10
	goto bu
bz:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 57 < uint32(a1) {
		goto bA
	}
	ar = a1 + -48
bB:
	if 15 < uint32(ar) {
		goto a
	}
	if j == 1 {
		k = ar
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 57 < uint32(a2) {
		goto bC
	}
	a3 = a2 + -48
bD:
	if 15 < uint32(a3) {
		goto a
	}
	cm = a3 | ar<<4
	if j == 2 {
		k = cm
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if 57 < uint32(a4) {
		goto bE
	}
	a5 = a4 + -48
bF:
	if 15 < uint32(a5) {
		goto a
	}
	cn = a5 | cm<<4
	if j == 3 {
		k = cn
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if 57 < uint32(a6) {
		goto bG
	}
	a7 = a6 + -48
bH:
	if 15 < uint32(a7) {
		goto a
	}
	co = 4
	cp = a7 | cn<<(uint(co)%32)
	if j == co {
		k = cp
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if 57 < uint32(a8) {
		goto bI
	}
	a9 = a8 + -48
bJ:
	if 15 < uint32(a9) {
		goto a
	}
	cq = a9 | cp<<4
	if j == 5 {
		k = cq
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if 57 < uint32(ba) {
		goto bK
	}
	bb = ba + -48
bL:
	if 15 < uint32(bb) {
		goto a
	}
	cr = bb | cq<<4
	if j == 6 {
		k = cr
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if 57 < uint32(bc) {
		goto bM
	}
	bd = bc + -48
bN:
	if 15 < uint32(bd) {
		goto a
	}
	cs = bd | cr<<4
	if j == 7 {
		k = cs
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	if 57 < uint32(be) {
		goto bO
	}
	bf = be + -48
bP:
	if 15 < uint32(bf) {
		goto a
	}
	k = bf | cs<<4
	goto b
bA:
	ar = (a1+-65)&-33 + 10
	goto bB
bC:
	a3 = (a2+-65)&-33 + 10
	goto bD
bE:
	a5 = (a4+-65)&-33 + 10
	goto bF
bG:
	a7 = (a6+-65)&-33 + 10
	goto bH
bI:
	a9 = (a8+-65)&-33 + 10
	goto bJ
bK:
	bb = (ba+-65)&-33 + 10
	goto bL
bM:
	bd = (bc+-65)&-33 + 10
	goto bN
bO:
	bf = (be+-65)&-33 + 10
	goto bP
bv:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.Env.Malloc(m, c)
	a = m.M
	if as == 0 {
		goto O
	}
	if c == 0 {
		bg = as
		goto J
	}
	base.MemoryCopy(m, as, ek, c)
	bg = as
	goto J
}
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cI, cJ, b, d, cK, bv, cL, cM, cN, w, N, aE, cO, k, cP, ah int32
	var O, cQ, bw, aF, cR, bx, cS, by, cT, x, cU, cV, cW, ai, cX, cY int32
	var bz, aj, aG, bA, f, cZ, bB, c0, y, P, aH, c1, l, c2, ak, Q int32
	var c3, bC, aI, c4, bD, c5, bE, c6, R, c7, c8, aJ, bF, c, al, bG int32
	var z, bH, A, bI, aK, c9, bJ, da, db, bK, bL, aL, bM, aM, n, aN int32
	var dc, bN, dd, am, de, df, dg, B, S, aO, dh, o, di, an, T, dj int32
	var bO, aP, dk, bP, dl, bQ, dm, ao, dn, do, C, U, aQ, dp, p, dq int32
	var ap, V, dr, bR, aR, ds, bS, dt, bT, du, W, dv, dw, dx, D, X int32
	var aS, dy, q, dz, aq, Y, dA, bU, aT, dB, bV, dC, bW, dD, E, dE int32
	var bX, ar, bY, bZ, dF, dG, F, Z, aU, dH, r, dI, as, aa, dJ, b0 int32
	var aV, dK, b1, dL, b2, dM, ab, dN, dO, dP, at, aW, dQ, b3, dR, b4 int32
	var dS, G, ac, aX, dT, s, dU, au, ad, dV, b5, aY, dW, b6, dX, b7 int32
	var dY, e, dZ, d0, b8, H, d1, av, b9, d2, v, aZ, ca, cb, d3, cc int32
	var cd, a0, a1, d4, d5, d6, d7, d8, g, a2, ce, d9, cf, cg, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, a3, ch, en, I, ae int32
	var a4, eo, t, ep, aw, af, eq, ci, a5, er, cj, es, ck, et, ag, eu int32
	var cl, J, cm, K, cn, a6, ev, co, ew, ex, cp, cq, a7, cr, a8, u int32
	var a9, ey, cs, ez, ax, eA, eB, eC, eD, ay, ba, ct, cu, eE, L, eF int32
	var cv, cw, eG, cx, cy, j, h, az, bb, bc, bd, aA, cz, be, aB, bf int32
	var bg, cA, bh, bi, cB, bj, bk, cC, cD, bl, bm, cE, bn, bo, cF, bp int32
	var bq, cG, br, bs, i, cH, eH, eI, eJ, eK, eL, aC, bt, eM, aD, bu int32
	var eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	cI = l2
	cJ = m.G0
	b = cJ - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cK != 0 {
		goto N
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	cL = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cL
	eP = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	cM = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cN = m.G0
	w = cN - 16
	m.G0 = w
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(cO)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	if k == bv {
		goto g
	}
	if uint32(k) < uint32(N) {
		goto O
	}
	if k == N {
		goto g
	}
P:
	cU = m.G1
	Fn258(m, aE, N, k, N, cU+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = aj + cM
	if uint32(aG) < uint32(aj) {
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bA == -1 {
		goto R
	}
	f = d + 80
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bB = 1
	c0 = m.G0
	y = c0 - 16
	m.G0 = y
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c1)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	if l == 0 {
		goto i
	}
	if uint32(l) < uint32(P) {
		goto S
	}
	if l == P {
		goto i
	}
T:
	c7 = m.G1
	Fn258(m, aH, P, l, P, c7+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if 2048 <= uint32(x) {
		goto V
	}
	aj = 2
	goto h
N:
	cV = m.G1
	cW = m.G0
	ai = cW - 16
	m.G0 = ai
	cX = m.G2
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(cX+69)<<32 | base.I64_extend_i32_u(ai+15)
	cY = m.G1
	Fn217(m, cY+3861, ai, cV+535804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if 128 <= uint32(x) {
		goto U
	}
	aj = 1
	goto h
g:
	if k == N {
		goto X
	}
	ah = aE + k
	O = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if O <= -1 {
		goto Y
	}
	x = O & 255
j:
	m.G0 = w + 16
	goto W
O:
	cP = int32(*(*int8)(unsafe.Add(a, uint32(aE+k))))
	if cP < -64 {
		goto P
	}
	goto g
Z:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	x = bx<<6 | cT&63 | aF<<18&1835008
	goto j
X:
	cS = m.G2
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(cS+32)<<32 | base.I64_extend_i32_u(w+4)
	by = m.G1
	Fn217(m, by+1099, w+8, by+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	bw = cQ & 63
	aF = O & 31
	if !(4294967263 < uint32(O)) {
		x = aF<<6 | bw
		goto j
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	bx = bw<<6 | cR&63
	if 4294967280 <= uint32(O) {
		goto Z
	}
	x = bx | aF<<12
	goto j
V:
	if uint32(x) < 65536 {
		goto aa
	}
	bz = 4
ab:
	aj = bz
	goto h
aa:
	bz = 3
	goto ab
ac:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eO + 1
	m.G0 = b + 64
	return
k:
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if el == c {
		goto ad
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	eS = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eS
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+76))
	en = m.G0
	I = en - 16
	m.G0 = I
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(eo)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	if t == 0 {
		goto l
	}
	if uint32(t) < uint32(ae) {
		goto ae
	}
	if t == ae {
		goto l
	}
af:
	eu = m.G1
	Fn258(m, a4, ae, t, ae, eu+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ej = m.G1
	ek = m.G1
	Fn296(m, ek+76355, 43, ej+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eh = m.G1
	ei = m.G1
	Fn296(m, ei+76355, 43, eh+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c8 = base.B2i32(R == 10)
	if R == 10 {
		goto ah
	}
	aJ = bA + bB
ai:
	bF = cZ + c8
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = d + 68
aj:
	bG = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bH == A {
		am = bG
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+84))
	c9 = Fn3196(m, l1)
	a = m.M
	if c9 != 10 {
		goto ak
	}
	if aK == -1 {
		goto al
	}
	bJ = 1
	bK = bJ
	bL = aK + bJ
am:
	aL = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aL) {
		goto an
	}
	aM = 1
C:
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = bK
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = bL
	n = aM + bH
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto m
	}
	if uint32(n) < uint32(A) {
		goto ao
	}
	if n == A {
		goto m
	}
ap:
	de = m.G1
	Fn258(m, aN, A, n, A, de+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l == P {
		goto aq
	}
	ak = aH + l
	Q = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if Q <= -1 {
		goto ar
	}
	R = Q & 255
n:
	m.G0 = y + 16
	goto ag
S:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(aH+l))))
	if c2 < -64 {
		goto T
	}
	goto i
as:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+3)))
	R = bD<<6 | c6&63 | aI<<18&1835008
	goto n
aq:
	c5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(c5+32)<<32 | base.I64_extend_i32_u(y+4)
	bE = m.G1
	Fn217(m, bE+1099, y+8, bE+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	bC = c3 & 63
	aI = Q & 31
	if !(4294967263 < uint32(Q)) {
		R = aI<<6 | bC
		goto n
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	bD = bC<<6 | c4&63
	if 4294967280 <= uint32(Q) {
		goto as
	}
	R = bD | aI<<12
	goto n
ah:
	aJ = bB
	goto ai
at:
	if am == 0 {
		goto k
	}
	Fn3195(m, l1)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if df == c {
		goto k
	}
	dg = m.G0
	B = dg - 16
	m.G0 = B
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(dh)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	if o == 0 {
		goto o
	}
	if uint32(o) < uint32(S) {
		goto au
	}
	if o == S {
		goto o
	}
av:
	dn = m.G1
	Fn258(m, aO, S, o, S, dn+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto at
al:
	db = m.G1
	Fn247(m, db+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if bI != -1 {
		bK = bI + 1
		bL = aK
		goto am
	}
	da = m.G1
	Fn247(m, da+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if !(2048 <= uint32(aL)) {
		aM = 2
		goto C
	}
	if uint32(aL) < 65536 {
		goto aw
	}
	bM = 4
ax:
	aM = bM
	goto C
aw:
	bM = 3
	goto ax
m:
	if n == A {
		am = bG
		goto d
	}
	bN = 1
	dd = int32(*(*int8)(unsafe.Add(a, uint32(aN+n))))
	if -1 < dd {
		am = bN
		goto d
	}
	am = bN
	goto d
ao:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(aN+n))))
	if dc < -64 {
		goto ap
	}
	goto m
ay:
	if ao == 125 {
		goto k
	}
	do = m.G0
	C = do - 16
	m.G0 = C
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(dp)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	if p == 0 {
		goto p
	}
	if uint32(p) < uint32(U) {
		goto az
	}
	if p == U {
		goto p
	}
aA:
	dv = m.G1
	Fn258(m, aQ, U, p, U, dv+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if o == S {
		goto aB
	}
	an = aO + o
	T = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if T <= -1 {
		goto aC
	}
	ao = T & 255
q:
	m.G0 = B + 16
	goto ay
au:
	di = int32(*(*int8)(unsafe.Add(a, uint32(aO+o))))
	if di < -64 {
		goto av
	}
	goto o
aD:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(an)+3)))
	ao = bP<<6 | dm&63 | aP<<18&1835008
	goto q
aB:
	dl = m.G2
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(dl+32)<<32 | base.I64_extend_i32_u(B+4)
	bQ = m.G1
	Fn217(m, bQ+1099, B+8, bQ+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	bO = dj & 63
	aP = T & 31
	if !(4294967263 < uint32(T)) {
		ao = aP<<6 | bO
		goto q
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	bP = bO<<6 | dk&63
	if 4294967280 <= uint32(T) {
		goto aD
	}
	ao = bP | aP<<12
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = H + av
	goto aj
aE:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto e
aF:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ef = m.G1
	eg = m.G1
	Fn296(m, eg+76355, 43, ef+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ed = m.G1
	ee = m.G1
	Fn296(m, ee+76355, 43, ed+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dS = m.G0
	G = dS - 16
	m.G0 = G
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(dT)+80))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	if s == 0 {
		goto r
	}
	if uint32(s) < uint32(ac) {
		goto aI
	}
	if s == ac {
		goto r
	}
aJ:
	dZ = m.G1
	Fn258(m, aX, ac, s, ac, dZ+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if uint32(W+-48) < 10 {
		goto D
	}
	switch W + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	dx = m.G0
	D = dx - 16
	m.G0 = D
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(dy)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	if q == 0 {
		goto s
	}
	if uint32(q) < uint32(X) {
		goto aL
	}
	if q == X {
		goto s
	}
aM:
	dE = m.G1
	Fn258(m, aS, X, q, X, dE+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if p == U {
		goto aN
	}
	ap = aQ + p
	V = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if V <= -1 {
		goto aO
	}
	W = V & 255
t:
	m.G0 = C + 16
	goto aK
az:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(aQ+p))))
	if dq < -64 {
		goto aA
	}
	goto p
aP:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	W = bS<<6 | du&63 | aR<<18&1835008
	goto t
aN:
	dt = m.G2
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(dt+32)<<32 | base.I64_extend_i32_u(C+4)
	bT = m.G1
	Fn217(m, bT+1099, C+8, bT+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	bR = dr & 63
	aR = V & 31
	if !(4294967263 < uint32(V)) {
		W = aR<<6 | bR
		goto t
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	bS = bR<<6 | ds&63
	if 4294967280 <= uint32(V) {
		goto aP
	}
	W = bS | aR<<12
	goto t
u:
	bY = ar + dw
	if uint32(bY) < uint32(ar) {
		goto aH
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bZ == -1 {
		goto aG
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dG = m.G0
	F = dG - 16
	m.G0 = F
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(dH)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r
	if r == 0 {
		goto v
	}
	if uint32(r) < uint32(Z) {
		goto aQ
	}
	if r == Z {
		goto v
	}
aR:
	dN = m.G1
	Fn258(m, aU, Z, r, Z, dN+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if 2048 <= uint32(E) {
		goto aT
	}
	ar = 2
	goto u
aU:
	if 128 <= uint32(E) {
		goto aS
	}
	ar = 1
	goto u
s:
	if q == X {
		goto aV
	}
	aq = aS + q
	Y = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if Y <= -1 {
		goto aW
	}
	E = Y & 255
w:
	m.G0 = D + 16
	goto aU
aL:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(aS+q))))
	if dz < -64 {
		goto aM
	}
	goto s
aX:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	E = bV<<6 | dD&63 | aT<<18&1835008
	goto w
aV:
	dC = m.G2
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(dC+32)<<32 | base.I64_extend_i32_u(D+4)
	bW = m.G1
	Fn217(m, bW+1099, D+8, bW+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	bU = dA & 63
	aT = Y & 31
	if !(4294967263 < uint32(Y)) {
		E = aT<<6 | bU
		goto w
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	bV = bU<<6 | dB&63
	if 4294967280 <= uint32(Y) {
		goto aX
	}
	E = bV | aT<<12
	goto w
aT:
	if uint32(E) < 65536 {
		goto aY
	}
	bX = 4
aZ:
	ar = bX
	goto u
aY:
	bX = 3
	goto aZ
a0:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dO
	eQ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	if c == 0 {
		aW = 1
		goto E
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = Fn252(m, c, 1)
	a = m.M
	if at == 0 {
		goto aF
	}
	if c == 0 {
		aW = at
		goto E
	}
	base.MemoryCopy(m, at, dP, c)
	aW = at
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eR
	b3 = 1
	dR = base.B2i32(ab == 10)
	if ab == 10 {
		goto a1
	}
	b4 = bZ + b3
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dF + dR
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
	goto c
v:
	if r == Z {
		goto a3
	}
	as = aU + r
	aa = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if aa <= -1 {
		goto a4
	}
	ab = aa & 255
x:
	m.G0 = F + 16
	goto a0
aQ:
	dI = int32(*(*int8)(unsafe.Add(a, uint32(aU+r))))
	if dI < -64 {
		goto aR
	}
	goto v
a5:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	ab = b1<<6 | dM&63 | aV<<18&1835008
	goto x
a3:
	dL = m.G2
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(dL+32)<<32 | base.I64_extend_i32_u(F+4)
	b2 = m.G1
	Fn217(m, b2+1099, F+8, b2+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	b0 = dJ & 63
	aV = aa & 31
	if !(4294967263 < uint32(aa)) {
		ab = aV<<6 | b0
		goto x
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	b1 = b0<<6 | dK&63
	if 4294967280 <= uint32(aa) {
		goto a5
	}
	ab = b1 | aV<<12
	goto x
a1:
	b4 = b3
	goto a2
y:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	av = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(H) <= uint32(d1-av) {
		goto F
	}
	b9 = 1
	d2 = m.G0
	v = d2 - 16
	m.G0 = v
	aZ = H + av
	if uint32(H) <= uint32(aZ) {
		goto a6
	}
	ca = 0
	Fn257(m, ca, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	if 2048 <= uint32(e) {
		goto a8
	}
	H = 2
	goto y
a9:
	d0 = base.B2i32(uint32(e) < 128)
	if d0 == 0 {
		goto a7
	}
	H = 1
	goto y
r:
	if s == ac {
		goto ba
	}
	au = aX + s
	ad = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if ad <= -1 {
		goto bb
	}
	e = ad & 255
z:
	m.G0 = G + 16
	goto a9
aI:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aX+s))))
	if dU < -64 {
		goto aJ
	}
	goto r
bc:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	e = b6<<6 | dY&63 | aY<<18&1835008
	goto z
ba:
	dX = m.G2
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(dX+32)<<32 | base.I64_extend_i32_u(G+4)
	b7 = m.G1
	Fn217(m, b7+1099, G+8, b7+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	b5 = dV & 63
	aY = ad & 31
	if !(4294967263 < uint32(ad)) {
		e = aY<<6 | b5
		goto z
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	b6 = b5<<6 | dW&63
	if 4294967280 <= uint32(ad) {
		goto bc
	}
	e = b6 | aY<<12
	goto z
a8:
	if uint32(e) < 65536 {
		goto bd
	}
	b8 = 4
be:
	H = b8
	goto y
bd:
	b8 = 3
	goto be
F:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	g = d8 + av
	if uint32(e) < 128 {
		goto aE
	}
	a2 = e&63 | -128
	ce = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto bf
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(a2)
	d9 = ce | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d9)
	goto e
a6:
	cb = *(*int32)(unsafe.Add(a, uint32(al)))
	d3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cc = 8
	cd = cb << 1
	if uint32(aZ) < uint32(cd) {
		goto bg
	}
	a0 = aZ
bh:
	if uint32(a0) < uint32(cc) {
		goto bi
	}
	a1 = a0
bj:
	Fn3691(m, v+4, cb, d3, a1, b9, b9)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if d4 != 1 {
		goto bk
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, d5, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	a0 = cd
	goto bh
bi:
	a1 = cc
	goto bj
bk:
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = a1
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = d7
	m.G0 = v + 16
	goto F
bf:
	cf = int32(uint32(e) >> 12)
	cg = ce&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(a2)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cg)
		ea = cf | 224
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ea)
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cg)
	eb = cf&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(eb)
	ec = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ec)
	goto e
a:
	if c != 0 {
		goto bl
	}
	bu = 1
G:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eN
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = e4
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto c
bm:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eZ
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK
	e0 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e0
	if c != 0 {
		goto bp
	}
	bt = 1
H:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e3
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto c
I:
	cy = base.B2i32(cx&255 == 43)
	j = a3 + cy
	h = ch - cy
	if uint32(h) < 9 {
		goto bq
	}
	az = 0
	bb = h
	bc = j
br:
	if bb == 0 {
		i = az
		goto b
	}
	if 268435455 < uint32(az) {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if 57 < uint32(bd) {
		goto bs
	}
	aA = bd + -48
bt:
	if 15 < uint32(aA) {
		goto a
	}
	cz = aA + az<<4
	if uint32(aA) <= uint32(cz) {
		az = cz
		bb = bb + -1
		bc = bc + 1
		goto br
	}
	goto a
bu:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cx = eG
	goto I
bv:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	switch cw + -43 {
	case 0, 2:
		goto a
	default:
		cx = cw
		goto I
	}
bw:
	ct = m.G1
	cu = 0
	eE = m.G0
	L = eE - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ct + 211964
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 24
	eF = m.G1
	cv = eF + 534508
	Fn784(m, cu, L+8, cv, L+12, cv, cu, L, ct+535788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	eB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eC
	eU = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eU
	if c != 0 {
		goto bx
	}
	ba = 1
J:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if ag != 125 {
		goto bw
	}
	cl = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cm == K {
		ax = cl
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+84))
	ev = Fn3196(m, l1)
	a = m.M
	if ev != 10 {
		goto bz
	}
	if a6 == -1 {
		goto bA
	}
	co = 1
	cp = co
	cq = a6 + co
bB:
	a7 = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(a7) {
		goto bC
	}
	a8 = 1
K:
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = cp
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = cq
	u = a8 + cm
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = u
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto A
	}
	if uint32(u) < uint32(K) {
		goto bD
	}
	if u == K {
		goto A
	}
bE:
	eA = m.G1
	Fn258(m, a9, K, u, K, eA+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if t == ae {
		goto bF
	}
	aw = a4 + t
	af = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if af <= -1 {
		goto bG
	}
	ag = af & 255
B:
	m.G0 = I + 16
	goto by
ae:
	ep = int32(*(*int8)(unsafe.Add(a, uint32(a4+t))))
	if ep < -64 {
		goto af
	}
	goto l
bH:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	ag = cj<<6 | et&63 | a5<<18&1835008
	goto B
bF:
	es = m.G2
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(es+32)<<32 | base.I64_extend_i32_u(I+4)
	ck = m.G1
	Fn217(m, ck+1099, I+8, ck+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	ci = eq & 63
	a5 = af & 31
	if !(4294967263 < uint32(af)) {
		ag = a5<<6 | ci
		goto B
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	cj = ci<<6 | er&63
	if 4294967280 <= uint32(af) {
		goto bH
	}
	ag = cj | a5<<12
	goto B
L:
	switch ch {
	case 0:
		goto bo
	case 1:
		goto bv
	default:
		goto bu
	}
bI:
	if ax == 0 {
		goto L
	}
	Fn3195(m, l1)
	a = m.M
	goto L
f:
	goto bI
bA:
	ex = m.G1
	Fn247(m, ex+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if cn != -1 {
		cp = cn + 1
		cq = a6
		goto bB
	}
	ew = m.G1
	Fn247(m, ew+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if !(2048 <= uint32(a7)) {
		a8 = 2
		goto K
	}
	if uint32(a7) < 65536 {
		goto bJ
	}
	cr = 4
bK:
	a8 = cr
	goto K
bJ:
	cr = 3
	goto bK
A:
	if u == K {
		ax = cl
		goto f
	}
	cs = 1
	ez = int32(*(*int8)(unsafe.Add(a, uint32(a9+u))))
	if -1 < ez {
		ax = cs
		goto f
	}
	ax = cs
	goto f
bD:
	ey = int32(*(*int8)(unsafe.Add(a, uint32(a9+u))))
	if ey < -64 {
		goto bE
	}
	goto A
bx:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.Env.Malloc(m, c)
	a = m.M
	if ay == 0 {
		goto bn
	}
	if c == 0 {
		ba = ay
		goto J
	}
	base.MemoryCopy(m, ay, eD, c)
	ba = ay
	goto J
M:
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(cI)
	eH = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eI
	eY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eY
	goto c
b:
	if uint32(i^55296+-1114112) < 4293855232 {
		goto a
	}
	cH = i
	goto M
bq:
	if h != 0 {
		goto bL
	}
	cH = 0
	goto M
bs:
	aA = (bd+-65)&-33 + 10
	goto bt
bL:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 57 < uint32(be) {
		goto bM
	}
	aB = be + -48
bN:
	if 15 < uint32(aB) {
		goto a
	}
	if h == 1 {
		i = aB
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 57 < uint32(bf) {
		goto bO
	}
	bg = bf + -48
bP:
	if 15 < uint32(bg) {
		goto a
	}
	cA = bg | aB<<4
	if h == 2 {
		i = cA
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 57 < uint32(bh) {
		goto bQ
	}
	bi = bh + -48
bR:
	if 15 < uint32(bi) {
		goto a
	}
	cB = bi | cA<<4
	if h == 3 {
		i = cB
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if 57 < uint32(bj) {
		goto bS
	}
	bk = bj + -48
bT:
	if 15 < uint32(bk) {
		goto a
	}
	cC = 4
	cD = bk | cB<<(uint(cC)%32)
	if h == cC {
		i = cD
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if 57 < uint32(bl) {
		goto bU
	}
	bm = bl + -48
bV:
	if 15 < uint32(bm) {
		goto a
	}
	cE = bm | cD<<4
	if h == 5 {
		i = cE
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if 57 < uint32(bn) {
		goto bW
	}
	bo = bn + -48
bX:
	if 15 < uint32(bo) {
		goto a
	}
	cF = bo | cE<<4
	if h == 6 {
		i = cF
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if 57 < uint32(bp) {
		goto bY
	}
	bq = bp + -48
bZ:
	if 15 < uint32(bq) {
		goto a
	}
	cG = bq | cF<<4
	if h == 7 {
		i = cG
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if 57 < uint32(br) {
		goto b0
	}
	bs = br + -48
b1:
	if 15 < uint32(bs) {
		goto a
	}
	i = bs | cG<<4
	goto b
bM:
	aB = (be+-65)&-33 + 10
	goto bN
bO:
	bg = (bf+-65)&-33 + 10
	goto bP
bQ:
	bi = (bh+-65)&-33 + 10
	goto bR
bS:
	bk = (bj+-65)&-33 + 10
	goto bT
bU:
	bm = (bl+-65)&-33 + 10
	goto bV
bW:
	bo = (bn+-65)&-33 + 10
	goto bX
bY:
	bq = (bp+-65)&-33 + 10
	goto bZ
b0:
	bs = (br+-65)&-33 + 10
	goto b1
bp:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = m.Env.Malloc(m, c)
	a = m.M
	if aC == 0 {
		goto bm
	}
	if c == 0 {
		bt = aC
		goto H
	}
	base.MemoryCopy(m, aC, eL, c)
	bt = aC
	goto H
bl:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = m.Env.Malloc(m, c)
	a = m.M
	if aD == 0 {
		goto ac
	}
	if c == 0 {
		bu = aD
		goto G
	}
	base.MemoryCopy(m, aD, eM, c)
	bu = aD
	goto G
}
