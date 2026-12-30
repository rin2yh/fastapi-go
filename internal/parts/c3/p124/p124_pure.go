//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p123"
	"unsafe"
)

func Fn329(m *base.Module) int32 {
	a := m.M
	var ag, b, l, ah, ai, t, n, aj, ak, u, v, w, x, al, y, am int32
	var z, an, A, f, ao, ap, aq, ar, as, B, C, at, D, E, au, F int32
	var G, av, H, o, aw, ax, I, c, ay, az, aA, aB, aC, aD, aE, J int32
	var g, aF, aG, aH, aI, aJ, K, h, aK, aL, aM, aN, aO, L, N, aP int32
	var O, p, aQ, aR, P, d, aS, aT, aU, aV, aW, aX, aY, Q, e, aZ int32
	var a0, a1, a2, a3, a4, R, q, a5, a6, S, T, a7, U, j, a8, a9 int32
	var ba, V, W, bb, X, Y, bc, Z, k, bd, be, bf, aa, r, bg, bh int32
	var ab, s, bi, bj, ac, bk, bl, ad, i, bm, ae, af int32
	var bn, bo, bp, bq int64
	ag = m.G0
	b = ag - 32
	m.G0 = b
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = y
	if y == 0 {
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	z = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25]))) = I
	if I == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	J = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	K = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	L = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	Q = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	R = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[52]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	Z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[54]))) = Z
	if Z == 0 {
		goto a
	}
	k = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57]))) = aa
	if aa == 0 {
		goto a
	}
	r = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63]))) = ac
	if ac == 0 {
		goto a
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = m.G1
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[64]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	bo = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	ae = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))) = ae
	if ae != 0 {
		af = 0
		goto b
	}
a:
	af = -1
b:
	m.G0 = b + 32
	return af
}
func Fn758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, g, N, aQ, C, aR, o, O, aS, P, Q, aT, aU, aV, D, aW int32
	var p, E, R, aX, aY, S, aZ, F, a0, q, T, U, a1, a2, a3, V int32
	var d, a4, W, a5, X, a6, a7, c, G, Y, Z, aa, a8, H, a9, r int32
	var ab, ac, ba, bb, bc, ad, e, ae, bd, I, be, s, af, ag, bf, bg int32
	var bh, ah, f, bi, ai, bj, aj, bk, bl, k, ak, al, bm, bn, J, K int32
	var am, an, ao, ap, l, t, aq, ar, as, h, at, au, av, aw, ax, ay int32
	var az, aA, x, aB, bo, bp, bq, y, aC, aD, br, L, bs, u, aE, aF int32
	var bt, bu, bv, aG, aH, n, v, w, aI, aJ, z, A, aK, aL, i, j int32
	var aM, aN, b, aO, B int32
	aP = m.G0
	g = aP - 16
	m.G0 = g
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[70])))
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, C, aR)
	a = m.M
	if o == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O < 1073741824 {
		goto A
	}
	aS = m.G5
	if o == aS {
		goto e
	}
b:
	aD = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[70])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[71])))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, L, bs)
	a = m.M
	if u == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		B = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	B = u
f:
	m.G0 = g + 16
	return B
a:
	aO = m.G1
	Fn632(m, aO+3644, b, aO+1605)
	a = m.M
	B = 0
	goto f
c:
	if j == 0 {
		b = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		b = i
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		b = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = i
	goto a
h:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		i = z
		j = A
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		i = z
		j = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	j = A
	goto c
d:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if c == 0 {
		i = v
		j = w
		goto c
	}
	z = v
	A = w
	goto h
j:
	z = 165
	A = 0
	goto h
C:
	if 1073741823 < y {
		b = x
		goto a
	}
	aH = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		b = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = x
	goto a
e:
	S = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[70])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if q == 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		d = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	d = q
k:
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto E
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	c = a6
F:
	G = 0
	if c != 0 {
		goto G
	}
	n = d
	v = 164
	w = G
	goto d
l:
	if 1073741823 < E {
		goto m
	}
	R = E + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aX = m.G5
	if p == aX {
		goto e
	}
	goto b
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Q, aU)
	a = m.M
	if aV != 0 {
		goto H
	}
	b = 163
	goto a
A:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	p = o
	E = P
	goto l
n:
	D = Fn635(m, C)
	a = m.M
	if D != 0 {
		goto I
	}
	b = 163
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
I:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	p = D
	E = aW
	goto l
m:
	aY = m.G5
	if p != aY {
		goto b
	}
	goto e
D:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto o
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, U, a2)
	a = m.M
	if a3 != 0 {
		goto J
	}
	b = 164
	goto a
o:
	V = Fn635(m, F)
	a = m.M
	if V != 0 {
		d = V
		goto k
	}
	b = 164
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
E:
	a7 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	c = a7
	goto F
G:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, H, a9)
	a = m.M
	if r == 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		e = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
	e = r
q:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[72])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bd, I, be)
	a = m.M
	if s == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		f = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	f = s
r:
	bi = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[75])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aj == 0 {
		goto M
	}
	bk = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	k = bk
N:
	if k != 0 {
		goto O
	}
	n = e
	v = 166
	w = f
	goto d
K:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto P
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ac, bb)
	a = m.M
	if bc == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ad = Fn635(m, H)
	a = m.M
	if ad == 0 {
		goto j
	}
	e = ad
	goto q
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bf = m.G17
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh != 0 {
		goto Q
	}
	n = e
	v = 166
	w = G
	goto d
s:
	ah = Fn635(m, I)
	a = m.M
	if ah != 0 {
		f = ah
		goto r
	}
	n = e
	v = 166
	w = G
	goto d
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	bl = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	k = bl
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G28
	if bm == bn {
		goto R
	}
	l = 0
	t = c
	aq = g + 8
	ar = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	as = 0
	h = Fn628(m, t, aq, ar, as)
	a = m.M
	if l == as {
		goto g
	}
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
g:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	x = 164
	if h == 0 {
		b = x
		goto a
	}
	aB = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[70])))
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[71])))
	bq = m.Env.PyDict_SetItem(m, bo, bp, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq < 0 {
		goto C
	}
	if 1073741823 < y {
		goto b
	}
	aC = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
R:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
T:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
U:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = K
	t = J
	aq = g + 4
	ar = 3
	goto S
B:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto y
	}
	bt = m.G17
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aF, bu)
	a = m.M
	if bv != 0 {
		goto V
	}
	b = 168
	goto a
y:
	aG = Fn635(m, L)
	a = m.M
	if aG != 0 {
		B = aG
		goto f
	}
	b = 168
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, N, aF, q, O, D, P, E, Q, aG, aH, F, R, G, S int32
	var r, aI, aJ, aK, aL, aM, T, H, I, U, aN, V, W, J, g, h int32
	var aO, aP, aQ, aR, X, Y, s, K, aS, Z, aT, aa, ab, i, aU, aV int32
	var ac, ad, ae, af, ag, c, ah, ai, t, d, aj, aW, aX, aY, ak, aZ int32
	var a0, a1, j, a2, a3, a4, a5, u, k, v, l, w, L, al, a6, am int32
	var an, ao, ap, aq, e, f, ar, n, x, as, at, y, au, av, z, aw int32
	var ax, o, A, a7, a8, a9, B, ay, az, C, aA, aB, aC, p int32
	var ba, aD int64
	_, _, _ = aK, aU, a9
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	ba = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 12625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+102398, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aC = m.G1
	Fn956(m, aC+12606, 1030, aC+2608)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 12625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21592
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+102398, b+32)
	a = m.M
	goto c
s:
	o = g + 2
	goto b
t:
	o = g + 3
	goto b
f:
	Y = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	if Z < 1 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aT != 20 {
		goto m
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[79]))) = ab
	i = *(*int32)(unsafe.Add(a, uint32(aa+866948+ab<<2)+2320))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(i))) = aD
	aU = m.Env.PyObject_Init(m, i, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
v:
	ai = m.Env.PySet_New(m, int32(0))
	a = m.M
	if ai != 0 {
		goto w
	}
	e = c
	f = 1038
a:
	ar = m.G1
	Fn956(m, ar+12606, f, ar+2608)
	a = m.M
	n = 0
	x = e
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = n
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		p = n
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = n
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto y
	}
	H = l2
	I = b + 72 + l2<<2
	U = T
z:
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if aN == 0 {
		o = H
		goto b
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto z
	}
	J = V
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = J
	h = b + 72 + J<<2
A:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		o = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto B
	}
	o = g + 1
	goto b
p:
	aL = m.G1
	aM = Fn1096(m, l3, O, b+56, b+72, l2, q, aL+12625)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aG = m.G1
	aH = Fn1096(m, l3, O, b+56, b+72, l2, q, aG+12625)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto l
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto t
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto A
	}
	goto f
m:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+152))
	ac = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto u
	}
	ad = 1030
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		e = ae
		f = ad
		goto a
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	e = ag
	f = ad
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	t = 1040
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		e = c
		f = t
		goto a
	}
	aj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80])))
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[81])))
	aY = m.Env.PyDict_SetItem(m, d, aW, aX)
	a = m.M
	if aY < 0 {
		goto i
	}
	ak = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	a1 = m.Env.PyDict_SetItem(m, d, aZ, a0)
	a = m.M
	if a1 < 0 {
		goto i
	}
	j = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	u = Fn947(m, j+686784, a2, c, a3, a4, a5)
	a = m.M
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = d
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	v = 1147
	l = Fn1158(m, u, aS)
	a = m.M
	if l == 0 {
		e = c
		f = v
		goto a
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		am = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = a6
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = am
	n = w
	x = c
	goto x
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		e = c
		f = v
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		e = c
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = c
	f = v
	goto a
i:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		e = c
		f = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		e = c
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = c
	f = t
	goto a
}
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, I, aC, p, J, x, K, y, L, aD, aE, z, N, A, O int32
	var q, aF, aG, aH, aI, aJ, P, B, C, Q, aK, R, S, D, e, f int32
	var aL, aM, aN, aO, T, i, aP, aQ, U, V, aR, E, aS, j, W, X int32
	var aT, aU, aV, Y, c, aW, Z, aX, aa, aY, aZ, d, r, ab, a0, a1 int32
	var F, G, ac, ad, ae, af, k, ag, ah, g, H, l, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, h, s, as, at, t, au, av, n, u, a2 int32
	var a3, a4, v, aw, ax, w, ay, az, aA, o int32
	var a5 int64
	_, _ = aH, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+102398, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aA = m.G1
	Fn1309(m, aA+51110, 188, aA+1774)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21592
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+102398, b+32)
	a = m.M
	goto c
v:
	n = e + 2
	goto b
w:
	n = e + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G48
	if aP != aQ {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		h = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	h = i
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		o = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto y
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
z:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == 0 {
		n = B
		goto b
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto z
	}
	D = R
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL == 0 {
		n = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aM != 0 {
		goto B
	}
	n = e + 1
	goto b
s:
	aI = m.G1
	aJ = Fn1520(m, l3, J, b+56, b+72, l2, p, aI+51538)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aD = m.G1
	aE = Fn1520(m, l3, J, b+56, b+72, l2, p, aD+51538)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
B:
	aN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aO == 0 {
		goto w
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto A
	}
	goto f
x:
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[90])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if j == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
n:
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[92])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aa == 0 {
		goto H
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = aY
I:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto J
	}
	if 1073741823 < r {
		goto o
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G28
	if a0 == a1 {
		goto K
	}
	k = d
	ag = -2147483648
	ah = b + 60
	g = 0
L:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn1298(m, k, ah, ag, H)
	a = m.M
	if g == H {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto a
	}
	am = 0
	Fn1350(m, l, am, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao == 0 {
		aq = l
		goto q
	}
a:
	ar = m.G1
	Fn1309(m, ar+51110, 196, ar+1774)
	a = m.M
	h = 0
	goto l
G:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, X, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn1312(m, E)
	a = m.M
	if Y == 0 {
		goto a
	}
	c = Y
	goto n
H:
	aZ = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = aZ
	goto I
q:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
J:
	if 1073741823 < r {
		goto a
	}
	ap = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	aq = c
	goto q
K:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = F
	ag = 1
	ah = b + 56
	g = G
	goto L
}
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, O, aK, n, w, P, x, Q, aL, aM, y, R, z, A, B int32
	var S, T, C, U, D, aN, V, W, aO, aP, E, X, F, Y, aQ, Z int32
	var aR, aS, aa, G, H, ab, aT, ac, ad, I, f, g, aU, aV, aW, aX int32
	var ae, J, af, K, ag, o, aY, aZ, a0, ah, p, L, N, ai, a1, aj int32
	var ak, d, a2, a3, al, am, an, ao, c, ap, aq, ar, a4, h, a5, a6 int32
	var a7, a8, a9, q, as, at, i, au, av, aw, ax, ay, az, e, r, aA int32
	var aB, s, aC, aD, j, t, ba, bb, bc, u, aE, aF, v, aG, aH, aI int32
	var k int32
	var bd, l int64
	_, _, _ = a0, a2, bc
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71871
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+102398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aI = m.G1
	Fn1902(m, aI+71838, 391, aI+1577)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 71871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+102398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[96])))
	if ai < 1 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a1 != 40 {
		goto m
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[96]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+876036+ak<<2)+2796))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a2 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
v:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	a4 = m.G2
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	q = Fn2085(m, a5, a4+994, a6, c, a7, a8, a9)
	a = m.M
	if q == ar {
		i = c
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = q
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = q
		az = c
		goto n
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		k = e
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = e
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
j:
	if l2 != 2 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if aM&4 == 0 {
		goto y
	}
	y = l2 << 2
	R = l1 + y
	z = b + 64 + y
	A = 0
z:
	B = A << 2
	S = *(*int32)(unsafe.Add(a, uint32(l3+16+B)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if T == 0 {
		goto A
	}
	C = z + 4
	U = T
	D = b + 80 + y
B:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if aN == S {
		goto C
	}
	V = 4
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W != 0 {
		C = C + V
		U = W
		D = D + V
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aO = m.G1
	aP = Fn2049(m, S, b+64, z, b+92, aO+71871)
	a = m.M
	switch aP + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto D
	}
o:
	Z = A + 1
	if Z != n {
		A = Z
		goto z
	}
E:
	if 1 < l2 {
		goto e
	}
	aa = (2 - l2) & 3
	if aa == 0 {
		I = l2
		goto F
	}
	G = l2
	H = b + 80 + l2<<2
	ab = aa
G:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if aT == 0 {
		j = G
		goto a
	}
	ac = G + 1
	ad = ab + -1
	if ad != 0 {
		G = ac
		H = H + 4
		ab = ad
		goto G
	}
	I = ac
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = I
	g = b + 80 + I<<2
H:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU == 0 {
		j = f
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aV != 0 {
		goto I
	}
	j = f + 1
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto k
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
y:
	aR = m.G1
	aS = Fn2051(m, l3, b+64, b+80, l2, n, aR+71871, 1)
	a = m.M
	if aS < 0 {
		goto b
	}
	goto E
D:
	F = *(*int32)(unsafe.Add(a, uint32(R+B)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+aQ<<2))) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(R+B)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	goto o
I:
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aX == 0 {
		goto s
	}
	ae = f + 4
	if ae != 2 {
		f = ae
		g = g + 16
		goto H
	}
	goto e
n:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = ay
	goto f
h:
	au = m.G1
	Fn1902(m, au+71838, 391, au+1577)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		e = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ax = 0
	if aw != 0 {
		e = ax
		goto f
	}
	ay = ax
	az = i
	goto n
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto t
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto h
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto h
}
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aN, b, K, s, t, L, u, aO, aP, g, aQ, N, aR, O, v int32
	var P, aS, Q, aT, R, w, S, aU, T, aV, U, x, V, aW, aX, aY int32
	var W, y, X, Y, z, l, aZ, Z, a0, a1, A, a2, a3, B, C, h int32
	var a4, aa, ab, a5, a6, a7, ac, ad, n, ae, af, o, ag, ah, ai, D int32
	var E, F, aj, a8, G, a9, i, ak, al, ba, bb, bc, am, d, bd, be int32
	var H, I, an, ao, ap, aq, c, e, ar, as, at, bf, f, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, j, p, aH, aI, q, aJ int32
	var aK, r, aL, aM, k int32
	var bg, bh int64
	_ = a7
	J = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	K = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	if l3 == J {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= -1 {
		goto b
	}
	if s == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 70494
	a4 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	if -1 < l2 {
		goto u
	}
	aa = h + 5666
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if -1 < l2 {
		goto w
	}
	ab = h + 21592
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, h+102398, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ai = m.G1
	Fn2729(m, ai+70468, 1496, ai+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	aj = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[105])))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a8, G, a9)
	a = m.M
	if i == 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		d = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
	d = i
n:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G28
	if bd == be {
		goto z
	}
	c = 0
	e = d
	ar = b + 48 | 4
	as = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	at = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	f = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[107])))
	if f == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
C:
	av = m.Env.PyObject_Vectorcall(m, e, ar, as, f)
	a = m.M
	if c == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto o
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if av == 0 {
		goto a
	}
	j = av
D:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		k = j
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		k = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = j
	goto c
E:
	if g == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
l:
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		goto t
	}
m:
	u = 0
	aO = m.G1
	aP = Fn2834(m, l3, l1+l2<<2, b+48, u, b+32, l2, s, aO+70494, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP < u {
		goto E
	}
	if g != 0 {
		v = g
		goto H
	}
	aQ = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
I:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	v = O
H:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		w = P
		goto J
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto K
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
K:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	w = R
J:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if S != 0 {
		D = v
		E = S
		F = w
		goto f
	}
	aU = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto L
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	D = v
	E = U
	F = w
	goto f
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	goto m
j:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = B
	E = C
	F = C
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if 1073741823 < z {
		goto N
	}
	aZ = m.G5
	Z = z + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z
	A = Z
O:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	if 1073741823 < A {
		B = l
		goto j
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = A + 1
	B = l
	goto j
F:
	aY = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aY)))
	if W < 1073741824 {
		goto P
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = y
	goto j
G:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
Q:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aX
	l = x
	goto q
P:
	X = m.G5
	Y = W + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	z = Y
	l = X
	goto q
N:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	A = a1
	goto O
u:
	aa = h + 4913
	goto v
w:
	ab = h + 102944
	goto x
a:
	aG = m.G1
	Fn2729(m, aG+70468, 1522, aG+2572)
	a = m.M
	j = 0
	goto D
y:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto R
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, al, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	am = Fn2745(m, G)
	a = m.M
	if am == 0 {
		goto a
	}
	d = am
	goto n
z:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
S:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
T:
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
	c = I
	e = H
	ar = b + 48
	as = 1
	goto A
B:
	if c == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, c, v, w, D, x, E, y, az, aA, F, aB, G, aC int32
	var H, d, I, aD, J, aE, K, e, L, aF, N, aG, O, f, P, aH int32
	var Q, aI, R, g, aJ, z, aK, A, aL, aM, aN, aO, h, aP, aQ, aR int32
	var S, i, aS, aT, aU, j, T, aV, aW, aX, aY, aZ, k, U, V, l int32
	var W, X, n, Y, Z, o, aa, ab, p, ac, ad, q, ae, af, r, ag int32
	var ah, ai, a0, aj, a1, s, ak, al, t, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, a2, ax, a3, a4, u int32
	var B, a5, a6, a7, a8 int64
	_, _, _, _ = aO, aR, aU, aZ
	C = 0
	ay = m.G0
	b = ay - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	c = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == C {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 38148
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, h+102398, b+16)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ai = m.G1
	Fn2729(m, ai+38122, 2520, ai+2572)
	a = m.M
	u = 0
i:
	m.G0 = b + 160
	return u
w:
	a0 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < aj {
		goto x
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = aj + 1
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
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
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = m.G5
	if 1073741823 < aw {
		u = a2
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	a3 = m.G5
	if ax != 0 {
		u = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a4 = m.G5
	u = a4
	goto i
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if j != 0 {
		goto w
	}
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 38148
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, T+94253, b+48)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 38148
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 21592
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, i+102398, b+64)
	a = m.M
	goto a
m:
	if l2 != 2 {
		goto v
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 38148
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, A+94253, b)
	a = m.M
	goto a
n:
	y = 0
	az = m.G1
	aA = Fn2834(m, l3, l1+l2<<2, b+96, y, b+128, l2, v, az+38148, y)
	a = m.M
	if aA < y {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F != 0 {
		d = F
		goto y
	}
	aB = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < G {
		goto z
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	d = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I != 0 {
		e = I
		goto A
	}
	aD = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < J {
		goto B
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	e = K
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if L != 0 {
		f = L
		goto C
	}
	aF = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < N {
		goto D
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = N + 1
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	f = O
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 0 {
		g = P
		goto E
	}
	aH = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Q {
		goto F
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	g = R
E:
	if 2 <= uint32(l2) {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if aJ == 0 {
		S = l2
		goto t
	}
	z = l2 + 1
	if z == 2 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+128+z<<2)))
	if aK != 0 {
		goto l
	}
	S = z
	goto t
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	goto o
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, c, v, w, D, x, E, y, az, aA, F, aB, G, aC int32
	var H, d, I, aD, J, aE, K, e, L, aF, N, aG, O, f, P, aH int32
	var Q, aI, R, g, aJ, z, aK, A, aL, aM, aN, aO, h, aP, aQ, aR int32
	var S, i, aS, aT, aU, j, T, aV, aW, aX, aY, aZ, k, U, V, l int32
	var W, X, n, Y, Z, o, aa, ab, p, ac, ad, q, ae, af, r, ag int32
	var ah, ai, a0, aj, a1, s, ak, al, t, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, a2, ax, a3, a4, u int32
	var B, a5, a6, a7, a8 int64
	_, _, _, _ = aO, aR, aU, aZ
	C = 0
	ay = m.G0
	b = ay - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	c = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == C {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 37678
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, h+102398, b+16)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ai = m.G1
	Fn2729(m, ai+37652, 2823, ai+2572)
	a = m.M
	u = 0
i:
	m.G0 = b + 160
	return u
w:
	a0 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < aj {
		goto x
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = aj + 1
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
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
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = m.G5
	if 1073741823 < aw {
		u = a2
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	a3 = m.G5
	if ax != 0 {
		u = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a4 = m.G5
	u = a4
	goto i
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if j != 0 {
		goto w
	}
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 37678
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, T+94253, b+48)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 37678
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 21592
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, i+102398, b+64)
	a = m.M
	goto a
m:
	if l2 != 2 {
		goto v
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 37678
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, A+94253, b)
	a = m.M
	goto a
n:
	y = 0
	az = m.G1
	aA = Fn2834(m, l3, l1+l2<<2, b+96, y, b+128, l2, v, az+37678, y)
	a = m.M
	if aA < y {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F != 0 {
		d = F
		goto y
	}
	aB = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < G {
		goto z
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	d = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I != 0 {
		e = I
		goto A
	}
	aD = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < J {
		goto B
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	e = K
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if L != 0 {
		f = L
		goto C
	}
	aF = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < N {
		goto D
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = N + 1
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	f = O
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 0 {
		g = P
		goto E
	}
	aH = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Q {
		goto F
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	g = R
E:
	if 2 <= uint32(l2) {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if aJ == 0 {
		S = l2
		goto t
	}
	z = l2 + 1
	if z == 2 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+128+z<<2)))
	if aK != 0 {
		goto l
	}
	S = z
	goto t
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	goto o
}
func Fn3293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, o, K, A, L, B, N, aF, aG, C, O, D, P int32
	var p, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, h, i int32
	var aN, aO, aP, aQ, U, aR, V, j, f, aS, W, aT, aU, c, aV, aW int32
	var X, q, Y, aX, aY, aZ, a0, Z, r, aa, ab, ac, ad, ae, a1, H int32
	var a2, k, af, ag, a3, a4, a5, ah, d, a6, ai, a7, aj, a8, a9, ak int32
	var al, am, an, ao, ap, s, t, aq, ar, e, as, I, at, u, v, au int32
	var av, g, w, aw, ax, l, x, ba, bb, bc, y, ay, az, z, aA, aB int32
	var aC, n int32
	var bd int64
	_, _ = aJ, bc
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+102398, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aC = m.G1
	Fn3161(m, aC+67812, 319, aC+811)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 67900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21592
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, x+102398, b+32)
	a = m.M
	goto c
v:
	l = h + 2
	goto b
w:
	l = h + 3
	goto b
f:
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[119])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if W == 0 {
		goto x
	}
	aT = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = aT
y:
	if c != 0 {
		goto z
	}
	e = 329
a:
	as = m.G1
	Fn3161(m, as+67812, e, as+811)
	a = m.M
	I = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == I {
		g = I
		goto i
	}
	u = at
	v = I
A:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		g = v
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		g = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		n = g
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		n = g
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = g
	goto e
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto B
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
C:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		l = E
		goto b
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto C
	}
	G = S
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
D:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aN == 0 {
		l = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aO != 0 {
		goto E
	}
	l = h + 1
	goto b
s:
	aK = m.G1
	aL = Fn3268(m, l3, K, b+56, b+72, l2, o, aK+67900)
	a = m.M
	if aL < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn3268(m, l3, K, b+56, b+72, l2, o, aF+67900)
	a = m.M
	if aG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aQ == 0 {
		goto w
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto D
	}
	goto f
x:
	aU = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = aU
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G12
	if aV != aW {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= q {
		goto m
	}
	if q <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aX+q<<2))) = j
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[120])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if k == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	d = k
o:
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[122])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if aj == 0 {
		goto M
	}
	a8 = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, f, ai, d)
	a = m.M
	ak = a8
N:
	if 0 <= ak {
		goto O
	}
	s = 330
	t = d
P:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		e = s
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = s
	goto a
p:
	s = 329
	t = c
	goto P
J:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = 0
	r = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), Z)
	a = m.M
	if r == Z {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto g
m:
	aY = m.Env.PyList_Append(m, c, j)
	a = m.M
	if 0 <= aY {
		goto g
	}
	goto p
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto q
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ag, a4)
	a = m.M
	if a5 != 0 {
		goto Q
	}
	e = 330
	goto a
q:
	ah = Fn3164(m, H)
	a = m.M
	if ah != 0 {
		d = ah
		goto o
	}
	e = 330
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	a9 = m.Env.PyObject_SetAttr(m, f, ai, d)
	a = m.M
	ak = a9
	goto N
O:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	an = 331
	ao = m.Env.PyObject_Size(m, j)
	a = m.M
	if ao == -1 {
		e = an
		goto a
	}
	ap = m.Env.PyLong_FromSsize_t(m, ao)
	a = m.M
	if ap != 0 {
		u = f
		v = ap
		goto A
	}
	e = an
	goto a
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, G, aC, n, H, v, I, w, J, aD, aE, x, K, y, L int32
	var o, aF, aG, aH, aI, aJ, N, z, A, O, aK, P, Q, B, d, e int32
	var aL, aM, aN, aO, R, S, aP, C, aQ, D, aR, i, T, U, aS, aT int32
	var aU, V, c, aV, W, aW, X, aX, aY, f, aZ, a0, E, F, Y, Z int32
	var aa, ab, j, g, ac, ad, p, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, h, q, as, at, r, au, av, k, s, a1, a2 int32
	var a3, t, aw, ax, u, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+102398, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aA = m.G1
	Fn3449(m, aA+4784, 292, aA+2393)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 4842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+102398, b+32)
	a = m.M
	goto c
v:
	k = d + 2
	goto b
w:
	k = d + 3
	goto b
f:
	S = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127])))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, D, aR)
	a = m.M
	if i == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[128])))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if X == 0 {
		goto y
	}
	aX = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	f = aX
z:
	if f == 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G28
	if aZ == a0 {
		goto B
	}
	j = c
	g = 0
	ac = b + 68
	ad = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	p = Fn3463(m, j, ac, ad)
	a = m.M
	if g == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		h = am
		goto p
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	h = ao
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		l = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto e
q:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto D
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
E:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 0 {
		k = z
		goto b
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto E
	}
	B = P
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = B
	e = b + 56 + B<<2
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL == 0 {
		k = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aM != 0 {
		goto G
	}
	k = d + 1
	goto b
s:
	aI = m.G1
	aJ = Fn3504(m, l3, H, b+64, b+56, l2, n, aI+4842)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aD = m.G1
	aE = Fn3504(m, l3, H, b+64, b+56, l2, n, aD+4842)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
G:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aO == 0 {
		goto w
	}
	R = d + 4
	if R != 2 {
		d = R
		e = e + 16
		goto F
	}
	goto f
a:
	ar = m.G1
	Fn3449(m, ar+4784, 293, ar+2393)
	a = m.M
	h = 0
	goto p
x:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto L
	}
	aS = m.G17
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	V = Fn3468(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
y:
	aY = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	f = aY
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	j = E
	g = F
	ac = b + 64
	ad = 3
	goto C
}
func Fn3819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, p, H, y, I, z, J, aB, K, aC, A, L, B int32
	var N, q, aD, aE, aF, aG, O, aH, P, C, D, Q, aI, R, S, E int32
	var g, h, aJ, aK, aL, aM, T, e, U, c, F, aN, aO, f, V, W int32
	var X, aP, aQ, Y, r, Z, aa, ab, ac, d, ad, ae, aR, aS, s, af int32
	var ag, ah, ai, aj, ak, i, j, al, k, l, am, an, ao, ap, t, aq int32
	var ar, u, as, at, n, v, aT, aU, aV, w, au, av, x, aw, ax, ay int32
	var o int32
	var aW int64
	_, _ = aF, aV
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 13718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+102398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ay = m.G1
	Fn3701(m, ay+13704, 245, ay+2189)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 13718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+102398, b+32)
	a = m.M
	goto b
v:
	n = g + 2
	goto a
w:
	n = g + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
x:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483647), F)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f != 0 {
		goto y
	}
	i = F
	j = 248
f:
	al = m.G1
	Fn3701(m, al+13704, j, al+2189)
	a = m.M
	k = 0
	l = i
z:
	if f == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = k
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		o = k
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		o = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = k
	goto d
n:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		n = C
		goto a
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto B
	}
	E = R
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		n = g
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto D
	}
	n = g + 1
	goto a
s:
	aG = m.G1
	O = 0
	aH = Fn3786(m, l3, H, b+56, b+72, l2, p, aG+13718, O)
	a = m.M
	if aH < O {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aB = m.G1
	K = 0
	aC = Fn3786(m, l3, H, b+56, b+72, l2, p, aB+13718, K)
	a = m.M
	if aC < K {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
D:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto w
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto C
	}
	goto e
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Y = 0
	r = m.Env.PyObject_VectorcallMethod(m, aQ, b+56, int32(-2147483646), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if r == 0 {
		i = Y
		j = 249
		goto f
	}
	ab = 250
	ac = Fn3820(m, r, e)
	a = m.M
	if !(0 <= ac) {
		i = r
		j = ab
		goto f
	}
	d = r
	ad = ac
J:
	if ad == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if s != 0 {
		goto M
	}
	i = d
	j = 251
	goto f
K:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
N:
	k = d
	l = d
	goto z
q:
	i = s
	j = ab
	goto f
M:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aj = Fn3820(m, s, e)
	a = m.M
	if 0 <= aj {
		d = s
		ad = aj
		goto J
	}
	goto q
	goto q
}
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aD, b, J, p, K, x, L, y, N, z, O, aE, P, aF, A int32
	var Q, B, R, C, S, q, aG, aH, aI, aJ, T, aK, U, V, D, E int32
	var aL, F, G, i, j, aM, aN, aO, aP, W, c, l, k, e, X, Y int32
	var aQ, aR, d, Z, aa, ab, f, ac, ad, ae, af, ag, r, s, ah, ai int32
	var aj, ak, al, am, an, ao, ap, H, g, aq, ar, h, as, at, au, av int32
	var n, t, aS, aT, aU, u, aw, ax, v, ay, az, w, aA, aB, aC, o int32
	var aV, aW int64
	_, _ = aI, aU
	I = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == I {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 40935
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+102398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aC = m.G1
	Fn3701(m, aC+40921, 500, aC+2189)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+102398, b+32)
	a = m.M
	goto c
y:
	n = j + 2
	goto b
z:
	n = j + 3
	goto b
A:
	n = l2 + E
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = Fn3828(m, l, k)
	a = m.M
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aR, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	ab = 0
	f = Fn3827(m, e, d, ab)
	a = m.M
	if f == ab {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ag = 0
	r = Fn3798(m, k, f, ag)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == ag {
		goto D
	}
	if 1073741823 < s {
		g = r
		goto g
	}
	ah = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		g = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = r
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = g
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		h = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
j:
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l == 0 {
		o = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		o = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = h
	goto e
s:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto E
	}
	D = b + 80 + l2<<2
	E = 0
F:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		goto A
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto F
	}
	G = l2 + F
E:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 80 + G<<2
	j = G
G:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM == 0 {
		n = j
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aN != 0 {
		goto H
	}
	n = j + 1
	goto b
v:
	aJ = m.G1
	T = 0
	aK = Fn3786(m, l3, K, b+64, b+80, l2, p, aJ+40935, T)
	a = m.M
	if aK < T {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aE = m.G1
	P = 0
	aF = Fn3786(m, l3, K, b+64, b+80, l2, p, aE+40935, P)
	a = m.M
	if aF < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
H:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aP == 0 {
		goto z
	}
	W = j + 4
	if W != 3 {
		i = i + 16
		j = W
		goto G
	}
	goto f
B:
	ap = m.G1
	Fn3701(m, ap+40921, 509, ap+2189)
	a = m.M
	H = 0
	if c == H {
		h = H
		goto j
	}
	g = H
	goto g
a:
	ao = m.G1
	Fn3701(m, ao+40921, 509, ao+2189)
	a = m.M
	g = 0
	goto g
t:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto a
D:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto a
	}
	an = f
	goto t
p:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if d == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		an = d
		goto t
	}
	goto a
	goto a
}
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, s, az, t, u, F, v, G, w, H, x, I, aA, aB, J int32
	var aC, K, aD, L, f, aE, y, aF, z, aG, i, N, A, B, O, C int32
	var P, D, Q, aH, R, aI, S, g, aJ, T, U, aK, aL, aM, d, e int32
	var c, V, h, aN, aO, j, W, X, Y, Z, aa, aP, aQ, ab, ac, ad int32
	var ae, af, k, ag, ah, ai, aj, ak, al, am, an, E, l, aR, aS, aT int32
	var n, ao, ap, o, aq, ar, p, as, at, q, au, av, aw, r int32
	var ax, aU, aV int64
	_, _, _ = aJ, aM, aT
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	s = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aU = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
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
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21592
	aJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto w
	}
	T = g + 4913
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 3 {
		goto y
	}
	U = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, g+102398, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aw = m.G1
	Fn4131(m, aw+3035, 141, aw+1148)
	a = m.M
	r = 0
g:
	m.G0 = b + 112
	return r
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 3128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, l+102398, b+32)
	a = m.M
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j != 0 {
		goto B
	}
	ae = 155
C:
	af = m.G1
	Fn4131(m, af+3035, ae, af+1148)
	a = m.M
	k = 0
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = k
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = k
	goto g
k:
	switch l2 + -3 {
	case 0:
		A = 0
		goto r
	case 1:
		goto E
	default:
		goto v
	}
l:
	aA = m.G1
	aB = Fn4171(m, l3, l1+l2<<2, b+64, b+96, l2, t, aA+3128)
	a = m.M
	if aB < 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		f = J
		goto F
	}
	aC = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < K {
		goto G
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = K + 1
G:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	f = L
F:
	if 2 < uint32(l2) {
		d = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE != 0 {
		goto H
	}
	E = l2
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
H:
	y = l2 + 1
	if y == 3 {
		d = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if aF == 0 {
		E = y
		goto h
	}
	z = l2 + 2
	if z == 3 {
		d = f
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if aG == 0 {
		E = z
		goto h
	}
	d = f
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	if A != 0 {
		d = A
		goto a
	}
	aH = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < R {
		goto P
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = R + 1
P:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
	goto a
E:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	A = i
	goto r
w:
	T = g + 5666
	goto x
y:
	U = 3
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483644), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if ab != 0 {
		k = ab
		goto D
	}
	ae = 156
	goto C
}
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bh, b, bi, w, ab, d, i, ac, bj, bk, bl, ad, bm, bn, ae, af int32
	var ag, x, bo, ah, c, y, E, h, bp, bq, ai, br, F, aj, G, ak int32
	var al, H, I, am, an, bs, bt, bu, ao, ap, J, aq, z, ar, as, at int32
	var bv, K, bw, q, au, av, bx, by, bz, aw, g, bA, bB, L, N, ax int32
	var ay, az, aA, r, aB, n, aC, bC, j, aD, aE, aF, aG, bD, O, bE int32
	var bF, aH, aI, s, k, l, aJ, aK, aL, aM, aN, aO, bG, aP, aQ, bH int32
	var e, bI, f, bJ, bK, bL, bM, aR, bN, aS, P, aT, Q, R, aU, aV int32
	var S, aW, bO, t, aX, T, U, aY, bP, aZ, V, o, bQ, bR, bS, A int32
	var W, a0, X, a1, bT, a2, Y, a3, bU, a4, u, Z, bV, aa, B, a5 int32
	var a6, C, a7, a8, a9, bW, bX, p, v, ba, bb, bY, bZ, bc, bd, be int32
	var bf, D, bg int32
	_ = bl
	bh = m.G0
	b = bh - 48
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bi != 0 {
		bg = 0
		goto C
	}
	if l2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = 0
	d = m.Env.PyList_New(m, ab)
	a = m.M
	if d == ab {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if i != 0 {
		goto D
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 95682
	bj = m.G43
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, ac+7274, b+16)
	a = m.M
	s = 0
f:
	k = s
	l = 0
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bG == 0 {
		goto E
	}
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if aQ != 0 {
		goto F
	}
	e = 0
G:
	bI = m.G30
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	if e == f {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	if -1 < bK {
		goto j
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bL&64 == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	if -1 < aR {
		goto q
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if bN&64 == 0 {
		goto q
	}
	aS = 1
	if e == f {
		t = aS
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if P == 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if 1 <= aT {
		goto J
	}
	aX = 0
K:
	aa = aX
r:
	if aa == 0 {
		goto a
	}
H:
	Fn4279(m, aP, b+32, b+44, b+40)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if C == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9 + 38916
	bW = m.G6
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	p = m.Env.PyObject_CallFunction(m, bX, a9+21592, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != 0 {
		goto L
	}
	if v == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb == 0 {
		be = v
		goto s
	}
a:
	bf = m.G1
	Fn4278(m, bf+26275, 317, bf+752)
	a = m.M
E:
	D = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4293(m, l0)
	a = m.M
	bg = D
C:
	m.G0 = b + 48
	return bg
D:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = m.G12
	if ad == bm {
		goto M
	}
	bn = m.G29
	if ad != bn {
		goto N
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 1073741823 {
		goto O
	}
	c = i
	y = 0
	E = 0
t:
	h = E
u:
	if y != 0 {
		goto P
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != bq {
		goto Q
	}
	if ai <= h {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(br+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj < 1073741824 {
		al = aj
		H = F
		goto v
	}
	I = F
w:
	J = h + 1
	aq = I
R:
	z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	if z == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	at = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[141])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[142])))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bv, K, bw)
	a = m.M
	if q == 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		g = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	g = q
x:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G28
	if bA == bB {
		goto T
	}
	r = g
	aB = -2147483647
	n = 0
	aC = b + 36
U:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	bC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC
	j = Fn4270(m, r, aC, aB)
	a = m.M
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
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if j == 0 {
		s = c
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD <= O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bE+O<<2))) = j
	h = J
	goto u
N:
	ag = 0
	x = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if x != 0 {
		goto W
	}
	k = 0
	l = ag
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	af = 0
	c = i
	y = af
	E = af
	goto t
W:
	bo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if ah == 0 {
		k = x
		l = ag
		goto h
	}
	c = x
	y = ah
	E = -1
	goto t
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		D = d
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		D = d
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = d
	goto m
P:
	am = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if am != 0 {
		J = h
		aq = am
		goto R
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto g
	}
	bs = m.G30
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn4304(m, an, bt)
	a = m.M
	if bu == 0 {
		s = c
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	I = H
	goto w
Q:
	if ai <= h {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		I = G
		goto w
	}
	al = ak
	H = G
	goto v
S:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto X
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, av, by)
	a = m.M
	if bz == 0 {
		s = c
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aw = Fn4287(m, K)
	a = m.M
	if aw == 0 {
		s = c
		goto f
	}
	g = aw
	goto x
T:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	r = L
	aB = 2
	n = N
	aC = b + 32
	goto U
V:
	bF = m.Env.PyList_Append(m, d, j)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if bF != 0 {
		k = c
		l = j
		goto h
	}
	h = J
	goto u
F:
	bH = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	e = bH
	goto G
j:
	bV = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	aa = bV
	goto r
q:
	if aR&67108864 == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= T {
		goto aa
	}
	Z = 0
B:
	aa = Z
	goto r
c:
	aX = t
	goto K
I:
	S = e
ab:
	if S == 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aW != f {
		S = aW
		goto ab
	}
	t = aS
	goto c
J:
	Q = P + 16
	R = aT + -1
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = base.B2i32(aU == f)
	if aU == f {
		t = aV
		goto c
	}
	if R != 0 {
		Q = Q + 4
		R = R + -1
		goto ad
	}
	t = aV
	goto c
ac:
	bO = m.G20
	t = base.B2i32(f == bO)
	goto c
aa:
	U = f + 16
	aY = T
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if e == bP {
		goto af
	}
	aZ = aY + -1
	if aZ != 0 {
		U = U + 4
		aY = aZ
		goto ae
	}
	V = 0
ag:
	o = *(*int32)(unsafe.Add(a, uint32(f+16+V<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+84))
	if -1 < bR {
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if bS&64 == 0 {
		goto d
	}
	A = 1
	if e == o {
		u = A
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if W == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a0 < 1 {
		goto d
	}
	X = W + 16
	a1 = a0
ai:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if bT == o {
		u = A
		goto e
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto d
	}
	X = X + 4
	a1 = a2
	goto ai
af:
	Z = 1
	goto B
e:
	Z = u
	goto B
aj:
	u = 0
	goto e
d:
	a4 = V + 1
	if a4 != T {
		V = a4
		goto ag
	}
	goto aj
ah:
	Y = e
ak:
	if Y == 0 {
		goto al
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if a3 != o {
		Y = a3
		goto ak
	}
	u = A
	goto e
al:
	bU = m.G20
	if o == bU {
		u = A
		goto e
	}
	goto d
s:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto a
L:
	m.Env.PyException_SetCause(m, p, v)
	a = m.M
	bY = m.G6
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetObject(m, bZ, p)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto a
	}
	be = p
	goto s
}
func Fn4678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, a0, b, c, Y, Z, aa, a1, K, a2, w, ab, ac, a3, a4, a5 int32
	var ad, L, d, a6, ae, a7, a8, a9, af, ba, bb, ag, bc, ah, ai, aj int32
	var ak, s, al, am, bd, be, N, O, an, ao, bf, A, B, x, P, Q int32
	var h, ap, aq, ar, as, C, e, f, bg, i, at, au, av, t, aw, ax int32
	var D, R, E, S, g, ay, az, bh, T, bi, U, aA, aB, F, j, k int32
	var l, n, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bj, aM, aN, V int32
	var o, p, q, aO, aP, y, aQ, aR, r, u, z, G, aS, aT, H, aU int32
	var aV, aW, aX, aY, bk, I, W, X, aZ, v int32
	_ = a9
	J = 0
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	c = m.Env.PyList_New(m, J)
	a = m.M
	if c != 0 {
		goto x
	}
	Y = m.G1
	Fn4423(m, Y+13893, 1268, Y+2220)
	a = m.M
	v = J
a:
	m.G0 = b + 32
	return v
x:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[143])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[144])))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, a1, K, a2)
	a = m.M
	if w == Z {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	d = w
A:
	a6 = m.G5
	if d != a6 {
		goto B
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 16104
	a7 = m.G4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, ae+102649, b)
	a = m.M
o:
	V = 0
p:
	o = V
	p = 0
	q = 1269
b:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	y = 0
	if p == y {
		r = o
		u = y
		z = q
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		r = o
		u = y
		z = q
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		r = o
		u = y
		z = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = o
	u = y
	z = q
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aY = m.G1
	Fn4423(m, aY+13893, z, aY+2220)
	a = m.M
	if u != 0 {
		goto C
	}
	v = 0
	goto a
r:
	if 1073741823 < X {
		v = I
		goto a
	}
	aZ = X + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ
	if aZ != 0 {
		v = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	v = I
	goto a
y:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto s
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ac, a4)
	a = m.M
	if a5 != 0 {
		goto D
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	V = ad
	goto p
s:
	L = Fn4447(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if L == 0 {
		goto o
	}
	d = L
	goto A
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G9
	bb = m.G1
	if af == ba {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[145])))
	bc = m.G33
	if af != bc {
		goto F
	}
E:
	ah = m.Env.PyDict_Size(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto G
	}
	x = d
	P = ah
	Q = 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if x == 0 {
		goto o
	}
	h = x
	ap = P
	aq = Q
H:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	e = C
	f = C
I:
	bg = Fn4668(m, h, ap, b+24, b+16, b+20, aq)
	a = m.M
	switch bg + 1 {
	case 0:
		j = 0
		k = e
		l = f
		n = 1269
		goto d
	case 1:
		goto J
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == av {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	D = 0
	R = Fn4626(m, t, D, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	E = 1268
	if R == D {
		j = D
		k = i
		l = t
		n = E
		goto d
	}
	S = Fn4626(m, t, 3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	if S != 0 {
		goto K
	}
	j = 0
	k = i
	l = t
	n = E
d:
	if l == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if k == 0 {
		o = j
		p = h
		q = n
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		o = j
		p = h
		q = n
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		o = j
		p = h
		q = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = j
	p = h
	q = n
	goto b
v:
	h = s
	ap = 0
	aq = ak
	goto H
F:
	if ag == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ak = 0
	s = m.Env.PyObject_VectorcallMethod(m, ag, b+28, int32(-2147483647), ak)
	a = m.M
	if s != 0 {
		goto M
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	V = al
	goto p
G:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + aj
	x = d
	P = ah
	Q = aj
	goto t
e:
	x = A
	P = B
	Q = 0
	goto t
L:
	bf = m.Env.PyObject_GetIter(m, d)
	a = m.M
	A = bf
	B = 0
	goto e
M:
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = m.G29
	if am == bd {
		goto v
	}
	be = m.G12
	if am == be {
		goto v
	}
	N = m.Env.PyObject_GetIter(m, s)
	a = m.M
	O = 0
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		A = N
		B = O
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		A = N
		B = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = N
	B = O
	goto e
J:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bj = m.Env.PyList_Sort(m, c)
	a = m.M
	if bj != -1 {
		goto N
	}
	r = 0
	u = c
	z = 1270
	goto c
O:
	j = g
	k = i
	l = t
	n = E
	goto d
K:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g == 0 {
		j = 0
		k = i
		l = t
		n = E
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh <= T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bi+T<<2))) = g
	F = 0
n:
	if F == 0 {
		e = i
		f = t
		goto I
	}
	goto O
Q:
	U = m.Env.PyList_Append(m, c, g)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		F = U
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		F = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = U
	goto n
N:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aM <= 1073741823) {
		v = c
		goto a
	}
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	I = c
	W = c
	X = aN
	goto r
C:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	I = 0
	W = u
	X = bk
	goto r
}
func Fn5215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aF, b, N, k, O, x, P, y, Q, z, R, aG, aH, A, S int32
	var B, T, C, U, l, aI, aJ, aK, aL, aM, V, W, D, E, aN, F int32
	var G, e, f, aO, aP, aQ, aR, X, Y, n, H, I, J, Z, aS, aa int32
	var ab, o, aT, aU, ac, ad, ae, af, c, K, ag, ah, ai, aj, aV, g int32
	var aW, aX, aY, aZ, a0, p, ak, al, h, am, an, ao, ap, aq, ar, d int32
	var q, as, at, r, au, av, s, aw, ax, i, t, a1, a2, a3, u, ay int32
	var az, v, aA, aB, w, aC, aD, aE, j int32
	var a4, a5 int64
	_, _, _ = aK, aT, a3
	L = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == L {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 34041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, l+102398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aE = m.G1
	Fn5097(m, aE+33983, 31, aE+1834)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 34041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+102398, b+32)
	a = m.M
	goto b
u:
	i = f + 2
	goto a
v:
	i = f + 3
	goto a
w:
	i = l2 + E
	goto a
e:
	Y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	if Z < 1 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aS != 68 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149]))) = ab
	o = *(*int32)(unsafe.Add(a, uint32(aa+908580+ab<<2)+524))
	base.MemoryFill(m, o, int32(0), int32(68))
	aT = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
x:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
B:
	aV = m.G2
	g = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	p = Fn5217(m, aW, aV+2709, aX, c, aY, aZ, a0)
	a = m.M
	if p == 0 {
		h = c
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = p
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al == 0 {
		aq = c
		ar = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		j = d
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		j = d
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		G = l2
		goto C
	}
	D = b + 80 + l2<<2
	E = 0
D:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		goto w
	}
	F = E + 1
	if W^F != 3 {
		D = D + 4
		E = F
		goto D
	}
	G = l2 + F
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
E:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO == 0 {
		i = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aP != 0 {
		goto F
	}
	i = f + 1
	goto a
r:
	aL = m.G1
	aM = Fn5204(m, l3, O, b+64, b+80, l2, k, aL+34041)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aG = m.G1
	aH = Fn5204(m, l3, O, b+64, b+80, l2, k, aG+34041)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aR == 0 {
		goto v
	}
	X = f + 4
	if X != 3 {
		e = e + 16
		f = X
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ar
	goto f
i:
	am = m.G1
	Fn5097(m, am+33983, 31, am+1834)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		d = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	ap = 0
	if ao != 0 {
		d = ap
		goto f
	}
	aq = h
	ar = ap
	goto p
o:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ac = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		h = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	h = af
	goto i
}
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, A, aM, B, C, P, D, Q, E, R, F, S, G, aN, aO int32
	var T, aP, i, U, j, V, aQ, k, W, l, aR, H, aS, I, n, X int32
	var Y, o, Z, J, K, L, aa, N, ab, aT, p, ac, O, aU, q, ad int32
	var g, aV, ae, af, aW, aX, aY, c, d, aZ, ag, e, a0, ah, a1, a2 int32
	var ai, aj, a3, ak, a4, al, a5, a6, am, an, ao, ap, aq, ar, f, r int32
	var as, at, s, au, av, t, aw, ax, u, ay, az, aA, v, a7, a8, a9 int32
	var w, aB, aC, x, aD, aE, y, aF, aG, z, aH, aI, aJ, h int32
	var aK, ba, bb int64
	_, _, _ = aV, aY, a9
	aL = m.G0
	b = aL - 112
	m.G0 = b
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	A = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	ba = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21592
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	ae = g + 4913
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto x
	}
	af = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+102398, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aJ = m.G1
	Fn5790(m, aJ+76141, 209, aJ+1713)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+102398, b+32)
	a = m.M
	goto d
a:
	aZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[159])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ah == 0 {
		goto z
	}
	a1 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, ag, d)
	a = m.M
	ai = a1
A:
	aj = 0
	if aj <= ai {
		goto B
	}
	aq = 210
C:
	ar = m.G1
	Fn5790(m, ar+76141, aq, ar+1713)
	a = m.M
	f = aj
q:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		h = f
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		h = f
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = f
	goto c
k:
	I = 0
	switch l2 + -2 {
	case 0:
		J = I
		K = I
		goto r
	case 1:
		Y = I
		goto s
	case 2:
		goto D
	default:
		goto u
	}
l:
	G = 0
	aN = m.G1
	aO = Fn5908(m, l3, l1+l2<<2, b+64, G, b+96, l2, B, aN+78734, G)
	a = m.M
	if aO < G {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T != 0 {
		j = T
		goto E
	}
	aP = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[158])))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	j = i
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		l = V
		goto G
	}
	aQ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[158])))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	l = k
G:
	if 1 < uint32(l2) {
		c = l
		d = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aR == 0 {
		aA = l2
		goto p
	}
	H = l2 + 1
	if H == 2 {
		c = l
		d = j
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if aS == 0 {
		aA = H
		goto p
	}
	c = l
	d = j
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto l
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto n
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto o
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	if K != 0 {
		O = K
		goto O
	}
	aT = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[158])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	O = p
O:
	if J != 0 {
		c = J
		d = O
		goto a
	}
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[158])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	c = q
	d = O
	goto a
s:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	J = Y
	K = o
	goto r
D:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	Y = n
	goto s
v:
	ae = g + 5666
	goto w
x:
	af = 2
	goto y
z:
	a2 = m.Env.PyObject_SetAttr(m, e, ag, d)
	a = m.M
	ai = a2
	goto A
B:
	a3 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[160])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if al == 0 {
		goto T
	}
	a5 = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, ak, c)
	a = m.M
	am = a5
U:
	if 0 <= am {
		goto V
	}
	aq = 211
	goto C
T:
	a6 = m.Env.PyObject_SetAttr(m, e, ak, c)
	a = m.M
	am = a6
	goto U
V:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		f = an
		goto q
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	f = ap
	goto q
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aJ, c, j, aK, aL, B, aM, aN, aO, aP, C, s, aQ, D, aR int32
	var aS, d, o, aT, aU, aV, aW, E, F, G, H, aX, I, t, aY, J int32
	var aZ, a0, g, K, L, a1, a2, a3, p, N, u, O, P, Q, R, S int32
	var T, a4, v, a5, k, U, V, a6, a7, a8, W, X, Y, e, a9, Z int32
	var w, ba, aa, bb, bc, f, bd, ab, be, ac, bf, bg, h, ad, ae, bh int32
	var bi, x, y, af, ag, ah, ai, i, l, aj, ak, bj, al, n, am, an int32
	var ao, ap, aq, ar, as, at, au, av, z, aw, ax, q, ay, az, aA, aB int32
	var r, aC, aD, b, bk, aE, aF, aG, aH, bl, bm, aI int32
	A = 0
	aJ = m.G0
	c = aJ - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aK {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aI = A
	}
v:
	m.G0 = c + 16
	return aI
h:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = bm
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5803(m, l0)
	a = m.M
	goto h
b:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aH + 1
	goto c
i:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
a:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bk == 0 {
		goto c
	}
	aE = m.G1
	Fn5972(m)
	a = m.M
	Fn5790(m, aE+43861, b, aE+1713)
	a = m.M
	goto c
d:
	a9 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[164])))
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if aa == 0 {
		goto w
	}
	bb = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, w, Z)
	a = m.M
	f = bb
x:
	if f == 0 {
		goto j
	}
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[165])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ac == 0 {
		goto y
	}
	bf = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	h = bf
z:
	if h == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G28
	if bh == bi {
		goto A
	}
	i = 0
	l = e
	aj = c + 4
	ak = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	al = 0
	n = Fn5785(m, l, aj, ak, al)
	a = m.M
	if i == al {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	as = 494
	if n == 0 {
		b = as
		goto a
	}
	at = Fn6021(m, l0, n, c+12)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if at == 1 {
		goto C
	}
	if at != 0 {
		b = as
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax == 0 {
		aF = z
		goto i
	}
	goto b
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
u:
	if l2 != 0 {
		goto b
	}
	b = 494
	goto a
t:
	aL = m.G5
	if l2 == aL {
		goto E
	}
	B = 490
	if l2 == 0 {
		b = B
		goto a
	}
	aM = m.G1
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+56199)
	a = m.M
	b = B
	goto a
E:
	aP = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[161])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if D == 0 {
		goto F
	}
	aR = m.T0[D].(func(*base.Module, int32, int32) int32)(m, s, C)
	a = m.M
	d = aR
G:
	o = 491
	if d == 0 {
		b = o
		goto a
	}
	aT = m.G23
	if d == aT {
		goto o
	}
	aU = m.G24
	if d == aU {
		goto o
	}
	aV = m.G5
	if d != aV {
		goto H
	}
o:
	aW = m.G23
	F = base.B2i32(d == aW)
I:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto p
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if F == 0 {
		goto J
	}
	aX = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[164])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if J == 0 {
		goto K
	}
	aZ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	g = aZ
L:
	K = 492
	if g == 0 {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	p = m.Env.PyObject_VectorcallMethod(m, a3, c, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto f
	}
	u = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		P = u
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O
N:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if p == 0 {
		b = K
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto b
	}
	aF = p
	goto i
F:
	aS = m.Env.PyObject_GetAttr(m, s, C)
	a = m.M
	d = aS
	goto G
H:
	E = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if E < 0 {
		goto D
	}
	F = E
	goto I
J:
	T = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	v = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[163])))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a4, v, a5)
	a = m.M
	if k == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	e = k
	goto d
K:
	a0 = m.Env.PyObject_GetAttr(m, t, I)
	a = m.M
	g = a0
	goto L
O:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto q
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, V, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	b = 494
	goto a
q:
	W = Fn5793(m, v)
	a = m.M
	if W != 0 {
		e = W
		goto d
	}
	b = 494
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
w:
	bc = m.Env.PyObject_GetAttr(m, w, Z)
	a = m.M
	f = bc
	goto x
j:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	r = 494
	if f == 0 {
		b = r
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		b = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = r
	goto a
y:
	bg = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	h = bg
	goto z
A:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	i = y
	l = x
	aj = c
	ak = 3
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aK, c, r, aL, aM, B, aN, aO, aP, aQ, C, s, aR, D, aS int32
	var aT, d, n, aU, aV, aW, aX, E, F, G, H, aY, I, t, aZ, J int32
	var a0, a1, g, K, L, N, a2, a3, o, O, u, P, Q, R, S, T int32
	var U, a4, v, a5, j, V, W, a6, a7, a8, X, Y, Z, e, a9, aa int32
	var w, ba, ab, bb, bc, f, bd, ac, be, ad, bf, bg, h, ae, af, bh int32
	var bi, x, y, ag, ah, ai, aj, i, k, ak, al, am, l, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, z, ax, ay, p, az, aA, aB, aC, q int32
	var aD, aE, b, bj, aF, aG, aH, aI, bk, bl, aJ int32
	A = 0
	aK = m.G0
	c = aK - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aJ = A
	}
v:
	m.G0 = c + 16
	return aJ
h:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = bl
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5803(m, l0)
	a = m.M
	goto h
b:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		goto c
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aI + 1
	goto c
i:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto b
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		goto c
	}
	aF = m.G1
	Fn5972(m)
	a = m.M
	Fn5790(m, aF+53166, b, aF+1713)
	a = m.M
	goto c
d:
	a9 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[164])))
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ab == 0 {
		goto w
	}
	bb = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, w, aa)
	a = m.M
	f = bb
x:
	if f == 0 {
		goto j
	}
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[166])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ad == 0 {
		goto y
	}
	bf = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	h = bf
z:
	if h == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G28
	if bh == bi {
		goto A
	}
	i = 0
	k = e
	ak = c + 8
	al = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	am = 0
	l = Fn5785(m, k, ak, al, am)
	a = m.M
	if i == am {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	at = 500
	if l == 0 {
		b = at
		goto a
	}
	au = Fn6021(m, l0, l, c+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if au == 1 {
		goto C
	}
	if au != 0 {
		b = at
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay == 0 {
		aG = z
		goto i
	}
	goto b
D:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		b = n
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
u:
	if l2 != 0 {
		goto b
	}
	b = 500
	goto a
t:
	aM = m.G5
	if l2 == aM {
		goto E
	}
	B = 496
	if l2 == 0 {
		b = B
		goto a
	}
	aN = m.G1
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+56199)
	a = m.M
	b = B
	goto a
E:
	aQ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[161])))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if D == 0 {
		goto F
	}
	aS = m.T0[D].(func(*base.Module, int32, int32) int32)(m, s, C)
	a = m.M
	d = aS
G:
	n = 497
	if d == 0 {
		b = n
		goto a
	}
	aU = m.G23
	if d == aU {
		goto o
	}
	aV = m.G24
	if d == aV {
		goto o
	}
	aW = m.G5
	if d != aW {
		goto H
	}
o:
	aX = m.G23
	F = base.B2i32(d == aX)
I:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto p
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if F == 0 {
		goto J
	}
	aY = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[164])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if J == 0 {
		goto K
	}
	a0 = m.T0[J].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	g = a0
L:
	K = 498
	if g == 0 {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
M:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	o = m.Env.PyObject_VectorcallMethod(m, a3, c+4, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	u = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		Q = u
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto f
	}
	Q = P
N:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if o == 0 {
		b = K
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	aG = o
	goto i
F:
	aT = m.Env.PyObject_GetAttr(m, s, C)
	a = m.M
	d = aT
	goto G
H:
	E = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if E < 0 {
		goto D
	}
	F = E
	goto I
J:
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[162])))
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[163])))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, v, a5)
	a = m.M
	if j == 0 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	e = j
	goto d
K:
	a1 = m.Env.PyObject_GetAttr(m, t, I)
	a = m.M
	g = a1
	goto L
O:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto q
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, W, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	b = 500
	goto a
q:
	X = Fn5793(m, v)
	a = m.M
	if X != 0 {
		e = X
		goto d
	}
	b = 500
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
w:
	bc = m.Env.PyObject_GetAttr(m, w, aa)
	a = m.M
	f = bc
	goto x
j:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = 500
	if f == 0 {
		b = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		b = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = q
	goto a
y:
	bg = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	h = bg
	goto z
A:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	i = y
	k = x
	ak = c + 4
	al = 2
	goto B
C:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn6030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, d, y, z, f, A, B, aG, v, w, C, D, E, aH int32
	var aI, g, F, G, H, I, J, K, L, N, O, P, q, Q, r, aJ int32
	var aK, aL, n, j, aM, aN, aO, R, S, T, s, x, aP, aQ, aR, U int32
	var V, aS, aT, h, W, X, aU, Y, aV, Z, aW, aX, c, aa, ab, e int32
	var aY, ac, aZ, a0, ad, a1, a2, a3, a4, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, aq, ar, as, a5, o, p, at, au, av int32
	var aw, ax, ay, az, u, a6, a7, a8, aA, aB, aC, aD, aE, l int32
	var a9 int64
	_, _ = aL, a8
	i = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		l = i
		goto b
	}
	y = 1
	if y < l2 {
		goto v
	}
	z = y
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		az = i
		goto g
	}
	l = i
b:
	m.G0 = b + 80
	return l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aE = m.G1
	Fn5790(m, aE+78219, 511, aE+1713)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 102944
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+102398, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
y:
	D = 1
	if l2 < D {
		goto A
	}
	E = D
B:
	aH = m.G1
	aI = Fn5908(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+78734, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if 0 < l2 {
		n = g
		goto e
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto D
	}
	G = l2
	H = F
E:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto E
	}
	K = I
D:
	if uint32(l2+6) < 7 {
		n = g
		goto e
	}
	L = K + -1
F:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto F
	}
	n = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto G
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+42410)
	a = m.M
c:
	as = m.G1
	Fn5790(m, as+78219, 516, as+1713)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = a5
	p = 0
l:
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		l = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		l = p
		goto b
	}
	az = p
	goto g
v:
	z = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	n = q
	goto e
A:
	E = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+102398, b)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[168])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[169])))
	if x != aP {
		goto K
	}
	U = 24
L:
	V = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if V == 0 {
		goto n
	}
	aS = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, S, -2147483646, 0)
	a = m.M
	h = aS
M:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if h == 0 {
		goto c
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[170])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto N
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	c = aW
O:
	if c == 0 {
		k = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ac == 0 {
		goto Q
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+10679)
	a = m.M
	if a0 != 0 {
		k = e
		goto d
	}
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		t = ad
		goto q
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		k = e
		goto d
	}
	a2 = m.G1
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+42561)
	a = m.M
	k = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if c == 0 {
		goto c
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	aT = m.Env.PyObject_VectorcallDict(m, s, S, int32(-2147483646), int32(0))
	a = m.M
	h = aT
	goto M
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aQ&8 == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	U = aR
	goto L
N:
	aX = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	c = aX
	goto O
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		o = n
		p = al
		goto l
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	o = n
	p = an
	goto l
Q:
	ae = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ae == 0 {
		k = e
		goto d
	}
	t = ae
	goto q
}
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, E, aE, u, v, F, w, G, x, aF, aG, H, aH, I, aI int32
	var J, y, aJ, j, aK, aL, aM, k, K, L, l, N, z, A, O, aN int32
	var P, aO, Q, d, aP, R, aQ, aR, n, f, aS, S, T, U, aT, aU int32
	var aV, o, V, W, X, aW, Y, aX, Z, aY, g, e, aZ, a0, a1, aa int32
	var ab, ac, p, B, a2, a3, a4, ad, ae, a5, a6, c, af, ag, ah, ai int32
	var aj, a7, a8, q, ak, C, al, am, an, ao, ap, aq, ar, as, at, D int32
	var au, av, aw, r, h, ax, ay, s, az, aA, t, aB, aC, i int32
	var a9 int64
	_, _, _ = aM, aS, aV
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 78734
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	S = f + 4913
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto x
	}
	T = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto z
	}
	U = f + 21592
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, f+102398, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn5790(m, X+76644, 694, X+1713)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
l:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		i = h
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		i = h
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto b
n:
	aw = m.G1
	Fn5790(m, aw+76644, av, aw+1713)
	a = m.M
	r = au
	h = 0
	goto l
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	aZ = m.G1
	a0 = m.G6
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.Env.PyErr_SetString(m, a1, aZ+42410)
	a = m.M
	D = 697
o:
	au = g
	av = D
	goto n
C:
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		g = n
		goto c
	}
	aX = m.G5
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	if Z != 0 {
		g = n
		goto c
	}
	aY = m.G5
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	g = n
	goto c
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
D:
	aQ = m.G5
	if d != aQ {
		g = d
		goto c
	}
	aR = m.G5
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto C
	}
	au = aR
	av = 696
	goto n
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto p
	case 1:
		goto E
	default:
		goto u
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	x = 0
	aF = m.G1
	aG = Fn5908(m, l3, l1+l2<<2, b+64, x, b+56, l2, u, aF+78734, x)
	a = m.M
	if aG < x {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H != 0 {
		y = H
		goto F
	}
	aH = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < I {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = I + 1
G:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	y = J
F:
	if l2 != 0 {
		d = y
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ != 0 {
		d = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, j+102398, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	goto j
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if z != 0 {
		d = z
		goto d
	}
	aN = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < P {
		goto K
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = P + 1
K:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	d = Q
	goto d
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	z = l
	goto p
v:
	S = f + 5666
	goto w
x:
	T = 1
	goto y
z:
	U = f + 102944
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[168])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[169])))
	if B != a2 {
		goto N
	}
	ad = 24
O:
	ae = *(*int32)(unsafe.Add(a, uint32(p+ad)))
	if ae == 0 {
		goto q
	}
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, ab, -2147483646, 0)
	a = m.M
	c = a5
P:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ah = 697
	if c == 0 {
		D = ah
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto h
	}
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		am = C
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto h
	}
	am = al
R:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if q == 0 {
		D = ah
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		at = aq
		goto S
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	at = as
S:
	r = g
	h = at
	goto l
q:
	a6 = m.Env.PyObject_VectorcallDict(m, p, ab, int32(-2147483646), int32(0))
	a = m.M
	c = a6
	goto P
N:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if a3&8 == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ad = a4
	goto O
}
func Fn6687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, H, aA, o, I, y, J, z, K, aB, aC, A, L, B, N int32
	var p, aD, aE, aF, aG, aH, O, C, D, P, aI, Q, R, E, g, h int32
	var aJ, aK, aL, aM, S, aN, T, e, aO, aP, aQ, U, V, aR, aS, d int32
	var W, X, i, aT, aU, aV, Y, Z, aa, aW, q, F, ab, c, G, aX int32
	var aY, r, ac, aZ, a0, a1, a2, j, ad, ae, a3, a4, a5, af, ag, ah int32
	var ai, aj, ak, al, s, am, an, ao, f, ap, k, t, aq, ar, u, as int32
	var at, l, v, a6, a7, a8, w, au, av, x, aw, ax, ay, n int32
	var a9 int64
	_, _ = aF, a8
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 40125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, p+102398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ay = m.G1
	Fn6563(m, ay+40084, 174, ay+1239)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 40125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+102398, b+32)
	a = m.M
	goto c
w:
	l = g + 2
	goto b
x:
	l = g + 3
	goto b
f:
	aN = m.G1
	T = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[177])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = m.Env.PyObject_SetItem(m, e, aO, aP)
	a = m.M
	if T <= aQ {
		goto y
	}
	f = 176
a:
	ap = m.G1
	Fn6563(m, ap+40084, f, ap+1239)
	a = m.M
	k = T
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		n = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = k
	goto e
m:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
A:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		l = C
		goto b
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto A
	}
	E = Q
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		l = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto C
	}
	l = g + 1
	goto b
t:
	aG = m.G1
	aH = Fn6663(m, l3, I, b+56, b+72, l2, o, aG+40125)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aB = m.G1
	aC = Fn6663(m, l3, I, b+56, b+72, l2, o, aB+40125)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
C:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto x
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto B
	}
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	i = 177
	if d == 0 {
		f = i
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G12
	if aT != aU {
		goto o
	}
	aV = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if aV == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto I
	}
	c = d
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[180])))
	if aX <= G {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+G<<2))) = r
L:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[181])))
	j = m.Env.PyUnicode_Join(m, a2, c)
	a = m.M
	if j == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[178])))
	a5 = m.Env.PyObject_SetItem(m, e, a4, j)
	a = m.M
	if 0 <= a5 {
		goto M
	}
	s = j
N:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		f = i
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		f = i
		goto a
	}
	ao = s
O:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	f = i
	goto a
r:
	if 1073741823 < F {
		c = q
		goto i
	}
	ab = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		c = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = q
	goto i
o:
	aa = m.Env.PySequence_List(m, d)
	a = m.M
	if aa != 0 {
		goto P
	}
	s = d
	goto N
I:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	q = d
	F = Z
	goto r
P:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	q = aa
	F = aW
	goto r
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		f = i
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		f = i
		goto a
	}
	ao = c
	goto O
J:
	a0 = m.Env.PyList_Append(m, c, r)
	a = m.M
	if a0 < 0 {
		goto p
	}
	goto L
M:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		k = ah
		goto l
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	k = aj
	goto l
}
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 37188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+102398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aC = m.G1
	Fn6862(m, aC+37136, 65, aC+1412)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 37188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+102398, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[184])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[185])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[185]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+921204+aa<<2)+600))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	p = Fn6975(m, aV, aU+3720, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn6963(m, l3, N, b+64, b+80, l2, l, aK+37188)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn6963(m, l3, N, b+64, b+80, l2, l, aF+37188)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn6862(m, ak+37136, 65, ak+1412)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn6984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 37048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+102398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aC = m.G1
	Fn6862(m, aC+36996, 71, aC+1412)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 37048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+102398, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[193])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[194])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[194]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+921204+aa<<2)+636))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	p = Fn6975(m, aV, aU+3721, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn6963(m, l3, N, b+64, b+80, l2, l, aK+37048)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn6963(m, l3, N, b+64, b+80, l2, l, aF+37048)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn6862(m, ak+36996, 71, ak+1412)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, n, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, o, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, p, I, J, K, Z, aR, aa int32
	var ab, c, aS, aT, ac, ad, ae, af, d, ag, ah, ai, aU, i, aV, aW int32
	var aX, aY, aZ, q, aj, ak, j, al, am, an, ao, ap, aq, e, r, ar int32
	var as, s, at, au, t, av, aw, k, u, a0, a1, a2, v, ax, ay, w int32
	var az, aA, x, aB, aC, aD, l int32
	var a3, a4, h int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+102398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aD = m.G1
	Fn8462(m, aD+53378, 115, aD+1802)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21592
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+102398, b+32)
	a = m.M
	goto b
u:
	k = g + 2
	goto a
v:
	k = g + 3
	goto a
w:
	k = l2 + F
	goto a
e:
	Y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[200])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != 52 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[201]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+934052+ab<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aS = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	q = Fn8583(m, aV, aU+4694, aW, d, aX, aY, aZ)
	a = m.M
	if q == 0 {
		j = d
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		e = q
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		ap = d
		aq = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		l = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		l = e
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		k = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	k = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn8569(m, l3, O, b+64, b+80, l2, n, aK+53412)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn8569(m, l3, O, b+64, b+80, l2, n, aF+53412)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto f
i:
	al = m.G1
	Fn8462(m, al+53378, 115, al+1802)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		e = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto f
	}
	ap = j
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ac != 0 {
		d = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
	goto i
}
func Fn8938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aM, b, J, y, z, K, A, L, B, N, aN, aO, O, aP, P int32
	var aQ, Q, C, R, aR, S, aS, T, D, aT, n, aU, aV, aW, o, U int32
	var V, p, W, X, q, Y, E, F, G, Z, aX, aa, aY, ab, H, aZ int32
	var ac, a0, ad, e, f, ae, r, I, af, a1, ag, ah, g, a2, h, a3 int32
	var ai, aj, ak, a4, a5, a6, s, al, am, t, an, ao, ap, a7, aq, ar int32
	var as, at, c, au, av, aw, a8, i, a9, ba, bb, bc, bd, u, ax, ay int32
	var j, az, aA, aB, aC, aD, aE, d, v, aF, aG, w, aH, aI, x, aJ int32
	var aK, k int32
	var be, bf, aL int64
	_, _, _, _ = aW, a2, a3, a6
	l = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == l {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6778
	a3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	ai = h + 4913
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto x
	}
	aj = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto z
	}
	ak = h + 21592
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, h+102398, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ap = m.G1
	Fn8718(m, ap+6747, 106, ap+1043)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		k = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		k = d
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aE
	goto a
j:
	az = m.G1
	Fn8718(m, az+6747, 106, az+1043)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		d = 0
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	aC = 0
	if aB != 0 {
		d = aC
		goto a
	}
	aD = j
	aE = aC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
D:
	a8 = m.G2
	i = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	u = Fn8922(m, a9, a8+4840, ba, c, bb, bc, bd)
	a = m.M
	if u == 0 {
		j = c
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = u
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		aD = c
		aE = u
		goto o
	}
	d = u
	goto a
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	aq = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto p
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
d:
	ae = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[209])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[210])))
	if af < 1 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a1 != 20 {
		goto q
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[210]))) = ah
	g = *(*int32)(unsafe.Add(a, uint32(ag+936436+ah<<2)+1120))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a2 = m.Env.PyObject_Init(m, g, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto p
k:
	switch l2 + -1 {
	case 0:
		E = 0
		F = l
		goto r
	case 1:
		X = l
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn8909(m, l3, l1+l2<<2, b+64, b+80, l2, y, aN+6778)
	a = m.M
	if aO < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O != 0 {
		C = O
		goto F
	}
	aP = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < P {
		goto G
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P + 1
G:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	C = Q
F:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R != 0 {
		D = R
		goto H
	}
	aR = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
I:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	D = T
H:
	if l2 != 0 {
		e = C
		f = D
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		e = C
		f = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 6778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+102398, b+32)
	a = m.M
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		H = E
		goto N
	}
	aX = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aa {
		goto O
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	H = ab
N:
	if F != 0 {
		e = H
		f = F
		goto d
	}
	aZ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ac {
		goto P
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	e = H
	f = ad
	goto d
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	E = q
	F = X
	goto r
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	X = p
	goto s
v:
	ai = h + 5666
	goto w
x:
	aj = 1
	goto y
z:
	ak = h + 102944
	goto A
}
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aM, b, L, A, B, N, C, O, D, P, aN, aO, Q, aP, n int32
	var R, E, S, aQ, T, aR, U, F, aS, o, aT, aU, aV, p, V, W int32
	var q, X, Y, r, Z, G, H, I, aa, aW, s, ab, J, aX, ac, aY int32
	var ad, e, f, ae, t, K, af, aZ, ag, ah, g, a0, h, a1, ai, aj int32
	var ak, a2, a3, a4, u, al, am, v, an, ao, ap, a5, aq, ar, as, at int32
	var c, au, av, aw, a6, i, a7, a8, a9, ba, bb, w, ax, ay, j, az int32
	var aA, aB, aC, aD, aE, d, x, aF, aG, y, aH, aI, z, aJ, aK, k int32
	var bc, bd, aL int64
	_, _, _, _ = aV, a0, a1, a4
	l = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == l {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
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
		goto n
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53166
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	ai = h + 4913
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto x
	}
	aj = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto z
	}
	ak = h + 21592
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+102398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ap = m.G1
	Fn8718(m, ap+52298, 186, ap+1043)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		k = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		k = d
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aE
	goto a
j:
	az = m.G1
	Fn8718(m, az+52298, 186, az+1043)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		d = 0
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	aC = 0
	if aB != 0 {
		d = aC
		goto a
	}
	aD = j
	aE = aC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
D:
	a6 = m.G2
	i = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	w = Fn8922(m, a7, a6+4850, a8, c, a9, ba, bb)
	a = m.M
	if w == 0 {
		j = c
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = w
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		aD = c
		aE = w
		goto o
	}
	d = w
	goto a
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aq = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto p
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
d:
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[219])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[220])))
	if af < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto q
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[220]))) = ah
	g = *(*int32)(unsafe.Add(a, uint32(ag+936436+ah<<2)+1480))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a0 = m.Env.PyObject_Init(m, g, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto p
k:
	switch l2 + -1 {
	case 0:
		G = 0
		H = l
		goto r
	case 1:
		Y = l
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn8909(m, l3, l1+l2<<2, b+64, b+80, l2, A, aN+53166)
	a = m.M
	if aO < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		E = Q
		goto F
	}
	aP = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[218])))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	E = n
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		F = S
		goto H
	}
	aQ = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < T {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = T + 1
I:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	F = U
H:
	if l2 != 0 {
		e = E
		f = F
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		e = E
		f = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, o+102398, b+32)
	a = m.M
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if G != 0 {
		J = G
		goto N
	}
	aW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[218])))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	J = s
N:
	if H != 0 {
		e = J
		f = H
		goto d
	}
	aX = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ac {
		goto P
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	e = J
	f = ad
	goto d
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	G = r
	H = Y
	goto r
E:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	Y = q
	goto s
v:
	ai = h + 5666
	goto w
x:
	aj = 1
	goto y
z:
	ak = h + 102944
	goto A
}
func Fn9485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, v, aG, j, I, w, J, x, K, y, L, z, N, aH, aI int32
	var A, O, B, P, C, Q, D, R, k, aJ, aK, aL, aM, aN, S, T int32
	var E, U, F, aO, V, W, G, d, e, aP, aQ, aR, aS, X, Y, aT int32
	var Z, f, aU, aa, aV, aW, c, ab, ac, aX, aY, l, ad, H, ae, af int32
	var ag, ah, ai, aj, ak, al, am, g, an, ao, n, ap, aq, o, ar, as int32
	var p, at, au, h, q, aZ, a0, a1, r, av, aw, s, ax, ay, t, az int32
	var aA, u, aB, aC, aD, i int32
	var aE, a2, a3 int64
	_, _ = aL, a1
	aF = m.G0
	b = aF - 112
	m.G0 = b
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	v = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, k+102398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aD = m.G1
	Fn9284(m, aD+73092, 818, aD+2460)
	a = m.M
	i = 0
d:
	m.G0 = b + 112
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+102398, b+32)
	a = m.M
	goto b
x:
	h = e + 2
	goto a
y:
	h = e + 3
	goto a
e:
	aT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[227])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aa == 0 {
		goto z
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	c = aV
A:
	if c == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
B:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	H = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		af = H
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
C:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		g = aj
		goto r
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	g = al
r:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		i = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		i = g
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = g
	goto d
t:
	S = 0
	T = (S - l2) & 3
	if T == S {
		G = l2
		goto D
	}
	E = b + 96 + l2<<2
	U = T
	F = l2
E:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if aO == 0 {
		h = F
		goto a
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		E = E + 4
		U = W
		F = V
		goto E
	}
	G = V
D:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + G<<2
	e = G
F:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 0 {
		h = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aQ != 0 {
		goto G
	}
	h = e + 1
	goto a
u:
	aM = m.G1
	aN = Fn9409(m, l3, I, b+64, b+96, l2, j, aM+73147)
	a = m.M
	if aN < 0 {
		goto b
	}
	goto t
l:
	if l2 != 4 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aH = m.G1
	aI = Fn9409(m, l3, I, b+64, b+96, l2, j, aH+73147)
	a = m.M
	if aI < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto m
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto n
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto o
G:
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aR == 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aS == 0 {
		goto y
	}
	X = 4
	Y = e + X
	if Y != X {
		d = d + 16
		e = Y
		goto F
	}
	goto e
z:
	aW = m.Env.PyObject_GetAttr(m, f, Z)
	a = m.M
	c = aW
	goto A
p:
	am = m.G1
	Fn9284(m, am+73092, 819, am+2460)
	a = m.M
	g = 0
	goto r
}
func Fn9515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aI, b, y, z, A, P, B, Q, C, R, D, S, E, T, aJ int32
	var aK, U, aL, V, aM, W, e, X, aN, Y, aO, Z, f, aP, F, aQ int32
	var G, aR, j, aa, ab, k, ac, H, I, J, ad, K, ae, L, af, aS int32
	var ag, aT, ah, N, aU, ai, aV, aj, g, aW, ak, al, aX, aY, aZ, c int32
	var d, a0, a1, l, n, am, an, o, ao, ap, p, aq, ar, q, as, at int32
	var r, au, av, O, s, a2, a3, a4, t, aw, ax, u, ay, az, v, aA int32
	var aB, w, aC, aD, x, aE, aF, aG, h int32
	var aH, a5, a6, a7 int64
	_, _, _ = aW, aZ, a4
	i = 0
	aI = m.G0
	b = aI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	y = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == i {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
		goto s
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67009
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21592
	aW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ak = g + 4913
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 3 {
		goto z
	}
	al = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, g+102398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	aG = m.G1
	Fn9284(m, aG+66953, 975, aG+2460)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+102398, b+32)
	a = m.M
	goto d
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = Fn9516(m, l0, a0, a1, d, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = l
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		h = l
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		h = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = l
	goto c
n:
	switch l2 + -3 {
	case 0:
		H = i
		I = 0
		goto t
	case 1:
		ab = i
		goto u
	case 2:
		goto B
	default:
		goto w
	}
o:
	aJ = m.G1
	aK = Fn9409(m, l3, l1+l2<<2, b+64, b+96, l2, z, aJ+67009)
	a = m.M
	if aK < 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		e = U
		goto C
	}
	aL = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < V {
		goto D
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = V + 1
D:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	e = W
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X != 0 {
		f = X
		goto E
	}
	aN = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Y {
		goto F
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y + 1
F:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	f = Z
E:
	if 2 < uint32(l2) {
		c = f
		d = e
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aP != 0 {
		goto G
	}
	O = l2
	goto i
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto o
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto r
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto s
G:
	F = l2 + 1
	if F == 3 {
		c = f
		d = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aQ == 0 {
		O = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		c = f
		d = e
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if aR == 0 {
		O = G
		goto i
	}
	c = f
	d = e
	goto a
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if I != 0 {
		N = I
		goto P
	}
	aS = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ag {
		goto Q
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ag + 1
Q:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
P:
	if H != 0 {
		c = H
		d = N
		goto a
	}
	aU = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ai {
		goto R
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = ai + 1
R:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	c = aj
	d = N
	goto a
u:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	H = ab
	I = k
	goto t
B:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	ab = j
	goto u
x:
	ak = g + 5666
	goto y
z:
	al = 3
	goto A
}
func Fn9944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, as, b, at, v, w, B, x, au, av, k, q, aw, ax, ay, r int32
	var C, d, az, aA, aB, D, aC, E, aD, s, aE, aF, aG, F, G, aH int32
	var e, o, aI, aJ, aK, aL, H, I, J, K, aM, aN, aO, aP, aQ, L int32
	var aR, N, aS, aT, g, l, O, P, aU, aV, c, Q, y, R, S, T int32
	var aW, aX, aY, aZ, U, V, n, W, a0, X, a1, Y, a2, a3, h, Z int32
	var aa, a4, a5, i, ab, z, ac, ad, ae, a6, a7, a8, a9, af, ag, ah int32
	var ai, ba, bb, p, aj, ak, al, t, am, an, f, ao, j, ap, aq, ar int32
	var u int32
	var bc int64
	_, _ = ay, aG
	A = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	at = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == A {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 47708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+102398, b)
	a = m.M
c:
	ar = m.G1
	Fn9710(m, ar+47691, 1314, ar+2355)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		u = j
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		u = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = j
	goto e
a:
	ao = m.G1
	Fn9710(m, ao+47691, f, ao+2355)
	a = m.M
	j = 0
	goto b
j:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		f = l
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = l
	goto a
u:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		f = o
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = o
	goto a
k:
	aQ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[234])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if N == 0 {
		goto v
	}
	aS = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	g = aS
w:
	l = 1323
	if g == 0 {
		f = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto f
	}
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		S = y
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto f
	}
	S = R
y:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if c == 0 {
		f = l
		goto a
	}
	aW = m.G23
	if c == aW {
		goto l
	}
	aX = m.G24
	if c == aX {
		goto l
	}
	aY = m.G5
	if c != aY {
		goto z
	}
l:
	aZ = m.G23
	V = base.B2i32(c == aZ)
A:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == 0 {
		goto B
	}
	if 1073741823 < n {
		goto m
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[236])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto C
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	h = a2
D:
	if h == 0 {
		f = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
E:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	z = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		ad = z
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac
F:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		f = l
		goto a
	}
	a6 = m.G23
	if i == a6 {
		goto n
	}
	a7 = m.G24
	if i == a7 {
		goto n
	}
	a8 = m.G5
	if i != a8 {
		goto G
	}
n:
	a9 = m.G23
	ag = base.B2i32(i == a9)
H:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ba = m.G23
	bb = m.G24
	if ag != 0 {
		goto I
	}
	p = ba
J:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	j = p
	goto b
p:
	o = 1322
	if e == 0 {
		f = o
		goto a
	}
	aI = m.G23
	if e == aI {
		goto q
	}
	aJ = m.G24
	if e == aJ {
		goto q
	}
	aK = m.G5
	if e != aK {
		goto K
	}
q:
	aL = m.G23
	I = base.B2i32(e == aL)
L:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto r
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if I != 0 {
		goto k
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[238])))
	aO = m.G44
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Fn9836(m, aP, aN)
	a = m.M
	f = o
	goto a
M:
	aH = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = aH
	goto p
N:
	if k == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
d:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[233])))
	if aA == 0 {
		goto k
	}
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[239])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto M
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = aD
	goto p
h:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		d = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
	d = r
	goto d
i:
	x = 0
	au = m.G1
	av = Fn9802(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, au+47708, x)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < x {
		goto N
	}
	if l2 != 0 {
		d = k
		goto d
	}
	if k != 0 {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+102398, b+32)
	a = m.M
	goto c
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
K:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		goto u
	}
	I = H
	goto L
v:
	aT = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	g = aT
	goto w
z:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if U < 0 {
		t = c
		goto j
	}
	V = U
	goto A
G:
	af = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if af < 0 {
		t = i
		goto j
	}
	ag = af
	goto H
B:
	if 1073741823 < n {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		j = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	goto b
C:
	a3 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	h = a3
	goto D
I:
	p = bb
	goto J
}
func Fn9959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, J, aF, q, K, y, L, z, N, A, aG, aH, B, O, C int32
	var P, r, aI, aJ, aK, D, aL, aM, Q, E, F, R, aN, S, T, G int32
	var h, i, aO, aP, aQ, aR, U, aS, V, j, c, aT, W, aU, aV, X int32
	var H, aW, Y, aX, Z, aY, aZ, e, a0, aa, a1, ab, a2, a3, ac, ad int32
	var ae, af, a4, I, a5, k, ag, ah, a6, a7, a8, ai, d, a9, aj, ba int32
	var ak, bb, bc, al, am, an, ao, ap, aq, s, t, ar, as, f, at, au int32
	var l, n, av, aw, g, u, ax, ay, o, v, bd, be, bf, w, az, aA int32
	var x, aB, aC, aD, p int32
	var bg int64
	_, _ = aK, bf
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+102398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aD = m.G1
	Fn9710(m, aD+76027, 1551, aD+2355)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+102398, b+32)
	a = m.M
	goto c
t:
	o = h + 2
	goto b
u:
	o = h + 3
	goto b
f:
	aS = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[242])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if W == 0 {
		goto v
	}
	aU = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, j)
	a = m.M
	X = aU
w:
	H = 0
	if H <= X {
		goto x
	}
	f = 1552
a:
	at = m.G1
	Fn9710(m, at+76027, f, at+2355)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		g = H
		goto h
	}
	l = au
	n = H
k:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		g = n
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		g = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		p = g
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		p = g
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = g
	goto e
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto y
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
z:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if aN == 0 {
		o = E
		goto b
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto z
	}
	G = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
A:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		o = h
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto B
	}
	o = h + 1
	goto b
q:
	D = 0
	aL = m.G1
	aM = Fn9802(m, l3, K, b+56, D, b+72, l2, q, aL+78734, D)
	a = m.M
	if aM < D {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aG = m.G1
	aH = Fn9802(m, l3, K, b+56, A, b+72, l2, q, aG+78734, A)
	a = m.M
	if aH < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto u
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto A
	}
	goto f
v:
	aV = m.Env.PyObject_SetAttr(m, c, V, j)
	a = m.M
	X = aV
	goto w
x:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[243])))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto G
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	e = aY
H:
	if e != 0 {
		goto I
	}
	f = 1553
	goto a
G:
	aZ = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	e = aZ
	goto H
I:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[244])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if ab == 0 {
		goto J
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, e)
	a = m.M
	ac = a2
K:
	if 0 <= ac {
		goto L
	}
	s = e
	t = 1553
M:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		f = t
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = t
	goto a
J:
	a3 = m.Env.PyObject_SetAttr(m, c, aa, e)
	a = m.M
	ac = a3
	goto K
L:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	af = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[245])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[246])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	d = k
n:
	a9 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[247])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+76))
	if ak == 0 {
		goto O
	}
	bb = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, d, aj, c)
	a = m.M
	al = bb
P:
	if 0 <= al {
		goto Q
	}
	s = d
	t = 1560
	goto M
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto o
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ah, a7)
	a = m.M
	if a8 != 0 {
		goto R
	}
	f = 1560
	goto a
o:
	ai = Fn9729(m, I)
	a = m.M
	if ai != 0 {
		d = ai
		goto n
	}
	f = 1560
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
O:
	bc = m.Env.PyObject_SetAttr(m, d, aj, c)
	a = m.M
	al = bc
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = c
		n = ao
		goto k
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = c
	n = aq
	goto k
}
func Fn10295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, s, S, l, T, g, t, U, u, v, V, W, X, n, Y int32
	var h, o, w, x, y, z, A, B, Z, p, aa, i, C, D, ab, ac int32
	var ad, E, b, ae, af, q, r, F, G, H, I, j, f, J, K, c int32
	var L, N, O, P, k, Q, d int32
	R = m.G0
	e = R - 16
	m.G0 = e
	s = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, S, l, T)
	a = m.M
	if g == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t < 1073741824 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == g {
		goto c
	}
e:
	B = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[248])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[250])))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, Z, p, aa)
	a = m.M
	if i == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		b = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	b = i
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = m.G28
	if ae == af {
		goto n
	}
	j = b
	f = 0
	J = e + 12
	K = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	c = Fn10238(m, j, J, K)
	a = m.M
	if f == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
a:
	m.G0 = e + 16
	return d
b:
	Q = m.G1
	Fn10242(m, Q+54668, 505, Q+1074)
	a = m.M
	d = 0
	goto a
c:
	y = m.G24
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		d = y
		goto a
	}
	A = m.G24
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	d = A
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < o {
		goto i
	}
	x = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	if w != h {
		goto e
	}
	goto c
k:
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		goto p
	}
	V = m.G17
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_GivenExceptionMatches(m, v, W)
	a = m.M
	if X == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p:
	n = Fn10244(m, l)
	a = m.M
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	h = n
	o = Y
	goto h
l:
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	h = g
	o = u
	goto h
i:
	if w != h {
		goto e
	}
	goto c
m:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto q
	}
	ab = m.G17
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_GivenExceptionMatches(m, D, ac)
	a = m.M
	if ad == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	E = Fn10244(m, p)
	a = m.M
	if E == 0 {
		goto b
	}
	b = E
	goto f
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
r:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	j = q
	f = r
	J = e + 8
	K = 2
	goto o
}
func Fn10575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aH, b, P, l, Q, y, R, z, S, A, T, B, aI, aJ, C int32
	var U, D, V, E, W, n, aK, aL, aM, F, aN, aO, X, Y, G, H int32
	var aP, I, J, f, g, aQ, aR, aS, aT, Z, aa, o, K, L, N, ab int32
	var aU, ac, ad, c, aV, aW, ae, af, ag, ah, d, ai, aj, ak, aX, p int32
	var aY, aZ, al, a0, q, am, an, i, ao, ap, aq, ar, as, at, e, r int32
	var au, av, s, aw, ax, t, ay, az, j, u, a1, a2, a3, v, aA, aB int32
	var w, aC, aD, x, aE, aF, aG, k int32
	var a4, a5, h int64
	_, _, _ = aM, aV, a3
	O = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == O {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12365
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+102398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aG = m.G1
	Fn10340(m, aG+12352, 826, aG+2409)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 12365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21592
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+102398, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[253])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[254])))
	if ab < 1 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aU != 48 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[254]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+952324+ad<<2)+3120))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aV = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aX = m.G2
	p = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[256])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[258])))
	q = Fn10479(m, aY, aX+5752, aZ, d, al, al, a0)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		e = q
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an == 0 {
		as = d
		at = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		k = e
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if aP == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		j = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aN = m.G1
	aO = Fn10470(m, l3, Q, b+64, F, b+80, l2, l, aN+12365, F)
	a = m.M
	if aO < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aI = m.G1
	aJ = Fn10470(m, l3, Q, b+64, B, b+80, l2, l, aI+12365, B)
	a = m.M
	if aJ < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	e = at
	goto f
i:
	ao = m.G1
	Fn10340(m, ao+12352, 826, ao+2409)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		e = 0
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	ar = 0
	if aq != 0 {
		e = ar
		goto f
	}
	as = i
	at = ar
	goto p
o:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ae = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn11589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, J, ax, p, K, y, L, z, N, ay, az, A, O, B, P int32
	var q, aA, aB, aC, aD, aE, Q, C, D, R, aF, S, T, E, f, g int32
	var aG, aH, aI, aJ, U, aK, V, r, F, aL, W, aM, aN, c, X, Y int32
	var aO, aP, Z, h, aa, G, ab, ac, ad, aQ, aR, H, aS, ae, aT, aU int32
	var aV, aW, i, aX, aY, aZ, j, af, ag, a0, s, I, ah, a1, ai, a2 int32
	var a3, d, e, aj, ak, k, l, al, am, t, an, ao, u, ap, aq, n int32
	var v, a4, a5, a6, w, ar, as, x, at, au, av, o int32
	var a7 int64
	_, _ = aC, a6
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 35827
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+102398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	av = m.G1
	Fn11252(m, av+35811, 1676, av+2891)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 35827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+102398, b+32)
	a = m.M
	goto c
s:
	n = f + 2
	goto b
t:
	n = f + 3
	goto b
f:
	aK = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[261])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if W == 0 {
		goto u
	}
	aM = m.T0[W].(func(*base.Module, int32, int32) int32)(m, F, V)
	a = m.M
	c = aM
v:
	X = 1678
	if c != 0 {
		goto w
	}
	d = 0
	e = X
a:
	aj = m.G1
	Fn11252(m, aj+35811, e, aj+2891)
	a = m.M
	k = 0
	l = d
x:
	if l == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = k
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		o = k
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = k
	goto e
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto y
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
z:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto z
	}
	E = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG == 0 {
		n = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH != 0 {
		goto B
	}
	n = f + 1
	goto b
p:
	aD = m.G1
	aE = Fn11405(m, l3, K, b+56, b+72, l2, p, aD+35827)
	a = m.M
	if aE < 0 {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	ay = m.G1
	az = Fn11405(m, l3, K, b+56, b+72, l2, p, ay+35827)
	a = m.M
	if az < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
B:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aJ == 0 {
		goto t
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto A
	}
	goto f
u:
	aN = m.Env.PyObject_GetAttr(m, F, V)
	a = m.M
	c = aN
	goto v
G:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
H:
	k = h
	l = h
	goto x
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = 0
	h = m.Env.PyObject_VectorcallMethod(m, aP, b+56, int32(-2147483646), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto j
	}
	G = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ac = G
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		d = Z
		e = X
		goto a
	}
	aQ = m.G5
	if h != aQ {
		goto G
	}
	aR = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[263])))
	aS = m.G5
	if H == aS {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	aU = m.G11
	if ae == aU {
		goto n
	}
	if aT&268435456 == 0 {
		goto n
	}
K:
	aV = m.Env.PyNumber_Remainder(m, H, r)
	a = m.M
	i = aV
L:
	aX = m.G5
	if i != 0 {
		goto M
	}
	d = aX
	e = 1681
	goto a
n:
	aW = m.Env.PyUnicode_Format(m, H, r)
	a = m.M
	i = aW
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aY = m.G31
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = Fn11261(m, aZ, b+60, -2147483647)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = m.G5
	s = 1680
	if j == 0 {
		d = a0
		e = s
		goto a
	}
	I = 0
	Fn11302(m, j, I, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = m.G5
	if 1073741823 < ah {
		d = a1
		e = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	a2 = m.G5
	if ai != 0 {
		d = a2
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a3 = m.G5
	d = a3
	e = s
	goto a
}
func Fn11594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, aL, b, C, D, E, O, F, P, G, Q, H, R, aM, aN, S int32
	var aO, f, T, g, U, aP, V, aQ, W, h, X, aR, Y, aS, Z, i int32
	var aT, I, aU, j, aa, ab, k, ac, J, K, L, ad, N, ae, aV, l int32
	var af, ag, aW, ah, aX, ai, aj, aY, ak, aZ, al, c, a0, am, an, a1 int32
	var a2, a3, n, o, p, a4, a5, q, r, ao, ap, s, aq, ar, t, as int32
	var at, u, au, av, v, aw, ax, ay, w, a6, a7, a8, x, az, aA, y int32
	var aB, aC, z, aD, aE, A, aF, aG, B, aH, aI, aJ, d int32
	var aK, a9, ba, bb int64
	_, _, _ = a0, a3, a8
	e = 0
	aL = m.G0
	b = aL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	C = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == e {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto m
	}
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 40648
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21592
	a0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	am = c + 4913
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 2 {
		goto y
	}
	an = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, c+102398, b)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aJ = m.G1
	Fn11252(m, aJ+40632, 1718, aJ+2891)
	a = m.M
	d = 0
b:
	m.G0 = b + 128
	return d
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 40648
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21592
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+102398, b+32)
	a = m.M
	goto d
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = Fn11595(m, a4, a5, p, o, n)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		d = q
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		d = q
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		d = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = q
	goto b
m:
	switch l2 + -2 {
	case 0:
		J = e
		K = 0
		goto s
	case 1:
		ab = e
		goto t
	case 2:
		goto A
	default:
		goto v
	}
n:
	aM = m.G1
	aN = Fn11405(m, l3, l1+l2<<2, b+64, b+96, l2, D, aM+40648)
	a = m.M
	if aN < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		g = S
		goto B
	}
	aO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[267])))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	g = f
B:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		h = U
		goto D
	}
	aP = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < V {
		goto E
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = V + 1
E:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	h = W
D:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X != 0 {
		i = X
		goto F
	}
	aR = m.G24
	Y = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Y {
		goto G
	}
	aS = m.G24
	*(*int32)(unsafe.Add(a, uint32(aS))) = Y + 1
G:
	Z = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	i = Z
F:
	if 1 < uint32(l2) {
		n = i
		o = h
		p = g
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT == 0 {
		ay = l2
		goto r
	}
	I = l2 + 1
	if I == 2 {
		n = i
		o = h
		p = g
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if aU == 0 {
		ay = I
		goto r
	}
	n = i
	o = h
	p = g
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto p
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	if K != 0 {
		ag = K
		goto N
	}
	aV = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[267])))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	ag = l
N:
	if J != 0 {
		aj = J
		goto P
	}
	aW = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ah {
		goto Q
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah + 1
Q:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	aj = ai
P:
	aY = m.G24
	ak = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ak {
		goto R
	}
	aZ = m.G24
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak + 1
R:
	al = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	n = al
	o = aj
	p = ag
	goto c
t:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	J = ab
	K = k
	goto s
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	ab = j
	goto t
w:
	am = c + 5666
	goto x
y:
	an = 2
	goto z
}
func Fn11739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, aC, v, w, G, x, aD, aE, f, q, aF, aG, aH, r int32
	var H, y, I, aI, z, aJ, i, J, s, aK, aL, aM, K, L, N, aN int32
	var aO, aP, O, d, aQ, P, aR, Q, aS, aT, c, t, R, S, aU, A int32
	var aV, j, T, U, aW, aX, aY, V, e, aZ, a0, B, C, W, X, Y int32
	var Z, g, k, aa, ab, l, ac, ad, ae, af, a1, a2, D, E, ag, ah int32
	var ai, aj, h, n, ak, al, a3, a4, a5, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, o, u, ay, az, aA, p int32
	var a6 int64
	_, _ = aH, aM
	F = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aC = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == F {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 12721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+102398, b)
	a = m.M
b:
	aA = m.G1
	Fn11657(m, aA+12707, 26, aA+2701)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = o
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		p = o
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto c
a:
	ax = m.G1
	Fn11657(m, ax+12707, 42, ax+2701)
	a = m.M
	o = 0
	goto k
d:
	aQ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[271])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if Q == 0 {
		goto v
	}
	aS = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	c = aS
w:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto x
	}
	if 1073741823 < t {
		goto l
	}
	R = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	S = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[269])))
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[272])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aU, A, aV)
	a = m.M
	if j == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = m.G28
	if aZ == a0 {
		goto z
	}
	g = 0
	k = e
	aa = b + 68
	ab = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	l = Fn11651(m, k, aa, ab)
	a = m.M
	if g == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G28
	if a1 == a2 {
		goto B
	}
	h = 0
	n = c
	ak = b + 64 | 4
	al = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	am = Fn11651(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if am == 0 {
		goto a
	}
	o = am
	goto k
D:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto E
	}
	aN = m.G17
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, N, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	O = Fn11664(m, z)
	a = m.M
	if O == 0 {
		goto a
	}
	d = O
	goto d
F:
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	I = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[269])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[270])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aI, z, aJ)
	a = m.M
	if i == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	d = i
	goto d
i:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	y = r
	goto h
j:
	x = 0
	aD = m.G1
	aE = Fn11740(m, l3, l1+l2<<2, b+64, x, b+60, l2, v, aD+12721, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE < x {
		goto F
	}
	if l2 != 0 {
		y = f
		goto h
	}
	if f != 0 {
		y = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+102398, b+32)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto j
v:
	aT = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	c = aT
	goto w
q:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	aw = c
	goto q
x:
	if 1073741823 < t {
		goto a
	}
	at = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		aw = d
		goto q
	}
	goto a
y:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aW = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn11664(m, A)
	a = m.M
	if V == 0 {
		goto f
	}
	e = V
	goto m
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
K:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	g = C
	k = B
	aa = b + 64
	ab = 2
	goto A
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
M:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	h = E
	n = D
	ak = b + 64
	al = 4
	goto C
}
func Fn11754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, d, y, z, f, A, B, aG, v, w, C, D, E, aH int32
	var aI, g, F, G, H, I, J, K, L, N, O, P, q, Q, r, aJ int32
	var aK, aL, n, j, aM, aN, aO, R, S, T, s, x, aP, aQ, aR, U int32
	var V, aS, aT, h, W, X, aU, Y, aV, Z, aW, aX, c, aa, ab, e int32
	var aY, ac, aZ, a0, ad, a1, a2, a3, a4, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, aq, ar, as, a5, o, p, at, au, av int32
	var aw, ax, ay, az, u, a6, a7, a8, aA, aB, aC, aD, aE, l int32
	var a9 int64
	_, _ = aL, a8
	i = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		l = i
		goto b
	}
	y = 1
	if y < l2 {
		goto v
	}
	z = y
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		az = i
		goto g
	}
	l = i
b:
	m.G0 = b + 80
	return l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aE = m.G1
	Fn11657(m, aE+76604, 89, aE+2701)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 102944
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+102398, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
y:
	D = 1
	if l2 < D {
		goto A
	}
	E = D
B:
	aH = m.G1
	aI = Fn11740(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+78734, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if 0 < l2 {
		n = g
		goto e
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto D
	}
	G = l2
	H = F
E:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto E
	}
	K = I
D:
	if uint32(l2+6) < 7 {
		n = g
		goto e
	}
	L = K + -1
F:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto F
	}
	n = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto G
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+42410)
	a = m.M
c:
	as = m.G1
	Fn11657(m, as+76604, 91, as+2701)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = a5
	p = 0
l:
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		l = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		l = p
		goto b
	}
	az = p
	goto g
v:
	z = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	n = q
	goto e
A:
	E = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+102398, b)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[275])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[276])))
	if x != aP {
		goto K
	}
	U = 24
L:
	V = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if V == 0 {
		goto n
	}
	aS = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, S, -2147483646, 0)
	a = m.M
	h = aS
M:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if h == 0 {
		goto c
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[277])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto N
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	c = aW
O:
	if c == 0 {
		k = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ac == 0 {
		goto Q
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+10679)
	a = m.M
	if a0 != 0 {
		k = e
		goto d
	}
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		t = ad
		goto q
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		k = e
		goto d
	}
	a2 = m.G1
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+42561)
	a = m.M
	k = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if c == 0 {
		goto c
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	aT = m.Env.PyObject_VectorcallDict(m, s, S, int32(-2147483646), int32(0))
	a = m.M
	h = aT
	goto M
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aQ&8 == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	U = aR
	goto L
N:
	aX = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	c = aX
	goto O
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		o = n
		p = al
		goto l
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	o = n
	p = an
	goto l
Q:
	ae = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ae == 0 {
		k = e
		goto d
	}
	t = ae
	goto q
}
