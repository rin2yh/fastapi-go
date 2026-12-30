//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p107"
	"math"
	"unsafe"
)

func Fn549(m *base.Module) int32 {
	a := m.M
	var T, b, w, c, s, U, V, W, X, Y, x, o, Z, aa, ab, ac int32
	var ad, ae, y, p, af, ag, ah, ai, aj, ak, z, q, al, am, an, ao int32
	var ap, aq, A, f, ar, as, at, au, av, aw, ax, ay, az, B, g, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, C, r, aJ, aK, aL, aM, aN, aO int32
	var D, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, E, k int32
	var a1, a2, a3, a4, a5, a6, a7, a8, F, h, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, G, i, bi, bj, bk, bl, bm, bn, bo, bp, bq, H, d int32
	var br, bs, bt, bu, bv, bw, bx, by, I, bz, bA, bB, bC, J, l, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, K, n, bL, bM, bN, bO, bP, bQ, bR int32
	var L, j, bS, bT, bU, bV, bW, bX, bY, bZ, b0, N, O, P, u, Q int32
	var v, R, S, t int32
	T = m.G0
	b = T - 112
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	s = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	x = Fn562(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	y = Fn562(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	z = Fn562(m, b+52, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	A = Fn562(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	B = Fn562(m, b+44, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	C = Fn562(m, b+40, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	D = Fn562(m, b+36, b+64, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	E = Fn562(m, b+32, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	F = Fn562(m, b+28, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	G = Fn562(m, b+24, b+64, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	H = Fn562(m, b+20, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	J = Fn562(m, b+16, b+64, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	K = Fn562(m, b+12, b+64, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	L = Fn562(m, b+8, b+64, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))) = L
	if L == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	N = Fn562(m, b+4, b+64, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91]))) = N
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		t = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	u = 0
	if P == u {
		S = u
		goto c
	}
	t = u
b:
	m.G0 = b + 112
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = S
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		t = w
		goto b
	}
	v = -1
	R = Q + v
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		t = v
		goto b
	}
	S = v
	goto c
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aU, b, aV, B, C, O, D, aW, aX, f, v, aY, aZ, a0, w int32
	var P, j, Q, a1, E, a2, q, R, x, a3, a4, a5, S, T, U, a6 int32
	var a7, a8, V, c, W, a9, F, ba, r, X, Y, bb, bc, bd, Z, d int32
	var be, bf, G, H, aa, ab, ac, ad, s, ae, k, af, ag, g, ah, ai int32
	var aj, ak, I, bg, al, bh, am, bi, bj, e, bk, an, bl, ao, bm, bn int32
	var l, ap, aq, bo, bp, J, K, ar, as, at, au, n, t, av, aw, ax int32
	var h, ay, az, aA, aB, aC, aD, aE, aF, L, y, z, aG, aH, aI, o int32
	var p, aJ, aK, aL, aM, aN, aO, aP, aQ, i, A, aR, aS, aT, u int32
	var bq int64
	_, _ = a0, a5
	N = 0
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aV = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == N {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 32346
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104795
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+104387, b)
	a = m.M
b:
	aT = m.G1
	Fn702(m, aT+32318, 113, aT+1578)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		u = i
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		u = i
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		u = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = i
	goto c
a:
	aQ = m.G1
	Fn702(m, aQ+32318, 116, aQ+1578)
	a = m.M
	i = 0
	goto d
e:
	W = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a9, F, ba)
	a = m.M
	if r == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		d = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	d = r
l:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G22
	if be == bf {
		goto A
	}
	s = d
	ae = b + 68
	k = 0
	af = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ag = 0
	g = Fn701(m, s, ae, af, ag)
	a = m.M
	if k == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	I = 0
	if g == I {
		aI = I
		goto n
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[96])))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto C
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, j, al)
	a = m.M
	e = bi
D:
	if e == 0 {
		o = I
		p = g
		goto o
	}
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[97])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ao == 0 {
		goto E
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	l = bm
F:
	if l != 0 {
		goto G
	}
	o = e
	p = g
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if p == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if o == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto a
	}
	aP = o
H:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto a
I:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto J
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, U, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	V = Fn709(m, E)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto e
K:
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if q == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		c = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	c = q
	goto e
j:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	j = w
	goto h
k:
	D = 0
	aW = m.G1
	aX = Fn785(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aW+32346, D)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < D {
		goto K
	}
	if l2 != 0 {
		j = f
		goto h
	}
	if f != 0 {
		j = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 32346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+104387, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
n:
	o = aI
	p = 0
	goto o
q:
	aI = 0
	goto n
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Y, bc)
	a = m.M
	if bd == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn709(m, F)
	a = m.M
	if Z == 0 {
		goto q
	}
	d = Z
	goto l
A:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	s = G
	ae = b + 64
	k = H
	af = 2
	goto B
C:
	bj = m.Env.PyObject_GetAttr(m, j, al)
	a = m.M
	e = bj
	goto D
E:
	bn = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	l = bn
	goto F
G:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G22
	if bo == bp {
		goto Q
	}
	n = 0
	t = c
	av = b + 68
	aw = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ax = 0
	h = Fn701(m, t, av, aw, ax)
	a = m.M
	if n == ax {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if h == 0 {
		goto a
	}
	L = 0
	y = Fn817(m, h, L, L)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == L {
		goto S
	}
	if 1073741823 < z {
		i = y
		goto d
	}
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		i = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = y
	goto d
Q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
T:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
U:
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
	n = K
	t = J
	av = b + 64
	aw = 3
	goto R
S:
	if 1073741823 < z {
		goto a
	}
	aH = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	aP = h
	goto H
}
func Fn1125(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G56
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G56
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, K, aM, t, L, A, N, B, O, aN, aO, C, P, D, Q int32
	var u, aP, aQ, aR, aS, aT, R, E, F, S, aU, T, U, G, l, n int32
	var aV, aW, aX, aY, V, aZ, W, e, d, a0, X, a1, a2, c, Y, a3 int32
	var p, a4, a5, H, a6, a7, a8, a9, g, ba, bb, bc, bd, be, I, Z int32
	var aa, q, ab, ac, v, bf, ad, bg, ae, bh, bi, f, bj, af, bk, ag int32
	var bl, bm, o, bn, bo, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, h, ax, ay, az, aA, aB, J, i, j, aC, aD int32
	var k, w, aE, aF, r, x, bp, bq, br, y, aG, aH, z, aI, aJ, aK int32
	var s int32
	var bs int64
	_, _ = aR, br
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bs = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 43418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, u+104387, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aK = m.G1
	Fn886(m, aK+43400, 1455, aK+2447)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 43418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+104387, b+32)
	a = m.M
	goto c
B:
	r = l + 2
	goto b
C:
	r = l + 3
	goto b
f:
	aZ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[100])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if X == 0 {
		goto D
	}
	a1 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	c = a1
E:
	Y = 1459
	if c == 0 {
		h = Y
		goto a
	}
	a3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[101])))
	a4 = m.G5
	if p != a4 {
		goto F
	}
	a5 = m.G5
	if c != a5 {
		goto g
	}
	q = 1
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto G
	}
	if 1073741823 < v {
		i = e
		j = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	i = e
	j = d
i:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		k = i
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		k = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		s = k
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		s = k
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = k
	goto e
o:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	S = R
I:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if aU == 0 {
		r = E
		goto b
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto I
	}
	G = T
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = G
	n = b + 56 + G<<2
J:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if aV == 0 {
		r = l
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aW != 0 {
		goto K
	}
	r = l + 1
	goto b
y:
	aS = m.G1
	aT = Fn978(m, l3, L, b+64, b+56, l2, t, aS+43418)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aN = m.G1
	aO = Fn978(m, l3, L, b+64, b+56, l2, t, aN+43418)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
K:
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aX == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aY == 0 {
		goto C
	}
	V = l + 4
	if V != 2 {
		l = V
		n = n + 16
		goto J
	}
	goto f
D:
	a2 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	c = a2
	goto E
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn886(m, aA+43400, az, aA+2447)
	a = m.M
	J = 0
	if aB == J {
		k = J
		goto k
	}
	i = J
	j = aB
	goto i
a:
	ax = m.G1
	Fn886(m, ax+43400, h, ax+2447)
	a = m.M
	i = 0
	j = d
	goto i
q:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	at = 1462
	if f == 0 {
		h = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		h = at
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	aw = 1462
	if av == 0 {
		ay = f
		az = aw
		goto p
	}
	h = aw
	goto a
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		h = Y
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = 1459
	if ap != 0 {
		h = aq
		goto a
	}
	ay = c
	az = aq
	goto p
g:
	g = m.Env.PyObject_RichCompare(m, c, p, int32(2))
	a = m.M
	if g == 0 {
		goto s
	}
	ba = m.G12
	if g == ba {
		goto t
	}
	bb = m.G11
	if g == bb {
		goto t
	}
	bc = m.G5
	if g != bc {
		goto P
	}
t:
	bd = m.G12
	I = base.B2i32(g == bd)
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto u
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if I < 0 {
		goto s
	}
	q = I
	goto h
F:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G23
	if H == a6 {
		goto g
	}
	a7 = m.G24
	if H != a7 {
		goto R
	}
	if c != p {
		goto g
	}
	q = 1
	goto h
R:
	a8 = m.G25
	if H != a8 {
		goto g
	}
	if c == p {
		q = 1
		goto h
	}
	a9 = m.Env.PyUnicode_Equal(m, c, p)
	a = m.M
	q = base.B2i32(a9 != 0)
	goto h
P:
	be = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	I = be
	goto Q
G:
	if 1073741823 < v {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
S:
	bf = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[100])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ae == 0 {
		goto T
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	f = bh
U:
	if f == 0 {
		goto q
	}
	bj = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ag == 0 {
		goto V
	}
	bl = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	o = bl
W:
	if o == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ah = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ah == 0 {
		goto X
	}
	i = ah
	j = d
	goto i
T:
	bi = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	f = bi
	goto U
V:
	bm = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	o = bm
	goto W
X:
	h = 1462
	goto a
}
func Fn1202(m *base.Module) int32 {
	a := m.M
	var o, b, f, p, g, h, q, i, c, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, j, d, b5, b6, k, e, b7, b8, l, n int32
	o = m.G0
	b = o - 624
	m.G0 = b
	f = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = i
	if i == 0 {
		goto a
	}
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b4
	j = m.Env.PyTuple_FromArray(m, b, int32(153))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264]))) = k
	if k == 0 {
		goto a
	}
	e = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 624
	return n
}
func Fn1498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, F, G, O, aR, aS, k, A, aT, aU, aV, B, P int32
	var r, Q, C, R, aW, S, T, s, aX, D, aY, aZ, a0, U, V, a1 int32
	var W, X, Y, Z, aa, ab, c, ac, ad, a2, H, a3, t, ae, af, a4 int32
	var a5, a6, ag, h, a7, a8, I, J, ah, ai, aj, ak, u, n, al, am int32
	var a9, e, an, ao, ap, aq, o, d, ar, ba, bb, bc, as, bd, be, bf int32
	var at, bg, bh, bi, v, bj, bk, bl, bm, p, w, bn, bo, K, L, au int32
	var av, aw, ax, ay, x, q, az, i, aA, aB, aC, aD, aE, aF, y, aG int32
	var aH, aI, aJ, f, g, aK, j, l, aL, aM, E, aN, aO, z int32
	var bp int64
	_, _, _ = aV, aX, a0
	N = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aQ = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == N {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 34712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104795
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, D+104387, b)
	a = m.M
b:
	ab = m.G1
	Fn1429(m, ab+34681, 77, ab+2519)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		z = j
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		z = j
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = j
	goto e
a:
	aK = m.G1
	Fn1429(m, aK+34681, f, aK+2519)
	a = m.M
	j = 0
	l = g
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
y:
	ad = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[270])))
	H = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[271])))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a2, H, a3)
	a = m.M
	if t == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		h = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	h = t
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = m.G22
	if a7 == a8 {
		goto A
	}
	u = h
	n = 0
	al = b + 60
	am = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	e = Fn1422(m, u, al, am)
	a = m.M
	if n == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	o = 80
	if e == 0 {
		f = o
		g = c
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	ar = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[272])))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[273])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto d
	}
	as = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[274])))
	be = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[275])))
	bf = m.Env.PyDict_SetItem(m, d, bd, be)
	a = m.M
	if bf < 0 {
		goto d
	}
	at = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[276])))
	bh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[277])))
	bi = m.Env.PyDict_SetItem(m, d, bg, bh)
	a = m.M
	if bi < 0 {
		goto d
	}
	v = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[279])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[270])))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[280])))
	p = Fn1427(m, v+660960, bj, c, bk, bl, bm)
	a = m.M
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	if w == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G22
	if bn == bo {
		goto C
	}
	ay = b + 60
	x = e
	q = 0
	az = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	i = Fn1422(m, x, ay, az)
	a = m.M
	if q == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	if i == 0 {
		f = o
		g = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= y {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	if y == 1073741823 {
		j = i
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		j = i
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	l = c
	goto c
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	W = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if W != 0 {
		c = W
		goto m
	}
	X = 77
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = X
		g = Y
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = X
	g = aa
	goto a
E:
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
i:
	Q = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[268])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[269])))
	if R < 1 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aW != 12 {
		goto r
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[269]))) = T
	s = *(*int32)(unsafe.Add(a, uint32(S+796724+T<<2)+476))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	aX = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
	goto m
j:
	if l2 != 1 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	r = B
	goto i
k:
	aR = m.G1
	aS = Fn1480(m, l3, l1+l2<<2, b+56, b+52, l2, F, aR+34712)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < 0 {
		goto E
	}
	if l2 != 0 {
		r = k
		goto i
	}
	if k != 0 {
		r = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 34712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104795
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, A+104387, b+32)
	a = m.M
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
z:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, af, a5)
	a = m.M
	if a6 != 0 {
		goto H
	}
	f = 80
	g = c
	goto a
s:
	ag = Fn1431(m, H)
	a = m.M
	if ag != 0 {
		h = ag
		goto n
	}
	f = 80
	g = c
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
I:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
J:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	u = I
	n = J
	al = b + 56
	am = 2
	goto B
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if d == 0 {
		f = o
		g = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		f = o
		g = c
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		f = o
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = o
	g = c
	goto a
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
K:
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
L:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ay = b + 56
	x = K
	q = L
	az = 2
	goto D
}
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aX, b, e, D, E, h, F, G, aY, x, y, H, I, J, aZ int32
	var a0, f, K, L, N, O, P, Q, R, S, s, T, d, U, a1, V int32
	var a2, W, a3, t, a4, a5, a6, X, Y, a7, c, Z, aa, a8, z, a9 int32
	var o, ab, ac, ba, bb, bc, ad, g, bd, be, A, B, ae, af, ag, ah int32
	var p, l, ai, aj, n, ak, al, am, an, bf, j, ao, bg, bh, u, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, q, aC, C, aD int32
	var aE, aF, aG, aH, aI, r, aJ, aK, v, aL, aM, aN, aO, aP, aQ, aR int32
	var w, bi, bj, bk, aS, aT, aU, aV, aW, k int32
	var bl int64
	_, _ = a6, bk
	i = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == i {
		k = i
		goto b
	}
	D = 1
	if D < l2 {
		goto z
	}
	E = D
A:
	h = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if h != 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		k = i
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		aR = i
		goto i
	}
	k = i
b:
	m.G0 = b + 80
	return k
a:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aW = m.G1
	Fn1653(m, aW+72602, 118, aW+1412)
	a = m.M
	k = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104795
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+104387, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = aR
	goto b
B:
	aY = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto m
	}
	if l2 == 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
C:
	I = 1
	if l2 < I {
		goto E
	}
	J = I
F:
	aZ = m.G1
	a0 = Fn1730(m, l3, l1+l2<<2, b+64, e, b+60, J, x, aZ+77019, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 < 0 {
		goto G
	}
	if 0 < l2 {
		d = f
		goto d
	}
	K = (1 - l2) & 7
	if K == 0 {
		Q = l2
		goto H
	}
	L = l2
	N = K
I:
	if f == 0 {
		goto l
	}
	O = L + 1
	P = N + -1
	if P != 0 {
		L = O
		N = P
		goto I
	}
	Q = O
H:
	if uint32(l2+6) < 7 {
		d = f
		goto d
	}
	R = Q + -1
J:
	if f == 0 {
		goto l
	}
	S = R + 8
	if S != 0 {
		R = S
		goto J
	}
	d = f
d:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
K:
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[282])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto L
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	c = a3
M:
	if c == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
N:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[283])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[284])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a8, z, a9)
	a = m.M
	if o == 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		g = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	g = o
n:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = m.G22
	if bd == be {
		goto P
	}
	p = g
	l = 0
	ai = b + 68
	aj = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = Fn1652(m, p, ai, aj)
	a = m.M
	if l == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bf = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[285])))
	if j == 0 {
		q = n
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
R:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[286])))
	u = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), j)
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
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if u == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		r = az
		goto v
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	r = aB
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		k = r
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		k = r
		goto b
	}
	aR = r
	goto i
z:
	E = l2
	goto A
L:
	a7 = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	c = a7
	goto M
G:
	if f == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+104387, b)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto d
E:
	J = l2
	goto F
c:
	aI = m.G1
	Fn1653(m, aI+72602, 121, aI+1412)
	a = m.M
	r = 0
	goto v
p:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto h
	}
	C = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aE = C
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD
U:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if q == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
f:
	q = 0
	goto p
O:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto V
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ac, bb)
	a = m.M
	if bc == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ad = Fn1655(m, z)
	a = m.M
	if ad == 0 {
		goto f
	}
	g = ad
	goto n
P:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto y
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	p = A
	l = B
	ai = b + 64
	aj = 3
	goto Q
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, J, aO, s, K, z, L, A, N, aP, aQ, B, O, C, P int32
	var t, aR, aS, aT, aU, aV, Q, D, E, R, aW, S, T, F, f, g int32
	var aX, aY, aZ, a0, U, V, a1, e, a2, G, a3, i, W, X, a4, a5 int32
	var a6, Y, c, Z, j, aa, a7, a8, k, ab, ac, ad, ae, l, af, ag int32
	var ah, ai, aj, a9, ba, H, I, ak, al, am, an, n, h, ao, ap, bb int32
	var bc, o, aq, ar, as, at, au, av, aw, bd, be, bf, ax, ay, az, aA int32
	var aB, p, aC, aD, d, u, aE, aF, v, aG, aH, q, w, bg, bh, bi int32
	var x, aI, aJ, y, aK, aL, aM, r int32
	var bj int64
	_, _ = aT, bi
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto m
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 59126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+104387, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aM = m.G1
	Fn1960(m, aM+59086, 28, aM+2131)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 59126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+104387, b+32)
	a = m.M
	goto b
z:
	q = f + 2
	goto a
A:
	q = f + 3
	goto a
e:
	V = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[289])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[290])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a2, G, a3)
	a = m.M
	if i == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	c = i
o:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
C:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		l = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	aa = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	k = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k != 0 {
		goto E
	}
	l = 0
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if l == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aj = m.G1
	Fn1960(m, aj+59086, 29, aj+2131)
	a = m.M
	d = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		r = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = d
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
G:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if aW == 0 {
		q = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = F
	g = b + 56 + F<<2
H:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		q = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto I
	}
	q = f + 1
	goto a
w:
	aU = m.G1
	aV = Fn2001(m, l3, K, b+64, b+56, l2, s, aU+59126)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aP = m.G1
	aQ = Fn2001(m, l3, K, b+64, b+56, l2, s, aP+59126)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto n
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto A
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto H
	}
	goto e
j:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		d = p
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = p
	goto f
N:
	aB = m.G1
	Fn1960(m, aB+59086, 30, aB+2131)
	a = m.M
	p = aw
	goto j
k:
	aA = m.G1
	Fn1960(m, aA+59086, 29, aA+2131)
	a = m.M
	d = 0
	goto f
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto O
	}
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, X, a5)
	a = m.M
	if a6 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	Y = Fn1962(m, G)
	a = m.M
	if Y == 0 {
		goto k
	}
	c = Y
	goto o
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G22
	if a9 == ba {
		goto P
	}
	n = c
	h = 0
	ao = b + 68
	ap = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	o = Fn1963(m, n, ao, ap)
	a = m.M
	if h == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if o == 0 {
		goto k
	}
	aw = 0
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[294])))
	bf = m.Env.PyObject_SetItem(m, o, be, a1)
	a = m.M
	if bf < aw {
		goto N
	}
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		p = ax
		goto j
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	p = az
	goto j
P:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
S:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	n = H
	h = I
	ao = b + 64
	ap = 3
	goto Q
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, Q, aX, t, R, C, S, D, T, aY, aZ, E, U, F, V int32
	var u, a0, a1, a2, a3, a4, W, G, H, X, a5, Y, Z, I, h, i int32
	var a6, a7, a8, a9, aa, ba, ab, o, j, bb, ac, bc, bd, c, ad, be int32
	var J, bf, p, ae, af, bg, bh, bi, ag, d, bj, ah, bk, ai, bl, bm int32
	var g, aj, ak, al, am, an, ao, ap, aq, bn, ar, bo, as, bp, bq, e int32
	var br, at, bs, au, bt, bu, f, av, aw, bv, ax, bw, ay, bx, by, az int32
	var aA, aB, aC, aD, aE, aF, K, L, N, v, O, q, P, aG, aH, aI int32
	var aJ, w, x, aK, aL, k, aM, bz, l, n, aN, aO, y, aP, aQ, r int32
	var z, bA, bB, bC, A, aR, aS, B, aT, aU, aV, s int32
	var bD int64
	_, _ = a2, bC
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bD = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 38971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+104387, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aV = m.G1
	Fn2077(m, aV+38918, 25, aV+2055)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 38971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+104387, b+32)
	a = m.M
	goto c
z:
	r = h + 2
	goto a
A:
	r = h + 3
	goto a
f:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[297])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto B
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	c = bc
C:
	if c != 0 {
		goto D
	}
	k = 26
b:
	aM = m.G1
	Fn2077(m, aM+38918, k, aM+2055)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = bz
	n = 0
n:
	if l == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = n
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		s = n
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = n
	goto e
o:
	W = (2 - l2) & 3
	if W == 0 {
		I = l2
		goto E
	}
	G = l2
	H = b + 72 + l2<<2
	X = W
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 == 0 {
		r = G
		goto a
	}
	Y = G + 1
	Z = X + -1
	if Z != 0 {
		G = Y
		H = H + 4
		X = Z
		goto F
	}
	I = Y
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = I
	i = b + 72 + I<<2
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 == 0 {
		r = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a7 != 0 {
		goto H
	}
	r = h + 1
	goto a
w:
	a3 = m.G1
	a4 = Fn2118(m, l3, R, b+56, b+72, l2, t, a3+38971)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aY = m.G1
	aZ = Fn2118(m, l3, R, b+56, b+72, l2, t, aY+38971)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a9 == 0 {
		goto A
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto G
	}
	goto f
B:
	bd = m.Env.PyObject_GetAttr(m, j, ab)
	a = m.M
	c = bd
	goto C
D:
	ad = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[298])))
	J = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[299])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if p == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		d = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	d = p
p:
	bj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[300])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ai == 0 {
		goto N
	}
	bl = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	g = bl
O:
	aj = 26
	if g == 0 {
		K = c
		L = d
		N = aj
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if am != -1 {
		goto P
	}
	v = c
	O = g
	q = 0
	P = aj
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if q == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if O == 0 {
		k = P
		goto b
	}
	w = O
	x = P
R:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		k = x
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		k = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = x
	goto b
j:
	v = K
	O = 0
	q = L
	P = N
	goto Q
s:
	K = c
	L = 0
	N = 26
	goto j
M:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto S
	}
	bg = m.G17
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, af, bh)
	a = m.M
	if bi == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ag = Fn2079(m, J)
	a = m.M
	if ag == 0 {
		goto s
	}
	d = ag
	goto p
N:
	bm = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	g = bm
	goto O
P:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if am == 0 {
		goto g
	}
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[297])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if as == 0 {
		goto T
	}
	bp = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	e = bp
U:
	if e != 0 {
		goto V
	}
	k = 27
	goto b
g:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		l = o
		n = aD
		goto n
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	l = o
	n = aF
	goto n
T:
	bq = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	e = bq
	goto U
V:
	br = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[301])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if au == 0 {
		goto W
	}
	bt = m.T0[au].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	f = bt
X:
	if f != 0 {
		goto Y
	}
	w = e
	x = 27
	goto R
W:
	bu = m.Env.PyObject_GetAttr(m, e, at)
	a = m.M
	f = bu
	goto X
Y:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bv = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[297])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ay == 0 {
		goto Z
	}
	bx = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, o, ax, f)
	a = m.M
	az = bx
aa:
	aA = 0
	if aA <= az {
		goto ab
	}
	K = f
	L = aA
	N = 27
	goto j
Z:
	by = m.Env.PyObject_SetAttr(m, o, ax, f)
	a = m.M
	az = by
	goto aa
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto g
}
func Fn2278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, a3, g, U, a4, a5, n, a6, a7, c, q, V, W, X, a8, O int32
	var a9, r, Y, Z, ba, bb, bc, aa, C, D, b, ab, ac, ad, ae, e int32
	var af, ag, ah, P, s, ai, bd, E, be, bf, F, aj, Q, bg, d, ak int32
	var G, bh, bi, bj, bk, f, al, bl, bm, am, an, i, ao, ap, aq, bn int32
	var bo, bp, t, bq, br, bs, bt, j, u, bu, bv, bw, ar, bx, by, as int32
	var at, au, av, aw, bz, ax, R, bA, bB, bC, ay, az, bD, bE, h, v int32
	var aA, aB, aC, aD, aE, aF, aG, bF, bG, bH, aH, S, T, aI, aJ, aK int32
	var aL, aM, aN, o, H, I, J, K, L, aO, aP, w, x, y, z, A int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, k, l, aY, p, B, aZ, a0, a1 int32
	var a2 int32
	N = 0
	a3 = m.G0
	g = a3 - 16
	m.G0 = g
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[303])))
	n = Fn2161(m, a5, g, 1, N, N)
	a = m.M
	if n != 0 {
		goto y
	}
	k = 98
	l = 0
a:
	aY = m.G1
	Fn2171(m, aY+15806, k, aY+1602)
	a = m.M
	p = N
	B = l
z:
	if B == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b:
	if p == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	m.G0 = g + 16
	return p
y:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[302])))
	c = Fn2162(m, n, a7)
	a = m.M
	if c != 0 {
		goto A
	}
	ab = n
	ac = 98
B:
	aK = ab
	aL = ac
	aM = 0
C:
	aN = 0
	o = aK
	H = aL
	I = 0
	J = aN
	K = aM
	L = aN
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	w = H
	x = J
	y = K
	z = I
	A = L
D:
	if y == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if z == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	if A == 0 {
		k = w
		l = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		k = w
		l = c
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		k = w
		l = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = w
	l = c
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 1
G:
	e = Fn2164(m, b)
	a = m.M
	if e != 0 {
		goto H
	}
	aK = b
	aL = D
	aM = b
	goto C
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[304])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[305])))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, O, a9)
	a = m.M
	if r == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		C = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	C = r
n:
	D = 100
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto E
	}
	ab = C
	ac = D
	goto B
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto o
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, Z, bb)
	a = m.M
	if bc != 0 {
		goto J
	}
	k = 100
	l = c
	goto a
o:
	aa = Fn2174(m, O)
	a = m.M
	if aa != 0 {
		C = aa
		goto n
	}
	k = 100
	l = c
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
H:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ah {
		goto K
	}
	Q = 0
L:
	bg = m.G8
	if Q != 0 {
		goto M
	}
	d = bg
N:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
O:
	G = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[306])))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[307])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[308])))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[309])))
	f = Fn2166(m, d, e, bh, bi, bj, bk)
	a = m.M
	if f != 0 {
		goto P
	}
	aI = 0
	aJ = b
Q:
	o = d
	H = D
	I = e
	J = aI
	K = aJ
	L = 0
	goto d
i:
	o = d
	H = 103
	I = e
	J = f
	K = S
	L = T
	goto d
q:
	S = i
	T = ap
	goto i
R:
	bF = m.G1
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+18968)
	a = m.M
	aH = 0
	w = 100
	x = aH
	y = b
	z = e
	A = aH
	goto D
K:
	P = e + 16
	s = 0
	ai = ah
S:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	E = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if s != 0 {
		goto T
	}
	F = E
r:
	aj = ai + -1
	if aj != 0 {
		P = P + 4
		s = F
		ai = aj
		goto S
	}
	Q = F
	goto L
T:
	be = m.Env.PyType_IsSubtype(m, s, E)
	a = m.M
	if be != 0 {
		F = s
		goto r
	}
	bf = m.Env.PyType_IsSubtype(m, E, s)
	a = m.M
	if bf == 0 {
		goto R
	}
	F = E
	goto r
M:
	d = Q
	goto N
P:
	if e == b {
		goto U
	}
	al = 0
	bl = m.G1
	bm = m.Env.PyDict_SetItemString(m, f, bl+79956, b)
	a = m.M
	if !(al <= bm) {
		o = d
		H = D
		I = e
		J = f
		K = b
		L = al
		goto d
	}
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		ao = 0
		S = ao
		T = ao
		goto i
	}
	ap = 0
	aq = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[310])))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[311])))
	bp = m.Env.PyDict_SetItem(m, i, bn, bo)
	a = m.M
	if bp < ap {
		goto q
	}
	t = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[312])))
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[308])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[304])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[313])))
	j = Fn2169(m, t+672204, bq, br, bs, bt)
	a = m.M
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = i
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	if u == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = m.G10
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[314])))
	if bu != bv {
		goto V
	}
	bx = m.Env.PyDict_SetItem(m, f, ar, j)
	a = m.M
	as = bx
W:
	at = 0
	if at <= as {
		goto X
	}
	S = at
	T = j
	goto i
V:
	by = m.Env.PyObject_SetItem(m, f, ar, j)
	a = m.M
	as = by
	goto W
X:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ax = g | 4
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[315])))
	if R != bA {
		goto Y
	}
	ay = 24
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	if az == 0 {
		goto u
	}
	bD = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ax, -2147483645, 0)
	a = m.M
	h = bD
aa:
	if h != 0 {
		goto ab
	}
	aI = f
	aJ = 0
	goto Q
u:
	bE = m.Env.PyObject_VectorcallDict(m, d, ax, int32(-2147483645), int32(0))
	a = m.M
	h = bE
	goto aa
Y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bB&8 == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ay = bC
	goto Z
ab:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	if v == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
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
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ac:
	p = h
	B = c
	goto z
}
func Fn2748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, x, y, J, aO, aP, i, p, aQ, aR, aS, q, K int32
	var z, j, aT, aU, aV, r, aW, aX, aY, L, N, O, P, Q, s, A int32
	var aZ, a0, a1, R, S, a2, a3, d, T, U, V, W, X, a4, a5, t int32
	var Y, B, Z, aa, ab, ac, ad, ae, a6, C, a7, n, af, ag, a8, a9 int32
	var ba, ah, e, bb, ai, bc, aj, bd, be, g, u, ak, bf, bg, D, E int32
	var al, am, an, ao, ap, h, f, aq, bh, bi, F, bj, bk, k, ar, v int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, G, aD, aE, aF, H int32
	var aG, aH, c, aI, l, w, aJ, aK, aL, o int32
	var bl int64
	_, _ = aS, aY
	I = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aN = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == I {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 78042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+104387, b)
	a = m.M
b:
	aL = m.G1
	Fn2460(m, aL+77991, 526, aL+2690)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		o = l
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		o = l
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = l
	goto c
a:
	aI = m.G1
	Fn2460(m, aI+77991, c, aI+2690)
	a = m.M
	l = 0
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[317])))
	A = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	if A != aZ {
		goto y
	}
	R = 24
z:
	S = *(*int32)(unsafe.Add(a, uint32(s+R)))
	if S == 0 {
		goto k
	}
	a2 = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, P, -2147483646, 0)
	a = m.M
	d = a2
A:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	V = 527
	if d == 0 {
		c = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
B:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto e
	}
	B = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		aa = B
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z
C:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if t == 0 {
		c = V
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	ae = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[320])))
	C = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[321])))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a6, C, a7)
	a = m.M
	if n == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		e = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	e = n
n:
	bb = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[322])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aj == 0 {
		goto E
	}
	bd = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	g = bd
F:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto G
	}
	if 1073741823 < u {
		goto o
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = m.G22
	if bf == bg {
		goto H
	}
	ap = b + 64 | 4
	h = g
	f = 0
	aq = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bh = m.G57
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	F = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	k = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[325])))
	if k == 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
K:
	v = m.Env.PyObject_Vectorcall(m, h, ap, aq, k)
	a = m.M
	if f == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if v != 0 {
		goto L
	}
	c = 528
	goto a
M:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto w
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+40175)
	a = m.M
	c = 527
	goto a
i:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	z = q
	goto g
j:
	aO = m.G1
	aP = Fn2662(m, l3, l1+l2<<2, b+64, b+60, l2, x, aO+78042)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP < 0 {
		goto M
	}
	if l2 != 0 {
		z = i
		goto g
	}
	if i != 0 {
		z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 78042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+104387, b+32)
	a = m.M
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
k:
	a3 = m.Env.PyObject_VectorcallDict(m, s, P, int32(-2147483646), int32(0))
	a = m.M
	d = a3
	goto A
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if a0&8 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	R = a1
	goto z
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto r
	}
	a8 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ag, a9)
	a = m.M
	if ba != 0 {
		goto P
	}
	c = 528
	goto a
r:
	ah = Fn2463(m, C)
	a = m.M
	if ah != 0 {
		e = ah
		goto n
	}
	c = 528
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	be = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	g = be
	goto F
J:
	if f == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	H = 528
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = H
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = H
	goto a
G:
	G = 528
	if 1073741823 < u {
		c = G
		goto a
	}
	aD = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = G
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ap = b + 64
	h = D
	f = E
	aq = 3
	goto I
L:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		goto d
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	goto d
}
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, q, O, B, P, C, Q, aR, aS, D, R, E, S int32
	var r, aT, aU, aV, aW, aX, T, F, G, U, aY, V, W, H, i, j int32
	var aZ, a0, a1, a2, X, I, s, Y, a3, a4, Z, a5, a6, a7, g, a8 int32
	var aa, a9, ab, ba, bb, f, ac, bc, t, ad, ae, bd, J, be, l, af int32
	var ag, bf, bg, bh, ah, ai, aj, ak, c, bi, al, bj, am, bk, bl, d int32
	var u, an, bm, bn, K, L, ao, ap, aq, ar, as, k, n, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, e, aD, v, aE, aF, h, w, aG, aH int32
	var x, aI, aJ, o, y, bo, bp, bq, z, aK, aL, A, aM, aN, aO, p int32
	var br int64
	_, _ = aV, bq
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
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
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 69275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn2460(m, aO+69226, 2905, aO+2690)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 69275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, y+104387, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto b
y:
	o = i + 3
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = m.G10
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[328])))
	if Y == a3 {
		goto z
	}
	a5 = m.G38
	if Y != a5 {
		goto A
	}
z:
	a6 = Fn2446(m, s, Z)
	a = m.M
	g = a6
B:
	if g == 0 {
		goto C
	}
	a8 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[329])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ab == 0 {
		goto D
	}
	ba = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, I, aa)
	a = m.M
	f = ba
E:
	ac = 2911
	if f == 0 {
		e = ac
		goto a
	}
	bc = m.Env.PyObject_SetItem(m, f, g, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc < 0 {
		goto F
	}
	if 1073741823 < t {
		goto m
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[320])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[330])))
	be = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bd, J, be)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		c = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	c = l
n:
	bi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[331])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if am == 0 {
		goto H
	}
	bk = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bk
I:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto J
	}
	if 1073741823 < u {
		goto o
	}
	an = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G22
	if bm == bn {
		goto K
	}
	as = b + 60
	k = 0
	n = d
	at = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	au = Fn2447(m, n, as, at)
	a = m.M
	if k == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if au != 0 {
		v = au
		goto M
	}
	e = 2912
a:
	aD = m.G1
	Fn2460(m, aD+69226, e, aD+2690)
	a = m.M
	v = 0
M:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		h = v
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		p = h
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto e
q:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto N
	}
	F = l2
	G = b + 72 + l2<<2
	U = T
O:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		o = F
		goto b
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto O
	}
	H = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = H
	j = b + 72 + H<<2
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == 0 {
		o = i
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a0 != 0 {
		goto Q
	}
	o = i + 1
	goto b
u:
	aW = m.G1
	aX = Fn2662(m, l3, O, b+56, b+72, l2, q, aW+69275)
	a = m.M
	if aX < 0 {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aR = m.G1
	aS = Fn2662(m, l3, O, b+56, b+72, l2, q, aR+69275)
	a = m.M
	if aS < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a2 == 0 {
		goto y
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto P
	}
	goto f
A:
	a7 = m.Env.PyObject_GetItem(m, s, Z)
	a = m.M
	g = a7
	goto B
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aC
	goto a
C:
	ak = m.G1
	Fn2460(m, ak+69226, 2910, ak+2690)
	a = m.M
	h = 0
	goto i
D:
	bb = m.Env.PyObject_GetAttr(m, I, aa)
	a = m.M
	f = bb
	goto E
F:
	if 1073741823 < t {
		e = ac
		goto a
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	aj = 2911
	if ai == 0 {
		aB = f
		aC = aj
		goto r
	}
	e = aj
	goto a
G:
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
		goto V
	}
	e = 2912
	goto a
s:
	ah = Fn2463(m, J)
	a = m.M
	if ah != 0 {
		c = ah
		goto n
	}
	e = 2912
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	bl = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bl
	goto I
J:
	if u <= 1073741823 {
		goto W
	}
	e = 2912
	goto a
K:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	as = b + 56
	k = L
	n = K
	at = 2
	goto L
W:
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 2912
	if az != 0 {
		e = aA
		goto a
	}
	aB = c
	aC = aA
	goto r
}
func Fn3474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aT, b, l, F, G, T, H, U, I, V, J, aU, aV, W, aW int32
	var X, aX, Y, c, Z, aY, aa, aZ, ab, d, ac, a0, ad, a1, ae, e int32
	var af, a2, ag, a3, ah, f, a4, K, a5, L, a6, N, ai, O, aj, P int32
	var ak, a7, n, a8, al, a9, ba, bb, am, bc, bd, be, an, bf, ao, ap int32
	var bg, o, bh, bi, bj, g, h, i, j, bk, bl, bm, p, q, aq, ar int32
	var r, as, at, s, au, av, t, aw, ax, u, ay, az, v, aA, aB, w int32
	var aC, aD, Q, x, bn, bo, bp, y, aE, aF, z, aG, aH, A, aI, aJ int32
	var B, aK, aL, C, aM, aN, D, aO, aP, E, aQ, aR, aS, k int32
	var R, bq, br, bs, bt int64
	_, _ = bj, bp
	S = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	l = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == S {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11950
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+104387, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	aS = m.G1
	Fn3304(m, aS+11911, 561, aS+2006)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 11950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+104387, b+32)
	a = m.M
	goto d
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = Fn3475(m, bk, bl, bm, g, i, h, j)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		k = p
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		k = p
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = p
	goto c
r:
	if l2 != 3 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	a7 = m.G12
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	if n < 1073741824 {
		goto B
	}
	a8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
v:
	ba = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < am {
		goto C
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = am + 1
C:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < an {
		goto D
	}
	bf = m.G11
	*(*int32)(unsafe.Add(a, uint32(bf))) = an + 1
D:
	ao = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = m.G12
	bg = m.G5
	g = ap
	h = bg
	i = ap
	j = ao
	goto a
s:
	J = 0
	aU = m.G1
	aV = Fn3405(m, l3, l1+l2<<2, b+64, J, b+96, l2, F, aU+11950, J)
	a = m.M
	if aV < J {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		c = W
		goto E
	}
	aW = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto F
	}
	aX = m.G12
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
F:
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	c = Y
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		d = Z
		goto G
	}
	aY = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto H
	}
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
H:
	ab = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	d = ab
G:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac != 0 {
		e = ac
		goto I
	}
	a0 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ad {
		goto J
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ad + 1
J:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	e = ae
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af != 0 {
		f = af
		goto K
	}
	a2 = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ag {
		goto L
	}
	a3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a3))) = ag + 1
L:
	ah = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	f = ah
K:
	if 2 < uint32(l2) {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a4 != 0 {
		goto M
	}
	Q = l2
	goto k
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto s
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto t
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto u
M:
	K = l2 + 1
	if K == 3 {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if a5 == 0 {
		Q = K
		goto k
	}
	L = l2 + 2
	if L == 3 {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if a6 == 0 {
		Q = L
		goto k
	}
	g = c
	h = e
	i = d
	j = f
	goto a
B:
	al = m.G12
	*(*int32)(unsafe.Add(a, uint32(al))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if n == 1073741823 {
		goto v
	}
	a9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a9))) = n + 2
	goto v
}
func Fn3903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, N, q, O, B, P, C, Q, D, R, aN, aO, E, S int32
	var F, T, G, U, r, aP, aQ, aR, aS, aT, V, W, H, I, aU, J int32
	var K, j, k, aV, aW, aX, aY, X, aZ, Y, e, g, f, a0, Z, a1 int32
	var a2, aa, ab, a3, a4, a5, a6, ac, ad, ae, a7, af, a8, ag, a9, ba int32
	var d, n, c, bb, ah, bc, ai, bd, be, aj, ak, al, bf, am, bg, an int32
	var bh, bi, h, bj, ao, bk, ap, bl, bm, aq, ar, as, at, au, av, s int32
	var t, aw, ax, i, ay, l, u, az, aA, v, aB, aC, w, aD, aE, o int32
	var x, bn, bo, bp, y, aF, aG, z, aH, aI, A, aJ, aK, aL, p int32
	var bq, br int64
	_, _ = aR, bp
	L = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == L {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+104387, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aL = m.G1
	Fn3859(m, aL+74877, 32, aL+2464)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+104387, b+32)
	a = m.M
	goto d
w:
	o = k + 2
	goto b
x:
	o = k + 3
	goto b
y:
	o = l2 + I
	goto b
g:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[338])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if Z == 0 {
		goto z
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, f, Y, g)
	a = m.M
	aa = a1
A:
	ab = 0
	if ab <= aa {
		goto B
	}
	i = 33
a:
	ay = m.G1
	Fn3859(m, ay+74877, i, ay+2464)
	a = m.M
	l = ab
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		p = l
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		p = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = l
	goto f
p:
	V = 3
	W = l2 & V
	if W == V {
		K = l2
		goto C
	}
	H = b + 80 + l2<<2
	I = 0
D:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU == 0 {
		goto y
	}
	J = I + 1
	if W^J != 3 {
		H = H + 4
		I = J
		goto D
	}
	K = l2 + J
C:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + K<<2
	k = K
E:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = k
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto F
	}
	o = k + 1
	goto b
t:
	aS = m.G1
	aT = Fn3904(m, l3, O, b+64, b+80, l2, q, aS+77019)
	a = m.M
	if aT < 0 {
		goto d
	}
	goto p
l:
	if l2 != 3 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aN = m.G1
	aO = Fn3904(m, l3, O, b+64, b+80, l2, q, aN+77019)
	a = m.M
	if aO < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto p
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
F:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto x
	}
	X = k + 4
	if X != 3 {
		j = j + 16
		k = X
		goto E
	}
	goto g
z:
	a2 = m.Env.PyObject_SetAttr(m, f, Y, g)
	a = m.M
	aa = a2
	goto A
B:
	a3 = m.G12
	if e == a3 {
		goto q
	}
	a4 = m.G11
	if e == a4 {
		goto q
	}
	a5 = m.G5
	if e != a5 {
		goto M
	}
q:
	a6 = m.G12
	ad = base.B2i32(e == a6)
N:
	if ad == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
	c = e
c:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[339])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ai == 0 {
		goto P
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, ah, c)
	a = m.M
	aj = bd
Q:
	if 0 <= aj {
		goto R
	}
	s = c
	t = 34
S:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		i = t
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto a
M:
	ac = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ac {
		ad = ac
		goto N
	}
	i = 34
	goto a
O:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[340])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto T
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	d = a9
U:
	if d != 0 {
		goto V
	}
	i = 34
	goto a
T:
	ba = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	d = ba
	goto U
V:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		c = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = d
	goto c
P:
	be = m.Env.PyObject_SetAttr(m, f, ah, c)
	a = m.M
	aj = be
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[341])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if an == 0 {
		goto W
	}
	bh = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bh
X:
	if h != 0 {
		goto Y
	}
	i = 35
	goto a
W:
	bi = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bi
	goto X
Y:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[341])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if ap == 0 {
		goto Z
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, f, ao, h)
	a = m.M
	aq = bl
aa:
	if 0 <= aq {
		goto ab
	}
	s = h
	t = 35
	goto S
Z:
	bm = m.Env.PyObject_SetAttr(m, f, ao, h)
	a = m.M
	aq = bm
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		l = at
		goto o
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
	goto o
}
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aO, b, Q, o, R, z, S, A, T, B, U, C, aP, aQ, D int32
	var V, E, W, F, X, p, aR, aS, aT, G, aU, aV, Y, Z, H, I int32
	var aW, J, K, g, h, aX, aY, aZ, a0, aa, c, e, ab, ac, ad, a1 int32
	var a2, f, ae, af, ag, ah, a3, a4, ai, aj, j, a5, a6, q, ak, al int32
	var am, an, ao, ap, d, a7, aq, a8, ar, a9, ba, as, at, au, av, L int32
	var aw, ax, r, N, O, ay, i, k, az, aA, s, aB, aC, t, aD, aE int32
	var u, aF, aG, l, v, bb, bc, bd, w, aH, aI, x, aJ, aK, y, aL int32
	var aM, aN, n int32
	var be, bf int64
	_, _ = aT, bd
	P = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == P {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+104387, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aN = m.G1
	Fn4108(m, aN+72763, 176, aN+1242)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21106
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+104387, b+32)
	a = m.M
	goto b
A:
	l = h + 2
	goto a
B:
	l = h + 3
	goto a
C:
	l = l2 + I
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
E:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f != 0 {
		goto F
	}
	N = e
	O = 177
p:
	ay = m.G1
	Fn4108(m, ay+72763, O, ay+1242)
	a = m.M
	i = 0
	k = N
q:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		n = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		n = i
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto d
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		K = l2
		goto G
	}
	H = b + 80 + l2<<2
	I = 0
H:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto C
	}
	J = I + 1
	if Z^J != 3 {
		H = H + 4
		I = J
		goto H
	}
	K = l2 + J
G:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + K<<2
	h = K
I:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		l = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto J
	}
	l = h + 1
	goto a
x:
	G = 0
	aU = m.G1
	aV = Fn4159(m, l3, R, b+64, G, b+80, l2, o, aU+77019, G)
	a = m.M
	if aV < G {
		goto b
	}
	goto s
l:
	if l2 != 3 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = 0
	aP = m.G1
	aQ = Fn4159(m, l3, R, b+64, C, b+80, l2, o, aP+77019, C)
	a = m.M
	if aQ < C {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto B
	}
	aa = h + 4
	if aa != 3 {
		g = g + 16
		h = aa
		goto I
	}
	goto e
F:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&6 != 0 {
		goto Q
	}
	d = f
k:
	a7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[345])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ar == 0 {
		goto R
	}
	a9 = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, d)
	a = m.M
	as = a9
S:
	if 0 <= as {
		goto T
	}
	N = d
	O = 182
	goto p
f:
	N = f
	O = r
	goto p
u:
	L = 180
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		r = L
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = L
	goto f
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
U:
	aj = m.Env.PyObject_Size(m, ad)
	a = m.M
	if aj == -1 {
		goto u
	}
	j = m.Env.PyLong_FromSsize_t(m, aj)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if q == 0 {
		r = 180
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		d = q
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		d = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = q
	goto k
R:
	ba = m.Env.PyObject_SetAttr(m, c, aq, d)
	a = m.M
	as = ba
	goto S
T:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		k = d
		goto q
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
	k = d
	goto q
}
func Fn4203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aG, b, aH, A, B, J, C, aI, aJ, g, r, aK, aL, aM, s int32
	var K, c, L, N, aN, D, aO, k, O, t, aP, aQ, aR, P, Q, R int32
	var aS, aT, aU, S, T, h, U, V, W, X, aV, E, aW, l, Y, Z int32
	var aX, aY, aZ, aa, i, ab, ac, ad, a0, ae, a1, a2, a3, a4, af, u int32
	var ag, a5, ah, a6, ai, aj, e, ak, al, am, a7, a8, d, F, a9, an int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, v, f, bl, bm, n int32
	var w, ao, bn, bo, o, ap, aq, ar, as, at, au, av, aw, ax, p, ay int32
	var az, x, aA, aB, aC, bp, G, y, H, aD, j, z, aE, aF, q int32
	var bq int64
	_, _ = aM, aR
	I = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aH = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == I {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+104387, b)
	a = m.M
a:
	T = m.G1
	Fn4108(m, T+14826, 280, T+1242)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		q = j
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		q = j
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto e
l:
	if 1073741823 < G {
		j = y
		goto f
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	if aD != 0 {
		j = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = y
	goto f
c:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	G = bp
	y = 0
	H = c
	goto l
m:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	aC = m.G1
	Fn4108(m, aC+14826, az, aC+1242)
	a = m.M
	goto c
d:
	ay = m.G1
	Fn4108(m, ay+14826, p, ay+1242)
	a = m.M
	goto c
g:
	U = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	if U != -1 {
		goto A
	}
	az = 282
	x = h
	goto m
B:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto C
	}
	aS = m.G17
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, R, aT)
	a = m.M
	if aU == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	S = Fn4110(m, D)
	a = m.M
	if S != 0 {
		h = S
		goto g
	}
D:
	p = 282
	goto d
E:
	if g == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
F:
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[348])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[349])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if k == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	h = k
	goto g
j:
	if l2 != 1 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto h
k:
	C = 0
	aI = m.G1
	aJ = Fn4159(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, aI+14863, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < C {
		goto E
	}
	if l2 != 0 {
		c = g
		goto h
	}
	if g != 0 {
		c = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+104387, b+32)
	a = m.M
	goto a
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
A:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if U == 0 {
		goto I
	}
	e = c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		j = e
		goto f
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	G = al
	y = e
	H = e
	goto l
J:
	am = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[351])))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[352])))
	d = Fn4204(m, c, a7, a8)
	a = m.M
	if d != 0 {
		goto K
	}
	p = 287
	goto d
I:
	X = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[348])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[350])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aV, E, aW)
	a = m.M
	if l == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		i = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	i = l
p:
	ab = m.Env.PyObject_IsInstance(m, c, i)
	a = m.M
	if ab != -1 {
		goto M
	}
	az = 284
	x = i
	goto m
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto q
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Z, aY)
	a = m.M
	if aZ != 0 {
		goto N
	}
	p = 284
	goto d
q:
	aa = Fn4110(m, E)
	a = m.M
	if aa != 0 {
		i = aa
		goto p
	}
	p = 284
	goto d
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ab == 0 {
		goto J
	}
	a0 = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ae {
		goto O
	}
	a1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a1))) = ae + 1
O:
	a2 = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[355])))
	af = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	u = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		goto s
	}
	a5 = m.G10
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah
	if ah != 0 {
		goto s
	}
	a6 = m.G10
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	if u == 0 {
		p = 285
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		e = u
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		e = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto i
K:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G25
	if F != a9 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		f = d
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	f = d
t:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[354])))
	n = m.Env.PyUnicode_Concat(m, bm, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto Q
	}
	if 1073741823 < w {
		goto u
	}
	ao = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	o = Fn4101(m, bo, b+68, -2147483647)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if o == 0 {
		goto b
	}
	Fn4200(m, o)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as == 0 {
		au = o
		goto w
	}
b:
	av = m.G1
	Fn4108(m, av+14826, 288, av+1242)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
P:
	ba = m.G24
	if F != ba {
		goto R
	}
	bb = m.G24
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = bd
x:
	if v == 0 {
		goto b
	}
	f = v
	goto t
R:
	be = m.G23
	if F == be {
		bf = m.G23
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = bh
		goto x
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[353])))
	bk = m.Env.PyObject_Format(m, d, bj)
	a = m.M
	v = bk
	goto x
w:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto b
Q:
	if 1073741823 < w {
		goto b
	}
	at = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto b
	}
	au = f
	goto w
}
func Fn5139(m *base.Module, l0 int32) {
	a := m.M
	var aY, aZ, a0, a1, a2, a3, a4, b, J, K, c, L, N, d, O, P int32
	var e, Q, R, f, S, T, g, U, V, h, W, X, i, Y, Z, j int32
	var aa, ab, k, ac, ad, l, ae, af, n, ag, ah, o, ai, aj, p, ak int32
	var al, q, am, an, r, ao, ap, s, aq, ar, t, as, at, u, au, av int32
	var v, aw, ax, w, ay, az, x, aA, aB, y, aC, aD, z, aE, aF, A int32
	var aG, aH, B, aI, aJ, C, aK, aL, D, aM, aN, E, aO, aP, F, aQ int32
	var aR, G, aS, aT, H, aU, aV, I, aW, aX, a5, a6 int32
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+196))
	if aZ == 0 {
		goto a
	}
	a0 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a0 != 0 {
		goto a
	}
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	if a3 != a1+2685 {
		goto a
	}
	a4 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a4 != 0 {
		goto I
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto F
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+160))
	m.T0[a6].(func(*base.Module, int32))(m, l0)
	a = m.M
I:
	return
}
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aV, b, L, N, B, C, O, D, P, E, aW, aX, Q, n, R int32
	var F, S, aY, T, aZ, U, G, a0, o, a1, a2, a3, p, V, W, q int32
	var X, H, I, Y, r, Z, aa, a4, ab, a5, ac, s, i, a6, c, a7 int32
	var ad, a8, J, a9, j, ae, g, ba, af, ag, ah, bb, bc, bd, t, ai int32
	var aj, u, ak, al, am, an, be, bf, bg, ao, bh, ap, bi, aq, bj, bk int32
	var ar, e, bl, as, bm, at, bn, bo, au, av, aw, bp, ax, bq, ay, br int32
	var bs, az, aA, bt, K, bu, k, aB, aC, bv, bw, bx, aD, f, by, aE int32
	var bz, aF, bA, bB, aG, aH, aI, aJ, aK, aL, v, w, aM, aN, d, aO int32
	var h, x, aP, aQ, y, aR, aS, z, aT, aU, l int32
	var bC, bD int64
	_, _, _ = a3, ba, bd
	A = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == A {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 77019
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 4536
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 21106
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, g+104387, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	am = m.G1
	Fn5078(m, am+72985, 1575, am+1639)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		l = h
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		l = h
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = h
	goto c
a:
	aO = m.G1
	Fn5078(m, aO+72985, d, aO+1639)
	a = m.M
	h = 0
	goto h
p:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		d = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = v
	goto a
d:
	bp = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[360])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if ay == 0 {
		goto D
	}
	br = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, s)
	a = m.M
	az = br
E:
	if 0 <= az {
		goto F
	}
	d = 1585
	goto a
k:
	bl = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[359])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if at == 0 {
		goto G
	}
	bn = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, e)
	a = m.M
	au = bn
H:
	if 0 <= au {
		goto I
	}
	v = 1582
	w = e
	goto p
J:
	bh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[359])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if aq == 0 {
		goto K
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, i)
	a = m.M
	ar = bj
L:
	if 0 <= ar {
		goto d
	}
	d = 1584
	goto a
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto q
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, an, bf)
	a = m.M
	if bg != 0 {
		goto N
	}
	d = 1582
	goto a
l:
	a6 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[358])))
	if i != a7 {
		goto J
	}
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[361])))
	J = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[364])))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a8, J, a9)
	a = m.M
	if j == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		e = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	e = j
	goto k
m:
	switch l2 + -1 {
	case 0:
		H = A
		goto r
	case 1:
		goto O
	default:
		goto w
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
n:
	E = 0
	aW = m.G1
	aX = Fn5203(m, l3, l1+l2<<2, b+64, E, b+80, l2, B, aW+77019, E)
	a = m.M
	if aX < E {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		F = Q
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(N)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	F = n
P:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		G = S
		goto R
	}
	aY = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < T {
		goto S
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = T + 1
S:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	G = U
R:
	if l2 != 0 {
		s = G
		i = F
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 != 0 {
		s = G
		i = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, o+104387, b+32)
	a = m.M
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto n
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if H != 0 {
		aa = H
		goto W
	}
	r = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	aa = r
W:
	a4 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ab {
		goto Y
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = ab + 1
Y:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	s = ac
	i = aa
	goto l
O:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	H = q
	goto r
x:
	af = g + 5039
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 104795
	goto C
q:
	ao = Fn5081(m, J)
	a = m.M
	if ao != 0 {
		e = ao
		goto k
	}
	d = 1582
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
K:
	bk = m.Env.PyObject_SetAttr(m, c, ap, i)
	a = m.M
	ar = bk
	goto L
G:
	bo = m.Env.PyObject_SetAttr(m, c, as, e)
	a = m.M
	au = bo
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
D:
	bs = m.Env.PyObject_SetAttr(m, c, ax, s)
	a = m.M
	az = bs
	goto E
F:
	aA = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[361])))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[362])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bt, K, bu)
	a = m.M
	if k == 0 {
		goto aa
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		f = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	f = k
s:
	by = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[363])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aF == 0 {
		goto ab
	}
	bA = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, f)
	a = m.M
	aG = bA
ac:
	if 0 <= aG {
		goto ad
	}
	v = 1586
	w = f
	goto p
aa:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto t
	}
	bv = m.G17
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aC, bw)
	a = m.M
	if bx != 0 {
		goto ae
	}
	d = 1586
	goto a
t:
	aD = Fn5081(m, K)
	a = m.M
	if aD != 0 {
		f = aD
		goto s
	}
	d = 1586
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ab:
	bB = m.Env.PyObject_SetAttr(m, c, aE, f)
	a = m.M
	aG = bB
	goto ac
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		h = aJ
		goto h
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	h = aL
	goto h
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, N, aT, s, O, z, P, A, Q, aU, aV, B, R, C, S int32
	var t, aW, aX, aY, aZ, a0, T, D, E, U, a1, V, W, F, i, j int32
	var a2, a3, a4, a5, X, Y, G, a6, H, a7, n, Z, aa, a8, a9, ba int32
	var ab, c, ac, bb, I, bc, o, ad, ae, bd, be, bf, af, e, bg, bh int32
	var J, K, ag, ah, ai, aj, ak, p, k, al, am, L, an, ao, ap, aq int32
	var ar, d, as, at, au, av, aw, bi, bj, bk, bl, l, ax, ay, az, aA int32
	var aB, f, g, aC, aD, aE, aF, aG, aH, aI, h, u, aJ, aK, v, aL int32
	var aM, q, w, bm, bn, bo, x, aN, aO, y, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aR = m.G1
	Fn5325(m, aR+84046, 839, aR+878)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 84252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+104387, b+32)
	a = m.M
	goto c
B:
	q = i + 2
	goto a
C:
	q = i + 3
	goto a
f:
	Y = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[367])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[368])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a6, H, a7)
	a = m.M
	if n == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
o:
	ac = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[367])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[369])))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bb, I, bc)
	a = m.M
	if o == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		e = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	e = o
p:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G22
	if bg == bh {
		goto F
	}
	ak = b + 60
	p = e
	k = 0
	al = -2147483648
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	L = Fn5318(m, p, ak, al)
	a = m.M
	if k == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ar = 0
	if L != 0 {
		goto H
	}
	f = 0
	g = ar
i:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if f == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	aI = m.G1
	Fn5325(m, aI+84046, 840, aI+878)
	a = m.M
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		r = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		r = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = h
	goto e
s:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 72 + l2<<2
	U = T
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 == 0 {
		q = D
		goto a
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto J
	}
	F = V
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		q = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a3 != 0 {
		goto L
	}
	q = i + 1
	goto a
y:
	aZ = m.G1
	a0 = Fn5429(m, l3, O, b+56, b+72, l2, s, aZ+84252)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto s
m:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aU = m.G1
	aV = Fn5429(m, l3, O, b+56, b+72, l2, s, aU+84252)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a5 == 0 {
		goto C
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto K
	}
	goto f
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	a8 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, aa, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn5328(m, H)
	a = m.M
	if ab == 0 {
		goto b
	}
	c = ab
	goto o
t:
	aB = 0
	f = aB
	g = aB
	goto i
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ae, be)
	a = m.M
	if bf == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn5328(m, I)
	a = m.M
	if af == 0 {
		goto t
	}
	e = af
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
T:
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
	ak = b + 56
	p = J
	k = K
	al = 1
	goto G
H:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		f = L
		g = ar
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto v
	}
	bi = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	l = bi
w:
	if l != 0 {
		goto V
	}
	f = 0
	g = d
	goto i
v:
	if au == 0 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bj != 0 {
		bk = Fn5333(m, c, d)
		a = m.M
		l = bk
		goto w
	}
W:
	bl = Fn5334(m, c, d)
	a = m.M
	l = bl
	goto w
V:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		h = l
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		h = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
	goto k
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a1, b, a2, J, K, Y, a3, a4, p, B, a5, a6, a7, C, Z int32
	var n, aa, e, D, a8, a9, ba, ab, ac, ad, bb, bc, ae, af, ag, ah int32
	var E, L, N, bd, ai, O, d, F, q, f, be, bf, aj, bg, P, ak int32
	var Q, al, am, R, S, an, ao, bh, bi, bj, ap, aq, ar, as, at, G int32
	var au, av, c, aw, ax, ay, bk, bl, az, bm, bn, bo, w, T, U, aA int32
	var aB, aC, bp, bq, x, aD, aE, aF, aG, br, bs, bt, y, aH, g, aI int32
	var bu, V, bv, W, aJ, aK, H, r, s, t, u, v, aL, aM, h, i int32
	var j, k, l, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, z, aX, o int32
	var I, aY, aZ, a0, A int32
	var bw int64
	_, _ = a7, ba
	X = 0
	a1 = m.G0
	b = a1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a2 = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == X {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 20510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104795
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, D+104387, b)
	a = m.M
a:
	a0 = m.G1
	Fn5516(m, a0+20470, 1655, a0+2659)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		A = o
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		A = o
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	if aZ != 0 {
		A = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = o
	goto e
c:
	aX = m.G1
	Fn5516(m, aX+20470, z, aX+2659)
	a = m.M
	o = aa
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = m.G37
	if ad == bb {
		goto z
	}
	bc = m.G32
	if ad != bc {
		goto A
	}
z:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae <= 1073741823 {
		goto B
	}
	O = 0
	d = n
	F = 0
p:
	q = O
	f = 0
C:
	if F != 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G37
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != bf {
		goto E
	}
	if aj <= q {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bg+q<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if ak < 1073741824 {
		am = ak
		R = P
		goto q
	}
	S = P
r:
	av = q + 1
	c = S
F:
	if f == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G10
	bl = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[371])))
	if ay == bk {
		goto G
	}
	bm = m.G38
	if ay != bm {
		goto H
	}
G:
	bn = Fn5674(m, c, az)
	a = m.M
	w = bn
I:
	T = 0
	U = 1660
	if w != 0 {
		goto J
	}
	aA = 0
	r = aA
	s = c
	t = U
	u = T
	v = aA
g:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		h = r
		i = d
		j = t
		k = u
		l = v
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		h = r
		i = d
		j = t
		k = u
		l = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = r
	i = d
	j = t
	k = u
	l = v
d:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if i == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if h == 0 {
		z = j
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		z = j
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		z = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = j
	goto c
K:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
l:
	aa = 0
	e = m.Env.PyList_New(m, aa)
	a = m.M
	if e != 0 {
		goto y
	}
	z = 1659
	goto c
n:
	if l2 != 1 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	n = C
	goto l
o:
	a3 = m.G1
	a4 = Fn5653(m, l3, l1+l2<<2, b+56, b+52, l2, J, a3+20510)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a4 < 0 {
		goto K
	}
	if l2 != 0 {
		n = p
		goto l
	}
	if p != 0 {
		n = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 20510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104795
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, B+104387, b+32)
	a = m.M
	goto a
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto o
A:
	ag = 1660
	ah = 0
	E = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if E != 0 {
		goto N
	}
	L = 0
	h = L
	i = L
	j = ag
	k = ah
	l = L
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	af = 0
	O = af
	d = n
	F = af
	goto p
N:
	N = 0
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ai == N {
		h = N
		i = E
		j = ag
		k = ah
		l = N
		goto d
	}
	O = -1
	d = E
	F = ai
	goto p
O:
	r = g
	s = c
	t = 1659
	u = T
	v = 0
	goto g
P:
	at = 1660
	G = 0
	if f != 0 {
		r = G
		s = f
		t = at
		u = G
		v = G
		goto g
	}
	au = 0
	h = au
	i = d
	j = at
	k = au
	l = G
	goto d
f:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if f != 0 {
		goto Q
	}
	o = e
	goto b
D:
	an = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if an != 0 {
		av = q
		c = an
		goto F
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto f
	}
	bh = m.G27
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn5540(m, ao, bi)
	a = m.M
	if bj == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	S = R
	goto r
E:
	if aj <= q {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		S = Q
		goto r
	}
	am = al
	R = Q
	goto q
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ar <= 1073741823) {
		o = e
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
H:
	bo = m.Env.PyObject_GetItem(m, c, az)
	a = m.M
	w = bo
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
R:
	aC = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if x == 0 {
		r = 0
		s = c
		t = U
		u = T
		v = w
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	br = m.G5
	bs = m.G11
	bt = m.G12
	if x == br {
		goto S
	}
	y = bs
T:
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
U:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g != 0 {
		goto V
	}
	r = 0
	s = c
	t = U
	u = y
	v = w
	goto g
S:
	y = bt
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
W:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu <= V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bv+V<<2))) = g
	H = 0
m:
	if H == 0 {
		q = av
		f = c
		goto C
	}
	goto O
X:
	W = m.Env.PyList_Append(m, e, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		H = W
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		H = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = W
	goto m
}
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, z, N, A, O, aO, aP, B, P, C, Q int32
	var q, aQ, aR, aS, aT, aU, R, D, E, S, aV, T, U, F, h, i int32
	var aW, aX, aY, aZ, V, W, a0, a1, G, a2, k, X, Y, a3, a4, a5 int32
	var Z, d, a6, aa, a7, ab, a8, a9, e, r, ac, ba, bb, H, I, ad int32
	var ae, af, ag, l, ah, j, ai, aj, bc, bd, f, ak, al, am, an, be int32
	var ao, bf, ap, bg, bh, c, s, aq, bi, ar, bj, as, bk, bl, at, bm int32
	var bn, bo, bp, au, av, t, aw, ax, ay, az, aA, aB, J, aC, g, u int32
	var aD, aE, v, aF, aG, n, w, bq, br, bs, x, aH, aI, y, aJ, aK int32
	var aL, o int32
	var bt int64
	_, _ = aS, bs
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aL = m.G1
	Fn5516(m, aL+51253, 2415, aL+2659)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 51293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, w+104387, b+32)
	a = m.M
	goto c
y:
	n = h + 2
	goto b
z:
	n = h + 3
	goto b
f:
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[376])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[377])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a1, G, a2)
	a = m.M
	if k == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
n:
	a6 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[378])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ab == 0 {
		goto B
	}
	a8 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	e = a8
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto D
	}
	if 1073741823 < r {
		goto o
	}
	ac = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G22
	if ba == bb {
		goto E
	}
	l = e
	ah = b + 64 | 4
	j = 0
	ai = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	aj = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	f = Fn5509(m, l, ah, ai)
	a = m.M
	if j == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[381])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ap == 0 {
		goto G
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bg
H:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto I
	}
	if 1073741823 < s {
		goto q
	}
	aq = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bi = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[382])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if as == 0 {
		goto J
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+8445)
	a = m.M
	if bl != 0 {
		goto i
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		t = at
		goto r
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		goto i
	}
	bn = m.G1
	bo = m.G18
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+40250)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	J = c
s:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a:
	aC = m.G1
	Fn5516(m, aC+51253, 2424, aC+2659)
	a = m.M
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = g
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		o = g
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = g
	goto e
t:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto K
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
L:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto L
	}
	F = T
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = F
	i = b + 56 + F<<2
M:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aW == 0 {
		n = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aX != 0 {
		goto N
	}
	n = h + 1
	goto b
v:
	aT = m.G1
	aU = Fn5653(m, l3, L, b+64, b+56, l2, p, aT+51293)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aO = m.G1
	aP = Fn5653(m, l3, L, b+64, b+56, l2, p, aO+51293)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
N:
	aY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aZ == 0 {
		goto z
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto M
	}
	goto f
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto S
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, Y, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	Z = Fn5519(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto n
B:
	a9 = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	e = a9
	goto C
D:
	if 1073741823 < r {
		goto a
	}
	az = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto a
	}
	J = d
	goto s
E:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = H
	ah = b + 64
	j = I
	ai = 4
	goto F
G:
	bh = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bh
	goto H
I:
	if 1073741823 < s {
		goto a
	}
	ay = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay == 0 {
		J = f
		goto s
	}
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		g = t
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		g = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = t
	goto j
J:
	au = 0
	av = m.Env.PyObject_Call(m, c, ar, au)
	a = m.M
	if av == au {
		goto i
	}
	t = av
	goto r
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+104387, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn5905(m, aN+88529, 1083, aN+1278)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+104387, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G22
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn5898(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[387])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[388])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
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
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn5962(m, l3, U, b+64, b+80, l2, p, aU+89259)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn5962(m, l3, U, b+64, b+80, l2, p, aP+89259)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn5905(m, ay+88529, 1087, ay+1278)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn5905(m, ax+88529, 1088, ax+1278)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+104387, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn5905(m, aN+88867, 1141, aN+1278)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+104387, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G22
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn5898(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[387])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[388])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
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
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn5962(m, l3, U, b+64, b+80, l2, p, aU+89259)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn5962(m, l3, U, b+64, b+80, l2, p, aP+89259)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn5905(m, ay+88867, 1145, ay+1278)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn5905(m, ax+88867, 1146, ax+1278)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, f, x, y, H, z, I, aF, aG, J, aH, K, aI, L int32
	var g, aJ, aK, N, aL, aM, aN, aO, O, aP, aQ, aR, aS, P, aT, aU int32
	var aV, aW, Q, aX, aY, aZ, A, a0, B, R, C, S, a1, c, a2, T int32
	var U, a3, V, a4, a5, W, D, a6, a7, X, h, a8, a9, ba, bb, bc int32
	var E, bd, be, Y, d, bf, Z, bg, i, aa, ab, j, ac, ad, ae, af int32
	var k, ag, ah, l, ai, aj, n, ak, al, bh, o, am, bi, an, bj, bk int32
	var ao, p, bl, bm, bn, q, ap, aq, r, ar, as, s, at, au, t, av int32
	var aw, u, ax, ay, v, az, aA, w, aB, aC, aD, e int32
	var F, bo, bp, bq, br int64
	_, _ = ba, bn
	G = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	f = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == G {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 33060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, h+104387, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aD = m.G1
	Fn6105(m, aD+32905, 171, aD+2765)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 33060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21106
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+104387, b+32)
	a = m.M
	goto d
c:
	bf = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Z {
		goto y
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Z + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bh = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		e = bh
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = m.G5
	if 1073741823 < am {
		e = bi
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	bj = m.G5
	if an != 0 {
		e = bj
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bk = m.G5
	e = bk
	goto b
u:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	if 1073741823 < E {
		goto z
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = E + 1
z:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	d = Y
	goto c
v:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	E = bc
	goto u
p:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	a1 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c < 1073741824 {
		goto C
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
D:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	D = a3
E:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	if 1073741823 < D {
		goto v
	}
	a7 = m.G5
	X = D + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = X
	E = X
	goto u
q:
	aF = m.G1
	aG = Fn6151(m, l3, l1+l2<<2, b+64, b+96, l2, x, aF+33060)
	a = m.M
	if aG < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J != 0 {
		g = J
		goto F
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
G:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	g = L
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < N {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = N + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		goto J
	}
	aO = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto K
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
K:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		goto L
	}
	aS = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < P {
		goto M
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = P + 1
M:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
L:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV != 0 {
		goto N
	}
	aW = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Q {
		goto O
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Q + 1
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
N:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aZ == 0 {
		ao = l2
		goto s
	}
	A = l2 + 1
	if A == 2 {
		d = g
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+A<<2)))
	if a0 == 0 {
		ao = A
		goto s
	}
	d = g
	goto c
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto q
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto r
R:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	if c < 1073741822 {
		goto S
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	goto v
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if c != 1073741823 {
		goto R
	}
	goto D
S:
	a5 = m.G5
	W = c + 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	D = W
	goto E
}
func Fn6983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, z, k, R, A, S, B, T, C, U, D, V, E, W int32
	var aT, aU, F, X, G, Y, H, Z, I, aa, J, ab, l, aV, aW, aX int32
	var aY, aZ, ac, K, ad, L, a0, ae, af, N, d, e, a1, a2, a3, a4 int32
	var ag, ah, n, ai, a5, a6, a7, aj, a8, c, a9, ba, bb, O, P, ak int32
	var al, am, an, ao, g, ap, f, aq, ar, as, at, au, av, h, o, aw int32
	var ax, p, ay, az, q, aA, aB, r, aC, aD, s, aE, aF, i, t, bc int32
	var bd, be, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, y, aO int32
	var aP, aQ, j int32
	var aR, bf, bg, bh int64
	_, _, _ = aX, a7, be
	Q = 0
	aS = m.G0
	b = aS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	z = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	if l3 == Q {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 97070
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, l+104387, b+16)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn6807(m, aQ+96956, 337, aQ+839)
	a = m.M
	j = 0
d:
	m.G0 = b + 144
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 97070
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 21106
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+104387, b+48)
	a = m.M
	goto b
z:
	i = e + 2
	goto a
A:
	i = e + 3
	goto a
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if n != 0 {
		goto B
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 32053
	a5 = m.G14
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, ai+50000, b)
	a = m.M
C:
	av = m.G1
	Fn6807(m, av+96956, 337, av+839)
	a = m.M
	h = 0
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = h
	goto d
t:
	ac = (1 - l2) & 3
	if ac == 0 {
		N = l2
		goto E
	}
	K = b + 112 + l2<<2
	ad = ac
	L = l2
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 112 + N<<2
	e = N
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == 0 {
		i = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a2 != 0 {
		goto H
	}
	i = e + 1
	goto a
w:
	aY = m.G1
	aZ = Fn6927(m, l3, R, b+80, b+112, l2, k, aY+97070)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aT = m.G1
	aU = Fn6927(m, l3, R, b+80, b+112, l2, k, aT+97070)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto t
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	goto r
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	goto s
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a4 == 0 {
		goto A
	}
	ag = e + 4
	if ag != 5 {
		d = d + 16
		e = ag
		goto G
	}
	goto e
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G22
	if ba == bb {
		goto T
	}
	ao = -2147483647
	g = c
	ap = b + 84
	f = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aq = Fn6806(m, g, ap, ao)
	a = m.M
	if f == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aq != 0 {
		h = aq
		goto D
	}
	goto C
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ao = 2
	g = O
	ap = b + 80
	f = P
	goto U
}
func Fn8092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, O, aV, D, E, P, aW, aX, Q, aY, t, R, F, aZ, u int32
	var a0, a1, a2, v, S, T, G, U, a3, w, V, H, W, o, a4, I int32
	var a5, p, X, x, a6, a7, a8, y, Y, Z, aa, ab, a9, ba, bb, ac int32
	var g, bc, ad, bd, ae, be, bf, c, af, ag, ah, ai, J, bg, bh, d int32
	var aj, ak, al, bi, K, bj, q, am, an, bk, bl, bm, ao, e, bn, bo int32
	var L, N, ap, aq, ar, as, h, f, at, au, bp, l, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, j, i, k, aJ, aK, z int32
	var A, aL, aM, n, aN, aO, aP, r, B, aQ, aR, C, aS, aT, s int32
	var bq int64
	_, _ = a2, a8
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bq = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 37402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104795
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+104387, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	aa = m.G1
	Fn7978(m, aa+37305, 67, aa+1015)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		s = r
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		s = r
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = r
	goto d
a:
	aP = m.G1
	Fn7978(m, aP+37305, 68, aP+1015)
	a = m.M
	r = 0
	goto n
h:
	bc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[402])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ae == 0 {
		goto A
	}
	be = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	c = be
B:
	if c != 0 {
		goto C
	}
	af = 0
	j = af
	i = g
	k = af
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if k == 0 {
		n = j
		goto i
	}
	z = j
	A = k
D:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		n = z
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		n = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = z
i:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto F
	}
	a9 = m.G17
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	ac = Fn7981(m, I)
	a = m.M
	if ac == 0 {
		goto a
	}
	g = ac
	goto h
j:
	W = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[400])))
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[401])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if p == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		g = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
	g = p
	goto h
l:
	if l2 != 1 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a3 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[399])))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	H = w
	goto j
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
m:
	aW = m.G1
	aX = Fn8079(m, l3, l1+l2<<2, b+64, b+56, l2, D, aW+37402)
	a = m.M
	if aX < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q != 0 {
		F = Q
		goto I
	}
	aY = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[399])))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	F = t
I:
	if l2 != 0 {
		H = F
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ != 0 {
		H = F
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 37402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+104387, b+32)
	a = m.M
	goto e
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	goto m
A:
	bf = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	c = bf
	goto B
C:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
L:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	d = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), J)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if d == 0 {
		z = J
		A = c
		goto D
	}
	al = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[400])))
	K = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[404])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bi, K, bj)
	a = m.M
	if q == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		e = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	e = q
r:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn == bo {
		goto N
	}
	h = c
	f = 0
	at = b + 64 | 4
	au = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bp = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[405])))
	if l == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
Q:
	aw = m.Env.PyObject_Vectorcall(m, h, at, au, l)
	a = m.M
	if f == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aw == 0 {
		goto a
	}
	r = aw
	goto n
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bk = m.G17
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, an, bl)
	a = m.M
	if bm != 0 {
		goto R
	}
	j = 0
	i = d
	k = c
	goto b
w:
	ao = Fn7981(m, K)
	a = m.M
	if ao != 0 {
		e = ao
		goto r
	}
	j = 0
	i = d
	k = c
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	h = L
	f = N
	at = b + 64
	au = 2
	goto O
P:
	if f == 0 {
		j = e
		i = d
		k = h
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		j = e
		i = d
		k = h
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		j = e
		i = d
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	i = d
	k = h
	goto b
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aR, b, aS, G, H, P, I, aT, aU, k, u, aV, aW, aX, v int32
	var Q, h, w, f, R, aY, S, aZ, T, a0, x, a1, a2, a3, U, V int32
	var a4, c, y, a5, W, a6, a7, a8, X, a9, ba, Y, bb, Z, aa, ab int32
	var ac, l, ad, ae, bc, bd, J, K, af, ag, be, z, A, r, L, N int32
	var o, ah, ai, aj, ak, B, d, e, bf, g, al, am, an, p, ao, ap int32
	var bg, bh, bi, aq, bj, bk, n, ar, as, at, au, bl, av, aw, ax, ay int32
	var az, aA, q, C, aB, aC, s, aD, aE, i, aF, aG, aH, aI, D, aJ int32
	var aK, E, aL, aM, aN, j, F, aO, aP, aQ, t int32
	var bm int64
	_, _, _ = aX, a3, a8
	O = 0
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	aS = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	if l3 == O {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 10069
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 104795
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+104387, b+16)
	a = m.M
a:
	aQ = m.G1
	Fn8287(m, aQ+10040, 189, aQ+1665)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		t = j
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		t = j
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = j
	goto d
c:
	aN = m.G1
	Fn8287(m, aN+10040, 195, aN+1665)
	a = m.M
	j = w
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	y = 0
	if c == y {
		i = y
		goto e
	}
	a5 = m.G5
	if c != a5 {
		goto C
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 14935
	a6 = m.G4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, W+104551, b)
	a = m.M
	i = y
e:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if i == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
D:
	a4 = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = a4
	goto q
E:
	if k == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	f = m.Env.PySet_New(m, w)
	a = m.M
	if f == w {
		goto c
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	aY = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[407])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if T == R {
		goto D
	}
	a0 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = a0
	goto q
o:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	h = v
	goto i
p:
	I = 0
	aT = m.G1
	aU = Fn8405(m, l3, l1+l2<<2, b+72, I, b+80, l2, G, aT+10069, I)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU < I {
		goto E
	}
	if l2 != 0 {
		h = k
		goto i
	}
	if k != 0 {
		h = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 10069
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 104795
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+104387, b+48)
	a = m.M
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto p
C:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G10
	ba = m.G1
	if X == a9 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[408])))
	bb = m.G38
	if X != bb {
		goto I
	}
H:
	Z = m.Env.PyDict_Size(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto J
	}
	r = c
	L = Z
	N = 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		i = y
		goto e
	}
	o = r
	ah = L
	ai = N
K:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	d = B
	e = B
u:
	bf = Fn8436(m, o, ah, b+92, b+84, b+88, ai)
	a = m.M
	switch bf + 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e == an {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if bh&16 == 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto v
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	n = bj
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n == 0 {
		q = g
		C = p
		goto l
	}
	ar = Fn8425(m, n, p)
	a = m.M
	if ar < 0 {
		q = g
		C = p
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	if ar == au {
		d = g
		e = p
		goto u
	}
	bl = m.Env.PySet_Add(m, f, g)
	a = m.M
	if bl == 0 {
		d = g
		e = p
		goto u
	}
	q = g
	C = p
l:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	s = C
O:
	if s == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	i = o
	goto e
y:
	o = l
	ah = 0
	ai = ac
	goto K
I:
	if Y == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = 0
	l = m.Env.PyObject_VectorcallMethod(m, Y, b+72, int32(-2147483647), ac)
	a = m.M
	if l != 0 {
		goto Q
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	i = ad
	goto e
J:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + ab
	r = c
	L = Z
	N = ab
	goto s
f:
	r = z
	L = A
	N = 0
	goto s
P:
	be = m.Env.PyObject_GetIter(m, c)
	a = m.M
	z = be
	A = 0
	goto f
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = m.G32
	if ae == bc {
		goto y
	}
	bd = m.G37
	if ae == bd {
		goto y
	}
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	K = 0
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		z = J
		A = K
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		z = J
		A = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = J
	A = K
	goto f
L:
	if d == 0 {
		s = e
		goto O
	}
	q = d
	C = e
	goto l
M:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if d == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if e != 0 {
		goto R
	}
	j = f
	goto b
v:
	bk = m.Env.PyObject_GetAttr(m, h, g)
	a = m.M
	n = bk
	goto N
R:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(az <= 1073741823) {
		j = f
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = f
	goto b
}
func Fn8732(m *base.Module, l0 int32) {
	a := m.M
	var ac, ad, ae, af, ag, ah, ai, b, t, u, c, v, w, d, x, y int32
	var e, z, A, f, B, C, g, D, E, h, F, G, i, H, I, j int32
	var J, K, k, L, N, l, O, P, n, Q, R, o, S, T, p, U int32
	var V, q, W, X, r, Y, Z, aj, aa, s, ak, ab, al int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+196))
	if ad == 0 {
		goto a
	}
	ae = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ae != 0 {
		goto a
	}
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != af+4717 {
		goto a
	}
	ai = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ai != 0 {
		goto r
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[409])))
	if 7 < s {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ak != 84 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[409]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ab+873060+s<<2+3096))) = l0
	return
r:
	return
s:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+160))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto r
}
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, R, aY, u, S, F, T, G, U, H, aZ, a0, I, V, J int32
	var W, v, a1, a2, a3, K, a4, a5, X, L, N, Y, a6, Z, aa, O int32
	var l, n, a7, a8, a9, ba, ab, ac, e, c, bb, P, bc, p, ad, ae int32
	var bd, be, bf, af, h, ag, ah, ai, w, aj, bg, bh, i, ak, al, am int32
	var an, bi, bj, o, ao, ap, aq, x, ar, as, at, au, av, bk, bl, j int32
	var aw, ax, ay, y, z, az, aA, aB, aC, aD, aE, aF, q, A, r, aG int32
	var aH, aI, aJ, aK, aL, d, aM, Q, aN, f, g, aO, aP, k, B, aQ int32
	var aR, s, C, bm, bn, bo, D, aS, aT, E, aU, aV, aW, t int32
	var bp int64
	_, _ = a3, bo
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto j
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+104387, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aW = m.G1
	Fn8637(m, aW+83471, 928, aW+2181)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+104387, b+32)
	a = m.M
	goto d
y:
	s = l + 2
	goto b
z:
	s = l + 3
	goto b
g:
	ac = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[412])))
	P = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[413])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if p == 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		h = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	h = p
l:
	ag = m.Env.PyObject_IsInstance(m, e, h)
	a = m.M
	if ag != -1 {
		goto B
	}
	aE = h
	aF = 929
C:
	q = 0
	A = aE
	r = aF
D:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if q == 0 {
		d = r
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		d = r
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		d = r
		goto a
	}
	aK = q
	aL = r
E:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	d = aL
a:
	aM = m.G1
	Fn8637(m, aM+83471, d, aM+2181)
	a = m.M
	Q = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == Q {
		k = Q
		goto i
	}
	f = aN
	g = Q
c:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		k = g
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		k = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		t = k
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = k
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto f
n:
	X = (2 - l2) & 3
	if X == 0 {
		O = l2
		goto F
	}
	L = l2
	N = b + 72 + l2<<2
	Y = X
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a6 == 0 {
		s = L
		goto b
	}
	Z = L + 1
	aa = Y + -1
	if aa != 0 {
		L = Z
		N = N + 4
		Y = aa
		goto G
	}
	O = Z
F:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = O
	n = b + 72 + O<<2
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		s = l
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a8 != 0 {
		goto I
	}
	s = l + 1
	goto b
v:
	K = 0
	a4 = m.G1
	a5 = Fn8768(m, l3, S, b+56, K, b+72, l2, u, a4+83556, K)
	a = m.M
	if a5 < K {
		goto d
	}
	goto n
j:
	if l2 != 2 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto g
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	aZ = m.G1
	a0 = Fn8768(m, l3, S, b+56, H, b+72, l2, u, aZ+83556, H)
	a = m.M
	if a0 < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto n
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto k
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ba == 0 {
		goto z
	}
	ab = l + 4
	if ab != 2 {
		l = ab
		n = n + 16
		goto H
	}
	goto g
A:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ae, be)
	a = m.M
	if bf != 0 {
		goto N
	}
	d = 929
	goto a
o:
	af = Fn8640(m, P)
	a = m.M
	if af != 0 {
		h = af
		goto l
	}
	d = 929
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
B:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag == 0 {
		goto O
	}
	if 1073741823 < w {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
P:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bh, b+56, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i != 0 {
		goto Q
	}
	d = 930
	goto a
r:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	f = c
	g = aD
	goto c
O:
	if 1073741823 < w {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
R:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ay = 932
	if j == 0 {
		d = ay
		goto a
	}
	y = Fn8866(m, j, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if y == 0 {
		goto S
	}
	if 1073741823 < z {
		f = c
		g = y
		goto c
	}
	az = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az == 0 {
		aC = j
		aD = y
		goto r
	}
	f = c
	g = y
	goto c
Q:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
T:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	o = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aq = 930
	if o == 0 {
		aE = i
		aF = aq
		goto C
	}
	x = Fn8866(m, i, o)
	a = m.M
	if x == 0 {
		q = o
		A = i
		r = aq
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		f = c
		g = x
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		f = c
		g = x
		goto c
	}
	aC = o
	aD = x
	goto r
S:
	if 1073741823 < z {
		d = ay
		goto a
	}
	aA = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	aB = 932
	if aA != 0 {
		d = aB
		goto a
	}
	aK = j
	aL = aB
	goto E
}
func Fn8873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, f, aP, g, aQ, y, N, aR, aS, z, O, A, B, C, P int32
	var Q, D, E, R, aT, S, T, aU, aV, F, U, G, V, aW, W, aX int32
	var aY, X, aZ, Y, a0, Z, h, aa, i, ab, j, ac, a1, ad, a2, ae int32
	var k, af, a3, ag, a4, ah, l, ai, aj, H, I, a5, ak, al, J, c int32
	var d, a6, a7, a8, a9, am, n, an, ba, bb, bc, bd, be, K, bf, bg int32
	var bh, bi, bj, ao, bk, o, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, bl, aA, bm, bn, p, bo, bp, bq, e, q, br, bs, bt, r, aB int32
	var aC, s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM int32
	var aN, x int32
	var L, bu, bv, bw int64
	_, _, _, _ = be, bi, bq, bt
	aO = m.G0
	b = aO - 160
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	f = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	bu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 104795
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, p+104387, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if v == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if w == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aN = m.G1
	Fn8637(m, aN+40642, 959, aN+2181)
	a = m.M
	x = 0
j:
	m.G0 = b + 160
	return x
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 104795
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, q+104387, b+64)
	a = m.M
	goto a
u:
	e = c + 2
	goto b
v:
	e = c + 3
	goto b
w:
	bj = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ao {
		goto x
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ao + 1
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = m.G5
	if 1073741823 < az {
		x = bl
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	bm = m.G5
	if aA != 0 {
		x = bm
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bn = m.G5
	x = bn
	goto j
l:
	if l2 != 1 {
		goto t
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 40659
	bf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, K+91793, b)
	a = m.M
	goto a
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	if aS&4 == 0 {
		goto y
	}
	z = l2 << 2
	O = l1 + z
	A = b + 96 + z
	B = 0
z:
	C = B << 2
	P = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q == 0 {
		goto A
	}
	D = b + 128 + z
	E = A + 4
	R = Q
B:
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if aT == P {
		goto C
	}
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if T != 0 {
		D = D + S
		E = E + S
		R = T
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aU = m.G1
	aV = Fn8770(m, P, b+96, A, b+156, aU+40659)
	a = m.M
	switch aV + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto D
	}
r:
	W = B + 1
	if W != g {
		B = W
		goto z
	}
E:
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if X != 0 {
		h = X
		goto F
	}
	aZ = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Y {
		goto G
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = Y + 1
G:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	h = Z
F:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aa != 0 {
		j = aa
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	j = i
H:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		k = ac
		goto J
	}
	a1 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ad {
		goto K
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ad + 1
K:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	k = ae
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af != 0 {
		l = af
		goto L
	}
	a3 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ag {
		goto M
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
M:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	l = ah
L:
	if 0 < l2 {
		goto d
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		J = l2
		goto N
	}
	aj = ai
	H = l2
	I = b + 128 + l2<<2
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		e = H
		goto b
	}
	ak = H + 1
	al = aj + -1
	if al != 0 {
		aj = al
		H = ak
		I = I + 4
		goto O
	}
	J = ak
N:
	if uint32(l2+2) < 3 {
		goto d
	}
	c = J
	d = b + 128 + J<<2
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 == 0 {
		e = c
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a7 != 0 {
		goto Q
	}
	e = c + 1
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	goto m
y:
	aX = m.G1
	aY = Fn8772(m, l3, b+96, b+128, l2, g, aX+40659, 1)
	a = m.M
	if aY < 0 {
		goto a
	}
	goto E
D:
	G = *(*int32)(unsafe.Add(a, uint32(O+C)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
S:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+128+aW<<2))) = G
	goto r
C:
	F = *(*int32)(unsafe.Add(a, uint32(O+C)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	goto r
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n != 0 {
		goto w
	}
	an = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, an+91793, b+48)
	a = m.M
	goto a
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a8 == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a9 == 0 {
		goto v
	}
	am = c + 4
	if am != 1 {
		c = am
		d = d + 16
		goto P
	}
	goto d
	goto d
}
func Fn8874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, aZ, b, c, h, U, C, D, V, a0, a1, W, a2, X, a3, Y int32
	var E, Z, a4, aa, a5, ab, F, ac, i, ad, G, ae, a6, af, a7, ag int32
	var H, ah, a8, ai, a9, aj, I, ak, ba, al, bb, am, J, bc, j, bd int32
	var be, bf, k, an, ao, K, ap, bg, l, bh, aq, bi, bj, n, ar, bk int32
	var d, bl, as, bm, at, bn, e, L, N, O, P, Q, R, bo, S, o int32
	var au, av, p, aw, ax, q, ay, az, r, aA, aB, s, aC, aD, t, aE int32
	var aF, u, aG, aH, aI, aJ, v, bp, bq, br, w, aK, aL, x, aM, aN int32
	var y, aO, aP, z, aQ, aR, A, aS, aT, B, aU, aV, aW, aX, aY, f int32
	var T, bs, bt, bu, bv int64
	_, _ = bf, br
	g = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		f = g
		goto a
	}
	h = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, v+104387, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aY = m.G1
	Fn8637(m, aY+40642, 973, aY+2181)
	a = m.M
	f = g
a:
	m.G0 = b + 128
	return f
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = Fn8875(m, bo, N, L, O, Q, R, P, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		f = S
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		f = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = S
	goto a
r:
	if l2 != 1 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	bg = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(bg)))
	if l < 1073741824 {
		goto A
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
u:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	n = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	bk = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	if d < 1073741824 {
		goto C
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
v:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
w:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	L = e
	N = e
	O = n
	P = e
	Q = e
	R = e
	goto j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
s:
	a0 = m.G1
	a1 = Fn8768(m, l3, l1+l2<<2, b+64, c, b+96, l2, C, a0+40659, 1)
	a = m.M
	if a1 < 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W != 0 {
		E = W
		goto D
	}
	a2 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < X {
		goto E
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = X + 1
E:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	E = Y
D:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		F = Z
		goto F
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto G
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
G:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	F = ab
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		G = ac
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	G = i
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae != 0 {
		H = ae
		goto J
	}
	a6 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < af {
		goto K
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = af + 1
K:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	H = ag
J:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah != 0 {
		I = ah
		goto L
	}
	a8 = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ai {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ai + 1
M:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	I = aj
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ak != 0 {
		J = ak
		goto N
	}
	ba = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < al {
		goto O
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = al + 1
O:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	J = am
N:
	if l2 != 0 {
		L = F
		N = E
		O = G
		P = J
		Q = H
		R = I
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc != 0 {
		L = F
		N = E
		O = G
		P = J
		Q = H
		R = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+104387, b+32)
	a = m.M
	goto c
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto s
A:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if l == 1073741823 {
		goto u
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = l + 2
	goto u
Q:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if 1073741821 < d {
		goto w
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = d + 3
	goto w
C:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if d != 1073741823 {
		goto Q
	}
	goto v
	goto v
}
func Fn9034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a9, d, U, ba, H, bb, v, V, bc, W, X, bd, be, bf, I, bg int32
	var w, J, Y, bh, bi, bj, K, Z, bk, bl, b, bm, L, aa, bn, bo int32
	var c, ab, bp, N, bq, x, ac, ad, br, bs, bt, ae, i, bu, af, bv int32
	var ag, bw, bx, e, ah, ai, aj, by, bz, ak, bA, bB, al, am, an, ao int32
	var ap, n, aq, bC, O, bD, y, ar, as, bE, bF, bG, at, j, bH, au int32
	var bI, av, bJ, bK, t, aw, ax, bL, bM, P, Q, ay, az, aA, aB, u int32
	var z, aC, aD, aE, o, aF, aG, aH, aI, aJ, aK, aL, aM, B, aN, bN int32
	var bO, bP, C, aO, aP, aQ, aR, D, R, S, aS, aT, E, F, aU, aV int32
	var p, q, aW, aX, aY, aZ, k, l, a0, bQ, T, bR, A, a1, a2, bS int32
	var bT, bU, a3, f, g, h, a4, r, s, G, a5, a6, a7, a8 int32
	a9 = m.G0
	d = a9 - 48
	m.G0 = d
	U = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[424])))
	H = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[425])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if v == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if V < 1073741824 {
		goto z
	}
	bc = m.G5
	if v == bc {
		goto b
	}
i:
	aZ = 0
	k = aZ
	l = aZ
c:
	a0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[424])))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[425])))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, T, bR)
	a = m.M
	if A == 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		r = k
		s = l
		G = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	r = k
	s = l
	G = A
d:
	if r == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	m.G0 = d + 48
	return G
a:
	a4 = m.G1
	Fn8910(m, a4+3990, h, a4+1306)
	a = m.M
	r = f
	s = g
	G = 0
	goto d
j:
	aY = 0
	f = aY
	g = aY
	h = 143
	goto a
b:
	bj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[426])))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		b = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[426])))
	b = bl
B:
	bm = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[427])))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		c = L
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[427])))
	c = bo
C:
	ab = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[424])))
	N = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[428])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bp, N, bq)
	a = m.M
	if x == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		i = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
	i = x
k:
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[429])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == 0 {
		goto E
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, i, af)
	a = m.M
	e = bw
F:
	if e != 0 {
		goto G
	}
	aQ = i
	aR = 146
H:
	D = aQ
	R = 0
	S = aR
I:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if e == 0 {
		p = R
		q = S
		goto g
	}
	E = R
	F = S
J:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		p = E
		q = F
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		p = E
		q = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = E
	q = F
g:
	if p == 0 {
		f = b
		g = c
		h = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		f = b
		g = c
		h = q
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		f = b
		g = c
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = b
	g = c
	h = q
	goto a
m:
	if 1073741823 < J {
		goto n
	}
	Y = J + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bh = m.G5
	if w != bh {
		goto i
	}
	goto b
y:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto K
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, X, be)
	a = m.M
	if bf == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	I = Fn8913(m, H)
	a = m.M
	if I == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	w = I
	J = bg
	goto m
z:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	w = v
	J = W
	goto m
n:
	bi = m.G5
	if w != bi {
		goto i
	}
	goto b
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	br = m.G17
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ad, bs)
	a = m.M
	if bt != 0 {
		goto L
	}
	f = b
	g = c
	h = 146
	goto a
o:
	ae = Fn8913(m, N)
	a = m.M
	if ae != 0 {
		i = ae
		goto k
	}
	f = b
	g = c
	h = 146
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
E:
	bx = m.Env.PyObject_GetAttr(m, i, af)
	a = m.M
	e = bx
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	aj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bz
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = 25
	an = 31
	ao = 2
	ap = 7
	n = Fn9032(m, d+16, 5, bA+bB<<1+8, al<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(al)>>(uint(ao)%32))&ap|(ak<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(ak)>>(uint(ao)%32))&ap))
	a = m.M
	if n == 0 {
		E = 0
		F = 147
		goto J
	}
	aq = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[424])))
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[428])))
	bD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bC, O, bD)
	a = m.M
	if y == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		j = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	j = y
q:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[432])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto N
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, j, au)
	a = m.M
	t = bJ
O:
	if t != 0 {
		goto P
	}
	D = n
	R = j
	S = 147
	goto I
r:
	aQ = n
	aR = 147
	goto H
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Q
	}
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	at = Fn8913(m, O)
	a = m.M
	if at == 0 {
		goto r
	}
	j = at
	goto q
N:
	bK = m.Env.PyObject_GetAttr(m, j, au)
	a = m.M
	t = bK
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G22
	if bL == bM {
		goto R
	}
	u = 0
	z = e
	aC = d + 8
	aD = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	aE = 0
	o = Fn8906(m, z, aC, aD, aE)
	a = m.M
	if u == aE {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	B = 146
	if o == 0 {
		f = b
		g = c
		h = B
		goto a
	}
	aN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[424])))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[425])))
	bP = m.Env.PyDict_SetItem(m, bN, bO, o)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP < 0 {
		goto T
	}
	if 1073741823 < C {
		k = b
		l = c
		goto c
	}
	aO = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		k = b
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = b
	l = c
	goto c
R:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
V:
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
	u = Q
	z = P
	aC = d + 4
	aD = 3
	goto S
T:
	if 1073741823 < C {
		f = b
		g = c
		h = B
		goto a
	}
	aP = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		f = b
		g = c
		h = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = b
	g = c
	h = B
	goto a
A:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto x
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, a2, bT)
	a = m.M
	if bU != 0 {
		goto W
	}
	f = k
	g = l
	h = 149
	goto a
x:
	a3 = Fn8913(m, T)
	a = m.M
	if a3 != 0 {
		r = k
		s = l
		G = a3
		goto d
	}
	f = k
	g = l
	h = 149
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
}
