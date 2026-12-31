//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p29"
	"unsafe"
)

func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, i, ao, ap, D, j, aq, ac, ar, aa, as, at, au, ad, av, S int32
	var aw, ax, T, ae, l, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, ab, af, bm, ag, bn, n, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ah, ai, k int32
	var V, aj, ak, al, am, s, U, W, b, c, d, e, f, g, h, t int64
	var E, u, X, v, F, w, G, o, Y, H, Z, x, I, y, J, p int64
	var K, z, L, A, N, q, O, B, P, C, Q, r, R, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aD, aG, aJ, aM, aP, aS, aV, aY, a1, a4, a7, ba, bd, bg, bj
	an = m.G0
	i = an - 112
	m.G0 = i
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 1 {
		goto d
	}
	ap = Fn1246(m, l0+8, l1, l2)
	a = m.M
	k = ap ^ 1
a:
	m.G0 = i + 112
	return k
e:
	Fn2746(m, 296, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = l0 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < 16 {
		goto f
	}
	aq = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	if ac != 0 {
		aa = ac
		goto g
	}
	ar = Fn267(m)
	a = m.M
	aa = ar
g:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	if ad != 0 {
		S = ad
		goto h
	}
	av = Fn268(m)
	a = m.M
	S = av
h:
	aw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(S+8)))
	aj = *(*int64)(unsafe.Add(a, uint32(S)+56))
	ak = *(*int64)(unsafe.Add(a, uint32(S)+40))
	al = *(*int64)(unsafe.Add(a, uint32(S)+48))
	am = *(*int64)(unsafe.Add(a, uint32(S)+32))
	s = *(*int64)(unsafe.Add(a, uint32(S)))
	T = m.Env.Malloc(m, int32(296))
	a = m.M
	if T == 0 {
		goto e
	}
	U = -1
	*(*int64)(unsafe.Add(a, uint32(T)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+280)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+264)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+256)) = U
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 120259084319
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T + 256
	W = V ^ base.I64_extend_i32_u(ax)
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	t = -6364136223846793006
	E = (W<<(uint(b)%64) | W&c<<(uint(d)%64) | (W&e<<(uint(f)%64) | W&g<<(uint(h)%64)) | (int64(uint64(V)>>(uint(h)%64))&g | int64(uint64(V)>>(uint(f)%64))&e | (int64(uint64(V)>>(uint(d)%64))&c | int64(uint64(V)>>(uint(b)%64))))) * t
	u = 3278503208170049880
	X = E<<(uint(b)%64) | E&c<<(uint(d)%64) | (E&e<<(uint(f)%64) | E&g<<(uint(h)%64)) | (int64(uint64(E)>>(uint(h)%64))&g | int64(uint64(E)>>(uint(f)%64))&e | (int64(uint64(E)>>(uint(d)%64))&c | int64(uint64(E)>>(uint(b)%64)))) ^ W*u
	v = X ^ aj
	F = (v<<(uint(b)%64) | v&c<<(uint(d)%64) | (v&e<<(uint(f)%64) | v&g<<(uint(h)%64)) | (int64(uint64(v)>>(uint(h)%64))&g | int64(uint64(v)>>(uint(f)%64))&e | (int64(uint64(v)>>(uint(d)%64))&c | int64(uint64(v)>>(uint(b)%64))))) * t
	w = v*u ^ (F<<(uint(b)%64) | F&c<<(uint(d)%64) | (F&e<<(uint(f)%64) | F&g<<(uint(h)%64)) | (int64(uint64(F)>>(uint(h)%64))&g | int64(uint64(F)>>(uint(f)%64))&e | (int64(uint64(F)>>(uint(d)%64))&c | int64(uint64(F)>>(uint(b)%64))))) ^ am
	G = (w<<(uint(b)%64) | w&c<<(uint(d)%64) | (w&e<<(uint(f)%64) | w&g<<(uint(h)%64)) | (int64(uint64(w)>>(uint(h)%64))&g | int64(uint64(w)>>(uint(f)%64))&e | (int64(uint64(w)>>(uint(d)%64))&c | int64(uint64(w)>>(uint(b)%64))))) * t
	o = G<<(uint(b)%64) | G&c<<(uint(d)%64) | (G&e<<(uint(f)%64) | G&g<<(uint(h)%64)) | (int64(uint64(G)>>(uint(h)%64))&g | int64(uint64(G)>>(uint(f)%64))&e | (int64(uint64(G)>>(uint(d)%64))&c | int64(uint64(G)>>(uint(b)%64)))) ^ w*u
	Y = s ^ U
	H = (o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64))))) * Y
	Z = s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = base.I64_rotl(H<<(uint(b)%64)|H&c<<(uint(d)%64)|(H&e<<(uint(f)%64)|H&g<<(uint(h)%64))|(int64(uint64(H)>>(uint(h)%64))&g|int64(uint64(H)>>(uint(f)%64))&e|(int64(uint64(H)>>(uint(d)%64))&c|int64(uint64(H)>>(uint(b)%64))))^o*Z, o)
	x = X ^ al
	I = (x<<(uint(b)%64) | x&c<<(uint(d)%64) | (x&e<<(uint(f)%64) | x&g<<(uint(h)%64)) | (int64(uint64(x)>>(uint(h)%64))&g | int64(uint64(x)>>(uint(f)%64))&e | (int64(uint64(x)>>(uint(d)%64))&c | int64(uint64(x)>>(uint(b)%64))))) * t
	y = x*u ^ (I<<(uint(b)%64) | I&c<<(uint(d)%64) | (I&e<<(uint(f)%64) | I&g<<(uint(h)%64)) | (int64(uint64(I)>>(uint(h)%64))&g | int64(uint64(I)>>(uint(f)%64))&e | (int64(uint64(I)>>(uint(d)%64))&c | int64(uint64(I)>>(uint(b)%64))))) ^ ak
	J = (y<<(uint(b)%64) | y&c<<(uint(d)%64) | (y&e<<(uint(f)%64) | y&g<<(uint(h)%64)) | (int64(uint64(y)>>(uint(h)%64))&g | int64(uint64(y)>>(uint(f)%64))&e | (int64(uint64(y)>>(uint(d)%64))&c | int64(uint64(y)>>(uint(b)%64))))) * t
	p = J<<(uint(b)%64) | J&c<<(uint(d)%64) | (J&e<<(uint(f)%64) | J&g<<(uint(h)%64)) | (int64(uint64(J)>>(uint(h)%64))&g | int64(uint64(J)>>(uint(f)%64))&e | (int64(uint64(J)>>(uint(d)%64))&c | int64(uint64(J)>>(uint(b)%64)))) ^ y*u
	K = (p<<(uint(b)%64) | p&c<<(uint(d)%64) | (p&e<<(uint(f)%64) | p&g<<(uint(h)%64)) | (int64(uint64(p)>>(uint(h)%64))&g | int64(uint64(p)>>(uint(f)%64))&e | (int64(uint64(p)>>(uint(d)%64))&c | int64(uint64(p)>>(uint(b)%64))))) * Y
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_rotl(K<<(uint(b)%64)|K&c<<(uint(d)%64)|(K&e<<(uint(f)%64)|K&g<<(uint(h)%64))|(int64(uint64(K)>>(uint(h)%64))&g|int64(uint64(K)>>(uint(f)%64))&e|(int64(uint64(K)>>(uint(d)%64))&c|int64(uint64(K)>>(uint(b)%64))))^p*Z, p)
	z = X ^ ak
	L = (z<<(uint(b)%64) | z&c<<(uint(d)%64) | (z&e<<(uint(f)%64) | z&g<<(uint(h)%64)) | (int64(uint64(z)>>(uint(h)%64))&g | int64(uint64(z)>>(uint(f)%64))&e | (int64(uint64(z)>>(uint(d)%64))&c | int64(uint64(z)>>(uint(b)%64))))) * t
	A = z*u ^ (L<<(uint(b)%64) | L&c<<(uint(d)%64) | (L&e<<(uint(f)%64) | L&g<<(uint(h)%64)) | (int64(uint64(L)>>(uint(h)%64))&g | int64(uint64(L)>>(uint(f)%64))&e | (int64(uint64(L)>>(uint(d)%64))&c | int64(uint64(L)>>(uint(b)%64))))) ^ aj
	N = (A<<(uint(b)%64) | A&c<<(uint(d)%64) | (A&e<<(uint(f)%64) | A&g<<(uint(h)%64)) | (int64(uint64(A)>>(uint(h)%64))&g | int64(uint64(A)>>(uint(f)%64))&e | (int64(uint64(A)>>(uint(d)%64))&c | int64(uint64(A)>>(uint(b)%64))))) * t
	q = N<<(uint(b)%64) | N&c<<(uint(d)%64) | (N&e<<(uint(f)%64) | N&g<<(uint(h)%64)) | (int64(uint64(N)>>(uint(h)%64))&g | int64(uint64(N)>>(uint(f)%64))&e | (int64(uint64(N)>>(uint(d)%64))&c | int64(uint64(N)>>(uint(b)%64)))) ^ A*u
	O = (q<<(uint(b)%64) | q&c<<(uint(d)%64) | (q&e<<(uint(f)%64) | q&g<<(uint(h)%64)) | (int64(uint64(q)>>(uint(h)%64))&g | int64(uint64(q)>>(uint(f)%64))&e | (int64(uint64(q)>>(uint(d)%64))&c | int64(uint64(q)>>(uint(b)%64))))) * Y
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_rotl(O<<(uint(b)%64)|O&c<<(uint(d)%64)|(O&e<<(uint(f)%64)|O&g<<(uint(h)%64))|(int64(uint64(O)>>(uint(h)%64))&g|int64(uint64(O)>>(uint(f)%64))&e|(int64(uint64(O)>>(uint(d)%64))&c|int64(uint64(O)>>(uint(b)%64))))^q*Z, q)
	B = X ^ am
	P = (B<<(uint(b)%64) | B&c<<(uint(d)%64) | (B&e<<(uint(f)%64) | B&g<<(uint(h)%64)) | (int64(uint64(B)>>(uint(h)%64))&g | int64(uint64(B)>>(uint(f)%64))&e | (int64(uint64(B)>>(uint(d)%64))&c | int64(uint64(B)>>(uint(b)%64))))) * t
	C = B*u ^ (P<<(uint(b)%64) | P&c<<(uint(d)%64) | (P&e<<(uint(f)%64) | P&g<<(uint(h)%64)) | (int64(uint64(P)>>(uint(h)%64))&g | int64(uint64(P)>>(uint(f)%64))&e | (int64(uint64(P)>>(uint(d)%64))&c | int64(uint64(P)>>(uint(b)%64))))) ^ al
	Q = (C<<(uint(b)%64) | C&c<<(uint(d)%64) | (C&e<<(uint(f)%64) | C&g<<(uint(h)%64)) | (int64(uint64(C)>>(uint(h)%64))&g | int64(uint64(C)>>(uint(f)%64))&e | (int64(uint64(C)>>(uint(d)%64))&c | int64(uint64(C)>>(uint(b)%64))))) * t
	r = Q<<(uint(b)%64) | Q&c<<(uint(d)%64) | (Q&e<<(uint(f)%64) | Q&g<<(uint(h)%64)) | (int64(uint64(Q)>>(uint(h)%64))&g | int64(uint64(Q)>>(uint(f)%64))&e | (int64(uint64(Q)>>(uint(d)%64))&c | int64(uint64(Q)>>(uint(b)%64)))) ^ C*u
	R = (r<<(uint(b)%64) | r&c<<(uint(d)%64) | (r&e<<(uint(f)%64) | r&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))) * Y
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_rotl(R<<(uint(b)%64)|R&c<<(uint(d)%64)|(R&e<<(uint(f)%64)|R&g<<(uint(h)%64))|(int64(uint64(R)>>(uint(h)%64))&g|int64(uint64(R)>>(uint(f)%64))&e|(int64(uint64(R)>>(uint(d)%64))&c|int64(uint64(R)>>(uint(b)%64))))^r*Z, r)
	l = i + 8
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = Fn1246(m, l, ay, az)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = Fn1246(m, l, aB, aC)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aG = Fn1246(m, l, aE, aF)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aJ = Fn1246(m, l, aH, aI)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aM = Fn1246(m, l, aK, aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aP = Fn1246(m, l, aN, aO)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aS = Fn1246(m, l, aQ, aR)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aV = Fn1246(m, l, aT, aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aY = Fn1246(m, l, aW, aX)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = Fn1246(m, l, aZ, a0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a4 = Fn1246(m, l, a2, a3)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a7 = Fn1246(m, l, a5, a6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ba = Fn1246(m, l, a8, a9)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bd = Fn1246(m, l, bb, bc)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bg = Fn1246(m, l, be, bf)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bj = Fn1246(m, l, bh, bi)
	a = m.M
	bk = Fn1246(m, l, l1, l2)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(i)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = bX
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == ae {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab == 0 {
		goto c
	}
	af = ab << 3
	if af+ab == -17 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, bm-af+-8)
	a = m.M
c:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	bY = *(*int64)(unsafe.Add(a, uint32(i)+60))
	*(*int64)(unsafe.Add(a, uint32(D))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+68))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+76))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+84))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(i)+92))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(i)+100))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = b3
	bn = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = bn
	k = bk ^ ag
	goto a
f:
	if j == 0 {
		goto b
	}
	n = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bo != l1 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bp == l2 {
		k = n
		goto a
	}
i:
	if j == 1 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq != l1 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if br == l2 {
		k = n
		goto a
	}
j:
	if j == 2 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bs != l1 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bt == l2 {
		k = n
		goto a
	}
k:
	if j == 3 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bu != l1 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bv == l2 {
		k = n
		goto a
	}
l:
	if j == 4 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bw != l1 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bx == l2 {
		k = n
		goto a
	}
m:
	if j == 5 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if by != l1 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bz == l2 {
		k = n
		goto a
	}
n:
	if j == 6 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bA != l1 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bB == l2 {
		k = n
		goto a
	}
o:
	if j == 7 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bC != l1 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bD == l2 {
		k = n
		goto a
	}
p:
	if j == 8 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bE != l1 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bF == l2 {
		k = n
		goto a
	}
q:
	if j == 9 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bG != l1 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bH == l2 {
		k = n
		goto a
	}
r:
	if j == 10 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bI != l1 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bJ == l2 {
		k = n
		goto a
	}
s:
	if j == 11 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bK != l1 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bL == l2 {
		k = n
		goto a
	}
t:
	if j == 12 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bM != l1 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bN == l2 {
		k = n
		goto a
	}
u:
	if j == 13 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bO != l1 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bP == l2 {
		k = n
		goto a
	}
v:
	if j == 14 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bQ != l1 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bR == l2 {
		k = n
		goto a
	}
b:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = j + ah
	ai = l0 + 8 + j<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ai))) = l1
	k = ah
	goto a
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, a5, H, X, a6, a7, a8, a9, ba, Y, Z, n, bb, bc, bd int32
	var be, I, J, bf, bg, bh, bi, bj, bk, aa, i, c, o, p, bl, ab int32
	var x, q, bm, ac, y, K, bn, bo, bp, L, bq, br, bs, bt, bu, bv int32
	var ad, ae, bw, af, bx, by, bz, bA, bB, ag, ah, ai, bC, aj, bD, bE int32
	var bF, bG, bH, ak, al, am, bI, an, bJ, bK, bL, bM, bN, ao, ap, aq int32
	var bO, ar, bP, bQ, bR, bS, bT, as, at, au, bU, av, bV, bW, bX, bY int32
	var bZ, aw, ax, ay, b0, az, b1, b2, b3, b4, b5, b6, aA, b7, aB, N int32
	var r, b8, aC, z, aD, b9, aE, ca, cb, cc, cd, ce, aF, aG, O, cf int32
	var cg, ch, P, ci, cj, Q, ck, aH, R, aI, aJ, cl, d, cm, cn, co int32
	var cp, cq, cr, aK, S, j, cs, aL, T, U, ct, cu, cv, V, aM, A int32
	var B, cw, cx, C, cy, cz, cA, cB, cC, cD, cE, s, cF, D, E, F int32
	var cG, aN, aO, t, u, v, aP, aQ, aR, e, f, g, G, w, k, cH int32
	var cI, aS, cJ, l, cK, aT, cL, W, aU, cM int32
	var h, cN, cO, cP, cQ, aV, aW, aX, aY, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, aZ, a0, a1, a2, a3, dj int64
	a4 = m.G0
	b = a4 - 736
	m.G0 = b
	a5 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	if H <= -1 {
		goto n
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))) = H + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))))
	if a6 == 0 {
		goto o
	}
	Fn186(m)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	a7 = m.G1
	Fn249(m, b+464, a7+496456, l1, l2, l3, b, 15)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if cN != 1 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+488))
	G = ba
	w = a9
	k = a8
c:
	if G != 1 {
		goto q
	}
	if w != 0 {
		goto r
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
	W = 0
e:
	aU = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[2]))) = cM + -1
	m.G0 = b + 736
	return W
a:
	Fn319(m, y)
	a = m.M
	Fn319(m, x)
	a = m.M
	G = e
	w = f
	k = g
	goto c
f:
	Fn319(m, z)
	a = m.M
	e = aP
	f = aQ
	g = aR
	goto a
g:
	S = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j == S {
		T = S
		goto h
	}
	cs = m.G15
	if j == cs {
		T = S
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
s:
	T = j
h:
	if i == 0 {
		aM = j
		goto i
	}
	U = 1
	switch c {
	case 0:
		A = U
		B = c
		goto d
	default:
	case 4:
		goto t
	case 6:
		goto u
	}
j:
	V = m.Env.Malloc(m, c)
	a = m.M
	if V == 0 {
		goto v
	}
	if c == 0 {
		goto w
	}
	base.MemoryCopy(m, V, i, c)
w:
	A = V
	B = c
d:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[4])))
	if cx == 2 {
		goto x
	}
	Fn313(m, b+735)
	a = m.M
x:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+680)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+664)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(b)+663)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+662)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(b)+661)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+660)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(b)+659)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(b)+658)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b)+657)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+656)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+620)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+600)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cy
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cz + 604248
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn519(m, b+688, cA+8, b+60, b+464)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if cB != 1 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+720))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+716))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+712))
	t = cE
	u = cD
	v = cC
b:
	Fn318(m, b+464)
	a = m.M
	G = t
	w = u
	k = v
	goto c
z:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+702)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+694)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a2
	co = m.G1
	Fn265(m, b+432, co+52609, 25, b+464)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+448))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+452))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+456))
	aP = cp
	aQ = cq
	aR = cr
	goto f
A:
	cn = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+424)) = uint16(cn)
	aK = 2
	goto g
B:
	aJ = m.G1
	cl = m.G0
	d = cl - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ + 202213
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ + 523636
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cj = m.G0
	Q = cj - 16
	m.G0 = Q
	if H != -1 {
		goto C
	}
	ck = m.G2
	aH = 8
	R = m.G1
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(ck+aH)<<32 | base.I64_extend_i32_u(R+525684)
	Fn217(m, R+3861, Q+aH, R+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z == Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto D
	}
	bb = m.G15
	if n != bb {
		goto E
	}
	I = 0
	J = n
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	i = I
	c = J
G:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == o {
		x = o
		goto k
	}
	bl = m.G15
	if p == bl {
		x = 0
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
H:
	x = p
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		y = o
		goto l
	}
	bm = m.G15
	if q == bm {
		y = o
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
I:
	y = q
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if K == 0 {
		goto J
	}
	bn = m.G15
	if K != bn {
		goto K
	}
	L = 2
L:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(L)
	ad = L
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		goto N
	}
	Fn310(m, b+464, ae)
	a = m.M
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if bw != 0 {
		goto O
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+145)) = uint8(af)
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(bx)
	ah = af
P:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai == 0 {
		goto Q
	}
	Fn310(m, b+464, ai)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if bC != 0 {
		goto R
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(aj)
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(bD)
	al = aj
S:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am == 0 {
		goto T
	}
	Fn310(m, b+464, am)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if bI != 0 {
		goto U
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(an)
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(bJ)
	ap = an
V:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq == 0 {
		goto W
	}
	Fn310(m, b+464, aq)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if bO != 0 {
		goto X
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(ar)
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(bP)
	at = ar
Y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au == 0 {
		goto Z
	}
	Fn310(m, b+464, au)
	a = m.M
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if bU != 0 {
		goto aa
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(av)
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(bV)
	ax = av
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ay == 0 {
		goto ac
	}
	Fn1170(m, b+464, ay)
	a = m.M
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if b0 != 0 {
		goto ad
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+466)))
	*(*uint8)(unsafe.Add(a, uint32(b)+346)) = uint8(az)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+345)) = uint8(b1)
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(b2)
	aB = az
ae:
	N = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == N {
		z = N
		goto m
	}
	b8 = m.G15
	if r == b8 {
		z = N
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
af:
	z = r
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aD == 0 {
		goto ag
	}
	Fn310(m, b+464, aD)
	a = m.M
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if b9 != 0 {
		goto ah
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	*(*uint8)(unsafe.Add(a, uint32(b)+385)) = uint8(aE)
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(ca)
	aG = aE
ai:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		goto A
	}
	cf = m.G15
	if O != cf {
		goto aj
	}
	P = 2
ak:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(b)+425)) = uint8(P)
	aK = P
	goto g
D:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	i = aa
	c = n
	goto G
al:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+472))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = bg
	cO = *(*int64)(unsafe.Add(a, uint32(b)+492))
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+484))
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bf
	bh = m.G1
	Fn265(m, b+72, bh+209028, 4, b+688)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = bk
	w = bj
	k = bi
	goto c
E:
	Fn311(m, b+464, n)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if bc != 0 {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+472))
	be = *(*int32)(unsafe.Add(a, uint32(b)+468))
	I = be
	J = bd
	goto F
J:
	bv = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(bv)
	ad = 2
	goto M
am:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+702)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+694)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	br = m.G1
	Fn265(m, b+112, br+52495, 8, b+464)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e = bs
	f = bt
	g = bu
	goto a
K:
	Fn310(m, b+464, K)
	a = m.M
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if bo != 0 {
		goto am
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	L = bp
	goto L
N:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(ag)
	ah = ag
	goto P
O:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	by = m.G1
	Fn265(m, b+152, by+52503, 13, b+688)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	e = bz
	f = bA
	g = bB
	goto a
Q:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+184)) = uint16(ak)
	al = ak
	goto S
R:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cY
	bE = m.G1
	Fn265(m, b+192, bE+52516, 16, b+688)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	e = bF
	f = bG
	g = bH
	goto a
T:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(ao)
	ap = ao
	goto V
U:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c2
	bK = m.G1
	Fn265(m, b+232, bK+52532, 12, b+688)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	e = bL
	f = bM
	g = bN
	goto a
W:
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(as)
	at = as
	goto Y
X:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c6
	bQ = m.G1
	Fn265(m, b+272, bQ+52544, 23, b+688)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	e = bR
	f = bS
	g = bT
	goto a
Z:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(aw)
	ax = aw
	goto ab
aa:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = da
	bW = m.G1
	Fn265(m, b+312, bW+52567, 10, b+688)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	e = bX
	f = bY
	g = bZ
	goto a
ac:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+346)) = uint8(aA)
	b7 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+344)) = uint16(b7)
	aB = aA
	goto ae
ad:
	db = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = de
	b3 = m.G1
	Fn265(m, b+352, b3+52577, 8, b+688)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	e = b4
	f = b5
	g = b6
	goto a
ag:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(aF)
	aG = aF
	goto ai
ah:
	df = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = di
	cb = m.G1
	Fn265(m, b+392, cb+52593, 16, b+688)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+412))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aP = cc
	aQ = cd
	aR = ce
	goto f
aj:
	Fn310(m, b+464, O)
	a = m.M
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if cg != 0 {
		goto z
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	P = ch
	goto ak
C:
	aI = m.G1
	Fn217(m, aI+205296, 125, aI+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = aM
	B = -2147483648
	goto d
u:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(i+4))))
	if cu^1752463728|(cv^28271) == 0 {
		aM = U
		goto i
	}
	goto j
t:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if ct != 1852797802 {
		goto j
	}
	A = U
	B = -2147483647
	goto d
v:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn318(m, b+464)
	a = m.M
	W = s
	goto e
y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn317(m, b+688, b+608)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	if dj != 1 {
		goto an
	}
	cF = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+720))
	E = *(*int32)(unsafe.Add(a, uint32(b)+716))
	F = *(*int32)(unsafe.Add(a, uint32(b)+712))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[2])))
	if !(0 < cG) {
		Fn224(m, s)
		a = m.M
		t = F
		u = E
		v = D
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		t = F
		u = E
		v = D
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		t = F
		u = E
		v = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = F
	u = E
	v = D
	goto b
q:
	aS = m.G1
	cJ = m.G0
	l = cJ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(l))) = aS + 205095
	cK = m.G2
	aT = 8
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(cK+aT)<<32 | base.I64_extend_i32_u(l)
	cL = m.G1
	Fn217(m, cL+3861, l+aT, aS+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn190(m, w, cH, cI)
	a = m.M
	W = 0
	goto e
}
func Fn1188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a7, b, a8, n, x, a9, T, c, U, ba, o, V, y, bb, bc, bd int32
	var be, bf, z, W, bg, X, d, bh, Y, bi, bj, A, bk, Z, bl, aa int32
	var ab, ac, ad, bm, p, ae, B, bn, bo, bp, bq, br, C, af, bs, ag int32
	var e, bt, ah, ai, aj, bu, q, ak, D, bv, bw, bx, by, bz, E, al int32
	var bA, am, f, bB, an, ao, bC, r, F, ap, G, bD, bE, bF, bG, bH int32
	var H, aq, bI, ar, g, bJ, as, at, au, av, bK, aw, s, bL, bM, I int32
	var ax, Q, ay, R, az, l, aA, J, bN, bO, bP, bQ, bR, K, aB, bS int32
	var aC, h, bT, aD, aE, aF, aG, bU, bV, t, bW, bX, aH, aI, L, bY int32
	var bZ, b0, b1, b2, N, aJ, b3, aK, i, b4, aL, aM, b5, b6, u, b7 int32
	var b8, aN, aO, O, b9, ca, cb, cc, cd, P, aP, ce, aQ, j, cf, aR int32
	var aS, cg, ch, v, ci, cj, aT, aU, aV, aW, ck, cl, w, cm, cn, aX int32
	var aY, aZ, a0, co, cp, cq, cr, S, cs, k, a1, a2, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, a3, a4, a5, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, a6, en, eo, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey int64
	a7 = m.G0
	b = a7 - 368
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	n = a8
y:
	if n == -1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	a9 = base.B2i32(x == n)
	if x == n {
		goto A
	}
	T = x
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = T
	if a9 == 0 {
		n = x
		goto y
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if U == 0 {
		goto D
	}
	ba = m.G1
	o = m.Env.PyUnicode_FromStringAndSize(m, ba+52481, int32(7))
	a = m.M
	if o == 0 {
		goto E
	}
	V = m.Env.PyDict_SetItem(m, c, o, U)
	a = m.M
	if -1 < V {
		goto b
	}
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto F
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	if bd == 2 {
		goto G
	}
	Fn187(m, b+367)
	a = m.M
G:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	if bc == bf {
		goto H
	}
	z = b + 328
	W = 0
	bg = m.G0
	X = 48
	d = bg - X
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(W)
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bh)
	Fn3039(m, d+36, d+47)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cI
	m.G0 = d + X
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
b:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	if V < 0 {
		goto I
	}
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ad == 0 {
		goto J
	}
	bm = m.G1
	p = m.Env.PyUnicode_FromStringAndSize(m, bm+52488, int32(7))
	a = m.M
	if p == 0 {
		goto K
	}
	ae = m.Env.PyDict_SetItem(m, c, p, ad)
	a = m.M
	if -1 < ae {
		goto d
	}
	B = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if B == 0 {
		goto L
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if bp == 2 {
		goto M
	}
	Fn187(m, b+367)
	a = m.M
M:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[6])))
	if bo == br {
		goto N
	}
	C = b + 328
	af = 0
	bs = m.G0
	ag = 48
	e = bs - ag
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(af)
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bt)
	Fn3039(m, e+36, e+47)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = cS
	m.G0 = e + ag
	cT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
d:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	if ae < 0 {
		goto O
	}
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aj == 0 {
		goto P
	}
	bu = m.G1
	q = m.Env.PyUnicode_FromStringAndSize(m, bu+52415, int32(7))
	a = m.M
	if q == 0 {
		goto Q
	}
	ak = m.Env.PyDict_SetItem(m, c, q, aj)
	a = m.M
	if -1 < ak {
		goto f
	}
	D = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if D == 0 {
		goto R
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[5])))
	if bx == 2 {
		goto S
	}
	Fn187(m, b+367)
	a = m.M
S:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[6])))
	if bw == bz {
		goto T
	}
	E = b + 328
	al = 0
	bA = m.G0
	am = 48
	f = bA - am
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(al)
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bB)
	Fn3039(m, f+36, f+47)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = c4
	m.G0 = f + am
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
f:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	if ak < 0 {
		goto U
	}
P:
	bC = m.G1
	r = m.Env.PyUnicode_FromStringAndSize(m, bC+209028, int32(4))
	a = m.M
	if r == 0 {
		goto V
	}
	F = Fn1189(m, l1+20)
	a = m.M
	ap = m.Env.PyDict_SetItem(m, c, r, F)
	a = m.M
	if -1 < ap {
		goto h
	}
	G = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if G == 0 {
		goto W
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	if bF == 2 {
		goto X
	}
	Fn187(m, b+367)
	a = m.M
X:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[6])))
	if bE == bH {
		goto Y
	}
	H = b + 328
	aq = 0
	bI = m.G0
	ar = 48
	g = bI - ar
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aq)
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bJ)
	Fn3039(m, g+36, g+47)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = dc
	m.G0 = g + ar
	dd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dg
h:
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= ap {
		goto Z
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	a5 = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = cE + -1
ab:
	m.G0 = b + 368
	return
ac:
	cD = m.G1
	Fn167(m, cD+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cC = m.G1
	Fn167(m, cC+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn193(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cB = m.G1
	Fn167(m, cB+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn193(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cA = m.G1
	Fn167(m, cA+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn193(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cz = m.G1
	Fn167(m, cz+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	er = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	goto a
Y:
	Fn193(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cy = m.G1
	Fn167(m, cy+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn193(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cx = m.G1
	Fn167(m, cx+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	en = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eq
	goto a
N:
	Fn193(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cw = m.G1
	Fn167(m, cw+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn193(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cv = m.G1
	Fn167(m, cv+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cu = m.G1
	Fn167(m, cu+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	S = m.G1
	cs = m.G0
	k = cs - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S + 526060
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 367
	a1 = m.G2
	a6 = 32
	a2 = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(a1+28)<<(uint(a6)%64) | base.I64_extend_i32_u(k+a2)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(a1+a2)<<(uint(a6)%64) | base.I64_extend_i32_u(k)
	ct = m.G1
	Fn217(m, ct+3518, k+16, S+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn189(m, b+64)
	a = m.M
	goto d
I:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	goto a
F:
	Fn189(m, b+32)
	a = m.M
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4294967296
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 256
	bi = Fn436(m, b+320, Y+206318, 24)
	a = m.M
	if bi != 0 {
		goto al
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bj
	cN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	A = m.Env.Malloc(m, int32(12))
	a = m.M
	if A == 0 {
		goto ak
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bk
	cO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(A))) = cO
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Z)
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bl + 526028
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	goto ab
A:
	T = n + 1
	goto B
R:
	Fn189(m, b+96)
	a = m.M
	goto f
W:
	Fn189(m, b+128)
	a = m.M
	goto h
Z:
	bK = m.G1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	s = m.Env.PyUnicode_FromStringAndSize(m, bK+52495, int32(8))
	a = m.M
	if s == 0 {
		goto aj
	}
	if aw&255 == 2 {
		goto am
	}
	bL = m.G31
	bM = m.G19
	if aw&1 != 0 {
		goto an
	}
	I = bL
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if ax < 1073741824 {
		R = I
		az = ax
		goto l
	}
	l = I
m:
	aA = m.Env.PyDict_SetItem(m, c, s, l)
	a = m.M
	if -1 < aA {
		goto n
	}
	J = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if J == 0 {
		goto ap
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	if bP == 2 {
		goto aq
	}
	Fn187(m, b+367)
	a = m.M
aq:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	if bO == bR {
		goto ai
	}
	K = b + 328
	aB = 0
	bS = m.G0
	aC = 48
	h = bS - aC
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aB)
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(bT)
	Fn3039(m, h+36, h+47)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = do
	m.G0 = h + aC
	dp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ds
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if -1 < aA {
		goto ar
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = dw
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(R))) = az + 1
	l = R
	goto m
am:
	Q = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		l = Q
		goto m
	}
	R = Q
	az = ay
	goto l
an:
	I = bM
	goto ao
ap:
	Fn189(m, b+160)
	a = m.M
	goto n
ar:
	bU = m.G1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	t = m.Env.PyUnicode_FromStringAndSize(m, bU+52503, int32(13))
	a = m.M
	if t == 0 {
		goto ah
	}
	bW = m.G31
	bX = m.G19
	if bV&1 != 0 {
		goto as
	}
	aH = bW
at:
	aI = m.Env.PyDict_SetItem(m, c, t, aH)
	a = m.M
	if -1 < aI {
		goto q
	}
	L = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if L == 0 {
		goto au
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[5])))
	if b0 == 2 {
		goto av
	}
	Fn187(m, b+367)
	a = m.M
av:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[6])))
	if bZ == b2 {
		goto ag
	}
	N = b + 328
	aJ = 0
	b3 = m.G0
	aK = 48
	i = b3 - aK
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(aJ)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(b4)
	Fn3039(m, i+36, i+47)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = dA
	m.G0 = i + aK
	dB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dE
q:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if -1 < aI {
		goto aw
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	goto a
as:
	aH = bX
	goto at
au:
	Fn189(m, b+192)
	a = m.M
	goto q
aw:
	b5 = m.G1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	u = m.Env.PyUnicode_FromStringAndSize(m, b5+52516, int32(16))
	a = m.M
	if u == 0 {
		goto af
	}
	b7 = m.G31
	b8 = m.G19
	if b6&1 != 0 {
		goto ax
	}
	aN = b7
ay:
	aO = m.Env.PyDict_SetItem(m, c, u, aN)
	a = m.M
	if -1 < aO {
		goto s
	}
	O = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if O == 0 {
		goto az
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[5])))
	if cb == 2 {
		goto aA
	}
	Fn187(m, b+367)
	a = m.M
aA:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[6])))
	if ca == cd {
		goto ae
	}
	P = b + 328
	aP = 0
	ce = m.G0
	aQ = 48
	j = ce - aQ
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(aP)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(cf)
	Fn3039(m, j+36, j+47)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = dM
	m.G0 = j + aQ
	dN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dQ
s:
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if -1 < aO {
		goto aB
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = dU
	goto a
ax:
	aN = b8
	goto ay
az:
	Fn189(m, b+224)
	a = m.M
	goto s
aB:
	cg = m.G1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	v = m.Env.PyUnicode_FromStringAndSize(m, cg+52532, int32(12))
	a = m.M
	if v == 0 {
		goto ad
	}
	ci = m.G31
	cj = m.G19
	if ch&1 != 0 {
		goto aC
	}
	aT = ci
aD:
	aU = m.Env.PyDict_SetItem(m, c, v, aT)
	a = m.M
	if -1 < aU {
		goto u
	}
	Fn286(m, b+320)
	a = m.M
	dV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if dV != 1 {
		goto aE
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
u:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if -1 < aU {
		goto aF
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	goto a
aC:
	aT = cj
	goto aD
aE:
	Fn189(m, b+256)
	a = m.M
	goto u
aF:
	ck = m.G1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	w = m.Env.PyUnicode_FromStringAndSize(m, ck+52544, int32(23))
	a = m.M
	if w == 0 {
		goto ac
	}
	cm = m.G31
	cn = m.G19
	if cl&1 != 0 {
		goto aG
	}
	aX = cm
aH:
	aY = m.Env.PyDict_SetItem(m, c, w, aX)
	a = m.M
	if -1 < aY {
		goto w
	}
	Fn286(m, b+320)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if d4 != 1 {
		goto aI
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d8
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if -1 < aY {
		goto aJ
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec
	goto a
aG:
	aX = cn
	goto aH
aI:
	Fn189(m, b+288)
	a = m.M
	goto w
aJ:
	co = m.G1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	Fn1190(m, b+320, c, co+52567, 10, cp)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if ed == 1 {
		ee = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
		ef = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
		eg = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b))) = eh
		goto a
	}
	cq = m.G1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn1190(m, b+320, c, cq+52593, 16, cr)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if ei == 1 {
		ej = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ek
		el = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
		em = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b))) = em
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	a5 = 0
	goto aa
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, br, y, S, bs, bt, bu, bv, bw, T, U, z, V, bx, by int32
	var bz, W, A, B, X, Y, Z, C, bA, bB, bC, D, bD, bE, bF, bG int32
	var bH, aa, ab, u, q, bI, ac, i, r, bJ, ad, j, ae, bK, af, bL int32
	var bM, bN, bO, bP, bQ, ag, ah, bR, ai, bS, bT, bU, bV, bW, aj, ak int32
	var al, bX, am, bY, bZ, b0, b1, b2, an, ao, ap, b3, aq, ar, b4, b5 int32
	var b6, b7, as, b8, at, au, av, aw, b9, ax, ay, ca, cb, cc, cd, az int32
	var ce, aA, aB, aC, aD, cf, aE, aF, cg, ch, ci, cj, aG, ck, aH, aI int32
	var aJ, aK, cl, aL, cm, cn, co, cp, cq, aM, cr, E, aN, aO, cs, ct int32
	var cu, cv, cw, cx, F, G, s, cy, aP, k, aQ, cz, cA, cB, cC, cD int32
	var cE, H, I, cF, cG, cH, J, K, t, cI, aR, n, cJ, v, w, x int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, cK, cL, cM, o, a0, cN, cO, cP int32
	var a1, cQ, cR, cS, cT, cU, L, a2, a3, a4, a5, N, O, P, a6, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, Q, c6, a7, R, a8, a9 int32
	var c7, l, c8, c9, ba, bb, bc, e, f, g, h, d, c, bd, da, p int32
	var db, be, dc, dd, de, bf, bg, df int32
	var dg, bh, bi, bj, bk, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, bl, dR, bm, bn, bo, bp, dS int64
	var dT, dU int64
	bq = m.G0
	b = bq - 864
	m.G0 = b
	br = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[2])))
	if y <= -1 {
		goto m
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = y + 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))))
	if bs == 0 {
		goto n
	}
	Fn186(m)
	a = m.M
n:
	base.MemoryFill(m, b, int32(0), int32(68))
	bt = m.G1
	Fn249(m, b+552, bt+499388, l1, l2, l3, b, 17)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if dg != 1 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+584))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+580))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+576))
	h = bw
	d = bv
	c = bu
b:
	if h != 1 {
		goto p
	}
	if d != 0 {
		goto q
	}
	m.Env.PyErr_SetRaisedException(m, c)
	a = m.M
r:
	bf = 0
s:
	bg = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2]))) = df + -1
	m.G0 = b + 864
	return bf
a:
	Fn319(m, j)
	a = m.M
	Fn319(m, i)
	a = m.M
	h = e
	d = f
	c = g
	goto b
f:
	Fn319(m, k)
	a = m.M
	e = ba
	f = bb
	g = bc
	goto a
t:
	c9 = m.G1
	Fn167(m, c9+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a9 = m.G1
	c7 = m.G0
	l = c7 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9 + 202213
	c8 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a9 + 523636
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c5 = m.G0
	Q = c5 - 16
	m.G0 = Q
	if y != -1 {
		goto v
	}
	c6 = m.G2
	a7 = 8
	R = m.G1
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(c6+a7)<<32 | base.I64_extend_i32_u(R+525684)
	Fn217(m, R+3861, Q+a7, R+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		goto w
	}
	V = 0
	B = V
	X = b + 72 | 4
	Y = V
x:
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == Z {
		goto y
	}
	bA = m.G15
	if C != bA {
		goto z
	}
	D = 2
A:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(D)
	ab = D
B:
	u = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == u {
		i = u
		goto g
	}
	bI = m.G15
	if q == bI {
		i = 0
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
C:
	i = q
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r == 0 {
		j = u
		goto h
	}
	bJ = m.G15
	if r == bJ {
		j = u
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
D:
	j = r
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		goto E
	}
	Fn310(m, b+552, ae)
	a = m.M
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if bK != 0 {
		goto F
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(af)
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bL)
	ag = af
G:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah == 0 {
		goto H
	}
	Fn310(m, b+552, ah)
	a = m.M
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if bR != 0 {
		goto I
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(ai)
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(bS)
	ak = ai
J:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 0 {
		goto K
	}
	Fn310(m, b+552, al)
	a = m.M
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if bX != 0 {
		goto L
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	*(*uint8)(unsafe.Add(a, uint32(b)+233)) = uint8(am)
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(bY)
	ao = am
M:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ap == 0 {
		goto N
	}
	Fn311(m, b+552, ap)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if b3 != 0 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	au = aq
	av = ar
P:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aw == 0 {
		goto Q
	}
	Fn311(m, b+552, aw)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if b9 != 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	aB = ax
	aC = ay
S:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == 0 {
		goto T
	}
	Fn311(m, b+552, aD)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if cf != 0 {
		goto U
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	aI = aE
	aJ = aF
V:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aK == 0 {
		goto W
	}
	Fn311(m, b+552, aK)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if cl != 0 {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aL
	cm = *(*int32)(unsafe.Add(a, uint32(b)+556))
	E = cm
	aN = aL
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = E
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO == 0 {
		goto Z
	}
	Fn310(m, b+552, aO)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if cs != 0 {
		goto aa
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	F = ct
ab:
	*(*uint8)(unsafe.Add(a, uint32(b)+433)) = uint8(F)
	G = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == G {
		k = G
		goto i
	}
	cy = m.G15
	if s == cy {
		k = G
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aP + 1
ac:
	k = s
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto ad
	}
	Fn310(m, b+552, aQ)
	a = m.M
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if cz != 0 {
		goto ae
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	H = cA
af:
	*(*uint8)(unsafe.Add(a, uint32(b)+473)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	cF = m.G15
	if I == cF {
		goto j
	}
	Fn310(m, b+552, I)
	a = m.M
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if cG != 0 {
		goto ag
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	J = cH
ah:
	*(*uint8)(unsafe.Add(a, uint32(b)+513)) = uint8(J)
	K = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == K {
		n = K
		goto k
	}
	cI = m.G15
	if t == cI {
		n = K
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
ai:
	n = t
k:
	Fn312(m, b+816, av, au, aC, aB, aJ, aI, E, aN)
	a = m.M
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+816)))
	if cJ != 1 {
		goto aj
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+848))
	w = *(*int32)(unsafe.Add(a, uint32(b)+844))
	x = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if n == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	if k == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	if j == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if i == 0 {
		h = x
		d = w
		c = v
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		h = x
		d = w
		c = v
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		h = x
		d = w
		c = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	h = x
	d = w
	c = v
	goto b
ak:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+560))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = c0
	dS = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+836)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+828)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+564))
	*(*int64)(unsafe.Add(a, uint32(b)+820)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = cZ
	c1 = m.G1
	Fn265(m, b+80, c1+52463, 6, b+816)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = c4
	d = c3
	c = c2
	goto b
w:
	bx = m.G15
	if z != bx {
		goto al
	}
	W = l2
	A = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	B = W
	X = b + 80
	Y = A
	goto x
al:
	Fn481(m, b+552, z)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if by != 0 {
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+556))
	W = bz
	A = 1
	goto am
y:
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(aa)
	ab = aa
	goto B
an:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+846)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+838)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+830)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+822)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bk
	bE = m.G1
	Fn265(m, b+120, bE+52469, 12, b+552)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	h = bH
	d = bG
	c = bF
	goto b
z:
	Fn310(m, b+552, C)
	a = m.M
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if bB != 0 {
		goto an
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	D = bC
	goto A
E:
	bQ = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(bQ)
	ag = 1
	goto G
F:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dk
	bM = m.G1
	Fn265(m, b+160, bM+52495, 8, b+816)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	e = bN
	f = bO
	g = bP
	goto a
H:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(aj)
	ak = aj
	goto J
I:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = do
	bT = m.G1
	Fn265(m, b+200, bT+52532, 12, b+816)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e = bU
	f = bV
	g = bW
	goto a
K:
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(an)
	ao = an
	goto M
L:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ds
	bZ = m.G1
	Fn265(m, b+240, bZ+52567, 10, b+816)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	e = b0
	f = b1
	g = b2
	goto a
N:
	as = 7
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	b8 = m.G1
	at = b8 + 43025
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	au = as
	av = at
	goto P
O:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dw
	b4 = m.G1
	Fn265(m, b+280, b4+53989, 14, b+816)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	e = b5
	f = b6
	g = b7
	goto a
Q:
	az = 7
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	ce = m.G1
	aA = ce + 43025
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aA
	aB = az
	aC = aA
	goto S
R:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dA
	ca = m.G1
	Fn265(m, b+320, ca+54003, 13, b+816)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+336))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+340))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+344))
	e = cb
	f = cc
	g = cd
	goto a
T:
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ck = m.G1
	aH = ck + 208763
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aH
	aI = aG
	aJ = aH
	goto V
U:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dE
	cg = m.G1
	Fn265(m, b+360, cg+54016, 10, b+816)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+380))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+384))
	e = ch
	f = ci
	g = cj
	goto a
W:
	aM = 9
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aM
	cr = m.G1
	E = cr + 43032
	aN = aM
	goto Y
X:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dI
	cn = m.G1
	Fn265(m, b+400, cn+54026, 12, b+816)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+416))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	e = co
	f = cp
	g = cq
	goto a
Z:
	F = 0
	goto ab
aa:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dM
	cu = m.G1
	Fn265(m, b+440, cu+54038, 17, b+816)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+464))
	e = cv
	f = cw
	g = cx
	goto a
ad:
	H = 0
	goto af
ae:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dQ
	cB = m.G1
	Fn265(m, b+480, cB+52593, 16, b+816)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+496))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+500))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ba = cC
	bb = cD
	bc = cE
	goto f
ag:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+846)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+838)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+830)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+822)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	cV = m.G1
	Fn265(m, b+520, cV+52609, 25, b+552)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+536))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+540))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+544))
	ba = cW
	bb = cX
	bc = cY
	goto f
j:
	J = 2
	goto ah
aj:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(b)+817))
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[4])))
	if cM == 2 {
		goto ao
	}
	Fn313(m, b+863)
	a = m.M
ao:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+768)) = uint8(o)
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = cL
	*(*uint8)(unsafe.Add(a, uint32(b)+752)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+751)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+750)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+749)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(b)+748)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+746)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(b)+744)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+708)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+688)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = a0 + 604248
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[7]))))
	if cN == 3 {
		goto ap
	}
	Fn402(m)
	a = m.M
ap:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[8])))
	a1 = 1
	Fn563(m, b+776, b+68, cP+8, b+552, Y, B, ab&a1, 1024)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if cQ != a1 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+808))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+804))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+800))
	N = cT
	O = cS
	P = cR
l:
	Fn318(m, b+552)
	a = m.M
	h = N
	d = O
	c = P
	goto b
ar:
	a6 = m.Env.PyBytes_FromStringAndSize(m, L, cU)
	a = m.M
	if a6 == 0 {
		goto t
	}
	if a2 == 0 {
		goto as
	}
	m.Env.Free(m, L)
	a = m.M
as:
	Fn318(m, b+552)
	a = m.M
	bf = a6
	goto s
aq:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+788))
	L = *(*int32)(unsafe.Add(a, uint32(b)+784))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+780))
	Fn317(m, b+776, b+696)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if dR != 1 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+804))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if a2 == 0 {
		N = a5
		O = a4
		P = a3
		goto l
	}
	m.Env.Free(m, L)
	a = m.M
	N = a5
	O = a4
	P = a3
	goto l
v:
	a8 = m.G1
	Fn217(m, a8+205296, 125, a8+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	de = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn190(m, d, dd, de)
	a = m.M
	goto r
p:
	bd = m.G1
	da = m.G0
	p = da - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(p))) = bd + 205095
	db = m.G2
	be = 8
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(db+be)<<32 | base.I64_extend_i32_u(p)
	dc = m.G1
	Fn217(m, dc+3861, p+be, bd+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var br, b, U, bs, bt, bu, al, g, bv, bw, am, V, bx, by, bz, an int32
	var bA, W, r, bB, bC, bD, ao, bE, bF, X, i, bG, bH, bI, ap, bJ int32
	var Y, bK, bL, bM, aq, bN, l, C, bO, bP, bQ, bR, bS, D, ar, bT int32
	var as, e, bU, bV, bW, bX, E, bY, at, au, bZ, b0, s, Z, av, b1 int32
	var aw, ax, ay, az, aA, b2, b3, aB, aC, aD, aE, b4, aa, o, p, ab int32
	var b5, b6, b7, aF, b8, f, t, b9, aG, aH, d, ac, ca, cb, cc, aI int32
	var cd, ce, aJ, aK, aL, aM, aN, cf, F, cg, u, ch, ci, ad, ae, aO int32
	var cj, A, G, ck, v, cl, cm, aP, cn, w, co, c, af, cp, cq, cr int32
	var aQ, cs, aR, ct, aS, cu, cv, cw, H, aT, aU, aV, n, cx, aW, ag int32
	var cy, j, I, cz, x, cA, cB, aX, aY, cC, k, cD, aZ, cE, cF, J int32
	var a0, K, ah, a1, cG, cH, a2, L, cI, a3, h, ai, N, cJ, q, cK int32
	var cL, cM, cN, cO, cP, cQ, a4, cR, cS, cT, cU, O, a5, P, cV, cW int32
	var y, cX, cY, a6, cZ, c0, a7, a8, Q, a9, c1, z, c2, c3, ba, c4 int32
	var c5, bb, bc, c6, bd, be, bf, c7, bg, bh, c8, R, B, aj, S, ak int32
	var bi, bj, bk, bl, bm, bn, bo, T, bp, bq int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	br = m.G0
	b = br - 528
	m.G0 = b
	U = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = c9
	bs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if bs != 2 {
		goto y
	}
	al = U + 508324
z:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn960(m, b+24, g, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bw != 1 {
		goto A
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 528
	return
y:
	bt = m.G1
	bu = Fn272(m, bt+508320, b+144)
	a = m.M
	al = bu
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	V = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = de
	bx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if bx != 2 {
		goto B
	}
	an = V + 508500
C:
	Fn967(m, b+24, g, an)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bA != 1 {
		goto D
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bq
	if bq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
B:
	by = m.G1
	bz = Fn272(m, by+508496, b+144)
	a = m.M
	an = bz
	goto C
D:
	W = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dj = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dj
	bB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if bB != 2 {
		goto E
	}
	ao = W + 508340
F:
	bE = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn1702(m, b+24, g, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF != 1 {
		goto G
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
E:
	bC = m.G1
	bD = Fn272(m, bC+508336, b+144)
	a = m.M
	ao = bD
	goto F
G:
	X = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	do = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = do
	bG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 527
	if bG != 2 {
		goto H
	}
	ap = X + 508356
I:
	Fn1091(m, b+144, g, ap)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bJ != 1 {
		goto J
	}
	Y = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dp
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b + 527
	if bK != 2 {
		goto K
	}
	aq = Y + 508372
L:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	if l != 0 {
		goto M
	}
	C = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if C == 0 {
		goto N
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5])))
	if bQ == 2 {
		goto O
	}
	Fn187(m, b+527)
	a = m.M
O:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[6])))
	if bP == bS {
		goto P
	}
	D = b + 488
	ar = 0
	bT = m.G0
	as = 48
	e = bT - as
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ar)
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bU)
	Fn3039(m, e+36, e+47)
	a = m.M
	dq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = dt
	m.G0 = e + as
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	E = b + 488
	du = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bZ != 1 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b0 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		goto R
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if av == 0 {
		goto S
	}
	m.T0[av].(func(*base.Module, int32))(m, Z)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if b1 == 0 {
		goto b
	}
	m.Env.Free(m, Z)
	a = m.M
b:
	if i == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE == 0 {
		goto p
	}
	goto a
H:
	bH = m.G1
	bI = Fn272(m, bH+508352, b+24)
	a = m.M
	ap = bI
	goto I
p:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
h:
	ab = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dC
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if b5 != 2 {
		goto T
	}
	aF = ab + 508388
U:
	Fn1112(m, b+24, g, aF)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b8 != 1 {
		goto V
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	if p == 0 {
		goto j
	}
	m.Env.Free(m, o)
	a = m.M
j:
	if i == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto a
	}
	goto p
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b4 == 0 {
		aa = aw
		o = ax
		p = ay
		goto h
	}
	Fn1019(m, b+144)
	a = m.M
	aa = aw
	o = ax
	p = ay
	goto h
P:
	Fn193(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[2])))
	if 0 < b3 {
		goto W
	}
	Fn224(m, s)
	a = m.M
	goto b
X:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto k
M:
	Fn431(m, b+24, l)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bY != 1 {
		goto X
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto g
N:
	Fn189(m, b+488)
	a = m.M
	goto Q
J:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aa = bV
	o = bW
	p = bX
	goto h
K:
	bL = m.G1
	bM = Fn272(m, bL+508368, b+468)
	a = m.M
	aq = bM
	goto L
W:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
T:
	b6 = m.G1
	b7 = Fn272(m, b6+508384, b+144)
	a = m.M
	aF = b7
	goto U
Y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ac = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dL
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 527
	if ca != 2 {
		goto Z
	}
	aI = ac + 508404
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(aI)))
	Fn971(m, b+184, g, cd)
	a = m.M
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if ce != 1 {
		goto ab
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + -1
	if aK != aJ {
		goto ac
	}
	Fn1372(m, b+16)
	a = m.M
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bk = 1
ad:
	if p == 0 {
		goto ae
	}
	m.Env.Free(m, o)
	a = m.M
ae:
	if bk == 0 {
		goto d
	}
	goto j
V:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if am != 0 {
		goto af
	}
	t = 0
ag:
	Fn1426(m, b+24, b+12, t, l2)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b9 != 1 {
		goto Y
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto i
af:
	t = b + 8
	goto ag
Z:
	cb = m.G1
	cc = Fn272(m, cb+508400, b+24)
	a = m.M
	aI = cc
	goto aa
ab:
	aN = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if cf&1 == aN {
		A = aN
		goto r
	}
	F = m.G1
	cg = m.G0
	u = cg - 16
	m.G0 = u
	dQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = dQ
	ch = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 15
	if ch != 2 {
		goto ah
	}
	ad = F + 508420
ai:
	m.G0 = u + 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aO {
		A = ae
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO + 1
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = cj
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	G = m.G1
	ck = m.G0
	v = ck - 16
	m.G0 = v
	dR = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = dR
	cl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 15
	if cl != 2 {
		goto aj
	}
	aP = G + 508436
ak:
	m.G0 = v + 16
	Fn1710(m, b+224, g, aP)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cn == 0 {
		goto al
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
am:
	Fn983(m, b+20)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + -1
	ag = 1
	if aW == ag {
		goto an
	}
	S = 1
	ak = ag
s:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if ak != 0 {
		bk = S
		goto ad
	}
	if S == 0 {
		goto d
	}
	goto j
ah:
	ci = Fn272(m, F+508416, u)
	a = m.M
	ad = ci
	goto ai
aj:
	cm = Fn272(m, G+508432, v)
	a = m.M
	aP = cm
	goto ak
l:
	S = 0
	ak = aj
	goto s
e:
	Fn319(m, K)
	a = m.M
	aj = B
	goto l
f:
	Fn1372(m, b+132)
	a = m.M
	B = R
	goto e
u:
	N = b + 344
	cJ = m.G0
	q = cJ - 16
	m.G0 = q
	if h == 0 {
		goto v
	}
	switch ai + -5 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	case 13:
		goto aq
	}
m:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	cQ = m.G2
	a4 = 8
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(cQ+a4)<<32 | base.I64_extend_i32_u(q)
	cR = m.G1
	Fn973(m, b+352, cR+2898, q+a4)
	a = m.M
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cS)
n:
	m.G0 = q + 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if cU == 0 {
		goto ar
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = er
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	Fn983(m, b+468)
	a = m.M
	Fn934(m, n)
	a = m.M
	Fn983(m, b+140)
	a = m.M
	Fn398(m, b+136)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + -1
	if a5 == O {
		R = O
		goto f
	}
	B = O
	goto e
an:
	Fn1372(m, b+16)
	a = m.M
	S = 1
	ak = ag
	goto s
as:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = A
	j = b + 144
	I = m.G1
	cz = m.G0
	x = cz - 16
	m.G0 = x
	d9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = d9
	cA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(x))) = x + 15
	if cA != 2 {
		goto at
	}
	aX = I + 508452
au:
	m.G0 = x + 16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = m.G0
	k = cC - 48
	m.G0 = k
	Fn961(m, k+8, g, aY)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cD != 1 {
		goto av
	}
	ea = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
o:
	m.G0 = k + 48
	cF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cF != 1 {
		goto aw
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	Fn983(m, b+468)
	a = m.M
	Fn934(m, n)
	a = m.M
	Fn983(m, b+140)
	a = m.M
	Fn398(m, b+136)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + -1
	if a0 != J {
		aj = J
		goto l
	}
	Fn1372(m, b+132)
	a = m.M
	aj = J
	goto l
al:
	w = b + 264
	co = m.G0
	c = co - 96
	m.G0 = c
	af = m.G1
	dW = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = dW
	cp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if cp != 2 {
		goto ax
	}
	aQ = af + 502348
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Fn971(m, c+48, cs, aR)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ct != 1 {
		goto az
	}
	dX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d0
aA:
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = d4
	aV = 1
aB:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aV)
	m.G0 = c + 96
	n = b + 224 | 4
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if cx != 1 {
		goto as
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn934(m, n)
	a = m.M
	goto am
ax:
	cq = m.G1
	cr = Fn272(m, cq+502344, c+48)
	a = m.M
	aQ = cr
	goto ay
az:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if aS != 2 {
		H = aS
		goto w
	}
	if t == 0 {
		H = 2
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn971(m, c+8, cu, aR)
	a = m.M
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cv != 0 {
		goto aA
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	H = cw
w:
	aT = 0
	if H&255 == 2 {
		goto aC
	}
	aU = H
aD:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(aU)
	aV = aT
	goto aB
aC:
	aU = aT
	goto aD
at:
	cB = Fn272(m, I+508448, x)
	a = m.M
	aX = cB
	goto au
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aZ != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = aZ
		goto o
	}
	if t != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(t)))
		Fn961(m, j, cE, aY)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto o
aw:
	K = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if K == 0 {
		h = 0
		ai = 0
		goto u
	}
	Fn352(m, b+304, K)
	a = m.M
	ah = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cG&ah == 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(b)+308))
		h = cH
		ai = a1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2
	L = b + 316
	cI = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cI
	ei = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ek
	Fn983(m, b+468)
	a = m.M
	Fn934(m, n)
	a = m.M
	Fn983(m, b+140)
	a = m.M
	Fn398(m, b+136)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + -1
	if a3 != a2 {
		B = ah
		goto e
	}
	R = ah
	goto f
aE:
	cT = 512
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(cT)
	goto n
aq:
	el = *(*int64)(unsafe.Add(a, uint32(h)))
	em = *(*int64)(unsafe.Add(a, uint32(h+8)))
	en = int64(*(*uint16)(unsafe.Add(a, uint32(h+16))))
	if el^8319100054835197299|(em^7164771209973754157)|(en^29541) == 0 {
		goto aE
	}
	goto m
v:
	cP = 256
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(cP)
	goto n
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if cN^1702258030|(cO^114) != 0 {
		goto m
	}
	goto v
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(h+4))))
	if cK^1635216481|(cL^29561) != 0 {
		goto m
	}
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(cM)
	goto n
ar:
	P = m.G1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	cW = m.G0
	y = cW - 16
	m.G0 = y
	es = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = es
	cX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 15
	if cX != 2 {
		goto aF
	}
	a6 = P + 508468
aG:
	m.G0 = y + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	Fn971(m, b+384, g, cZ)
	a = m.M
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if c0 != 1 {
		goto aH
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if p == 0 {
		goto aI
	}
	m.Env.Free(m, o)
	a = m.M
aI:
	Fn983(m, b+468)
	a = m.M
	Fn934(m, n)
	a = m.M
	Fn983(m, b+140)
	a = m.M
	Fn398(m, b+136)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + -1
	a8 = 0
	if a7 == 1 {
		R = a8
		goto f
	}
	B = a8
	goto e
aF:
	cY = Fn272(m, P+508464, y)
	a = m.M
	a6 = cY
	goto aG
aH:
	Q = m.G1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	c1 = m.G0
	z = c1 - 16
	m.G0 = z
	ex = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = ex
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(z))) = z + 15
	if c2 != 2 {
		goto aJ
	}
	ba = Q + 508484
aK:
	m.G0 = z + 16
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	Fn971(m, b+424, g, c4)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if c5 != 1 {
		goto aL
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if p == 0 {
		goto aM
	}
	m.Env.Free(m, o)
	a = m.M
aM:
	Fn983(m, b+468)
	a = m.M
	Fn934(m, n)
	a = m.M
	Fn983(m, b+140)
	a = m.M
	Fn398(m, b+136)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + -1
	bc = 0
	if bb == 1 {
		R = bc
		goto f
	}
	B = bc
	goto e
aJ:
	c3 = Fn272(m, Q+508480, z)
	a = m.M
	ba = c3
	goto aK
aL:
	eC = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eC
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c6
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	if bd == 2 {
		goto aN
	}
	be = bd
aO:
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(be)
	if a9&255 == 2 {
		goto aP
	}
	bf = a9
aQ:
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10
	c7 = Fn1052(m, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7
	Fn319(m, K)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn319(m, c8)
	a = m.M
	goto c
aN:
	be = 0
	goto aO
aP:
	bf = 0
	goto aQ
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, bB, b, P, bC, bD, bE, aq, Q, bF, R, k, bG, bH, bI, ar int32
	var bJ, bK, as, bL, bM, S, bN, bO, bP, at, bQ, g, x, bR, bS, bT int32
	var bU, bV, y, au, bW, av, d, bX, z, bY, aw, ax, T, U, V, ay int32
	var az, h, A, l, W, bZ, b0, b1, aA, b2, f, B, X, aB, b3, aC int32
	var aD, C, aE, aF, aG, Y, aH, aI, aJ, aK, aL, aM, b4, e, aN, b5 int32
	var b6, b7, aO, b8, b9, Z, ca, cb, cc, aP, cd, ce, aa, cf, cg, ch int32
	var aQ, ci, i, cj, aR, aS, ck, n, cl, cm, ab, cn, co, cp, aT, cq int32
	var cr, cs, ct, cu, cv, aU, ac, ad, ae, D, E, af, v, ag, ah, cw int32
	var cx, aV, aW, w, aX, aY, aZ, a0, a1, a2, a3, ai, aj, F, G, H int32
	var I, J, ak, cy, al, cz, K, cA, j, am, a4, cB, a5, an, cC, cD int32
	var cE, cF, cG, c, cH, a6, a7, a8, a9, ba, bb, bc, bd, cI, cJ, be int32
	var bf, bg, cK, L, cL, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, ao int32
	var cM, cN, cO, br, ap, cP, cQ, N, bs, cR, o, cS, cT, bt, cU, cV int32
	var p, cW, q, cX, cY, cZ, r, c0, c1, bu, O, c2, c3, s, c4, c5 int32
	var bv, c6, c7, bw, c8, bx, by, bz, c9, da, t int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bA, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	_, _ = cY, c1
	u = 0
	bB = m.G0
	b = bB - 400
	m.G0 = b
	P = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = db
	bC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if bC != 2 {
		goto r
	}
	aq = P + 504684
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn967(m, b+72, Q, aq)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bF != 1 {
		goto t
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 400
	return
r:
	bD = m.G1
	bE = Fn272(m, bD+504680, b+24)
	a = m.M
	aq = bE
	goto s
t:
	R = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dg
	bG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if bG != 2 {
		goto u
	}
	ar = R + 504828
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	Fn1089(m, b+72, Q, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bK != 1 {
		goto w
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
a:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
u:
	bH = m.G1
	bI = Fn272(m, bH+504824, b+24)
	a = m.M
	ar = bI
	goto v
h:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ao = m.G1
	dZ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dZ
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if cM != 2 {
		goto x
	}
	br = ao + 504780
y:
	if l2 == 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	cP = *(*int32)(unsafe.Add(a, uint32(br)))
	Fn971(m, b+232, ap, cP)
	a = m.M
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if cQ == 0 {
		goto A
	}
	t = b + 240
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d5 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d8
	Fn1419(m, b+180)
	a = m.M
	Fn398(m, b+56)
	a = m.M
	if h == 0 {
		goto b
	}
	m.Env.Free(m, l)
	a = m.M
	goto b
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as == -1 {
		goto B
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h = as
	A = bL
	l = bM
e:
	W = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dy
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if bZ != 2 {
		goto C
	}
	aA = W + 504716
D:
	Fn1090(m, b+72, Q, aA)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b2 != 1 {
		goto E
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if h == 0 {
		goto a
	}
F:
	m.Env.Free(m, l)
	a = m.M
	goto a
c:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Fn1419(m, b+180)
	a = m.M
	if h == 0 {
		goto a
	}
	goto F
d:
	cK = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[2])))
	if 0 < cL {
		goto G
	}
	Fn224(m, L)
	a = m.M
	goto c
f:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
g:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = be + -1
	if be != 1 {
		goto f
	}
	Fn1372(m, b+20)
	a = m.M
	goto f
H:
	cI = m.G1
	cJ = m.G1
	Fn217(m, cJ+206009, 145, cI+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn194(m, 4, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bd = m.G1
	Fn217(m, bd+201954, 35, bd+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	S = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dl
	bN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if bN != 2 {
		goto L
	}
	at = S + 504700
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	g = m.Env.PyObject_GetAttr(m, k, bQ)
	a = m.M
	if g != 0 {
		goto N
	}
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto O
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5])))
	if bT == 2 {
		goto P
	}
	Fn187(m, b+399)
	a = m.M
P:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[6])))
	if bS == bV {
		goto K
	}
	y = b + 360
	au = 0
	bW = m.G0
	av = 48
	d = bW - av
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(au)
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bX)
	Fn3039(m, d+36, d+47)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = dp
	m.G0 = d + av
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = b + 360
	dq = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	goto a
L:
	bO = m.G1
	bP = Fn272(m, bO+504696, b+24)
	a = m.M
	at = bP
	goto M
N:
	Fn431(m, b+72, g)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bY != 1 {
		goto R
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
O:
	Fn189(m, b+360)
	a = m.M
	goto Q
R:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		h = V
		A = T
		l = U
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		h = V
		A = T
		l = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = V
	A = T
	l = U
	goto e
C:
	b0 = m.G1
	b1 = Fn272(m, b0+504712, b+24)
	a = m.M
	aA = b1
	goto D
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 29826162 <= uint32(B) {
		goto J
	}
	X = B * 72
	if X != 0 {
		goto S
	}
	aC = 4
	aD = 0
	C = B
T:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	if C == aE {
		goto h
	}
	aF = b + 192 | 4
	aG = 0
	Y = aG
	aH = aG
	aI = u
	aJ = u
	aK = u
	aL = u
	aM = u
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b4+Y)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+87)))
	if b6&32 != 0 {
		goto W
	}
	b7 = m.G14
	aO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aO {
		goto X
	}
	b8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b8))) = aO + 1
X:
	b9 = m.G14
	Fn274(m, l0+8, e, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
S:
	aB = m.Env.Malloc(m, X)
	a = m.M
	if aB == 0 {
		goto I
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = aB
	aD = B
	C = b3
	goto T
W:
	Z = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dD
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 399
	if ca != 2 {
		goto Y
	}
	aP = Z + 504732
Z:
	Fn1120(m, b+192, e, aP)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cd != 1 {
		goto aa
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
Y:
	cb = m.G1
	cc = Fn272(m, cb+504728, b+72)
	a = m.M
	aP = cc
	goto Z
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	dI = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	aa = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dJ
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if cf != 2 {
		goto ab
	}
	aQ = aa + 504748
ac:
	Fn1112(m, b+72, e, aQ)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci != 1 {
		goto ad
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
ab:
	cg = m.G1
	ch = Fn272(m, cg+504744, b+24)
	a = m.M
	aQ = ch
	goto ac
ad:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn1426(m, b+72, b+16, l2, l3)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cj == 1 {
		dO = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = dQ
		dR = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
		aR = m.G2
		bA = 32
		aS = b + 24
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(aR+59)<<(uint(bA)%64) | base.I64_extend_i32_u(aS)
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aR+33)<<(uint(bA)%64) | base.I64_extend_i32_u(b)
		ck = m.G1
		Fn973(m, l0+8, ck+3798, b+56)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn656(m, aS)
		a = m.M
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	cl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cl != 55 {
		goto ae
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(n+42))))
	if cm == 1 {
		goto af
	}
ae:
	ab = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dS
	cn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if cn != 2 {
		goto ag
	}
	aT = ab + 504764
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(aT)))
	Fn1688(m, b+72, e, cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cr != 0 {
		dT = *(*int64)(unsafe.Add(a, uint32(b)+80))
		dU = *(*int64)(unsafe.Add(a, uint32(b)+88))
		dV = *(*int64)(unsafe.Add(a, uint32(b)+96))
		dW = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dW
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dV
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dU
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dT
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto g
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[2])))
	if cv <= 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != -1 {
		goto aj
	}
	aX = ah
	aY = 0
	aZ = aI
	a0 = aJ
	a1 = aK
	a2 = aL
	a3 = aM
ak:
	ai = aX
	aj = aY
	F = aZ
	G = a0
	H = a1
	I = a2
	J = a3
	ak = 0
m:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	dX = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	al = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if al != cz {
		goto n
	}
	K = b + 180
	cA = m.G0
	j = cA - 16
	m.G0 = j
	am = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a5 = a4 << 1
	if uint32(am) < uint32(a5) {
		goto al
	}
	an = am
am:
	Fn259(m, j+am, a4, cB, an, 4, 72)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cC != 1 {
		goto an
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, cD, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cs = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(cs+33)<<32 | base.I64_extend_i32_u(b)
	ct = m.G1
	Fn973(m, l0+8, ct+27863, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
ag:
	co = m.G1
	cp = Fn272(m, co+504760, b+24)
	a = m.M
	aT = cp
	goto ah
aj:
	aV = 1
	aW = 2
	if uint32(v) < uint32(aW) {
		goto ao
	}
	w = v + -2
ap:
	switch w {
	default:
		ai = w
		aj = aV
		F = 4
		G = D
		H = E
		I = af
		J = w
		ak = w
		goto m
	case 1:
		goto aq
	case 2:
		goto ar
	}
ao:
	w = aW
	goto ap
aq:
	aX = D
	aY = aV
	aZ = E
	a0 = ac
	a1 = ad
	a2 = ae
	a3 = af
	goto ak
ar:
	if v != 2 {
		ai = D
		aj = aU
		F = E
		G = ac
		H = ad
		I = ae
		J = af
		ak = v
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
n:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c = cG + al*72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	dY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dY
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = al + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ba = aH + 1
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) < uint32(bb) {
		goto as
	}
	bc = bb
at:
	if uint32(ba) < uint32(bc) {
		Y = Y + 4
		aH = ba
		aI = F
		aJ = G
		aK = H
		aL = I
		aM = J
		goto U
	}
	goto h
al:
	an = a5
	goto am
an:
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cF
	m.G0 = j + 16
	goto n
as:
	bc = C
	goto at
G:
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
x:
	cN = m.G1
	cO = Fn272(m, cN+504776, b+24)
	a = m.M
	br = cO
	goto y
q:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = d4
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 11
	da = Fn1052(m, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = da
	goto b
au:
	O = m.G1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	c3 = m.G0
	s = c3 - 16
	m.G0 = s
	d3 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = d3
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 15
	if c4 != 2 {
		goto av
	}
	bv = O + 504812
aw:
	m.G0 = s + 16
	c6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn971(m, b+312, ap, c6)
	a = m.M
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if c7 == 0 {
		goto ax
	}
	t = b + 320
	goto j
z:
	p = m.G1
	cW = m.G0
	q = cW - 16
	m.G0 = q
	d1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = d1
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 15
	if cX != 2 {
		goto ay
	}
az:
	m.G0 = q + 16
	cZ = m.G0
	r = cZ - 16
	m.G0 = r
	d2 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = d2
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 15
	if c0 != 2 {
		goto aA
	}
aB:
	m.G0 = r + 16
	bu = 2
	bx = bu
	by = 1
	bz = bu
	goto q
A:
	N = m.G1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	cR = m.G0
	o = cR - 16
	m.G0 = o
	d0 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = d0
	cS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if cS != 2 {
		goto aC
	}
	bt = N + 504796
aD:
	m.G0 = o + 16
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	Fn971(m, b+272, ap, cU)
	a = m.M
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if cV == 0 {
		goto au
	}
	t = b + 280
	goto j
aC:
	cT = Fn272(m, N+504792, o)
	a = m.M
	bt = cT
	goto aD
ay:
	cY = Fn272(m, p+504792, q)
	a = m.M
	goto az
aA:
	c1 = Fn272(m, p+504808, r)
	a = m.M
	goto aB
av:
	c5 = Fn272(m, O+504808, s)
	a = m.M
	bv = c5
	goto aw
ax:
	if bs == 2 {
		goto aE
	}
	bw = bs
aF:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	bx = c8
	by = bw
	bz = c2
	goto q
aE:
	bw = 1
	goto aF
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bj, b, V, bk, bl, bm, bn, bo, K, bp, c, A, B, bq, ak, L int32
	var br, bs, bt, bu, bv, N, al, bw, am, d, bx, O, by, bz, bA, bB int32
	var C, bC, bD, bE, bF, g, an, ao, D, bG, E, P, bH, bI, bJ, bK int32
	var bL, Q, ap, bM, aq, e, bN, R, ar, as, bO, v, W, bP, l, k int32
	var at, bQ, bR, bS, au, av, bT, bU, bV, n, o, p, j, aw, ax, F int32
	var X, bW, bX, G, Y, bY, ay, bZ, Z, b0, b1, b2, b3, b4, az, b5 int32
	var aA, S, b6, b7, b8, b9, ca, T, aB, cb, aC, f, cc, cd, aD, w int32
	var aE, ce, cf, cg, ch, aF, ci, x, aG, cj, aH, aI, aJ, aK, ck, aa int32
	var aL, cl, ab, aM, cm, ac, aN, cn, co, cp, ad, h, aO, aP, H, cq int32
	var ae, i, aQ, aR, I, q, u, U, cr, y, af, aS, cs, J, ct, cu int32
	var aT, aU, cv, z, ag, aV, cw, cx, cy, aW, aX, cz, cA, cB, aY, cC int32
	var cD, r, s, t, aZ, cE, ah, ai, aj int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, a0, a1, a2 int64
	var a3, a4, cS, cT, cU, cV, cW, cX, cY, cZ, a5, a6, a7, a8, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, a9 int64
	var ba, bb, bc, bd, dh, be, bf, bg, bh, bi, di, dj, dk, dl, dm, dn int64
	var do, dp, dq int64
	bj = m.G0
	b = bj - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V + 43632
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V + 43641
	bk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 239
	if bk != 2 {
		goto m
	}
	bl = m.G1
	K = bl + 604244
n:
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	if A == bp {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = m.Env.PyObject_IsInstance(m, c, bq)
	a = m.M
	if -1 < ak {
		goto p
	}
	L = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if L == 0 {
		goto q
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[5])))
	if bt == 2 {
		goto r
	}
	Fn187(m, b+239)
	a = m.M
r:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6])))
	if bs == bv {
		goto s
	}
	N = b + 8
	al = 0
	bw = m.G0
	am = 48
	d = bw - am
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(al)
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bx)
	Fn3039(m, d+36, d+47)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = cI
	m.G0 = d + am
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = b + 8
	cJ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cQ
	by = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
a:
	m.G0 = b + 240
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	do = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dq
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z + 43632
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z + 43641
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 239
	if b0 != 2 {
		goto u
	}
	b1 = m.G1
	az = b1 + 604244
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = m.Env.PyObject_CallOneArg(m, b5, c)
	a = m.M
	if aA != 0 {
		goto w
	}
	S = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if S == 0 {
		goto x
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[5])))
	if b8 == 2 {
		goto y
	}
	Fn187(m, b+239)
	a = m.M
y:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[6])))
	if b7 == ca {
		goto z
	}
	T = b + 152
	aB = 0
	cb = m.G0
	aC = 48
	f = cb - aC
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aB)
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cc)
	Fn3039(m, f+36, f+47)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = c7
	m.G0 = f + aC
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = db
A:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	cd = m.G7
	aD = Fn439(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(cd)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
B:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if ce == 3 {
		goto C
	}
	cf = Fn612(m, b+104)
	a = m.M
	aF = cf
D:
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
E:
	cj = m.Env.PyErr_GivenExceptionMatches(m, x, w)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if cj != 0 {
		goto F
	}
	ck = m.G9
	aa = *(*int32)(unsafe.Add(a, uint32(ck)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= aL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
G:
	cl = m.G39
	ab = *(*int32)(unsafe.Add(a, uint32(cl)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
H:
	cm = m.G40
	ac = *(*int32)(unsafe.Add(a, uint32(cm)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn1806(m, b+144, b+104, b+72)
	a = m.M
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if cn != 0 {
		goto J
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if co != 0 {
		goto K
	}
b:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	cC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = 1
	s = cC
	t = cD
c:
	if aD == 2 {
		goto L
	}
	m.Env.PyGILState_Release(m, aD)
	a = m.M
L:
	aZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2]))) = cE + -1
	ah = r
	ai = s
	aj = t
	goto g
M:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn194(m, 1, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn193(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn193(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = a8
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = a7
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = a6
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = a5
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c3
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bZ
	goto a
m:
	bm = m.G1
	Fn446(m, b+144, bm+604240, b+104)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn != 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	K = bo
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= G {
		goto R
	}
	Y = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if G != 1073741823 {
		goto S
	}
R:
	bY = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
p:
	if ak == 1 {
		goto T
	}
	if l2 != 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+87)))
	if bA&16 != 0 {
		goto V
	}
	bB = m.G6
	C = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < C {
		goto e
	}
	bC = m.G6
	*(*int32)(unsafe.Add(a, uint32(bC))) = C + 1
	if C == 1073741823 {
		goto e
	}
	bD = m.G6
	*(*int32)(unsafe.Add(a, uint32(bD))) = C
	if C != 0 {
		goto e
	}
	bE = m.G6
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto e
q:
	Fn189(m, b+8)
	a = m.M
	goto t
T:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= F {
		goto W
	}
	X = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if F != 1073741823 {
		goto X
	}
W:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
U:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	E = m.Env.PyType_GetQualName(m, bG)
	a = m.M
	if E != 0 {
		goto Y
	}
	P = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if P == 0 {
		goto Z
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[5])))
	if bJ == 2 {
		goto aa
	}
	Fn187(m, b+239)
	a = m.M
aa:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[6])))
	if bI == bL {
		goto O
	}
	Q = b + 200
	ap = 0
	bM = m.G0
	aq = 48
	e = bM - aq
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ap)
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bN)
	Fn3039(m, e+36, e+47)
	a = m.M
	cS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = cV
	m.G0 = e + aq
ab:
	R = b + 200
	cW = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
ac:
	v = *(*int32)(unsafe.Add(a, uint32(b)+176))
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l = 8
	k = m.Env.Malloc(m, l)
	a = m.M
	if k == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 7957695015191409222
	if bP != 0 {
		goto ad
	}
	n = 8
	o = k
	p = l
d:
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
ae:
	ax = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
V:
	bF = Fn1805(m, c)
	a = m.M
	if bF == 0 {
		goto e
	}
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	cR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cR
	D = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ao
	ah = 0
	ai = 1
	aj = g
	goto g
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	n = bT
	o = bU
	p = bV
	goto d
Y:
	Fn431(m, b+144, E)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bO != 1 {
		goto ag
	}
	goto ac
Z:
	Fn189(m, b+200)
	a = m.M
	goto ab
ad:
	if W == 0 {
		goto ah
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if at == 0 {
		goto ai
	}
	m.T0[at].(func(*base.Module, int32))(m, W)
	a = m.M
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bQ != 0 {
		goto aj
	}
	n = 8
	o = k
	p = l
	goto d
ah:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2])))
	if 0 < bS {
		goto ak
	}
	Fn224(m, v)
	a = m.M
	n = 8
	o = k
	p = l
	goto d
aj:
	m.Env.Free(m, W)
	a = m.M
	n = 8
	o = k
	p = l
	goto d
ak:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(au <= 1073741823) {
		n = 8
		o = k
		p = l
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		n = 8
		o = k
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = 8
	o = k
	p = l
	goto d
X:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 2
	if 1073741821 < F {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
S:
	ay = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G + ay
	if 1073741821 < G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
al:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aY = m.G1
	Fn217(m, aY+211140, 81, aY+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
an:
	di = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	cz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ah = 1
	ai = cz
	aj = cA
	goto g
u:
	b2 = m.G1
	Fn446(m, b+144, b2+604240, b+104)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b3 != 0 {
		goto an
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	az = b4
	goto v
x:
	Fn189(m, b+72)
	a = m.M
	goto A
C:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cg != 1 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ch != 0 {
		goto k
	}
	aF = b + 128
	goto D
J:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cv == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ag == 0 {
		goto ao
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if aV == 0 {
		goto ap
	}
	m.T0[aV].(func(*base.Module, int32))(m, ag)
	a = m.M
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cw == 0 {
		goto b
	}
	m.Env.Free(m, ag)
	a = m.M
	goto b
l:
	u = 1
	U = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cr == U {
		r = U
		s = u
		t = q
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	af = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if af == 0 {
		goto aq
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if aS == 0 {
		goto ar
	}
	m.T0[aS].(func(*base.Module, int32))(m, af)
	a = m.M
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cs == 0 {
		r = U
		s = u
		t = q
		goto c
	}
	m.Env.Free(m, af)
	a = m.M
	r = U
	s = u
	t = q
	goto c
K:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ae = *(*int32)(unsafe.Add(a, uint32(cq)))
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ae
	aR = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	dh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dh
	I = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aR
	q = i
	goto l
F:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ad = *(*int32)(unsafe.Add(a, uint32(cp)))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto am
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	aP = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	dg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dg
	H = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aP
	q = h
	goto l
aq:
	J = 0
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[2])))
	if !(J < cu) {
		Fn224(m, y)
		a = m.M
		r = J
		s = u
		t = q
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		r = J
		s = u
		t = q
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		r = J
		s = u
		t = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = J
	s = u
	t = q
	goto c
ao:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[2])))
	if !(0 < cy) {
		Fn224(m, z)
		a = m.M
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bC, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, bD, ck, cl, cm, ae, bE, cn, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, B, co, cp, cq, cr int64
	var cs, n, C, j, av, ct, aw, bF, bG, cu, cv, cw, cx, cy, cz, bH int64
	var bI, k, f, bJ, ax, bK, bL, bM, bN int64
	var cA, b, bO, D, bP, cB, c, x, y, bQ, t, z, A, h, cC, ay int32
	var cD, az, cE, aA, cF, aB, cG, aC, cH, aD, cI, aE, cJ, aF, cK, aG int32
	var cL, aH, cM, aI, cN, aJ, cO, aK, cP, aL, cQ, aM, cR, aN, cS, aO int32
	var cT, aP, cU, aQ, cV, aR, cW, aS, cX, aT, cY, aU, cZ, aV, c0, aW int32
	var c1, aX, c2, aY, c3, aZ, c4, a0, c5, a1, c6, a2, c7, a3, c8, a4 int32
	var c9, a5, da, a6, db, bR, bS, dc, bT, E, a7, bU, a8, F, dd, v int32
	var a9, bV, de, bW, ba, df, dg, dh, di, dj, dk, bb, bX, dl, dm, bc int32
	var r, d, bd, dn, l, be, do, bY, o, dp, bf, dq, dr, bg, ds, dt int32
	var bh, du, dv, bi, dw, dx, bj, dy, dz, bk, dA, dB, bl, dC, dD, bm int32
	var dE, dF, bn, dG, dH, bo, dI, dJ, bp, dK, dL, bq, dM, dN, br, dO int32
	var dP, bs, dQ, dR, bt, dS, dT, bu, dU, dV, bv, dW, bZ, dX, dY, b0 int32
	var dZ, b1, b2, p, q, b3, G, H, b4, b5, w, bw, d0, d1, b6, d2 int32
	var d3, b7, u, d4, d5, d6, b8, bx, d7, d8, b9, d9, ea, by, I, bz int32
	var bA, ca, e, g, i, bB, J, s, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj int32
	bC = 0
	cA = m.G0
	b = cA - 48
	m.G0 = b
	if l2 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
f:
	m.G0 = b + 48
	return
p:
	bO = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 78 {
		s = bO
		goto e
	}
	if D != 45 {
		c = bO
		x = D
		y = 1
		goto i
	}
	bP = 1
	if l2 != bP {
		goto q
	}
	ce = 6
	cf = bP
	cg = D
	bM = bC
r:
	ch = ce
	ci = cf
	cj = cg
	bN = bM
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cj
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
j:
	ce = 13
	cf = cd
	cg = x
	bM = bL
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
	goto f
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
	goto f
i:
	bQ = x & 255
	if bQ == 48 {
		goto u
	}
	if bQ == 73 {
		s = c
		goto e
	}
	if uint32((x+-49)&255) < 9 {
		goto v
	}
	cd = c
	bL = bC
	goto j
q:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = 1
	x = cB
	y = 0
	goto i
g:
	if J != l2 {
		goto t
	}
	cb = bB
	cc = -1
	bK = ax
	goto k
v:
	A = c + 1
	if uint32(A) < uint32(l2) {
		goto w
	}
	h = A
x:
	L = base.I64_extend_i32_u(x) & 15
	if uint32(A) < uint32(l2) {
		goto y
	}
	i = h
	f = L
a:
	if y != 0 {
		goto z
	}
	bJ = 0 - f
A:
	bB = l1
	J = i
	ax = bJ
	goto g
u:
	K = 0
	t = c + 1
	if uint32(l2) <= uint32(t) {
		bB = l1
		J = t
		ax = K
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if z == 46 {
		s = t
		goto e
	}
	if z == 69 {
		s = t
		goto e
	}
	if z == 101 {
		s = t
		goto e
	}
	if uint32((z+-48)&255) < 10 {
		cd = t
		bL = K
		goto j
	}
	bB = z
	J = t
	ax = K
	goto g
w:
	h = l2
	goto x
y:
	cC = m.G1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+201186+ay))))
	if cD != 0 {
		goto B
	}
	e = A
	g = ay
	k = L
b:
	if g == 46 {
		s = e
		goto e
	}
	if g == 69 {
		s = e
		goto e
	}
	if g == 101 {
		s = e
		goto e
	}
	i = e
	f = k
	goto a
B:
	N = L*10 + base.I64_extend_i32_u(ay)&15
	az = c | 2
	if !(uint32(az) < uint32(l2)) {
		i = h
		f = N
		goto a
	}
	cE = m.G1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+az))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+201186+aA))))
	if cF != 1 {
		e = az
		g = aA
		k = N
		goto b
	}
	O = N*10 + base.I64_extend_i32_u(aA)&15
	aB = c + 3
	if !(uint32(aB) < uint32(l2)) {
		i = h
		f = O
		goto a
	}
	cG = m.G1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aB))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+201186+aC))))
	if cH != 1 {
		e = aB
		g = aC
		k = O
		goto b
	}
	P = O*10 + base.I64_extend_i32_u(aC)&15
	aD = c | 4
	if !(uint32(aD) < uint32(l2)) {
		i = h
		f = P
		goto a
	}
	cI = m.G1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aD))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+201186+aE))))
	if cJ != 1 {
		e = aD
		g = aE
		k = P
		goto b
	}
	Q = P*10 + base.I64_extend_i32_u(aE)&15
	aF = c + 5
	if !(uint32(aF) < uint32(l2)) {
		i = h
		f = Q
		goto a
	}
	cK = m.G1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aF))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+201186+aG))))
	if cL != 1 {
		e = aF
		g = aG
		k = Q
		goto b
	}
	R = Q*10 + base.I64_extend_i32_u(aG)&15
	aH = c | 6
	if !(uint32(aH) < uint32(l2)) {
		i = h
		f = R
		goto a
	}
	cM = m.G1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aH))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+201186+aI))))
	if cN != 1 {
		e = aH
		g = aI
		k = R
		goto b
	}
	S = R*10 + base.I64_extend_i32_u(aI)&15
	aJ = c + 7
	if !(uint32(aJ) < uint32(l2)) {
		i = h
		f = S
		goto a
	}
	cO = m.G1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aJ))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+201186+aK))))
	if cP != 1 {
		e = aJ
		g = aK
		k = S
		goto b
	}
	T = S*10 + base.I64_extend_i32_u(aK)&15
	aL = c | 8
	if !(uint32(aL) < uint32(l2)) {
		i = h
		f = T
		goto a
	}
	cQ = m.G1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aL))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+201186+aM))))
	if cR != 1 {
		e = aL
		g = aM
		k = T
		goto b
	}
	U = T*10 + base.I64_extend_i32_u(aM)&15
	aN = c + 9
	if !(uint32(aN) < uint32(l2)) {
		i = h
		f = U
		goto a
	}
	cS = m.G1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+201186+aO))))
	if cT != 1 {
		e = aN
		g = aO
		k = U
		goto b
	}
	V = U*10 + base.I64_extend_i32_u(aO)&15
	aP = c | 10
	if !(uint32(aP) < uint32(l2)) {
		i = h
		f = V
		goto a
	}
	cU = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aP))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+201186+aQ))))
	if cV != 1 {
		e = aP
		g = aQ
		k = V
		goto b
	}
	W = V*10 + base.I64_extend_i32_u(aQ)&15
	aR = c + 11
	if !(uint32(aR) < uint32(l2)) {
		i = h
		f = W
		goto a
	}
	cW = m.G1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aR))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+201186+aS))))
	if cX != 1 {
		e = aR
		g = aS
		k = W
		goto b
	}
	X = W*10 + base.I64_extend_i32_u(aS)&15
	aT = c | 12
	if !(uint32(aT) < uint32(l2)) {
		i = h
		f = X
		goto a
	}
	cY = m.G1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aT))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+201186+aU))))
	if cZ != 1 {
		e = aT
		g = aU
		k = X
		goto b
	}
	Y = X*10 + base.I64_extend_i32_u(aU)&15
	aV = c + 13
	if !(uint32(aV) < uint32(l2)) {
		i = h
		f = Y
		goto a
	}
	c0 = m.G1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aV))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+201186+aW))))
	if c1 != 1 {
		e = aV
		g = aW
		k = Y
		goto b
	}
	Z = Y*10 + base.I64_extend_i32_u(aW)&15
	aX = c | 14
	if !(uint32(aX) < uint32(l2)) {
		i = h
		f = Z
		goto a
	}
	c2 = m.G1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aX))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+201186+aY))))
	if c3 != 1 {
		e = aX
		g = aY
		k = Z
		goto b
	}
	aa = Z*10 + base.I64_extend_i32_u(aY)&15
	aZ = c + 15
	if !(uint32(aZ) < uint32(l2)) {
		i = h
		f = aa
		goto a
	}
	c4 = m.G1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aZ))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+201186+a0))))
	if c5 != 1 {
		e = aZ
		g = a0
		k = aa
		goto b
	}
	ab = aa*10 + base.I64_extend_i32_u(a0)&15
	a1 = c | 16
	if !(uint32(a1) < uint32(l2)) {
		i = h
		f = ab
		goto a
	}
	c6 = m.G1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a1))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+201186+a2))))
	if c7 != 1 {
		e = a1
		g = a2
		k = ab
		goto b
	}
	ac = ab*10 + base.I64_extend_i32_u(a2)&15
	a3 = c + 17
	if !(uint32(a3) < uint32(l2)) {
		i = h
		f = ac
		goto a
	}
	c8 = m.G1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a3))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+201186+a4))))
	if c9 != 1 {
		e = a3
		g = a4
		k = ac
		goto b
	}
	ad = ac*10 + base.I64_extend_i32_u(a4)&15
	a5 = c | 18
	if !(uint32(a5) < uint32(l2)) {
		i = h
		f = ad
		goto a
	}
	da = m.G1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a5))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+201186+a6))))
	if db != 1 {
		e = a5
		g = a6
		k = ad
		goto b
	}
	bD = ad*10 + base.I64_extend_i32_u(a6)&15
	if bD != 0 {
		goto C
	}
	bR = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
D:
	bc = y ^ 1
	r = c
	d = c + 19
E:
	bd = r + 19
	if uint32(bd) < uint32(l2) {
		goto F
	}
	j = 0
c:
	if uint32(l2) < uint32(bd) {
		goto G
	}
	b4 = l2
H:
	b5 = r + 19
	w = b4
	av = j
I:
	if 4301 <= uint32(w-bc) {
		aw = av
		goto h
	}
	bw = w - b5
	if 18 <= uint32(bw) {
		goto J
	}
	d0 = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(d0+202416+bw<<3)))
	Fn2976(m, b, ct)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d1 == 0 {
		goto K
	}
L:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	b9 = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	Fn2897(m, b+32, b+16, av)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	if y != 0 {
		goto M
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ea = 2 - d9
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ea)
M:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != -2 {
		goto N
	}
	bz = by
	bA = I
	ca = w
	bI = bH
O:
	if bz != 0 {
		ch = bz
		ci = bA
		cj = ca
		bN = bI
		goto s
	}
	s = bA
	goto e
C:
	bS = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dc
	cm = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	bT = 0
	E = 1
	a7 = bT
	ae = bD
	bU = 4
	a8 = bT
P:
	if E+-1 != a8 {
		bb = bU
		bX = a8
		goto l
	}
	F = b + 32
	dd = m.G0
	v = dd - 16
	m.G0 = v
	a9 = 4
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	de = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bW = bV << 1
	if uint32(a9) < uint32(bW) {
		goto Q
	}
	ba = a9
R:
	Fn2992(m, v+a9, bV, de, ba)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if df != 1 {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, dg, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	cn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	dm = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dm)
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(bb+a7))) = base.I32_wrap_i64(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	bE = int64(uint64(ae) >> 32)
	if base.B2i32(bE == 0) == 0 {
		E = E + 1
		a7 = a7 + 4
		ae = bE
		bU = bb
		a8 = bX
		goto P
	}
	goto T
U:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = dj
	bX = dk
	goto l
Q:
	ba = bW
	goto R
S:
	di = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = di
	m.G0 = v + 16
	goto U
N:
	if w == l2 {
		cb = by
		cc = I
		bK = bH
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
	if I < 1 {
		goto f
	}
	m.Env.Free(m, by)
	a = m.M
	goto f
m:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d7 == 0 {
		goto V
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.Env.Free(m, d8)
	a = m.M
V:
	bz = b8
	bA = bx
	ca = bx
	bI = bG
	goto O
K:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d6)
	goto L
J:
	d2 = m.G1
	d3 = m.G0
	b7 = 32
	u = d3 - b7
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 18
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bw
	d4 = m.G2
	bF = base.I64_extend_i32_u(d4+b7) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bF | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bF | base.I64_extend_i32_u(u+12)
	d5 = m.G1
	Fn217(m, d5+1375, u+16, d2+523764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if y != 0 {
		goto W
	}
	b6 = 4302
X:
	b8 = 14
	bx = b6
	bG = aw
	goto m
n:
	if H == 46 {
		goto o
	}
	if H == 69 {
		goto o
	}
	if H != 101 {
		b5 = b3
		w = G
		av = C
		goto I
	}
o:
	if 4300 < uint32(G-bc) {
		aw = C
		goto h
	}
	b8 = 0
	bx = G
	bG = C
	goto m
d:
	b3 = r + 19
	G = p
	H = q
	C = n
	goto n
Y:
	b3 = r + 19
	G = r + 36
	H = bv
	C = B
	goto n
F:
	dn = m.G1
	l = l1 + r
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l+19))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+201186+be))))
	if do == 0 {
		p = d
		q = be
		n = 0
		goto d
	}
	af = base.I64_extend_i32_u(be) & 15
	if uint32(d) < uint32(l2) {
		goto Z
	}
	bY = d
aa:
	o = r - bY
	if o+20 == 0 {
		j = af
		goto c
	}
	dp = m.G1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l+20))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+201186+bf))))
	if dq == 1 {
		goto ab
	}
	p = d + 1
	q = bf
	n = af
	goto d
Z:
	bY = l2
	goto aa
ab:
	ag = af*10 + base.I64_extend_i32_u(bf)&15
	if o+21 == 0 {
		j = ag
		goto c
	}
	dr = m.G1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+21))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+201186+bg))))
	if ds != 1 {
		p = d + 2
		q = bg
		n = ag
		goto d
	}
	ah = ag*10 + base.I64_extend_i32_u(bg)&15
	if o+22 == 0 {
		j = ah
		goto c
	}
	dt = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l+22))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+201186+bh))))
	if du != 1 {
		p = d + 3
		q = bh
		n = ah
		goto d
	}
	ai = ah*10 + base.I64_extend_i32_u(bh)&15
	if o+23 == 0 {
		j = ai
		goto c
	}
	dv = m.G1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l+23))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+201186+bi))))
	if dw != 1 {
		p = d + 4
		q = bi
		n = ai
		goto d
	}
	aj = ai*10 + base.I64_extend_i32_u(bi)&15
	if o+24 == 0 {
		j = aj
		goto c
	}
	dx = m.G1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l+24))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+201186+bj))))
	if dy != 1 {
		p = d + 5
		q = bj
		n = aj
		goto d
	}
	ak = aj*10 + base.I64_extend_i32_u(bj)&15
	if o+25 == 0 {
		j = ak
		goto c
	}
	dz = m.G1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l+25))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz+201186+bk))))
	if dA != 1 {
		p = d + 6
		q = bk
		n = ak
		goto d
	}
	al = ak*10 + base.I64_extend_i32_u(bk)&15
	if o+26 == 0 {
		j = al
		goto c
	}
	dB = m.G1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l+26))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+201186+bl))))
	if dC != 1 {
		p = d + 7
		q = bl
		n = al
		goto d
	}
	am = al*10 + base.I64_extend_i32_u(bl)&15
	if o+27 == 0 {
		j = am
		goto c
	}
	dD = m.G1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l+27))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+201186+bm))))
	if dE != 1 {
		p = d + 8
		q = bm
		n = am
		goto d
	}
	an = am*10 + base.I64_extend_i32_u(bm)&15
	if o+28 == 0 {
		j = an
		goto c
	}
	dF = m.G1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l+28))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+201186+bn))))
	if dG != 1 {
		p = d + 9
		q = bn
		n = an
		goto d
	}
	ao = an*10 + base.I64_extend_i32_u(bn)&15
	if o+29 == 0 {
		j = ao
		goto c
	}
	dH = m.G1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l+29))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+201186+bo))))
	if dI != 1 {
		p = d + 10
		q = bo
		n = ao
		goto d
	}
	ap = ao*10 + base.I64_extend_i32_u(bo)&15
	if o+30 == 0 {
		j = ap
		goto c
	}
	dJ = m.G1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l+30))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+201186+bp))))
	if dK != 1 {
		p = d + 11
		q = bp
		n = ap
		goto d
	}
	aq = ap*10 + base.I64_extend_i32_u(bp)&15
	if o+31 == 0 {
		j = aq
		goto c
	}
	dL = m.G1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l+31))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+201186+bq))))
	if dM != 1 {
		p = d + 12
		q = bq
		n = aq
		goto d
	}
	ar = aq*10 + base.I64_extend_i32_u(bq)&15
	if o+32 == 0 {
		j = ar
		goto c
	}
	dN = m.G1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+201186+br))))
	if dO != 1 {
		p = d + 13
		q = br
		n = ar
		goto d
	}
	as = ar*10 + base.I64_extend_i32_u(br)&15
	if o+33 == 0 {
		j = as
		goto c
	}
	dP = m.G1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l+33))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+201186+bs))))
	if dQ != 1 {
		p = d + 14
		q = bs
		n = as
		goto d
	}
	at = as*10 + base.I64_extend_i32_u(bs)&15
	if o+34 == 0 {
		j = at
		goto c
	}
	dR = m.G1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l+34))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+201186+bt))))
	if dS != 1 {
		p = d + 15
		q = bt
		n = at
		goto d
	}
	au = at*10 + base.I64_extend_i32_u(bt)&15
	if o+35 == 0 {
		j = au
		goto c
	}
	dT = m.G1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l+35))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+201186+bu))))
	if dU != 1 {
		p = d + 16
		q = bu
		n = au
		goto d
	}
	B = au*10 + base.I64_extend_i32_u(bu)&15
	if o+36 == 0 {
		j = B
		goto c
	}
	dV = m.G1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l+36))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+201186+bv))))
	if dW != 1 {
		goto Y
	}
	if uint32(bc|4300) < uint32(r+37) {
		aw = B
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1000000000000000000
	Fn2895(m, b+32, bZ, dX, b+16, 2)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if dY == 0 {
		goto ac
	}
	m.Env.Free(m, bZ)
	a = m.M
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	co = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	if b0 != 0 {
		goto ad
	}
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dZ)
ad:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	b1 = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	Fn2897(m, b, b+32, B*10+base.I64_extend_i32_u(bv)&15)
	a = m.M
	b2 = 18
	r = r + b2
	d = d + b2
	goto E
G:
	b4 = bd
	goto H
W:
	b6 = 4301
	goto X
z:
	bJ = f
	goto A
}
func Fn1931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bV, b, c, bW, aj, K, F, L, ak, bX, bY, bZ, al, b0, b1, am int32
	var b2, b3, b4, b5, G, N, H, O, u, P, an, Q, ao, R, f, ap int32
	var b6, S, b7, aq, b8, ar, as, at, au, av, aw, ax, ay, g, az, aA int32
	var v, aB, aC, w, x, y, z, I, T, aD, aE, p, l, s, t, n int32
	var aF, aG, aH, aI, aJ, aK, aL, b9, aM, aN, q, U, ca, cb, A, B int32
	var C, cc, aO, aP, aQ, aR, aS, cd, ce, cf, cg, h, aT, aU, ch, V int32
	var ci, i, aV, aW, cj, ck, aX, aY, aZ, a0, a1, cl, cm, cn, co, j int32
	var a2, a3, cp, W, cq, k, a4, a5, cr, cs, a6, a7, a8, a9, ba, ct int32
	var bb, bc, cu, d, cv, cw, X, cx, cy, bd, be, bf, bg, bh, cz, bi int32
	var bj, bk, cA, e, cB, cC, Y, cD, cE, cF, cG, cH, cI, cJ, cK, bl int32
	var r, Z, bm, cL, cM, cN, bn, cO, bo, aa, ab, ac, bp, ad, ae, bq int32
	var br, af, ag, D, bs, bt, o, bu, bv, cP, cQ, cR, cS, E, bw, bx int32
	var cT, cU, cV, cW, cX, J, cY, by, cZ, c0, c1, c2, bz, c3, c4, c5 int64
	var c6, bA, bB, bC, bD, bE, bF, c7, c8, bG, bH, c9, da, db, dc, bI int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, bJ, dn, do, bK, dp, dq int64
	var bL, bM, bN, bO, dr, ds, dt, du, ah, ai, bP, bQ, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, bR, bS, bT, bU, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM int64
	bV = m.G0
	b = bV - 304
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aj == 2 {
		goto x
	}
	K = aj
y:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	Fn1790(m, b+16, c, K&3, F)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == -1 {
		goto z
	}
	if L != 0 {
		goto A
	}
	if K&1 == 0 {
		goto B
	}
A:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
a:
	m.G0 = b + 304
	return
x:
	K = bW
	goto y
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == -1 {
		goto d
	}
	Fn1791(m, b+152, b+8)
	a = m.M
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if ca == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dk
	cb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb
b:
	if aN&65535 == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aN = base.I32_wrap_i64(J)
	q = base.I32_wrap_i64(int64(uint64(J) >> 32))
	bI = J
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aM)
	goto e
B:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((bY+-1)&255) {
		goto D
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bZ)
D:
	al = 0
	Fn1775(m, b+224, l2, al, al, F)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	switch b0 + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	Fn1259(m, b+224)
	a = m.M
	aw = l2
	ax = L
	ay = F
G:
	p = aw
	l = 2
	s = ax
	t = -1
	n = ay
c:
	if t == -1 {
		goto H
	}
	aF = l1
	aG = p
	aH = l
	aI = s
	aJ = 0
	aK = n
	bF = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c8
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bF | base.I64_extend_i32_u(aI)
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG<<(uint(aL)%32) | aH&65535
	Fn1259(m, b+aL)
	a = m.M
	goto a
z:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bX {
	default:
		goto e
	case 1:
	case 2:
		aM = ak
		goto g
	}
	if ak&255 != 0 {
		goto e
	}
	aM = 0
	goto g
J:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if l&65535 == 2 {
		goto K
	}
	Fn1259(m, b+16)
	a = m.M
	bG = 65535
	bH = base.I64_extend_i32_u(n)<<32 | base.I64_extend_i32_u(p)&bG<<16 | base.I64_extend_i32_u(l)&bG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	aN = l
	q = n
	bI = bH
	goto f
h:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	if c5&72057594037927935 == 0 {
		goto L
	}
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	aA = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c6
	v = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aA
	aB = 0
	w = aB
	x = 1
	y = aB
	z = g
N:
	I = 1
	if am != 2 {
		p = w
		l = x
		s = I
		t = y
		n = z
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		p = w
		l = x
		s = I
		t = y
		n = z
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aE
	if aE != 0 {
		p = w
		l = x
		s = I
		t = y
		n = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	p = w
	l = x
	s = I
	t = y
	n = z
	goto c
i:
	Fn1266(m, b+224|4)
	a = m.M
	aw = au
	ax = u
	ay = av
	goto G
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if u == 0 {
		au = l2
		av = F
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+232))
	an = 0
	Q = an
	ao = an
O:
	R = Q
	f = P + Q*72
P:
	ap = f + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b6 == -2147483575 {
		goto Q
	}
	S = R + 1
	if u != S {
		R = S
		f = f + 72
		goto P
	}
	if ao&1 != 0 {
		goto j
	}
	au = S
	av = P
	goto i
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	cY = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	by = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	am = base.I32_wrap_i64(by)
	if am != 2 {
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
		cZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = c0
		goto h
	}
	Fn469(m, b+224, b+56|4)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b3 != 1 {
		goto h
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	bz = *(*int64)(unsafe.Add(a, uint32(b)+236))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		O = N
		goto k
	}
	H = N + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		O = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	O = H
k:
	aF = b4
	aG = O
	aH = G
	aI = base.I32_wrap_i64(bz)
	aJ = 1
	aK = b5
	bF = bz & -4294967296
	goto I
R:
	at = *(*int32)(unsafe.Add(a, uint32(b)+228))
	p = int32(uint32(at) >> 16)
	l = at
	s = u
	t = 0
	n = P
	goto c
j:
	goto R
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aq
	c3 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c3
	Fn979(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483582
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aq
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = c4
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b8
	ar = 1
	as = R + ar
	if as != u {
		Q = as
		ao = ar
		goto O
	}
	goto j
L:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	w = aC
	x = 0
	y = -1
	z = int32(uint32(aC) >> 16)
	goto N
K:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = db
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b9
	dc = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
S:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1265(m, l0, b+96, c)
	a = m.M
	goto b
m:
	E = m.G1
	dI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	goto l
d:
	bs = base.I32_wrap_i64(bI)
	if bs&1 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto a
C:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+157)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+154)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if cc != 1 {
		goto n
	}
	aO = C & 65535
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if aO == aP {
		goto U
	}
	aS = base.B2i32(uint32(aO) <= uint32(aP))
V:
	if aS == 0 {
		goto o
	}
n:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	if ck == 0 {
		goto p
	}
	aX = C & 65535
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if aX == aY {
		goto W
	}
	a1 = base.B2i32(uint32(aX) < uint32(aY))
X:
	if a1 == 0 {
		goto q
	}
p:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if cs == 0 {
		goto r
	}
	a6 = C & 65535
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	if a6 == a7 {
		goto Y
	}
	ba = base.B2i32(uint32(a7) <= uint32(a6))
Z:
	if ba == 0 {
		goto s
	}
r:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if cy == 0 {
		goto t
	}
	bd = C & 65535
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if bd == be {
		goto aa
	}
	bh = base.B2i32(uint32(be) < uint32(bd))
ab:
	if bh == 0 {
		goto u
	}
t:
	if U == 2 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2052(m, b+224, U, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cF != 1 {
		goto ac
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bO
	dr = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bN
	ds = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bM
	dt = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bL
	du = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = du
	cG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cG
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	cf = Fn470(m, l1+14, b+224)
	a = m.M
	if cf != 0 {
		goto ad
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	dl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dl
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
af:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	dm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = dm
	ch = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ch
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
ag:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32(A&255) <= uint32(cd) {
		goto n
	}
	goto o
U:
	aQ = B & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aQ == aR {
		goto ag
	}
	aS = base.B2i32(uint32(aQ) <= uint32(aR))
	goto V
ae:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	V = m.G1
	ci = m.G0
	i = ci - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 461777
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V + 495332
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 303
	aV = m.G2
	bJ = 32
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(aV+28)<<(uint(bJ)%64) | base.I64_extend_i32_u(i+aW)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(aV+aW)<<(uint(bJ)%64) | base.I64_extend_i32_u(i)
	cj = m.G1
	Fn217(m, cj+3518, i+16, V+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cm + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	cn = Fn470(m, l1+20, b+224)
	a = m.M
	if cn != 0 {
		goto ah
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = co
	dn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	a3 = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	do = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = do
	cp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = cp
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
ak:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if uint32(A&255) < uint32(cl) {
		goto p
	}
	goto q
W:
	aZ = B & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if aZ == a0 {
		goto ak
	}
	a1 = base.B2i32(uint32(aZ) < uint32(a0))
	goto X
ai:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	W = m.G1
	cq = m.G0
	k = cq - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 303
	a4 = m.G2
	bK = 32
	a5 = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(a4+28)<<(uint(bK)%64) | base.I64_extend_i32_u(k+a5)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(a4+a5)<<(uint(bK)%64) | base.I64_extend_i32_u(k)
	cr = m.G1
	Fn217(m, cr+3518, k+16, W+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bb = b + 236
	bc = 0
	cu = m.G0
	d = cu - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cv + 517956
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	cw = Fn470(m, l1+26, d+12)
	a = m.M
	if cw == bc {
		goto al
	}
	X = m.G1
	Fn223(m, X+461777, 55, d+31, X+495332, X+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if uint32(ct) <= uint32(A&255) {
		goto r
	}
	goto s
Y:
	a8 = B & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a8 == a9 {
		goto am
	}
	ba = base.B2i32(uint32(a9) <= uint32(a8))
	goto Z
an:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483628
	Fn1265(m, l0, b+224, c)
	a = m.M
	goto b
al:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = cx
	dp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = dp
	m.G0 = d + 32
	goto an
u:
	bi = b + 236
	bj = 32
	bk = 0
	cA = m.G0
	e = cA - bj
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB + 517956
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	cC = Fn470(m, l1+bj, e+12)
	a = m.M
	if cC == bk {
		goto ao
	}
	Y = m.G1
	Fn223(m, Y+461777, 55, e+31, Y+495332, Y+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if uint32(cz) < uint32(A&255) {
		goto t
	}
	goto u
aa:
	bf = B & 255
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if bf == bg {
		goto ap
	}
	bh = base.B2i32(uint32(bg) < uint32(bf))
	goto ab
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483629
	Fn1265(m, l0, b+224, c)
	a = m.M
	goto b
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cD
	dq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = dq
	m.G0 = e + 32
	goto aq
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2053(m, b+192, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cI == 2 {
		cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
		cK = m.G0
		bl = 16
		r = cK - bl
		m.G0 = r
		Z = m.G1
		bm = cJ & 255
		cL = int32(*(*uint8)(unsafe.Add(a, uint32(Z+490964+bm))))
		*(*int32)(unsafe.Add(a, uint32(r)+4)) = cL
		cM = *(*int32)(unsafe.Add(a, uint32(Z+600880+bm<<2)))
		*(*int32)(unsafe.Add(a, uint32(r))) = cM
		cN = m.G2
		bn = 8
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(cN+bn)<<32 | base.I64_extend_i32_u(r)
		Fn973(m, b+192, Z+2718, r+bn)
		a = m.M
		m.G0 = r + bl
		ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+250)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+226)) = ai
		*(*int64)(unsafe.Add(a, uint32(b)+58)) = ai
		bP = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+66)) = bP
		bQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+74)) = bQ
		*(*int64)(unsafe.Add(a, uint32(b)+82)) = ah
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = ai
		dv = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dv
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bP
		dw = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dw
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bQ
		dx = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dx
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = ah
		dy = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dy
		cO = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cO
		goto b
	}
	bo = 65535
	aa = C & bo
	ab = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ac = ab & bo
	if aa == ac {
		goto ar
	}
	af = base.B2i32(uint32(ac) < uint32(aa)) - base.B2i32(uint32(aa) < uint32(ac))
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch af & 255 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	if ag&1 != 0 {
		goto m
	}
	goto d
ar:
	bp = 255
	ad = B & bp
	ae = int32(uint32(ab)>>16) & bp
	if ad != ae {
		af = base.B2i32(uint32(ae) < uint32(ad)) - base.B2i32(uint32(ad) < uint32(ae))
		goto v
	}
	bq = A & 255
	br = int32(uint32(ab) >> 24)
	af = base.B2i32(uint32(br) < uint32(bq)) - base.B2i32(uint32(bq) < uint32(br))
	goto v
w:
	D = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	goto l
at:
	if ag&1 != 0 {
		goto d
	}
	goto w
as:
	if ag&1 == 0 {
		goto w
	}
	goto m
T:
	bt = int32(uint32(bs) >> 16)
	if bt != 0 {
		goto au
	}
	o = m.Env.Malloc(m, int32(72))
	a = m.M
	if o == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
av:
	bv = -1
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bv
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 22
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cP + 39000
	goto a
au:
	Fn2055(m, b+224, bt, q, int32(uint32(q)>>8))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cQ == 1 {
		bR = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
		bS = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = bU
		dE = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dE
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bT
		dF = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dF
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bS
		dG = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dG
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = bR
		dH = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dH
		cR = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cS
	goto a
}
func Fn2039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bn, b, bo, l, aa, bp, bq, br, bs, ab, bt, n, ac, bu, ad, ae int32
	var af, ag, bv, o, ah, bw, bx, by, bz, ai, bA, p, aj, bB, ak, al int32
	var am, an, bC, bD, bE, bF, bG, bH, q, ao, bI, bJ, bK, ap, r, F int32
	var bL, bM, bN, aq, ar, as, bO, at, bP, bQ, au, s, G, bR, bS, bT int32
	var av, H, z, aw, bU, bV, bW, bX, bY, bZ, ax, b0, e, A, b1, ay int32
	var az, b2, f, aA, aB, aC, aD, b3, aE, t, I, b4, b5, b6, aF, aG int32
	var aH, b7, aI, b8, b9, aJ, u, J, ca, cb, cc, aK, K, B, cd, ce int32
	var aL, C, g, cf, L, U, h, cg, N, V, O, ch, ci, aM, c, aN int32
	var aO, cj, ck, W, aP, cl, cm, cn, aQ, v, P, co, cp, cq, aR, aS int32
	var aT, cr, aU, cs, ct, aV, w, Q, cu, cv, cw, aW, R, D, cx, cy int32
	var aX, cz, d, aY, aZ, S, x, cA, a0, T, a1, E, i, a2, X, cB int32
	var cC, Y, a3, cD, j, cE, a4, a5, cF, k, a6, a7, a8, a9, ba, bb int32
	var bc, cG, cH, bd, cI, cJ, cK, cL, be, cM, cN, cO, cP, cQ, y, Z int32
	var bf, cR, cS, cT, bg, bh int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de, bi, bj, bk, bl, bm, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt int64
	bn = m.G0
	b = bn - 208
	m.G0 = b
	bo = m.G9
	l = *(*int32)(unsafe.Add(a, uint32(bo)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
x:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bp == 3 {
		goto y
	}
	bq = Fn612(m, l1)
	a = m.M
	ab = bq
z:
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
A:
	bu = m.Env.PyErr_GivenExceptionMatches(m, n, l)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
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
	if bu != 0 {
		goto B
	}
	bv = m.G43
	o = *(*int32)(unsafe.Add(a, uint32(bv)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
C:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bw == 3 {
		goto D
	}
	bx = Fn612(m, l1)
	a = m.M
	ai = bx
E:
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	p = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
F:
	bB = m.Env.PyErr_GivenExceptionMatches(m, p, o)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if bB != 0 {
		goto G
	}
	bC = Fn2258(m, l1)
	a = m.M
	if bC != 0 {
		goto H
	}
	bD = Fn2259(m, l1)
	a = m.M
	if bD != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
a:
	m.G0 = b + 208
	return
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cQ == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Z == 0 {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if bf == 0 {
		goto K
	}
	m.T0[bf].(func(*base.Module, int32))(m, Z)
	a = m.M
K:
	cR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cR == 0 {
		goto a
	}
	m.Env.Free(m, Z)
	a = m.M
	goto a
L:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cO = m.G1
	cP = m.G1
	Fn217(m, cP+206009, 145, cO+518324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn194(m, 8, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cN = m.G1
	Fn225(m, b+120, cN+40870, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cM = m.G1
	Fn225(m, b+120, cM+40870, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G1
	Fn217(m, be+211140, 81, be+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cK = m.G1
	cL = m.G1
	Fn217(m, cL+206009, 145, cK+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cJ = m.G1
	Fn225(m, b+120, cJ+40804, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cI = m.G1
	Fn225(m, b+120, cI+40804, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bd = m.G1
	Fn217(m, bd+211140, 81, bd+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cH = m.G1
	Fn225(m, b+120, cH+40840, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cG = m.G1
	Fn225(m, b+120, cG+40840, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = m.G1
	Fn217(m, bc+211140, 81, bc+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bb = m.G1
	Fn217(m, bb+211140, 81, bb+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ba = m.G1
	Fn217(m, ba+211140, 81, ba+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if br != 1 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bs != 0 {
		goto n
	}
	ab = l1 + 24
	goto z
aa:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn352(m, b+112, j)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cE != 1 {
		goto ab
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(W)))
	x = *(*int32)(unsafe.Add(a, uint32(S)+44))
	if x != 0 {
		goto ac
	}
	X = 8
p:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[2])))
	if cC <= 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(S)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(S)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(cD)
	Fn2260(m, l0, b+112)
	a = m.M
	goto b
q:
	aX = 72
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn1288(m, b+aX, cz+40)
	a = m.M
	d = m.Env.Malloc(m, aX)
	a = m.M
	if d == 0 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aY {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	aZ = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	de = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = de
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
r:
	aP = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[85]))))
	if cm != 3 {
		goto af
	}
	aR = aP + 509952
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == aT {
		goto o
	}
	cr = m.Env.PyType_IsSubtype(m, aS, aT)
	a = m.M
	if cr != 0 {
		goto o
	}
	aU = m.G1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[85]))))
	if cs != 3 {
		goto ah
	}
	aW = aU + 509952
ai:
	R = *(*int32)(unsafe.Add(a, uint32(aW)))
	D = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741824 <= D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = D + 1
	if D == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn341(m, b, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	if cy == 0 {
		goto aa
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aj:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cj != 1 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ck != 0 {
		goto j
	}
	W = l1 + 24
	goto r
s:
	aL = 1
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	g = *(*int32)(unsafe.Add(a, uint32(C+44)))
	if g == 0 {
		U = aL
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C+40)))
	L = m.Env.Malloc(m, g)
	a = m.M
	if L == 0 {
		goto U
	}
	if g == 0 {
		U = L
		goto t
	}
	base.MemoryCopy(m, L, cf, g)
	U = L
t:
	h = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if h == 0 {
		V = aL
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C+52)))
	N = m.Env.Malloc(m, h)
	a = m.M
	if N == 0 {
		goto T
	}
	if h == 0 {
		V = N
		goto u
	}
	base.MemoryCopy(m, N, cg, h)
	V = N
u:
	O = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if O == 0 {
		goto v
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	if ci <= 0 {
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
v:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN + 1
ak:
	aO = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483588
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
w:
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == aH {
		goto q
	}
	b7 = m.Env.PyType_IsSubtype(m, aG, aH)
	a = m.M
	if b7 != 0 {
		goto q
	}
	aI = m.G1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[86]))))
	if b8 != 3 {
		goto al
	}
	aK = aI + 510124
am:
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	B = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= B {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = B + 1
	if B == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if cd == 3 {
		goto aj
	}
	ce = Fn612(m, l1)
	a = m.M
	W = ce
	goto r
an:
	b3 = m.G0
	aE = 16
	t = b3 - aE
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = I + 510324
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I + 67804
	b4 = m.G2
	Fn196(m, b+112, I+510084, b4+6, I+40804, 18, t+4)
	a = m.M
	m.G0 = t + aE
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b5 != 0 {
		goto W
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aF = b6
	goto w
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	b1 = m.Env.PyUnicode_AsUTF8AndSize(m, e, b)
	a = m.M
	if b1 != 0 {
		goto ap
	}
	Fn239(m, b+120)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
G:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bW == 3 {
		goto aq
	}
	bX = Fn612(m, l1)
	a = m.M
	ax = bX
ar:
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	e = m.Env.PyObject_Str(m, b0)
	a = m.M
	if e != 0 {
		goto ao
	}
	A = b + 176
	Fn239(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cY = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	goto b
B:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bE == 3 {
		goto as
	}
	bF = Fn612(m, l1)
	a = m.M
	q = bF
at:
	ao = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[87]))))
	if bJ != 3 {
		goto au
	}
	aq = ao + 513660
av:
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == as {
		goto s
	}
	bO = m.Env.PyType_IsSubtype(m, ar, as)
	a = m.M
	if bO != 0 {
		goto s
	}
	at = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[87]))))
	if bP != 3 {
		goto aw
	}
	av = at + 513660
ax:
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = z + 1
	if z == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
e:
	aw = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[86]))))
	if bV != 3 {
		goto an
	}
	aF = aw + 510124
	goto w
D:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if by != 1 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bz != 0 {
		goto m
	}
	ai = l1 + 24
	goto E
as:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bG != 1 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bH != 0 {
		goto l
	}
	q = l1 + 24
	goto at
au:
	bK = m.G0
	ap = 16
	r = bK - ap
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F + 514680
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F + 67804
	bL = m.G2
	Fn196(m, b+112, F+513620, bL+5, F+40840, 19, r+4)
	a = m.M
	m.G0 = r + ap
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bM != 0 {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = bN
	goto av
aw:
	bQ = m.G0
	au = 16
	s = bQ - au
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = G + 514680
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G + 67804
	bR = m.G2
	Fn196(m, b+112, G+513620, bR+5, G+40840, 19, s+4)
	a = m.M
	m.G0 = s + au
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bS != 0 {
		goto Y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = bT
	goto ax
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bY != 1 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bZ != 0 {
		goto k
	}
	ax = l1 + 24
	goto ar
ap:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	b2 = Fn1886(m, b)
	a = m.M
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA + 1
ay:
	aB = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 2147483707
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
al:
	b9 = m.G0
	aJ = 16
	u = b9 - aJ
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J + 510324
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J + 67804
	ca = m.G2
	Fn196(m, b+112, J+510084, ca+6, J+40804, 18, u+4)
	a = m.M
	m.G0 = u + aJ
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb != 0 {
		goto V
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aK = cc
	goto am
af:
	cn = m.G0
	aQ = 16
	v = cn - aQ
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P + 511932
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = P + 67804
	co = m.G2
	Fn196(m, b+112, P+509912, co+27, P+40870, 15, v+4)
	a = m.M
	m.G0 = v + aQ
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cp != 0 {
		goto Q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aR = cq
	goto ag
ah:
	ct = m.G0
	aV = 16
	w = ct - aV
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q + 511932
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Q + 67804
	cu = m.G2
	Fn196(m, b+112, Q+509912, cu+27, Q+40870, 15, w+4)
	a = m.M
	m.G0 = w + aV
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aW = cw
	goto ai
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(S)+40))
	a0 = x * 56
	T = Fn252(m, a0, 8)
	a = m.M
	if T == 0 {
		goto N
	}
	a1 = x
	E = 0
az:
	if x*56 == E {
		X = T
		goto p
	}
	Fn1281(m, b+112, cA+E)
	a = m.M
	i = T + E
	df = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(i))) = dl
	a2 = a1 + -1
	if a2 != 0 {
		a1 = a2
		E = E + 56
		goto az
	}
	X = T
	goto p
ab:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	cF = Fn1886(m, b+40)
	a = m.M
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6 + 1
aA:
	a7 = -1
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cF
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 2147483706
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
J:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[2])))
	if !(0 < cT) {
		Fn224(m, y)
		a = m.M
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bP, b, A, bQ, B, G, ai, aj, bR, bS, bT, ak, bU, bV, al, bW int32
	var bX, bY, bZ, C, H, D, I, p, J, am, K, an, e, L, ao, b0 int32
	var N, b1, ap, b2, aq, ar, as, at, au, av, aw, ax, O, ay, az, q int32
	var aA, aB, r, s, t, u, E, P, aC, aD, h, j, n, i, o, aE int32
	var aF, aG, aH, aI, aJ, aK, b3, aL, aM, k, Q, b4, b5, v, w, x int32
	var b6, aN, aO, aP, aQ, aR, b7, b8, b9, ca, R, aS, aT, cb, S, cc int32
	var f, aU, aV, cd, ce, aW, aX, aY, aZ, a0, cf, cg, ch, ci, T, a1 int32
	var a2, cj, U, ck, g, a3, a4, cl, cm, a5, a6, a7, a8, a9, cn, ba int32
	var bb, co, c, cp, cq, V, cr, cs, bc, bd, be, bf, bg, ct, bh, bi int32
	var bj, cu, d, cv, cw, W, cx, cy, cz, cA, cB, cC, cD, cE, bk, l int32
	var X, bl, cF, cG, cH, bm, cI, bn, Y, Z, aa, bo, ab, ac, bp, bq int32
	var ad, ae, y, br, bs, af, bt, bu, cJ, cK, cL, cM, z, bv, bw int32
	var cN, cO, cP, cQ, cR, F, cS, bx, cT, cU, cV, cW, by, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, bz, c5, c6, bA, bB, c7, c8, c9, da, bC, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, bD, dl, dm, bE, dn, do, bF int64
	var bG, bH, bI, dp, dq, dr, ds, ag, ah, bJ, bK, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, bL, bM, bN, bO, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK int64
	bP = m.G0
	b = bP - 304
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	Fn2221(m, b+16, l2, B)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == -1 {
		goto x
	}
	if G != 0 {
		goto y
	}
	if A&255 == 2 {
		goto z
	}
	ai = A
A:
	if ai&1 == 0 {
		goto B
	}
y:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
a:
	m.G0 = b + 304
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == -1 {
		goto d
	}
	Fn1791(m, b+152, b+8)
	a = m.M
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if b4 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	db = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = di
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b5
b:
	if aM&65535 == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	aM = base.I32_wrap_i64(F)
	k = base.I32_wrap_i64(int64(uint64(F) >> 32))
	bC = F
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aL)
	goto e
B:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((bS+-1)&255) {
		goto D
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bT)
D:
	ak = 0
	Fn2222(m, b+224, l2, ak, ak, B)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	switch bU + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	Fn1259(m, b+224)
	a = m.M
	av = A
	aw = B
	ax = G
G:
	h = 2
	j = av
	n = -1
	i = aw
	o = ax
c:
	if n == -1 {
		goto H
	}
	aE = l1
	aF = 0
	aG = h
	aH = j
	aI = i
	aJ = o
	bz = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz | base.I64_extend_i32_u(aJ)
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH<<(uint(aK)%32) | aG&65535
	Fn1259(m, b+aK)
	a = m.M
	goto a
x:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bR {
	default:
		goto e
	case 1:
		goto J
	case 2:
		aL = aj
		goto g
	}
z:
	ai = bQ
	goto A
J:
	if aj&255 != 0 {
		goto e
	}
	aL = 0
	goto g
K:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if h&65535 == 2 {
		goto L
	}
	Fn1259(m, b+16)
	a = m.M
	bA = 65535
	bB = base.I64_extend_i32_u(i)<<32 | base.I64_extend_i32_u(j)&bA<<16 | base.I64_extend_i32_u(h)&bA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	aM = h
	k = i
	bC = bB
	goto f
h:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+236))
	if cZ&72057594037927935 == 0 {
		goto M
	}
	O = m.Env.Malloc(m, int32(72))
	a = m.M
	if O == 0 {
		goto K
	}
	ay = b + 192
	Fn2181(m, ay, l2)
	a = m.M
	az = b + 224
	Fn2182(m, az, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -1
	q = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c4
	base.MemoryCopy(m, O, az, int32(72))
	aA = 0
	r = 1
	s = aA
	t = aA
	u = O
N:
	E = 1
	if al != 2 {
		h = r
		j = s
		n = t
		i = u
		o = E
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		h = r
		j = s
		n = t
		i = u
		o = E
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aD
	if aD != 0 {
		h = r
		j = s
		n = t
		i = u
		o = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = r
	j = s
	n = t
	i = u
	o = E
	goto c
i:
	Fn1266(m, b+224|4)
	a = m.M
	av = at
	aw = au
	ax = p
	goto G
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if p == 0 {
		at = A
		au = B
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+232))
	am = 0
	K = am
	an = am
O:
	e = J + K*72
	L = K
P:
	ao = e + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if b0 == -2147483575 {
		goto Q
	}
	N = L + 1
	if p != N {
		e = e + 72
		L = N
		goto P
	}
	if an&1 != 0 {
		goto j
	}
	at = N
	au = J
	goto i
E:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	cS = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	bx = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	al = base.I32_wrap_i64(bx)
	if al != 2 {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
		cT = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = cU
		goto h
	}
	Fn469(m, b+224, b+56|4)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bX != 1 {
		goto h
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	by = *(*int64)(unsafe.Add(a, uint32(b)+236))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < H {
		I = H
		goto k
	}
	D = H + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		I = D
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	I = D
k:
	aE = bY
	aF = 1
	aG = C
	aH = I
	aI = bZ
	aJ = base.I32_wrap_i64(by)
	bz = by & -4294967296
	goto I
R:
	as = *(*int32)(unsafe.Add(a, uint32(b)+228))
	h = as
	j = int32(uint32(as) >> 16)
	n = 0
	i = J
	o = p
	goto c
j:
	goto R
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ap
	cX = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	Fn979(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483582
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	cY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = cY
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b2
	aq = 1
	ar = L + aq
	if ar != p {
		K = ar
		an = aq
		goto O
	}
	goto j
M:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	r = 0
	s = aB
	t = -1
	u = int32(uint32(aB) >> 16)
	goto N
L:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c9
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b3
	da = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
S:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2202(m, l0, b+96, l2)
	a = m.M
	goto b
m:
	z = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	goto l
d:
	br = base.I32_wrap_i64(bC)
	if br&1 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
C:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+157)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+154)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if b6 != 1 {
		goto n
	}
	aN = x & 65535
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if aN == aO {
		goto U
	}
	aR = base.B2i32(uint32(aN) <= uint32(aO))
V:
	if aR == 0 {
		goto o
	}
n:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	if ce == 0 {
		goto p
	}
	aW = x & 65535
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if aW == aX {
		goto W
	}
	a0 = base.B2i32(uint32(aW) < uint32(aX))
X:
	if a0 == 0 {
		goto q
	}
p:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if cm == 0 {
		goto r
	}
	a5 = x & 65535
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	if a5 == a6 {
		goto Y
	}
	a9 = base.B2i32(uint32(a6) <= uint32(a5))
Z:
	if a9 == 0 {
		goto s
	}
r:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if cs == 0 {
		goto t
	}
	bc = x & 65535
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if bc == bd {
		goto aa
	}
	bg = base.B2i32(uint32(bd) < uint32(bc))
ab:
	if bg == 0 {
		goto u
	}
t:
	if Q == 2 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2052(m, b+224, Q, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cz != 1 {
		goto ac
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bI
	dp = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bH
	dq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bG
	dr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bF
	ds = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ds
	cA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8 + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	b9 = Fn470(m, l1+14, b+224)
	a = m.M
	if b9 != 0 {
		goto ad
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ca
	dj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dj
	R = m.Env.Malloc(m, int32(72))
	a = m.M
	if R == 0 {
		goto ae
	}
	aS = b + 56
	Fn2181(m, aS, l2)
	a = m.M
	aT = b + 224
	Fn2182(m, aT, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	dk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dk
	cb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	base.MemoryCopy(m, R, aT, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
af:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32(v&255) <= uint32(b7) {
		goto n
	}
	goto o
U:
	aP = w & 255
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aP == aQ {
		goto af
	}
	aR = base.B2i32(uint32(aP) <= uint32(aQ))
	goto V
ae:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	S = m.G1
	cc = m.G0
	f = cc - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 461777
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 495332
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 303
	aU = m.G2
	bD = 32
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aU+28)<<(uint(bD)%64) | base.I64_extend_i32_u(f+aV)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aU+aV)<<(uint(bD)%64) | base.I64_extend_i32_u(f)
	cd = m.G1
	Fn217(m, cd+3518, f+16, S+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cg + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	ch = Fn470(m, l1+20, b+224)
	a = m.M
	if ch != 0 {
		goto ag
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ci
	dl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dl
	T = m.Env.Malloc(m, int32(72))
	a = m.M
	if T == 0 {
		goto ah
	}
	a1 = b + 56
	Fn2181(m, a1, l2)
	a = m.M
	a2 = b + 224
	Fn2182(m, a2, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	dm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dm
	cj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cj
	base.MemoryCopy(m, T, a2, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
ai:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if uint32(v&255) < uint32(cf) {
		goto p
	}
	goto q
W:
	aY = w & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if aY == aZ {
		goto ai
	}
	a0 = base.B2i32(uint32(aY) < uint32(aZ))
	goto X
ah:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	U = m.G1
	ck = m.G0
	g = ck - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 303
	a3 = m.G2
	bE = 32
	a4 = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(a3+28)<<(uint(bE)%64) | base.I64_extend_i32_u(g+a4)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(a3+a4)<<(uint(bE)%64) | base.I64_extend_i32_u(g)
	cl = m.G1
	Fn217(m, cl+3518, g+16, U+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ba = b + 236
	bb = 0
	co = m.G0
	c = co - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cp + 517956
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	cq = Fn470(m, l1+26, c+12)
	a = m.M
	if cq == bb {
		goto aj
	}
	V = m.G1
	Fn223(m, V+461777, 55, c+31, V+495332, V+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if uint32(cn) <= uint32(v&255) {
		goto r
	}
	goto s
Y:
	a7 = w & 255
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a7 == a8 {
		goto ak
	}
	a9 = base.B2i32(uint32(a8) <= uint32(a7))
	goto Z
al:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483628
	Fn2202(m, l0, b+224, l2)
	a = m.M
	goto b
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = cr
	dn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = dn
	m.G0 = c + 32
	goto al
u:
	bh = b + 236
	bi = 32
	bj = 0
	cu = m.G0
	d = cu - bi
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cv + 517956
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	cw = Fn470(m, l1+bi, d+12)
	a = m.M
	if cw == bj {
		goto am
	}
	W = m.G1
	Fn223(m, W+461777, 55, d+31, W+495332, W+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if uint32(ct) < uint32(v&255) {
		goto t
	}
	goto u
aa:
	be = w & 255
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if be == bf {
		goto an
	}
	bg = base.B2i32(uint32(bf) < uint32(be))
	goto ab
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483629
	Fn2202(m, l0, b+224, l2)
	a = m.M
	goto b
am:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cx
	do = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = do
	m.G0 = d + 32
	goto ao
ac:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2053(m, b+192, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cC == 2 {
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
		cE = m.G0
		bk = 16
		l = cE - bk
		m.G0 = l
		X = m.G1
		bl = cD & 255
		cF = int32(*(*uint8)(unsafe.Add(a, uint32(X+490644+bl))))
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = cF
		cG = *(*int32)(unsafe.Add(a, uint32(X+599600+bl<<2)))
		*(*int32)(unsafe.Add(a, uint32(l))) = cG
		cH = m.G2
		bm = 8
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(cH+bm)<<32 | base.I64_extend_i32_u(l)
		Fn973(m, b+192, X+2718, l+bm)
		a = m.M
		m.G0 = l + bk
		ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+250)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+226)) = ah
		*(*int64)(unsafe.Add(a, uint32(b)+58)) = ah
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+66)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+74)) = bK
		*(*int64)(unsafe.Add(a, uint32(b)+82)) = ag
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = ah
		dt = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dt
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bJ
		du = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = du
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bK
		dv = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dv
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = ag
		dw = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dw
		cI = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cI
		goto b
	}
	bn = 65535
	Y = x & bn
	Z = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aa = Z & bn
	if Y == aa {
		goto ap
	}
	ad = base.B2i32(uint32(aa) < uint32(Y)) - base.B2i32(uint32(Y) < uint32(aa))
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch ad & 255 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	if ae&1 != 0 {
		goto m
	}
	goto d
ap:
	bo = 255
	ab = w & bo
	ac = int32(uint32(Z)>>16) & bo
	if ab != ac {
		ad = base.B2i32(uint32(ac) < uint32(ab)) - base.B2i32(uint32(ab) < uint32(ac))
		goto v
	}
	bp = v & 255
	bq = int32(uint32(Z) >> 24)
	ad = base.B2i32(uint32(bq) < uint32(bp)) - base.B2i32(uint32(bp) < uint32(bq))
	goto v
w:
	y = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	goto l
ar:
	if ae&1 != 0 {
		goto d
	}
	goto w
aq:
	if ae&1 == 0 {
		goto w
	}
	goto m
T:
	bs = int32(uint32(br) >> 16)
	if bs != 0 {
		goto as
	}
	af = m.Env.Malloc(m, int32(72))
	a = m.M
	if af == 0 {
		goto S
	}
	bt = b + 56
	Fn2181(m, bt, l2)
	a = m.M
	bu = b + 224
	Fn2182(m, bu, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = 22
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cJ + 39000
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = -2147483583
	base.MemoryCopy(m, af, bu, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
as:
	Fn2055(m, b+224, bs, k, int32(uint32(k)>>8))
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cK == 1 {
		bL = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = bO
		dC = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dC
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bN
		dD = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dD
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bM
		dE = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dE
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = bL
		dF = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dF
		cL = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cL
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cM
	goto a
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, bW, b, bX, am, o, an, ao, bY, bZ, b0, ap, aq, ar, as, b1 int32
	var y, at, au, r, av, b2, b3, aw, ax, b4, b5, b6, z, ay, az, b7 int32
	var b8, aA, s, aB, b9, ca, aC, aD, cb, cc, cd, A, B, C, D, E int32
	var F, G, H, I, aE, aF, aG, aH, t, ce, cf, h, u, j, J, v int32
	var K, w, x, cg, aI, L, ch, ci, cj, ck, cl, k, l, N, aJ, aK int32
	var aL, cm, cn, co, aM, aN, cp, cq, cr, cs, ct, O, aO, aP, cu, P int32
	var cv, e, aQ, aR, cw, aS, Q, aT, aU, aV, cx, cy, cz, aW, aX, cA int32
	var cB, cC, cD, cE, R, aY, aZ, cF, S, cG, f, a0, a1, cH, a2, T int32
	var a3, a4, a5, cI, cJ, cK, a6, a7, cL, cM, cN, cO, cP, U, a8, a9 int32
	var cQ, V, cR, g, ba, bb, cS, bc, W, bd, be, bf, cT, cU, cV, bg int32
	var bh, cW, cX, bi, bj, cY, d, cZ, c0, X, c1, bk, c2, c3, bl, bm int32
	var c4, n, bn, bo, bp, c5, c6, c7, bq, Y, br, bs, p, bt, bu, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, c8 int32
	var c9, da, db, dc, dd, de, df, dg, c, bv, ai, bw, bx, by, dh, di int64
	var dj, dk, bz, dl, dm, bA, bB, aj, bC, bD, bE, dn, do, dp, dq, bF int64
	var dr, ds, bG, bH, ak, bI, bJ, bK, dt, du, dv, dw, bL, dx, dy, bM int64
	var bN, al, bO, bP, bQ, dz, dA, dB, dC, bR, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, bS, bT, bU, bV, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX int64
	var q, dY float64
	i = 0
	bW = m.G0
	b = bW - 176
	m.G0 = b
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if am == 2 {
		goto t
	}
	o = am
u:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an < 0 {
		goto v
	}
	ao = 3
w:
	switch ao + -2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
c:
	Y = m.Env.Malloc(m, int32(72))
	a = m.M
	if Y == 0 {
		goto B
	}
	br = b + 40
	Fn2181(m, br, l2)
	a = m.M
	bs = b + 96
	Fn2182(m, bs, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	p = m.G1
	dR = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dV
	base.MemoryCopy(m, Y, bs, int32(72))
	bt = Y
C:
	bu = 1
	Z = bt
	aa = o
	ab = bu
	ac = i
	ad = 0
	ae = bu
	af = i
	ag = i
	ah = i
o:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+23))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c8
	dW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = dX
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
a:
	m.G0 = b + 176
	return
t:
	o = bX
	goto u
B:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == -1 {
		goto e
	}
	if j == 2 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+115)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	k = h
	l = j
E:
	c = *(*int64)(unsafe.Add(a, uint32(b)+108))
	if L == 2 {
		goto f
	}
	bv = int64(uint64(c) >> 48)
	if L&l != 0 {
		goto F
	}
	N = 255
	aJ = 3600
	aK = 60
	aL = base.I32_wrap_i64(int64(uint64(c)>>32))&N*aJ + base.I32_wrap_i64(bv)&N + base.I32_wrap_i64(int64(uint64(c)>>40))&N*aK
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aM = cm*aK + cn*aJ + co
	if aL == aM {
		goto G
	}
	aN = base.B2i32(uint32(aL) <= uint32(aM))
H:
	if aN == 0 {
		goto g
	}
f:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aS == 2 {
		goto h
	}
	bB = int64(uint64(c) >> 48)
	if l&aS&1 != 0 {
		goto I
	}
	Q = 255
	aT = 3600
	aU = 60
	aV = base.I32_wrap_i64(int64(uint64(c)>>32))&Q*aT + base.I32_wrap_i64(bB)&Q + base.I32_wrap_i64(int64(uint64(c)>>40))&Q*aU
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	aW = cx*aU + cy*aT + cz
	if aV == aW {
		goto J
	}
	aX = base.B2i32(uint32(aV) < uint32(aW))
K:
	if aX == 0 {
		goto i
	}
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a2 == 2 {
		goto j
	}
	bH = int64(uint64(c) >> 48)
	if l&a2&1 != 0 {
		goto L
	}
	T = 255
	a3 = 3600
	a4 = 60
	a5 = base.I32_wrap_i64(int64(uint64(c)>>32))&T*a3 + base.I32_wrap_i64(bH)&T + base.I32_wrap_i64(int64(uint64(c)>>40))&T*a4
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	a6 = cI*a4 + cJ*a3 + cK
	if a5 == a6 {
		goto M
	}
	a7 = base.B2i32(uint32(a6) <= uint32(a5))
N:
	if a7 == 0 {
		goto k
	}
j:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bc == 2 {
		goto l
	}
	bN = int64(uint64(c) >> 48)
	if l&bc&1 != 0 {
		goto O
	}
	W = 255
	bd = 3600
	be = 60
	bf = base.I32_wrap_i64(int64(uint64(c)>>32))&W*bd + base.I32_wrap_i64(bN)&W + base.I32_wrap_i64(int64(uint64(c)>>40))&W*be
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	bg = cT*be + cU*bd + cV
	if bf == bg {
		goto P
	}
	bh = base.B2i32(uint32(bg) < uint32(bf))
Q:
	if bh == 0 {
		goto m
	}
l:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bk == -1 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn2225(m, b+96, bk, c2, l, k, l2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c3 == -1 {
		goto e
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
b:
	if j != 2 {
		goto a
	}
R:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
p:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aI)
	goto d
S:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch cg {
	default:
		goto d
	case 1:
		goto T
	case 2:
		aI = J
		goto p
	}
U:
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = cf
	u = t
	j = ap
	J = 1
	v = ce
	K = int32(uint32(t) >> 24)
	w = int32(uint32(t) >> 16)
	x = int32(uint32(t) >> 8)
	goto q
V:
	aE = b + 40
	Fn2181(m, aE, l2)
	a = m.M
	aF = b + 96
	Fn2182(m, aF, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -2147483577
	base.MemoryCopy(m, y, aF, int32(72))
	aH = 1
	Z = y
	aa = as
	ab = aH
	ac = i
	ad = aG
	ae = aH
	af = i
	ag = i
	ah = i
	goto o
r:
	if E == -1 {
		h = A
		u = B
		j = C
		J = D
		v = F
		K = G
		w = H
		x = I
		goto q
	}
	Z = A
	aa = B
	ab = C
	ac = D
	ad = E
	ae = F
	af = G
	ag = H
	ah = I
	goto o
z:
	if o&1 != 0 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_ne(q, q) != 0 {
		goto W
	}
	dY = m.Env.Round(m, base.F64_mul(base.F64_abs(base.F64_sub(q, base.F64_trunc(q))), float64(1e+06)))
	a = m.M
	Fn2224(m, b+40, l2, base.I64_trunc_sat_f64_s(base.F64_floor(q)), base.I32_trunc_sat_f64_u(dY))
	a = m.M
X:
	aA = -1
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB != aA {
		goto Y
	}
	aC = 0
	aD = aA
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = cc
	B = s
	C = cd
	D = aC
	E = aD
	F = cb
	G = int32(uint32(s) >> 24)
	H = int32(uint32(s) >> 16)
	I = int32(uint32(s) >> 8)
	goto r
y:
	if o&1 != 0 {
		goto c
	}
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto S
	}
	ay = b + 40
	Fn2181(m, ay, l2)
	a = m.M
	az = b + 96
	Fn2182(m, az, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = 43
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7 + 61997
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -2147483577
	base.MemoryCopy(m, z, az, int32(72))
	bt = z
	goto C
aa:
	at = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn2224(m, b+96, l2, c9, at)
	a = m.M
	au = -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == au {
		aw = at
		ax = au
		goto ab
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+117))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+125))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	aw = b3
	ax = av
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	A = b5
	B = r
	C = b6
	D = aw
	E = ax
	F = b4
	G = int32(uint32(r) >> 24)
	H = int32(uint32(r) >> 16)
	I = int32(uint32(r) >> 8)
	goto r
A:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	Fn1789(m, b+80, bY, bZ, 0, b0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap != 2 {
		goto U
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+598480+aq<<2)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+(ar+490364)))))
	y = m.Env.Malloc(m, int32(72))
	a = m.M
	if y != 0 {
		goto V
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if o&1 == 0 {
		goto aa
	}
	goto c
v:
	ao = an ^ -2147483648
	goto w
W:
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 24
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -2147483577
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8 + 41866
	Fn2202(m, b+40, b+96, l2)
	a = m.M
	goto X
Y:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+61))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aC = ca
	aD = aB
	goto Z
T:
	if J&255 != 0 {
		goto d
	}
	aI = 0
	goto p
e:
	if j == 2 {
		bq = h
		goto s
	}
	Fn2058(m, b+96, j, h)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c4 != 1 {
		goto ac
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dM
ad:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bV
	dN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bU
	dO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bT
	dP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bS
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dQ
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c7
	goto a
D:
	Fn474(m, b+96, b+84)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ch == 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(b)+104))
		cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
		k = ci
		l = cj
		goto E
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = df
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto R
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 40
	cs = Fn471(m, l1, b+96)
	a = m.M
	if cs != 0 {
		goto ae
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	dl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dl
	O = m.Env.Malloc(m, int32(72))
	a = m.M
	if O == 0 {
		goto af
	}
	aO = b + 40
	Fn2181(m, aO, l2)
	a = m.M
	aP = b + 96
	Fn2182(m, aP, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dm
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	base.MemoryCopy(m, O, aP, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
G:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(cq) {
		goto f
	}
	goto g
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(cp) {
		goto f
	}
	goto g
F:
	ai = 255
	bw = 3600
	bx = 60
	by = bv&ai - base.I64_extend_i32_s(k) + int64(uint64(c)>>32)&ai*bw + int64(uint64(c)>>40)&ai*bx
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	di = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bz = dh*bw - di + dj*bx + dk
	if by == bz {
		goto ag
	}
	aN = base.B2i32(by <= bz)
	goto H
af:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	P = m.G1
	cv = m.G0
	e = cv - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 461777
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P + 495332
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 175
	aQ = m.G2
	bA = 32
	aR = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aQ+28)<<(uint(bA)%64) | base.I64_extend_i32_u(e+aR)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(aQ+aR)<<(uint(bA)%64) | base.I64_extend_i32_u(e)
	cw = m.G1
	Fn217(m, cw+3518, e+16, P+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 40
	cD = Fn471(m, l1+16, b+96)
	a = m.M
	if cD != 0 {
		goto ah
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	dr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	R = m.Env.Malloc(m, int32(72))
	a = m.M
	if R == 0 {
		goto ai
	}
	aY = b + 40
	Fn2181(m, aY, l2)
	a = m.M
	aZ = b + 96
	Fn2182(m, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ds = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ds
	cF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	base.MemoryCopy(m, R, aZ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
J:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(cB) {
		goto h
	}
	goto i
aj:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(cA) {
		goto h
	}
	goto i
I:
	aj = 255
	bC = 3600
	bD = 60
	bE = bB&aj - base.I64_extend_i32_s(k) + int64(uint64(c)>>32)&aj*bC + int64(uint64(c)>>40)&aj*bD
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	do = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	bF = dn*bC - do + dp*bD + dq
	if bE == bF {
		goto aj
	}
	aX = base.B2i32(bE < bF)
	goto K
ai:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	S = m.G1
	cG = m.G0
	f = cG - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 461777
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 495332
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 175
	a0 = m.G2
	bG = 32
	a1 = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(a0+28)<<(uint(bG)%64) | base.I64_extend_i32_u(f+a1)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(a0+a1)<<(uint(bG)%64) | base.I64_extend_i32_u(f)
	cH = m.G1
	Fn217(m, cH+3518, f+16, S+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cN + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 40
	cO = Fn471(m, l1+32, b+96)
	a = m.M
	if cO != 0 {
		goto ak
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cP
	dx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dx
	U = m.Env.Malloc(m, int32(72))
	a = m.M
	if U == 0 {
		goto al
	}
	a8 = b + 40
	Fn2181(m, a8, l2)
	a = m.M
	a9 = b + 96
	Fn2182(m, a9, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483628
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dy
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	base.MemoryCopy(m, U, a9, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
M:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(cM) <= uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
am:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(cL) <= uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
L:
	ak = 255
	bI = 3600
	bJ = 60
	bK = bH&ak - base.I64_extend_i32_s(k) + int64(uint64(c)>>32)&ak*bI + int64(uint64(c)>>40)&ak*bJ
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	du = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	bL = dt*bI - du + dv*bJ + dw
	if bK == bL {
		goto am
	}
	a7 = base.B2i32(bL <= bK)
	goto N
al:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	V = m.G1
	cR = m.G0
	g = cR - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 175
	ba = m.G2
	bM = 32
	bb = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(ba+28)<<(uint(bM)%64) | base.I64_extend_i32_u(g+bb)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(ba+bb)<<(uint(bM)%64) | base.I64_extend_i32_u(g)
	cS = m.G1
	Fn217(m, cS+3518, g+16, V+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bi = b + 108
	bj = 0
	cY = m.G0
	d = cY - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cZ + 517956
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	c0 = Fn471(m, l1+48, d+12)
	a = m.M
	if c0 == bj {
		goto an
	}
	X = m.G1
	Fn223(m, X+461777, 55, d+31, X+495332, X+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(cX) < uint32(base.I32_wrap_i64(c)) {
		goto l
	}
	goto m
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(cW) < uint32(base.I32_wrap_i64(c)) {
		goto l
	}
	goto m
O:
	al = 255
	bO = 3600
	bP = 60
	bQ = bN&al - base.I64_extend_i32_s(k) + int64(uint64(c)>>32)&al*bO + int64(uint64(c)>>40)&al*bP
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	dA = int64(*(*int32)(unsafe.Add(a, uint32(l1)+52)))
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	bR = dz*bO - dA + dB*bP + dC
	if bQ == bR {
		goto ao
	}
	bh = base.B2i32(bR < bQ)
	goto Q
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -2147483629
	Fn2202(m, l0, b+96, l2)
	a = m.M
	goto b
an:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = c1
	dD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = dD
	m.G0 = d + 32
	goto ap
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	goto a
ac:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n != 0 {
		goto aq
	}
	bn = 0
ar:
	Fn2059(m, b+40, u, x, w, v, bn)
	a = m.M
	if n == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c5 != 0 {
		goto ad
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = c6
	goto s
aq:
	bn = b + 8
	goto ar
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, b, bi, h, ab, bj, bk, bl, bm, ac, bn, i, ad, bo, ae, af int32
	var ag, ah, bp, j, ai, bq, br, bs, bt, aj, bu, k, ak, bv, al, am int32
	var an, ao, bw, bx, by, bz, bA, bB, l, ap, bC, bD, bE, aq, n, B int32
	var bF, bG, bH, ar, as, at, bI, au, bJ, bK, av, o, C, bL, bM, bN int32
	var aw, D, v, ax, bO, bP, bQ, bR, bS, bT, ay, bU, c, w, bV, az int32
	var aA, bW, R, aB, aC, aD, aE, bX, aF, p, E, bY, bZ, b0, aG, aH int32
	var aI, b1, aJ, b2, b3, aK, q, F, b4, b5, b6, aL, G, x, b7, b8 int32
	var aM, y, d, b9, H, S, e, ca, I, T, J, cb, cc, aN, U, aO int32
	var aP, cd, ce, V, aQ, cf, cg, ch, aR, r, K, ci, cj, ck, aS, aT int32
	var aU, cl, aV, cm, cn, aW, s, L, co, cp, cq, aX, N, z, cr, cs int32
	var ct, W, aY, aZ, O, t, cu, a0, P, A, a1, f, a2, X, cv, cw int32
	var Y, a3, cx, g, cy, a4, a5, cz, Z, cA, a6, Q, a7, a8, a9, ba int32
	var bb, cB, cC, bc, cD, cE, cF, cG, bd, cH, cI, cJ, cK, cL, u, aa int32
	var be, cM, cN, cO, bf, bg int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds int64
	bh = m.G0
	b = bh - 240
	m.G0 = b
	bi = m.G9
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
x:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bj == 3 {
		goto y
	}
	bk = Fn612(m, l1)
	a = m.M
	ac = bk
z:
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	i = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
A:
	bo = m.Env.PyErr_GivenExceptionMatches(m, i, h)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if bo != 0 {
		goto B
	}
	bp = m.G43
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
C:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bq == 3 {
		goto D
	}
	br = Fn612(m, l1)
	a = m.M
	aj = br
E:
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
F:
	bv = m.Env.PyErr_GivenExceptionMatches(m, k, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if bv != 0 {
		goto G
	}
	bw = Fn2258(m, l1)
	a = m.M
	if bw != 0 {
		goto H
	}
	bx = Fn2259(m, l1)
	a = m.M
	if bx != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
a:
	m.G0 = b + 240
	return
b:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cL == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aa == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be == 0 {
		goto K
	}
	m.T0[be].(func(*base.Module, int32))(m, aa)
	a = m.M
K:
	cM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cM == 0 {
		goto a
	}
	m.Env.Free(m, aa)
	a = m.M
	goto a
L:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cJ = m.G1
	cK = m.G1
	Fn217(m, cK+206009, 145, cJ+518324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn194(m, 8, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cI = m.G1
	Fn225(m, b+136, cI+40870, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cH = m.G1
	Fn225(m, b+136, cH+40870, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bd = m.G1
	Fn217(m, bd+211140, 81, bd+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cF = m.G1
	cG = m.G1
	Fn217(m, cG+206009, 145, cF+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cE = m.G1
	Fn225(m, b+136, cE+40804, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cD = m.G1
	Fn225(m, b+136, cD+40804, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = m.G1
	Fn217(m, bc+211140, 81, bc+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cC = m.G1
	Fn225(m, b+136, cC+40840, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cB = m.G1
	Fn225(m, b+136, cB+40840, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = m.G1
	Fn217(m, bb+211140, 81, bb+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ba = m.G1
	Fn217(m, ba+211140, 81, ba+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a9 = m.G1
	Fn217(m, a9+211140, 81, a9+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bl != 1 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bm != 0 {
		goto n
	}
	ac = l1 + 24
	goto z
aa:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn352(m, b+48, g)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cy != 1 {
		goto ab
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
o:
	O = *(*int32)(unsafe.Add(a, uint32(V)))
	t = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if t != 0 {
		goto ac
	}
	X = 8
p:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	if cw <= 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(O)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(cx)
	Fn2260(m, l0, b+128)
	a = m.M
	goto b
q:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn1288(m, b+88, ct+40)
	a = m.M
	W = m.Env.Malloc(m, int32(72))
	a = m.M
	if W == 0 {
		goto O
	}
	aY = b + 48
	Fn2181(m, aY, l2)
	a = m.M
	aZ = b + 128
	Fn2182(m, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	base.MemoryCopy(m, W, aZ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
r:
	aQ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[85]))))
	if cg != 3 {
		goto ae
	}
	aS = aQ + 509952
af:
	aT = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == aU {
		goto o
	}
	cl = m.Env.PyType_IsSubtype(m, aT, aU)
	a = m.M
	if cl != 0 {
		goto o
	}
	aV = m.G1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[85]))))
	if cm != 3 {
		goto ag
	}
	aX = aV + 509952
ah:
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = z + 1
	if z == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c:
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn341(m, b+8, cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cs == 0 {
		goto aa
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cd != 1 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ce != 0 {
		goto j
	}
	V = l1 + 24
	goto r
s:
	aM = 1
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if d == 0 {
		S = aM
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y+40)))
	H = m.Env.Malloc(m, d)
	a = m.M
	if H == 0 {
		goto U
	}
	if d == 0 {
		S = H
		goto t
	}
	base.MemoryCopy(m, H, b9, d)
	S = H
t:
	e = *(*int32)(unsafe.Add(a, uint32(y+56)))
	if e == 0 {
		T = aM
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(y+52)))
	I = m.Env.Malloc(m, e)
	a = m.M
	if I == 0 {
		goto T
	}
	if e == 0 {
		T = I
		goto u
	}
	base.MemoryCopy(m, I, ca, e)
	T = I
u:
	J = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if J == 0 {
		goto v
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[2])))
	if cc <= 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
v:
	U = m.Env.Malloc(m, int32(72))
	a = m.M
	if U == 0 {
		goto R
	}
	aO = b + 48
	Fn2181(m, aO, l2)
	a = m.M
	aP = b + 128
	Fn2182(m, aP, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483588
	base.MemoryCopy(m, U, aP, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
w:
	aH = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == aI {
		goto q
	}
	b1 = m.Env.PyType_IsSubtype(m, aH, aI)
	a = m.M
	if b1 != 0 {
		goto q
	}
	aJ = m.G1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86]))))
	if b2 != 3 {
		goto aj
	}
	aL = aJ + 510124
ak:
	G = *(*int32)(unsafe.Add(a, uint32(aL)))
	x = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= x {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = x + 1
	if x == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
d:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if b7 == 3 {
		goto ai
	}
	b8 = Fn612(m, l1)
	a = m.M
	V = b8
	goto r
al:
	bX = m.G0
	aF = 16
	p = bX - aF
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E + 510324
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E + 67804
	bY = m.G2
	Fn196(m, b+128, E+510084, bY+6, E+40804, 18, p+4)
	a = m.M
	m.G0 = p + aF
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bZ != 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aG = b0
	goto w
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bV = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+128)
	a = m.M
	if bV != 0 {
		goto an
	}
	Fn239(m, b+56)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
G:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bQ == 3 {
		goto ao
	}
	bR = Fn612(m, l1)
	a = m.M
	ay = bR
ap:
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	c = m.Env.PyObject_Str(m, bU)
	a = m.M
	if c != 0 {
		goto am
	}
	w = b + 208
	Fn239(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cT = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	goto b
B:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if by == 3 {
		goto aq
	}
	bz = Fn612(m, l1)
	a = m.M
	l = bz
ar:
	ap = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[87]))))
	if bD != 3 {
		goto as
	}
	ar = ap + 513660
at:
	as = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == at {
		goto s
	}
	bI = m.Env.PyType_IsSubtype(m, as, at)
	a = m.M
	if bI != 0 {
		goto s
	}
	au = m.G1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[87]))))
	if bJ != 3 {
		goto au
	}
	aw = au + 513660
av:
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v + 1
	if v == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	ax = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[86]))))
	if bP != 3 {
		goto al
	}
	aG = ax + 510124
	goto w
D:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bs != 1 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bt != 0 {
		goto m
	}
	aj = l1 + 24
	goto E
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bA != 1 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bB != 0 {
		goto l
	}
	l = l1 + 24
	goto ar
as:
	bE = m.G0
	aq = 16
	n = bE - aq
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B + 514680
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B + 67804
	bF = m.G2
	Fn196(m, b+128, B+513620, bF+5, B+40840, 19, n+4)
	a = m.M
	m.G0 = n + aq
	bG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bG != 0 {
		goto Z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = bH
	goto at
au:
	bK = m.G0
	av = 16
	o = bK - av
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C + 514680
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C + 67804
	bL = m.G2
	Fn196(m, b+128, C+513620, bL+5, C+40840, 19, o+4)
	a = m.M
	m.G0 = o + av
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bM != 0 {
		goto Y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aw = bN
	goto av
ao:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bS != 1 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bT != 0 {
		goto k
	}
	ay = l1 + 24
	goto ap
an:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	bW = Fn1886(m, b+128)
	a = m.M
	R = m.Env.Malloc(m, int32(72))
	a = m.M
	if R == 0 {
		goto X
	}
	aB = b + 8
	Fn2181(m, aB, l2)
	a = m.M
	aC = b + 128
	Fn2182(m, aC, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 2147483707
	base.MemoryCopy(m, R, aC, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
aj:
	b3 = m.G0
	aK = 16
	q = b3 - aK
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F + 510324
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F + 67804
	b4 = m.G2
	Fn196(m, b+128, F+510084, b4+6, F+40804, 18, q+4)
	a = m.M
	m.G0 = q + aK
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b5 != 0 {
		goto V
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aL = b6
	goto ak
ae:
	ch = m.G0
	aR = 16
	r = ch - aR
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K + 511932
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = K + 67804
	ci = m.G2
	Fn196(m, b+128, K+509912, ci+27, K+40870, 15, r+4)
	a = m.M
	m.G0 = r + aR
	cj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cj != 0 {
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aS = ck
	goto af
ag:
	cn = m.G0
	aW = 16
	s = cn - aW
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L + 511932
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L + 67804
	co = m.G2
	Fn196(m, b+128, L+509912, co+27, L+40870, 15, s+4)
	a = m.M
	m.G0 = s + aW
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cp != 0 {
		goto P
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cq
	goto ah
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(O)+40))
	a0 = t * 56
	P = Fn252(m, a0, 8)
	a = m.M
	if P == 0 {
		goto N
	}
	A = 0
	a1 = t
aw:
	if t*56 == A {
		X = P
		goto p
	}
	Fn1281(m, b+128, cu+A)
	a = m.M
	f = P + A
	de = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f))) = dk
	a2 = a1 + -1
	if a2 != 0 {
		A = A + 56
		a1 = a2
		goto aw
	}
	X = P
	goto p
ab:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	cz = Fn1886(m, b+128)
	a = m.M
	Z = m.Env.Malloc(m, int32(72))
	a = m.M
	if Z == 0 {
		goto L
	}
	cA = m.G0
	a6 = 16
	Q = cA - a6
	m.G0 = Q
	Fn2181(m, Q, l2)
	a = m.M
	Fn2182(m, b+128, Q)
	a = m.M
	m.G0 = Q + a6
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 2147483706
	base.MemoryCopy(m, Z, b+128, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	if !(0 < cO) {
		Fn224(m, u)
		a = m.M
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bP, b, E, bQ, F, P, aq, ar, bR, bS, bT, bU, bV, as, bW, bX int32
	var bY, bZ, G, Q, H, R, t, S, at, T, au, h, U, av, b0, V int32
	var b1, aw, b2, ax, ay, az, aA, aB, aC, aD, aE, c, aF, I, W, u int32
	var aG, aH, v, w, x, y, J, X, aI, aJ, l, o, r, n, s, aK int32
	var aL, aM, aN, aO, aP, aQ, b3, aR, aS, p, Y, b4, b5, z, A, B int32
	var b6, aT, aU, aV, aW, aX, b7, b8, b9, ca, d, K, Z, cb, aa, cc int32
	var i, aY, aZ, cd, ce, a0, a1, a2, a3, a4, cf, cg, ch, ci, e, L int32
	var ab, cj, ac, ck, j, a5, a6, cl, cm, a7, a8, a9, ba, bb, cn, bc int32
	var bd, co, f, cp, cq, ad, cr, cs, be, bf, bg, bh, bi, ct, bj, bk int32
	var bl, cu, g, cv, cw, ae, cx, cy, cz, cA, cB, cC, cD, cE, bm, q int32
	var af, bn, cF, cG, cH, bo, cI, bp, ag, ah, ai, bq, aj, ak, br, bs int32
	var al, am, C, bt, bu, k, N, an, cJ, cK, cL, cM, D, bv, bw int32
	var cN, cO, cP, cQ, cR, O, cS, bx, cT, cU, cV, cW, by, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, bz, c5, c6, bA, bB, c7, c8, c9, da, bC, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, bD, dl, dm, bE, dn, do, bF int64
	var bG, bH, bI, dp, dq, dr, ds, ao, ap, bJ, bK, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, bL, bM, bN, bO, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK int64
	bP = m.G0
	b = bP - 272
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	Fn2352(m, b+16, l2, l3, F)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P == -1 {
		goto B
	}
	if P != 0 {
		goto C
	}
	if E&255 == 2 {
		goto D
	}
	aq = E
E:
	if aq&1 == 0 {
		goto F
	}
C:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
a:
	m.G0 = b + 272
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y == -1 {
		goto d
	}
	Fn1791(m, b+152, b+8)
	a = m.M
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if b4 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	db = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = di
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b5
b:
	if aS&65535 == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	aS = base.I32_wrap_i64(O)
	p = base.I32_wrap_i64(int64(uint64(O) >> 32))
	bC = O
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aR)
	goto e
F:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((bS+-1)&255) {
		goto H
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bT)
H:
	Fn2353(m, b+224, l2, l3, 0, F)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	switch bU + 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	Fn1259(m, b+224)
	a = m.M
	aC = E
	aD = F
	aE = P
K:
	l = 2
	o = aC
	r = -1
	n = aD
	s = aE
c:
	if r == -1 {
		goto L
	}
	aK = l1
	aL = 0
	aM = l
	aN = o
	aO = n
	aP = s
	bz = 0
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz | base.I64_extend_i32_u(aP)
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN<<(uint(aQ)%32) | aM&65535
	Fn1259(m, b+aQ)
	a = m.M
	goto a
B:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+20))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch bR {
	default:
		goto e
	case 1:
		goto N
	case 2:
		aR = ar
		goto g
	}
D:
	aq = bQ
	goto E
N:
	if ar&255 != 0 {
		goto e
	}
	aR = 0
	goto g
O:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if l&65535 == 2 {
		goto Q
	}
	Fn1259(m, b+16)
	a = m.M
	bA = 65535
	bB = base.I64_extend_i32_u(n)<<32 | base.I64_extend_i32_u(o)&bA<<16 | base.I64_extend_i32_u(l)&bA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	aS = l
	p = n
	bC = bB
	goto f
h:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+236))
	if cZ&72057594037927935 == 0 {
		goto R
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto P
	}
	aF = 1
	if l3 == 0 {
		W = aF
		goto i
	}
	I = m.Env.Malloc(m, l3)
	a = m.M
	if I == 0 {
		goto O
	}
	if l3 == 0 {
		W = I
		goto i
	}
	base.MemoryCopy(m, I, l2, l3)
	W = I
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	u = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c4
	aG = 0
	v = aF
	w = aG
	x = aG
	y = c
S:
	J = 1
	if as != 2 {
		l = v
		o = w
		r = x
		n = y
		s = J
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aI {
		l = v
		o = w
		r = x
		n = y
		s = J
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ
	if aJ != 0 {
		l = v
		o = w
		r = x
		n = y
		s = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = v
	o = w
	r = x
	n = y
	s = J
	goto c
j:
	Fn1266(m, b+224|4)
	a = m.M
	aC = aA
	aD = aB
	aE = t
	goto K
J:
	t = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if t == 0 {
		aA = E
		aB = F
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+232))
	at = 0
	T = at
	au = at
T:
	h = S + T*72
	U = T
U:
	av = h + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b0 == -2147483575 {
		goto V
	}
	V = U + 1
	if t != V {
		h = h + 72
		U = V
		goto U
	}
	if au&1 != 0 {
		goto k
	}
	aA = V
	aB = S
	goto j
I:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	cS = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	bx = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	as = base.I32_wrap_i64(bx)
	if as != 2 {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
		cT = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = cU
		goto h
	}
	Fn469(m, b+224, b+56|4)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bX != 1 {
		goto h
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	by = *(*int64)(unsafe.Add(a, uint32(b)+236))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		R = Q
		goto l
	}
	H = Q + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		R = H
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	R = H
l:
	aK = bY
	aL = 1
	aM = G
	aN = R
	aO = bZ
	aP = base.I32_wrap_i64(by)
	bz = by & -4294967296
	goto M
W:
	az = *(*int32)(unsafe.Add(a, uint32(b)+228))
	l = az
	o = int32(uint32(az) >> 16)
	r = 0
	n = S
	s = t
	goto c
k:
	goto W
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aw
	cX = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	Fn979(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483582
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aw
	cY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = cY
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b2
	ax = 1
	ay = U + ax
	if ay != t {
		T = ay
		au = ax
		goto T
	}
	goto k
R:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	v = 0
	w = aH
	x = -1
	y = int32(uint32(aH) >> 16)
	goto S
Q:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c9
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b3
	da = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
X:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2345(m, l0, b+96, l2, l3)
	a = m.M
	goto b
n:
	D = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	goto m
d:
	bt = base.I32_wrap_i64(bC)
	if bt&1 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
G:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+157)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+154)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if b6 != 1 {
		goto o
	}
	aT = B & 65535
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if aT == aU {
		goto aa
	}
	aX = base.B2i32(uint32(aT) <= uint32(aU))
ab:
	if aX == 0 {
		goto p
	}
o:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	if ce == 0 {
		goto q
	}
	a0 = B & 65535
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if a0 == a1 {
		goto ac
	}
	a4 = base.B2i32(uint32(a0) < uint32(a1))
ad:
	if a4 == 0 {
		goto r
	}
q:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if cm == 0 {
		goto s
	}
	a7 = B & 65535
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	if a7 == a8 {
		goto ae
	}
	bb = base.B2i32(uint32(a8) <= uint32(a7))
af:
	if bb == 0 {
		goto t
	}
s:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if cs == 0 {
		goto u
	}
	be = B & 65535
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if be == bf {
		goto ag
	}
	bi = base.B2i32(uint32(bf) < uint32(be))
ah:
	if bi == 0 {
		goto v
	}
u:
	if Y == 2 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2052(m, b+224, Y, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cz != 1 {
		goto ai
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bI
	dp = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bH
	dq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bG
	dr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bF
	ds = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ds
	cA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8 + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	b9 = Fn470(m, l1+14, b+224)
	a = m.M
	if b9 != 0 {
		goto aj
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ca
	dj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dj
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto ak
	}
	if l3 == 0 {
		Z = 1
		goto w
	}
	K = m.Env.Malloc(m, l3)
	a = m.M
	if K == 0 {
		goto al
	}
	if l3 == 0 {
		Z = K
		goto w
	}
	base.MemoryCopy(m, K, l2, l3)
	Z = K
w:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	dk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = dk
	cb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
am:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32(z&255) <= uint32(b7) {
		goto o
	}
	goto p
aa:
	aV = A & 255
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aV == aW {
		goto am
	}
	aX = base.B2i32(uint32(aV) <= uint32(aW))
	goto ab
al:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aa = m.G1
	cc = m.G0
	i = cc - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 461777
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa + 495332
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 271
	aY = m.G2
	bD = 32
	aZ = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(aY+28)<<(uint(bD)%64) | base.I64_extend_i32_u(i+aZ)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(aY+aZ)<<(uint(bD)%64) | base.I64_extend_i32_u(i)
	cd = m.G1
	Fn217(m, cd+3518, i+16, aa+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cg + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	ch = Fn470(m, l1+20, b+224)
	a = m.M
	if ch != 0 {
		goto an
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ci
	dl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dl
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto ao
	}
	if l3 == 0 {
		ab = 1
		goto x
	}
	L = Fn252(m, l3, 1)
	a = m.M
	if L == 0 {
		goto ap
	}
	if l3 == 0 {
		ab = L
		goto x
	}
	base.MemoryCopy(m, L, l2, l3)
	ab = L
x:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	dm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = dm
	cj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
aq:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if uint32(z&255) < uint32(cf) {
		goto q
	}
	goto r
ac:
	a2 = A & 255
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if a2 == a3 {
		goto aq
	}
	a4 = base.B2i32(uint32(a2) < uint32(a3))
	goto ad
ap:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ac = m.G1
	ck = m.G0
	j = ck - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 461777
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac + 495332
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 271
	a5 = m.G2
	bE = 32
	a6 = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(a5+28)<<(uint(bE)%64) | base.I64_extend_i32_u(j+a6)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(a5+a6)<<(uint(bE)%64) | base.I64_extend_i32_u(j)
	cl = m.G1
	Fn217(m, cl+3518, j+16, ac+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bc = b + 236
	bd = 0
	co = m.G0
	f = co - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cp + 517956
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	cq = Fn470(m, l1+26, f+12)
	a = m.M
	if cq == bd {
		goto ar
	}
	ad = m.G1
	Fn223(m, ad+461777, 55, f+31, ad+495332, ad+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if uint32(cn) <= uint32(z&255) {
		goto s
	}
	goto t
ae:
	a9 = A & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a9 == ba {
		goto as
	}
	bb = base.B2i32(uint32(ba) <= uint32(a9))
	goto af
at:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483628
	Fn2345(m, l0, b+224, l2, l3)
	a = m.M
	goto b
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cr
	dn = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = dn
	m.G0 = f + 32
	goto at
v:
	bj = b + 236
	bk = 32
	bl = 0
	cu = m.G0
	g = cu - bk
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cv + 517956
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	cw = Fn470(m, l1+bk, g+12)
	a = m.M
	if cw == bl {
		goto au
	}
	ae = m.G1
	Fn223(m, ae+461777, 55, g+31, ae+495332, ae+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if uint32(ct) < uint32(z&255) {
		goto u
	}
	goto v
ag:
	bg = A & 255
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if bg == bh {
		goto av
	}
	bi = base.B2i32(uint32(bh) < uint32(bg))
	goto ah
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483629
	Fn2345(m, l0, b+224, l2, l3)
	a = m.M
	goto b
au:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = cx
	do = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = do
	m.G0 = g + 32
	goto aw
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2053(m, b+192, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cC == 2 {
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
		cE = m.G0
		bm = 16
		q = cE - bm
		m.G0 = q
		af = m.G1
		bn = cD & 255
		cF = int32(*(*uint8)(unsafe.Add(a, uint32(af+490884+bn))))
		*(*int32)(unsafe.Add(a, uint32(q)+4)) = cF
		cG = *(*int32)(unsafe.Add(a, uint32(af+600560+bn<<2)))
		*(*int32)(unsafe.Add(a, uint32(q))) = cG
		cH = m.G2
		bo = 8
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(cH+bo)<<32 | base.I64_extend_i32_u(q)
		Fn973(m, b+192, af+2718, q+bo)
		a = m.M
		m.G0 = q + bm
		ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+250)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+226)) = ap
		*(*int64)(unsafe.Add(a, uint32(b)+58)) = ap
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+66)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+74)) = bK
		*(*int64)(unsafe.Add(a, uint32(b)+82)) = ao
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = ap
		dt = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dt
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bJ
		du = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = du
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bK
		dv = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dv
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = ao
		dw = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dw
		cI = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cI
		goto b
	}
	bp = 65535
	ag = B & bp
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = ah & bp
	if ag == ai {
		goto ax
	}
	al = base.B2i32(uint32(ai) < uint32(ag)) - base.B2i32(uint32(ag) < uint32(ai))
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch al & 255 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	if am&1 != 0 {
		goto n
	}
	goto d
ax:
	bq = 255
	aj = A & bq
	ak = int32(uint32(ah)>>16) & bq
	if aj != ak {
		al = base.B2i32(uint32(ak) < uint32(aj)) - base.B2i32(uint32(aj) < uint32(ak))
		goto y
	}
	br = z & 255
	bs = int32(uint32(ah) >> 24)
	al = base.B2i32(uint32(bs) < uint32(br)) - base.B2i32(uint32(br) < uint32(bs))
	goto y
z:
	C = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	goto m
az:
	if am&1 != 0 {
		goto d
	}
	goto z
ay:
	if am&1 == 0 {
		goto z
	}
	goto n
Z:
	bu = int32(uint32(bt) >> 16)
	if bu != 0 {
		goto aA
	}
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto Y
	}
	if l3 == 0 {
		an = 1
		goto A
	}
	N = m.Env.Malloc(m, l3)
	a = m.M
	if N == 0 {
		goto X
	}
	if l3 == 0 {
		an = N
		goto A
	}
	base.MemoryCopy(m, N, l2, l3)
	an = N
A:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 22
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cJ + 39000
	goto a
aA:
	Fn2055(m, b+224, bu, p, int32(uint32(p)>>8))
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cK == 1 {
		bL = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = bO
		dC = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dC
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bN
		dD = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dD
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bM
		dE = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dE
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = bL
		dF = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dF
		cL = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cL
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cM
	goto a
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bU, b, I, J, ah, ai, aj, ak, bV, bW, bX, bY, bZ, al, b0, b1 int32
	var b2, b3, E, K, F, L, t, N, am, O, an, P, e, ao, b4, Q int32
	var b5, ap, b6, aq, ar, as, at, au, av, aw, ax, f, ay, az, u, aA int32
	var aB, v, w, x, y, G, R, aC, aD, o, k, r, l, s, aE, aF int32
	var aG, aH, aI, aJ, aK, b7, aL, aM, p, S, b8, b9, z, A, B, ca int32
	var aN, aO, aP, aQ, aR, cb, cc, cd, ce, g, aS, aT, cf, T, cg, h int32
	var aU, aV, ch, ci, aW, aX, aY, aZ, a0, cj, ck, cl, cm, i, a1, a2 int32
	var cn, U, co, j, a3, a4, cp, cq, a5, a6, a7, a8, a9, cr, ba, bb int32
	var cs, c, ct, cu, V, cv, cw, bc, bd, be, bf, bg, cx, bh, bi, bj int32
	var cy, d, cz, cA, W, cB, cC, cD, cE, cF, cG, cH, cI, bk, q, X int32
	var bl, cJ, cK, cL, bm, cM, bn, Y, Z, aa, bo, ab, ac, bp, bq, ad int32
	var ae, C, br, bs, n, bt, bu, cN, cO, cP, cQ, D, bv, bw int32
	var cR, cS, cT, cU, cV, H, cW, bx, cX, cY, cZ, c0, by, c1, c2, c3 int64
	var c4, bz, bA, bB, bC, bD, bE, c5, c6, bF, bG, c7, c8, c9, da, bH int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, bI, dl, dm, bJ, dn, do int64
	var bK, bL, bM, bN, dp, dq, dr, ds, af, ag, bO, bP, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, bQ, bR, bS, bT, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK int64
	bU = m.G0
	b = bU - 304
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	Fn2533(m, b+16, l2, l3, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == -1 {
		goto x
	}
	if ai != 0 {
		goto y
	}
	if I&255 == 2 {
		goto z
	}
	aj = I
A:
	if aj&1 == 0 {
		goto B
	}
y:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
a:
	m.G0 = b + 304
	return
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == -1 {
		goto d
	}
	Fn1791(m, b+152, b+8)
	a = m.M
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if b8 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	db = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = di
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b9
b:
	if aM&65535 == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aM = base.I32_wrap_i64(H)
	p = base.I32_wrap_i64(int64(uint64(H) >> 32))
	bH = H
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aL)
	goto e
B:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((bW+-1)&255) {
		goto D
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bX)
D:
	Fn2534(m, b+224, l2, l3, 0, ah)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	switch bY + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	Fn1259(m, b+224)
	a = m.M
	av = l2
	aw = I
	ax = J
G:
	o = av
	k = 2
	r = aw
	l = ax
	s = -1
c:
	if s == -1 {
		goto H
	}
	aE = l1
	aF = o
	aG = 0
	aH = k
	aI = r
	aJ = l
	bE = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bE | base.I64_extend_i32_u(aI)
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF<<(uint(aK)%32) | aH&65535
	Fn1259(m, b+aK)
	a = m.M
	goto a
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch bV {
	default:
		goto e
	case 1:
		goto J
	case 2:
		aL = ak
		goto g
	}
z:
	aj = J
	goto A
J:
	if ak&255 != 0 {
		goto e
	}
	aL = 0
	goto g
K:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if k&65535 == 2 {
		goto L
	}
	Fn1259(m, b+16)
	a = m.M
	bF = 65535
	bG = base.I64_extend_i32_u(l)<<32 | base.I64_extend_i32_u(o)&bF<<16 | base.I64_extend_i32_u(k)&bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	aM = k
	p = l
	bH = bG
	goto f
h:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	if c3&72057594037927935 == 0 {
		goto M
	}
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	az = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c4
	u = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = az
	aA = 0
	v = aA
	w = 1
	x = f
	y = aA
O:
	G = 1
	if al != 2 {
		o = v
		k = w
		r = G
		l = x
		s = y
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aC {
		o = v
		k = w
		r = G
		l = x
		s = y
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aD
	if aD != 0 {
		o = v
		k = w
		r = G
		l = x
		s = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	o = v
	k = w
	r = G
	l = x
	s = y
	goto c
i:
	Fn1266(m, b+224|4)
	a = m.M
	av = at
	aw = t
	ax = au
	goto G
F:
	t = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if t == 0 {
		at = l2
		au = J
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+232))
	am = 0
	O = am
	an = am
P:
	P = O
	e = N + O*72
Q:
	ao = e + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if b4 == -2147483575 {
		goto R
	}
	Q = P + 1
	if t != Q {
		P = Q
		e = e + 72
		goto Q
	}
	if an&1 != 0 {
		goto j
	}
	at = Q
	au = N
	goto i
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	cW = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	bx = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	al = base.I32_wrap_i64(bx)
	if al != 2 {
		b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = b0
		cX = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = cY
		goto h
	}
	Fn469(m, b+224, b+56|4)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 != 1 {
		goto h
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	by = *(*int64)(unsafe.Add(a, uint32(b)+236))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < K {
		L = K
		goto k
	}
	F = K + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		L = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	L = F
k:
	aE = b2
	aF = L
	aG = 1
	aH = E
	aI = base.I32_wrap_i64(by)
	aJ = b3
	bE = by & -4294967296
	goto I
S:
	as = *(*int32)(unsafe.Add(a, uint32(b)+228))
	o = int32(uint32(as) >> 16)
	k = as
	r = t
	l = N
	s = 0
	goto c
j:
	goto S
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ap
	c1 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c1
	Fn979(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483582
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = c2
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b6
	aq = 1
	ar = P + aq
	if ar != t {
		O = ar
		an = aq
		goto P
	}
	goto j
M:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	v = aB
	w = 0
	x = int32(uint32(aB) >> 16)
	y = -1
	goto O
L:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c9
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b7
	da = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
T:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1265(m, l0, b+96, l3)
	a = m.M
	goto b
m:
	D = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	goto l
d:
	br = base.I32_wrap_i64(bH)
	if br&1 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
C:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+157)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+154)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if ca != 1 {
		goto n
	}
	aN = B & 65535
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if aN == aO {
		goto V
	}
	aR = base.B2i32(uint32(aN) <= uint32(aO))
W:
	if aR == 0 {
		goto o
	}
n:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	if ci == 0 {
		goto p
	}
	aW = B & 65535
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if aW == aX {
		goto X
	}
	a0 = base.B2i32(uint32(aW) < uint32(aX))
Y:
	if a0 == 0 {
		goto q
	}
p:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if cq == 0 {
		goto r
	}
	a5 = B & 65535
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	if a5 == a6 {
		goto Z
	}
	a9 = base.B2i32(uint32(a6) <= uint32(a5))
aa:
	if a9 == 0 {
		goto s
	}
r:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if cw == 0 {
		goto t
	}
	bc = B & 65535
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if bc == bd {
		goto ab
	}
	bg = base.B2i32(uint32(bd) < uint32(bc))
ac:
	if bg == 0 {
		goto u
	}
t:
	if S == 2 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2052(m, b+224, S, cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cD != 1 {
		goto ad
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bN
	dp = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bM
	dq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bL
	dr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bK
	ds = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ds
	cE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cE
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cc + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	cd = Fn470(m, l1+14, b+224)
	a = m.M
	if cd != 0 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	dj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dj
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto af
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aS {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aS + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	aT = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	dk = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = dk
	cf = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cf
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
ah:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32(z&255) <= uint32(cb) {
		goto n
	}
	goto o
V:
	aP = A & 255
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aP == aQ {
		goto ah
	}
	aR = base.B2i32(uint32(aP) <= uint32(aQ))
	goto W
af:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	T = m.G1
	cg = m.G0
	h = cg - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 461777
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T + 495332
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 303
	aU = m.G2
	bI = 32
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aU+28)<<(uint(bI)%64) | base.I64_extend_i32_u(h+aV)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aU+aV)<<(uint(bI)%64) | base.I64_extend_i32_u(h)
	ch = m.G1
	Fn217(m, ch+3518, h+16, T+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ck + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	cl = Fn470(m, l1+20, b+224)
	a = m.M
	if cl != 0 {
		goto ai
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	dl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dl
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < a1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a1 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	a2 = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	dm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = dm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = a2
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
al:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if uint32(z&255) < uint32(cj) {
		goto p
	}
	goto q
X:
	aY = A & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if aY == aZ {
		goto al
	}
	a0 = base.B2i32(uint32(aY) < uint32(aZ))
	goto Y
aj:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	U = m.G1
	co = m.G0
	j = co - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 461777
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U + 495332
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 303
	a3 = m.G2
	bJ = 32
	a4 = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(a3+28)<<(uint(bJ)%64) | base.I64_extend_i32_u(j+a4)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(a3+a4)<<(uint(bJ)%64) | base.I64_extend_i32_u(j)
	cp = m.G1
	Fn217(m, cp+3518, j+16, U+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ba = b + 236
	bb = 0
	cs = m.G0
	c = cs - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ct + 517956
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	cu = Fn470(m, l1+26, c+12)
	a = m.M
	if cu == bb {
		goto am
	}
	V = m.G1
	Fn223(m, V+461777, 55, c+31, V+495332, V+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if uint32(cr) <= uint32(z&255) {
		goto r
	}
	goto s
Z:
	a7 = A & 255
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a7 == a8 {
		goto an
	}
	a9 = base.B2i32(uint32(a8) <= uint32(a7))
	goto aa
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483628
	Fn1265(m, l0, b+224, l3)
	a = m.M
	goto b
am:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = cv
	dn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = dn
	m.G0 = c + 32
	goto ao
u:
	bh = b + 236
	bi = 32
	bj = 0
	cy = m.G0
	d = cy - bi
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cz + 517956
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	cA = Fn470(m, l1+bi, d+12)
	a = m.M
	if cA == bj {
		goto ap
	}
	W = m.G1
	Fn223(m, W+461777, 55, d+31, W+495332, W+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if uint32(cx) < uint32(z&255) {
		goto t
	}
	goto u
ab:
	be = A & 255
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if be == bf {
		goto aq
	}
	bg = base.B2i32(uint32(bf) < uint32(be))
	goto ac
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483629
	Fn1265(m, l0, b+224, l3)
	a = m.M
	goto b
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cB
	do = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = do
	m.G0 = d + 32
	goto ar
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2053(m, b+192, cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cG == 2 {
		cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
		cI = m.G0
		bk = 16
		q = cI - bk
		m.G0 = q
		X = m.G1
		bl = cH & 255
		cJ = int32(*(*uint8)(unsafe.Add(a, uint32(X+491204+bl))))
		*(*int32)(unsafe.Add(a, uint32(q)+4)) = cJ
		cK = *(*int32)(unsafe.Add(a, uint32(X+601840+bl<<2)))
		*(*int32)(unsafe.Add(a, uint32(q))) = cK
		cL = m.G2
		bm = 8
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(cL+bm)<<32 | base.I64_extend_i32_u(q)
		Fn973(m, b+192, X+2718, q+bm)
		a = m.M
		m.G0 = q + bk
		af = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+250)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+226)) = ag
		*(*int64)(unsafe.Add(a, uint32(b)+58)) = ag
		bO = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+66)) = bO
		bP = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+74)) = bP
		*(*int64)(unsafe.Add(a, uint32(b)+82)) = af
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = ag
		dt = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dt
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bO
		du = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = du
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bP
		dv = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dv
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = af
		dw = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dw
		cM = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cM
		goto b
	}
	bn = 65535
	Y = B & bn
	Z = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aa = Z & bn
	if Y == aa {
		goto as
	}
	ad = base.B2i32(uint32(aa) < uint32(Y)) - base.B2i32(uint32(Y) < uint32(aa))
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch ad & 255 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	if ae&1 != 0 {
		goto m
	}
	goto d
as:
	bo = 255
	ab = A & bo
	ac = int32(uint32(Z)>>16) & bo
	if ab != ac {
		ad = base.B2i32(uint32(ac) < uint32(ab)) - base.B2i32(uint32(ab) < uint32(ac))
		goto v
	}
	bp = z & 255
	bq = int32(uint32(Z) >> 24)
	ad = base.B2i32(uint32(bq) < uint32(bp)) - base.B2i32(uint32(bp) < uint32(bq))
	goto v
w:
	C = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	goto l
au:
	if ae&1 != 0 {
		goto d
	}
	goto w
at:
	if ae&1 == 0 {
		goto w
	}
	goto m
U:
	bs = int32(uint32(br) >> 16)
	if bs != 0 {
		goto av
	}
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bt {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bt + 1
aw:
	bu = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = bu
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 22
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cN + 39000
	goto a
av:
	Fn2055(m, b+224, bs, p, int32(uint32(p)>>8))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cO == 1 {
		bQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
		bR = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
		bS = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = bT
		dC = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dC
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = bS
		dD = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dD
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = bR
		dE = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dE
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = bQ
		dF = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dF
		cP = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cP
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cQ
	goto a
}
func Fn3294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, as, S, f, T, s, at, U, au int32
	var t, av, aw, ax, ay, az, aA, aB, u, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, V, g, W, v, aM, X, aN, w, aO, aP, aQ, aR, aS int32
	var x, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, Y, h, Z, y, a3 int32
	var aa, a4, z, a5, a6, a7, a8, a9, ba, bb, A, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, ab, i, ac, B, bm, ad, bn, C, bo, bp, bq int32
	var D, j, k, d, E, br, bs, bt, F, bu, G, l, bv, n, o, e int32
	var H, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, ae, p, af int32
	var I, bI, bJ, J, bK, bL, bM, bN, bO, K, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, ag, q, ah, L, b2, b3, N, b4, b5 int32
	var b6, b7, b8, O, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, ai, r, aj, P, cm, cn, Q, co, cp, cq, cr, cs, R, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, c, ak int32
	var cF, cG, cH, cI, cJ int64
	al = m.G0
	b = al - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch am {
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
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+461832, 5)
	a = m.M
	c = ar
a:
	m.G0 = b + 48
	return c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	cl = m.G1
	ai = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cm = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, r, cl+461859, 11)
	a = m.M
	if cm != 0 {
		c = ai
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if cn&128 != 0 {
		goto o
	}
	Q = 1
	co = m.G1
	cp = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, r, co+75101, Q)
	a = m.M
	if cp != 0 {
		c = Q
		goto a
	}
	cq = Fn3736(m, b+12, l1)
	a = m.M
	if cq == 0 {
		goto b
	}
	c = Q
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	b1 = m.G1
	ag = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	b2 = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, q, b1+461853, 6)
	a = m.M
	if b2 != 0 {
		c = ag
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if b3&128 != 0 {
		goto p
	}
	N = 1
	b4 = m.G1
	b5 = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, q, b4+75101, N)
	a = m.M
	if b5 != 0 {
		c = N
		goto a
	}
	b6 = Fn3736(m, b+12, l1)
	a = m.M
	if b6 == 0 {
		goto c
	}
	c = N
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	bH = m.G1
	ae = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bI = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, p, bH+461703, 7)
	a = m.M
	if bI != 0 {
		c = ae
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bJ&128 != 0 {
		goto q
	}
	J = 1
	bK = m.G1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, p, bK+75101, J)
	a = m.M
	if bL != 0 {
		c = J
		goto a
	}
	bM = Fn3735(m, b+12, l1)
	a = m.M
	if bM == 0 {
		goto d
	}
	c = J
	goto a
k:
	bl = m.G1
	ab = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bm = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, i, bl+459796, 10)
	a = m.M
	if bm != 0 {
		c = ab
		goto a
	}
	ad = l0 + 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bn&128 != 0 {
		goto r
	}
	C = 1
	bo = m.G1
	bp = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, i, bo+75101, C)
	a = m.M
	if bp != 0 {
		c = C
		goto a
	}
	bq = m.G0
	D = 16
	j = bq - D
	m.G0 = j
	ak = 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0 + ak
	k = m.G2
	d = m.G1
	E = 3
	br = Fn898(m, l1, d+459796, 10, d+459806, E, l0+D, k+39, d+459809, E, ad, k+422, d+459812, 6, l0+20, k+94, d+459818, E, j+ak, k+423)
	a = m.M
	m.G0 = j + D
	if br == 0 {
		goto e
	}
	c = C
	goto a
j:
	a2 = m.G1
	Y = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	a3 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, h, a2+461849, 4)
	a = m.M
	if a3 != 0 {
		c = Y
		goto a
	}
	aa = l0 + 4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if a4&128 != 0 {
		goto s
	}
	z = 1
	a5 = m.G1
	a6 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, h, a5+75101, z)
	a = m.M
	if a6 != 0 {
		c = z
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = Fn3733(m, aa, a7, a8)
	a = m.M
	if a9 == 0 {
		goto f
	}
	c = z
	goto a
i:
	aL = m.G1
	V = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aM = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, g, aL+461844, 5)
	a = m.M
	if aM != 0 {
		c = V
		goto a
	}
	X = l0 + 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aN&128 != 0 {
		goto t
	}
	w = 1
	aO = m.G1
	aP = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, g, aO+75101, w)
	a = m.M
	if aP != 0 {
		c = w
		goto a
	}
	aQ = Fn3732(m, X, l1)
	a = m.M
	if aQ == 0 {
		goto g
	}
	c = w
	goto a
h:
	as = m.G1
	S = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(T)+12))
	at = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, as+461837, 7)
	a = m.M
	if at != 0 {
		c = S
		goto a
	}
	U = l0 + 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if au&128 != 0 {
		goto u
	}
	t = 1
	av = m.G1
	aw = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, av+75101, t)
	a = m.M
	if aw != 0 {
		c = t
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = Fn3731(m, U, ax, ay)
	a = m.M
	if az != 0 {
		c = t
		goto a
	}
v:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+209096, 1)
	a = m.M
	c = aK
	goto a
u:
	aA = m.G1
	aB = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, aA+75102, 2)
	a = m.M
	if aB != 0 {
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(u)
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	aD = Fn3731(m, U, b+32, aC+521756)
	a = m.M
	if aD != 0 {
		c = u
		goto a
	}
	aE = m.G1
	aF = Fn838(m, b+32, aE+75099, 2)
	a = m.M
	if aF != 0 {
		c = u
		goto a
	}
	goto v
g:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aY, aX+209096, 1)
	a = m.M
	c = a1
	goto a
t:
	aR = m.G1
	aS = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, g, aR+75102, 2)
	a = m.M
	if aS != 0 {
		c = V
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 521756
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	aU = Fn3732(m, X, b+32)
	a = m.M
	if aU != 0 {
		c = x
		goto a
	}
	aV = m.G1
	aW = Fn838(m, b+16, aV+75099, 2)
	a = m.M
	if aW != 0 {
		c = x
		goto a
	}
	goto g
f:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, bh, bg+209096, 1)
	a = m.M
	c = bk
	goto a
s:
	ba = m.G1
	bb = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, h, ba+75102, 2)
	a = m.M
	if bb != 0 {
		c = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(A)
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	bd = Fn3733(m, aa, b+32, bc+521756)
	a = m.M
	if bd != 0 {
		c = A
		goto a
	}
	be = m.G1
	bf = Fn838(m, b+32, be+75099, 2)
	a = m.M
	if bf != 0 {
		c = A
		goto a
	}
	goto f
e:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bD, bC+209096, 1)
	a = m.M
	c = bG
	goto a
r:
	bs = m.G1
	bt = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, i, bs+75102, 2)
	a = m.M
	if bt != 0 {
		c = ab
		goto a
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 521756
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cG
	G = 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + G
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + l
	bv = m.G0
	n = bv - l
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l0 + G
	o = m.G2
	e = m.G1
	H = 3
	bw = Fn898(m, b+32, e+459796, 10, e+459806, H, l0+l, o+39, e+459809, H, ad, o+422, e+459812, 6, l0+20, o+94, e+459818, H, n+G, o+423)
	a = m.M
	m.G0 = n + l
	if bw != 0 {
		c = F
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, by, bx+75099, 2)
	a = m.M
	if bB != 0 {
		c = F
		goto a
	}
	goto e
d:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, bX, bW+209096, 1)
	a = m.M
	c = b0
	goto a
q:
	bN = m.G1
	bO = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, p, bN+75102, 2)
	a = m.M
	if bO != 0 {
		c = ae
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 521756
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	bQ = Fn3735(m, b+12, b+32)
	a = m.M
	if bQ != 0 {
		c = K
		goto a
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bS, bR+75099, 2)
	a = m.M
	if bV != 0 {
		c = K
		goto a
	}
	goto d
c:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, cg+209096, 1)
	a = m.M
	c = ck
	goto a
p:
	b7 = m.G1
	b8 = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, q, b7+75102, 2)
	a = m.M
	if b8 != 0 {
		c = ag
		goto a
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + 521756
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	ca = Fn3736(m, b+12, b+32)
	a = m.M
	if ca != 0 {
		c = O
		goto a
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	cf = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, cc, cb+75099, 2)
	a = m.M
	if cf != 0 {
		c = O
		goto a
	}
	goto c
b:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, cB, cA+209096, 1)
	a = m.M
	c = cE
	goto a
o:
	cr = m.G1
	cs = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, r, cr+75102, 2)
	a = m.M
	if cs != 0 {
		c = ai
		goto a
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + 521756
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	cu = Fn3736(m, b+12, b+32)
	a = m.M
	if cu != 0 {
		c = R
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cz = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, cw, cv+75099, 2)
	a = m.M
	if cz != 0 {
		c = R
		goto a
	}
	goto b
	goto b
}
func Fn3478(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+396))
	return base.B2i32(2 < uint32(a))
}
func Fn3735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, b, h, f, w, x, y, z, j, k, l, A, B, C, n int32
	var c, D, e, o, E, p, q, r, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, s, V, W, X, Y, Z, g, t, u int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, d int32
	var av, aw int64
	i = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	h = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, h+461703, 7)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	j = 8
	k = 4
	l = m.G2
	A = Fn302(m, b+j, h+461710, 5, f+k, l+39)
	a = m.M
	B = Fn302(m, A, h+479830, k, f+j, l+424)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if C == i {
		goto b
	}
	d = 1
a:
	m.G0 = b + 48
	return d
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if D&128 != 0 {
		goto c
	}
	e = 1
	o = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	p = n & e
	if p != 0 {
		goto d
	}
	q = o + 75093
e:
	if p != 0 {
		goto f
	}
	r = 3
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, q, r)
	a = m.M
	if H != 0 {
		d = e
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+459818, 3)
	a = m.M
	if N != 0 {
		d = e
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, O+209296, 2)
	a = m.M
	if S != 0 {
		d = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = Fn3294(m, T, c)
	a = m.M
	if U != 0 {
		d = e
		goto a
	}
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ak&128 != 0 {
		goto i
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+75274, 2)
	a = m.M
	d = ap
	goto a
c:
	s = 1
	if n&s != 0 {
		goto j
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75096, 3)
	a = m.M
	if Z != 0 {
		d = s
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 521756
	av = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	u = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aa = Fn838(m, u, t+459818, 3)
	a = m.M
	if aa != 0 {
		d = g
		goto a
	}
	ab = m.G1
	ac = Fn838(m, b+16, ab+209296, 2)
	a = m.M
	if ac != 0 {
		d = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = Fn3294(m, ad, b+32)
	a = m.M
	if ae != 0 {
		d = g
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+75099, 2)
	a = m.M
	if aj == 0 {
		goto h
	}
	d = 1
	goto a
d:
	q = o + 208540
	goto e
f:
	r = 2
	goto g
i:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, aq+208578, 1)
	a = m.M
	d = au
	goto a
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, i, f, g, u, j, v, w, x, k, y, z, l, A, B int32
	var C, D, n, E, F, G, H, I, J, K, L, c, o, e, p, q int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, d int32
	var r, h, ac, ad, ae, af, ag, s int32
	var ah, ai, aj, ak int64
	t = m.G0
	b = t - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i+4)))
	u = m.G1
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+476292, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				L = Fn3294(m, g, l1)
				a = m.M
				c = L
			} else {
				z = m.G1
				l = 1
				A = *(*int32)(unsafe.Add(a, uint32(l1)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208868, l)
				a = m.M
				if D != 0 {
					c = l
				} else {
					ah = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = ah
					E = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 521756
					ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					F = Fn3294(m, g, b+16)
					a = m.M
					if F != 0 {
						c = n
					} else {
						G = m.G1
						H = *(*int32)(unsafe.Add(a, uint32(b)+16))
						I = *(*int32)(unsafe.Add(a, uint32(b)+20))
						J = *(*int32)(unsafe.Add(a, uint32(I)+12))
						K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+75099, 2)
						a = m.M
						c = K
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			o = 28
			e = g + o
			p = f*o + -28
			q = c
			for {
				if q&1 == 0 {
					N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if N&128 == 0 {
						R = m.G1
						S = *(*int32)(unsafe.Add(a, uint32(l1)))
						T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						U = *(*int32)(unsafe.Add(a, uint32(T)+12))
						V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+208540, 2)
						a = m.M
						if V != 0 {
							d = 1
						} else {
							W = Fn3294(m, e, l1)
							a = m.M
							d = W
						}
					} else {
						aj = *(*int64)(unsafe.Add(a, uint32(l1)))
						O = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(O)
						*(*int64)(unsafe.Add(a, uint32(b))) = aj
						P = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 521756
						ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						Q = Fn3294(m, e, b+16)
						a = m.M
						if Q == 0 {
							X = m.G1
							Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
							aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
							ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+75099, 2)
							a = m.M
							d = ab
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -28
				if r != 0 {
					e = e + 28
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		s = 1
	} else {
		ac = m.G1
		ad = *(*int32)(unsafe.Add(a, uint32(l1)))
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+476293, 1)
		a = m.M
		s = ag
	}
	m.G0 = b + 32
	return s
}
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cW, b, o, Q, cX, bz, aF, cY, bA, cZ, J, R, S, T, p, U int32
	var c0, bB, aG, c1, bC, c2, t, V, bD, aj, ak, bE, c3, bF, i, u int32
	var bG, W, c4, bH, aH, c5, bI, c6, x, K, c7, al, am, c8, y, aI int32
	var bJ, bK, c9, bL, bM, aJ, aK, da, db, dc, dd, de, aL, aM, an, aN int32
	var bN, df, dg, aO, h, aP, aQ, dh, di, dj, dk, dl, dm, bO, bP, X int32
	var Y, v, dn, do, dp, j, Z, L, dq, ao, bQ, dr, z, aR, bR, bS int32
	var ds, bT, bU, aS, aT, dt, du, dv, dw, dx, bV, bW, bX, ap, dy, aU int32
	var aa, e, aV, f, c, dz, ab, A, dA, bY, bZ, b0, dB, aq, dC, k int32
	var dD, b1, dE, dF, dG, dH, dI, dJ, b2, dK, N, dL, dM, dN, dO, dP int32
	var dQ, b3, dR, b4, dS, dT, dU, dV, aW, ac, q, ad, dW, b5, aX, dX int32
	var b6, dY, ae, af, dZ, ar, d0, B, aY, b7, b8, d1, b9, ca, aZ, a0 int32
	var d2, d3, d4, d5, d6, d7, r, ag, d8, cb, a1, d9, cc, ea, O, as int32
	var eb, ec, ed, ee, ef, eg, cd, ce, eh, ei, ej, ek, el, em, en, eo int32
	var a2, cf, ep, C, a3, cg, ch, eq, ci, cj, a4, a5, er, es, et, eu int32
	var ev, a6, ew, ck, cl, at, au, cm, ex, g, a7, ey, ah, ez, cn, a8 int32
	var eA, co, eB, av, aw, s, ai, eC, cp, a9, eD, cq, eE, w, P, eF int32
	var eG, eH, eI, d, ba, bb, eJ, eK, eL, eM, cr, bc, cs, eN, D, bd int32
	var ct, cu, eO, cv, cw, be, bf, eP, eQ, eR, eS, eT, eU, cx, bg, eV int32
	var cy, bh, cz, ax, ay, eW, E, bi, cA, cB, eX, cC, cD, bj, bk, eY int32
	var eZ, e0, e1, cE, e2, e3, cF, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, cG, F, fh, az, bl, fi, fj, l, bm, fk, aA, cH int32
	var fl, G, bn, cI, cJ, fm, cK, cL, bo, bp, fn, fo, fp, fq, fr, cM int32
	var aB, fs, bq, br, cN, cO, ft, fu, fv, fw, fx, fy, fz, fA, fB, H int32
	var fC, aC, bs, fD, fE, fF, bt, n, fG, aD, cP, fH, I, bu, cQ, cR int32
	var fI, cS, cT, bv, bw, fJ, fK, fL, fM, fN, cU, aE, fO, bx, by, cV int32
	var fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	_ = ey
	cW = m.G0
	b = cW - 64
	m.G0 = b
	if l2 == l3 {
		goto y
	}
	o = l2
W:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if Q <= -1 {
		goto X
	}
	J = o + 1
	R = Q & 255
g:
	switch R + -9 {
	case 0, 1, 4:
		goto Y
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		goto z
	case 26:
		goto Z
	case 38:
		goto aa
	case 54:
		goto ab
	default:
	}
	if R != 92 {
		goto z
	}
aa:
	S = l2
	T = 0
ac:
	p = S
ad:
	U = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if U <= -1 {
		goto ae
	}
	t = p + 1
	V = U & 255
h:
	switch V + -9 {
	case 0, 1, 4:
		goto af
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		aj = T
		ak = S
		goto i
	case 38:
		goto ag
	default:
	}
	if V != 92 {
		aj = T
		ak = S
		goto i
	}
ag:
	bD = T + 1
	if t != l3 {
		S = t
		T = bD
		goto ac
	}
	aj = bD
	ak = t
i:
	if uint32(aj) <= 1 {
		goto ah
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bE == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	i = l2
	u = bF
	bG = 1
A:
	W = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if W <= -1 {
		goto ai
	}
	x = i + 1
	K = W & 255
k:
	switch K + -9 {
	case 0, 1, 4:
		goto aj
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		an = u
		goto b
	case 38:
		goto ak
	default:
	}
	if K != 92 {
		an = u
		goto b
	}
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c7 != u {
		aL = bG
		goto B
	}
	al = b + 24
	am = 1
	c8 = m.G0
	y = c8 - 16
	m.G0 = y
	aI = am + u
	if uint32(am) <= uint32(aI) {
		goto al
	}
	bJ = 0
	Fn257(m, bJ, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fS = m.G1
	Fn2784(m, aC, bs, 0, H, fS+596200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
y:
	fB = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fB != 1 {
		goto am
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if H != 0 {
		goto an
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = fC
ao:
	bx = 0
	by = cU
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	cV = by + bx
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cV
	gj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gj
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cV
	gk = *(*int64)(unsafe.Add(a, uint32(l5)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = gl
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fP)
	fQ = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fQ
	gm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l5)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gp
	fR = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fR
	goto a
X:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bz = cX & 63
	aF = Q & 31
	if !(4294967263 < uint32(Q)) {
		J = o + 2
		R = aF<<6 | bz
		goto g
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bA = bz<<6 | cY&63
	if !(4294967280 <= uint32(Q)) {
		J = o + 3
		R = bA | aF<<12
		goto g
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	J = o + 4
	R = bA<<6 | cZ&63 | aF<<18&1835008
	goto g
Y:
	if J != l3 {
		o = J
		goto W
	}
	goto y
Z:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fA
	gf = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gi
	Fn3911(m, l0, b+24, l5, l2, l3)
	a = m.M
	goto a
ab:
	fd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fd != 0 {
		goto ap
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fe == 0 {
		goto aq
	}
	cG = l5 + 12
ar:
	F = *(*int32)(unsafe.Add(a, uint32(cG)))
	if F != 0 {
		goto as
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = fh
at:
	bq = 0
	br = cM
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = br + bq
	cN = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	Fn3930(m, b+24, l1, l4, cN, l2, l3)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cO != 2 {
		goto au
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ft)
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fu == 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, fv)
	a = m.M
	goto a
ah:
	d = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if d == 0 {
		goto av
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if uint32(d) < uint32(bb) {
		goto aw
	}
	if d != bb {
		goto F
	}
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(cr-bc) {
		cx = cr
		bg = bc
		goto G
	}
	cs = 1
	eN = m.G0
	D = eN - 16
	m.G0 = D
	bd = d + bc
	if uint32(d) <= uint32(bd) {
		goto ay
	}
	ct = 0
	Fn257(m, ct, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl + h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	at = m.G1
	au = b + 24
	cm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(au)))
	g = at + 475789
	a7 = ex
az:
	ey = base.B2i32(g == at+475791)
	if g == at+475791 {
		goto l
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if ah <= -1 {
		goto aA
	}
	av = g + 1
	aw = ah & 255
m:
	if a7 == cm {
		goto l
	}
	s = a7
aB:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if ai <= -1 {
		goto aC
	}
	w = s + 1
	P = ai & 255
n:
	if 13 < uint32(P) {
		goto I
	}
	if int32(1)<<(uint(P)%32)&9728 == 0 {
		goto I
	}
	if w != cm {
		s = w
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = w
aD:
	if g == at+475791 {
		goto aE
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eF
	fX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f0
	Fn3918(m, l0, b+24, ak, l3, l4, aO)
	a = m.M
	goto a
J:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) <= uint32(eo-a2) {
		a6 = a2
		goto K
	}
	cf = 1
	ep = m.G0
	C = ep - 16
	m.G0 = C
	a3 = h + a2
	if uint32(h) <= uint32(a3) {
		goto aF
	}
	cg = 0
	Fn257(m, cg, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if dk != 0 {
		goto aG
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dl == 0 {
		goto aH
	}
	bP = l5 + 12
aI:
	X = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	v = *(*int32)(unsafe.Add(a, uint32(bP)))
	if v != 0 {
		goto aJ
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = X
	bW = Y
	bX = dn
aK:
	aU = 0
	aa = bV
	e = bW
	aV = bX
L:
	f = aV + aU
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	dz = m.G0
	ab = dz - 16
	m.G0 = ab
	if uint32(f) <= uint32(c) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto aL
	}
	dA = int32(*(*int8)(unsafe.Add(a, uint32(A+c))))
	if dA <= -65 {
		goto aM
	}
aL:
	bY = A + c
	bZ = f - c
	b0 = bZ
aN:
	Fn2797(m, ab+8, 47, bY, b0)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if dB != 1 {
		goto M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bY+aq))))
	if dC == 47 {
		goto aO
	}
	if uint32(bZ) < uint32(aq) {
		goto M
	}
	b0 = aq
	goto aN
ae:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bB = c0 & 63
	aG = U & 31
	if !(4294967263 < uint32(U)) {
		t = p + 2
		V = aG<<6 | bB
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	bC = bB<<6 | c1&63
	if !(4294967280 <= uint32(U)) {
		t = p + 3
		V = bC | aG<<12
		goto h
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	t = p + 4
	V = bC<<6 | c2&63 | aG<<18&1835008
	goto h
af:
	if t != l3 {
		p = t
		goto ad
	}
	aj = T
	ak = S
	goto i
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	h = aO + 1
	if h == 0 {
		goto aP
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if uint32(h) < uint32(aQ) {
		goto aQ
	}
	if h != aQ {
		goto N
	}
	goto J
aR:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an != 2 {
		goto aS
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if bN == 0 {
		goto aT
	}
	m.Env.Free(m, aN)
	a = m.M
aT:
	if df != 12079 {
		goto o
	}
	goto j
ai:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bH = c4 & 63
	aH = W & 31
	if !(4294967263 < uint32(W)) {
		x = i + 2
		K = aH<<6 | bH
		goto k
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bI = bH<<6 | c5&63
	if !(4294967280 <= uint32(W)) {
		x = i + 3
		K = bI | aH<<12
		goto k
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	x = i + 4
	K = bI<<6 | c6&63 | aH<<18&1835008
	goto k
b:
	goto aR
aj:
	if x != l3 {
		i = x
		goto A
	}
	an = u
	goto b
B:
	*(*uint8)(unsafe.Add(a, uint32(aL+u))) = uint8(K)
	aM = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	if x != l3 {
		i = x
		u = aM
		bG = aL
		goto A
	}
	an = aM
	goto b
aU:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aL = de
	goto B
al:
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bL = 8
	bM = bK << 1
	if uint32(aI) < uint32(bM) {
		goto aV
	}
	aJ = aI
aW:
	if uint32(aJ) < uint32(bL) {
		goto aX
	}
	aK = aJ
aY:
	Fn3910(m, y+4, bK, c9, aK, am, am)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if da != 1 {
		goto aZ
	}
	db = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, db, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	aJ = bM
	goto aW
aX:
	aK = bL
	goto aY
aZ:
	dd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = aK
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dd
	m.G0 = y + 16
	goto aU
o:
	dg = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	m.T0[dg].(func(*base.Module, int32, int32))(m, bE, 3)
	a = m.M
	goto j
aS:
	if bN == 0 {
		goto o
	}
	m.Env.Free(m, aN)
	a = m.M
	goto o
N:
	dj = m.G1
	Fn2784(m, aP, aQ, 0, h, dj+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	di = int32(*(*int8)(unsafe.Add(a, uint32(aP+h))))
	if -65 < di {
		goto J
	}
	goto N
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = l1 + 8
	cl = dh
	goto H
O:
	if j == 0 {
		aU = j
		aa = Z
		e = L
		aV = ap
		goto L
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, dy+ap, L, j)
	aU = j
	aa = Z
	e = L
	aV = ap
	goto L
p:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(j) <= uint32(dq-ao) {
		goto a0
	}
	bQ = 1
	dr = m.G0
	z = dr - 16
	m.G0 = z
	aR = j + ao
	if uint32(j) <= uint32(aR) {
		goto a1
	}
	bR = 0
	Fn257(m, bR, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	bP = l5 + 4
	goto aI
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	j = bO
	Z = bO
	L = dm
	goto p
aJ:
	if uint32(v) < uint32(X) {
		goto a2
	}
	if v == X {
		j = v
		Z = v
		L = Y
		goto p
	}
a3:
	dp = m.G1
	Fn2784(m, Y, X, 0, v, dp+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	do = int32(*(*int8)(unsafe.Add(a, uint32(Y+v))))
	if -65 < do {
		j = v
		Z = X
		L = Y
		goto p
	}
	goto a3
a0:
	if j != 0 {
		ap = ao
		goto O
	}
	bV = Z
	bW = L
	bX = ao
	goto aK
a4:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = dx
	goto O
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = 8
	bU = bS << 1
	if uint32(aR) < uint32(bU) {
		goto a5
	}
	aS = aR
a6:
	if uint32(aS) < uint32(bT) {
		goto a7
	}
	aT = aS
a8:
	Fn3910(m, z+4, bS, ds, aT, bQ, bQ)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dt != 1 {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, du, dv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	aS = bU
	goto a6
a7:
	aT = bT
	goto a8
a9:
	dw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dw
	m.G0 = z + 16
	goto a4
ba:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != dK {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if N == 0 {
		goto r
	}
	if uint32(N) < uint32(aa) {
		goto bb
	}
	if N == aa {
		goto r
	}
bc:
	dM = m.G1
	Fn2784(m, e, aa, 0, N, dM+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = ab + 16
	goto ba
d:
	if uint32(f) < uint32(k) {
		goto c
	}
	if uint32(f) <= uint32(k) {
		goto P
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(A+k))))
	if -65 < dJ {
		goto P
	}
	b2 = m.G1
	Fn296(m, b2+475900, 48, b2+596504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dI = m.G1
	Fn258(m, A, f, k, f, dI+596488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dH = m.G1
	Fn247(m, dH+596472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dG = m.G1
	Fn258(m, A, f, c, f, dG+596456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	k = c + aq + 1
	if l4&255 != 0 {
		goto d
	}
	if uint32(k) < uint32(f) {
		goto bd
	}
	if f != k {
		goto Q
	}
be:
	if f-k != 2 {
		goto d
	}
	b1 = A + k
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if 25 < uint32((dE&223+-65)&255) {
		goto d
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+1)))
	if dF != 58 {
		goto d
	}
	goto c
bd:
	dD = int32(*(*int8)(unsafe.Add(a, uint32(A+k))))
	if dD < -64 {
		goto Q
	}
	goto be
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto c
q:
	r = l2
bf:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if ag <= -1 {
		goto bg
	}
	O = r + 1
	as = ag & 255
s:
	switch as + -9 {
	case 0, 1, 4:
		goto bh
	default:
	case 38:
		goto bi
	}
bj:
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eb)
	Fn3927(m, b, l1, l4, b+24, c, l2, l3)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = ec
	ce = ed
bk:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	fT = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fW
	ei = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+28)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+30)))
	Fn3915(m, l0, b+24, l4, ei, ej, ek, el, l5+52, em, en, c, ce, cd)
	a = m.M
	goto a
r:
	switch N + -2 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	default:
	}
e:
	ac = 2
f:
	if ac&255 != 2 {
		goto t
	}
	q = l2
bp:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if ad <= -1 {
		goto bq
	}
	ae = q + 1
	af = ad & 255
u:
	if 13 < uint32(af) {
		goto t
	}
	if int32(1)<<(uint(af)%32)&9728 == 0 {
		goto t
	}
	if ae != l3 {
		q = ae
		goto bp
	}
	goto q
bb:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(e+N))))
	if -65 < dL {
		goto r
	}
	goto bc
t:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dZ != c {
		goto R
	}
	ar = 1
	d0 = m.G0
	B = d0 - 16
	m.G0 = B
	aY = ar + c
	if uint32(ar) <= uint32(aY) {
		goto br
	}
	b7 = 0
	Fn257(m, b7, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = aW
	goto f
bs:
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if dV != 1701603686 {
		goto e
	}
	aW = 0
	goto v
bm:
	b3 = 1
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	b4 = e + 2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if (dR^29559|(dS^115))&65535 == 0 {
		aW = b3
		goto v
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if (dT^29798|(dU^112))&65535 == 0 {
		aW = b3
		goto v
	}
	goto e
bl:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dQ != 29559 {
		goto e
	}
	ac = 1
	goto f
bo:
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if dO^1886680168|(dP^115) != 0 {
		goto e
	}
	ac = 1
	goto f
bn:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if dN != 1886680168 {
		goto bs
	}
	ac = 1
	goto f
bq:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	b5 = dW & 63
	aX = ad & 31
	if !(4294967263 < uint32(ad)) {
		ae = q + 2
		af = aX<<6 | b5
		goto u
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	b6 = b5<<6 | dX&63
	if !(4294967280 <= uint32(ad)) {
		ae = q + 3
		af = b6 | aX<<12
		goto u
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ae = q + 4
	af = b6<<6 | dY&63 | aX<<18&1835008
	goto u
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d7 = 47
	*(*uint8)(unsafe.Add(a, uint32(d6+c))) = uint8(d7)
	goto q
br:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = 8
	ca = b8 << 1
	if uint32(aY) < uint32(ca) {
		goto bt
	}
	aZ = aY
bu:
	if uint32(aZ) < uint32(b9) {
		goto bv
	}
	a0 = aZ
bw:
	Fn3910(m, B+4, b8, d1, a0, ar, ar)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d2 != 1 {
		goto bx
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, d3, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	aZ = ca
	goto bu
bv:
	a0 = b9
	goto bw
bx:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d5
	m.G0 = B + 16
	goto R
bi:
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ee)
	Fn3927(m, b+8, l1, l4, b+24, c, O, l3)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = ef
	ce = eg
	goto bk
bg:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	cb = d8 & 63
	a1 = ag & 31
	if !(4294967263 < uint32(ag)) {
		O = r + 2
		as = a1<<6 | cb
		goto s
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	cc = cb<<6 | d9&63
	if !(4294967280 <= uint32(ag)) {
		O = r + 3
		as = cc | a1<<12
		goto s
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	O = r + 4
	as = cc<<6 | ea&63 | a1<<18&1835008
	goto s
bh:
	if O != l3 {
		r = O
		goto bf
	}
	goto bj
K:
	if h == 0 {
		goto by
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, ew+a6, aP, h)
by:
	ck = l1 + 8
	cl = a6
	goto H
bz:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = ev
	goto K
aF:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = 8
	cj = ch << 1
	if uint32(a3) < uint32(cj) {
		goto bA
	}
	a4 = a3
bB:
	if uint32(a4) < uint32(ci) {
		goto bC
	}
	a5 = a4
bD:
	Fn3910(m, C+4, ch, eq, a5, cf, cf)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if er != 1 {
		goto bE
	}
	es = *(*int32)(unsafe.Add(a, uint32(C)+8))
	et = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, es, et)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	a4 = cj
	goto bB
bC:
	a5 = ci
	goto bD
bE:
	eu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eu
	m.G0 = C + 16
	goto bz
aE:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f4
	Fn3918(m, l0, b+24, eH, eG, l4, aO)
	a = m.M
	goto a
l:
	goto aD
aA:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cn = ez & 63
	a8 = ah & 31
	if !(4294967263 < uint32(ah)) {
		av = g + 2
		aw = a8<<6 | cn
		goto m
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	co = cn<<6 | eA&63
	if !(4294967280 <= uint32(ah)) {
		av = g + 3
		aw = co | a8<<12
		goto m
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	av = g + 4
	aw = co<<6 | eB&63 | a8<<18&1835008
	goto m
I:
	*(*int32)(unsafe.Add(a, uint32(au))) = w
	if P == aw {
		g = av
		a7 = w
		goto az
	}
	goto l
aC:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	cp = eC & 63
	a9 = ai & 31
	if !(4294967263 < uint32(ai)) {
		w = s + 2
		P = a9<<6 | cp
		goto n
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	cq = cp<<6 | eD&63
	if !(4294967280 <= uint32(ai)) {
		w = s + 3
		P = cq | a9<<12
		goto n
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	w = s + 4
	P = cq<<6 | eE&63 | a9<<18&1835008
	goto n
S:
	ax = cz + d
	*(*int32)(unsafe.Add(a, uint32(cy))) = ax
	if bh != ax {
		goto T
	}
	ay = 1
	eW = m.G0
	E = eW - 16
	m.G0 = E
	bi = ay + bh
	if uint32(ay) <= uint32(bi) {
		goto bF
	}
	cA = 0
	Fn257(m, cA, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	eM = m.G1
	Fn2784(m, ba, bb, 0, d, eM+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(ba+d))))
	if -65 < eL {
		goto ax
	}
	goto F
av:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = l1 + 8
	bh = eJ
	cz = eK
	goto S
G:
	if d == 0 {
		goto bG
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, eV+bg, ba, d)
bG:
	cy = l1 + 8
	bh = cx
	cz = bg
	goto S
bH:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cx = eT
	bg = eU
	goto G
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = 8
	cw = cu << 1
	if uint32(bd) < uint32(cw) {
		goto bI
	}
	be = bd
bJ:
	if uint32(be) < uint32(cv) {
		goto bK
	}
	bf = be
bL:
	Fn3910(m, D+4, cu, eO, bf, cs, cs)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eP != 1 {
		goto bM
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn257(m, eQ, eR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	be = cw
	goto bJ
bK:
	bf = cv
	goto bL
bM:
	eS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bf
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eS
	m.G0 = D + 16
	goto bH
T:
	cE = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax + cE
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e3 = 47
	*(*uint8)(unsafe.Add(a, uint32(e2+ax))) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(cE)
	cF = b + 24
	Fn3927(m, b+16, l1, l4, cF, d, J, l3)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e6
	f5 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f8
	e7 = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	e8 = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	e9 = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	fa = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+28)))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+30)))
	Fn3915(m, l0, cF, l4, e7, e8, e9, fa, l5+52, fb, fc, d, e5, e4)
	a = m.M
	goto a
bF:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = 8
	cD = cB << 1
	if uint32(bi) < uint32(cD) {
		goto bN
	}
	bj = bi
bO:
	if uint32(bj) < uint32(cC) {
		goto bP
	}
	bk = bj
bQ:
	Fn3910(m, E+4, cB, eX, bk, ay, ay)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if eY != 1 {
		goto bR
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, eZ, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	bj = cD
	goto bO
bP:
	bk = cC
	goto bQ
bR:
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e1
	m.G0 = E + 16
	goto T
U:
	if l == 0 {
		bq = l
		br = aB
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, fs+aB, bm, l)
	bq = l
	br = aB
	goto E
w:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) <= uint32(fk-aA) {
		goto bS
	}
	cH = 1
	fl = m.G0
	G = fl - 16
	m.G0 = G
	bn = l + aA
	if uint32(l) <= uint32(bn) {
		goto bT
	}
	cI = 0
	Fn257(m, cI, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cG = l5 + 4
	goto ar
aq:
	ff = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	fg = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	l = ff
	bm = fg
	goto w
as:
	az = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if uint32(F) < uint32(bl) {
		goto bU
	}
	if F == bl {
		l = F
		bm = az
		goto w
	}
bV:
	fj = m.G1
	Fn2784(m, az, bl, 0, F, fj+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	fi = int32(*(*int8)(unsafe.Add(a, uint32(az+F))))
	if -65 < fi {
		l = F
		bm = az
		goto w
	}
	goto bV
bS:
	if l != 0 {
		aB = aA
		goto U
	}
	cM = aA
	goto at
bW:
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = fr
	goto U
bT:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = 8
	cL = cJ << 1
	if uint32(bn) < uint32(cL) {
		goto bX
	}
	bo = bn
bY:
	if uint32(bo) < uint32(cK) {
		goto bZ
	}
	bp = bo
b0:
	Fn3910(m, G+4, cJ, fm, bp, cH, cH)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if fn != 1 {
		goto b1
	}
	fo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn257(m, fo, fp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	bo = cL
	goto bY
bZ:
	bp = cK
	goto b0
b1:
	fq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fq
	m.G0 = G + 16
	goto bW
au:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cN
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f9
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fx
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l5)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = gc
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fz
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ge
	goto a
V:
	if n == 0 {
		bx = n
		by = aE
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, fO+aE, bt, n)
	bx = n
	by = aE
	goto D
x:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) <= uint32(fG-aD) {
		goto b2
	}
	cP = 1
	fH = m.G0
	I = fH - 16
	m.G0 = I
	bu = n + aD
	if uint32(n) <= uint32(bu) {
		goto b3
	}
	cQ = 0
	Fn257(m, cQ, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	fE = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	bt = fF
	n = fE
	goto x
an:
	aC = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if uint32(H) < uint32(bs) {
		goto b4
	}
	if H == bs {
		bt = aC
		n = H
		goto x
	}
	goto C
b4:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(aC+H))))
	if fD <= -65 {
		goto C
	}
	bt = aC
	n = H
	goto x
b2:
	if n != 0 {
		aE = aD
		goto V
	}
	cU = aD
	goto ao
b5:
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = fN
	goto V
b3:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cS = 8
	cT = cR << 1
	if uint32(bu) < uint32(cT) {
		goto b6
	}
	bv = bu
b7:
	if uint32(bv) < uint32(cS) {
		goto b8
	}
	bw = bv
b9:
	Fn3910(m, I+4, cR, fI, bw, cP, cP)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fJ != 1 {
		goto ca
	}
	fK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, fK, fL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	bv = cT
	goto b7
b8:
	bw = cS
	goto b9
ca:
	fM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bw
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fM
	m.G0 = I + 16
	goto b5
}
