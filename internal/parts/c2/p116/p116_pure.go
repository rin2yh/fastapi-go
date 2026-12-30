//go:build !arm64 && !amd64

package p116

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115"
	"unsafe"
)

func Fn747(m *base.Module) int32 {
	a := m.M
	var ab, b, A, c, q, ac, ad, ae, af, ag, B, r, ah, ai, aj, ak int32
	var al, C, l, am, an, ao, ap, aq, ar, D, n, as, at, au, av, aw int32
	var ax, E, d, ay, az, aA, aB, aC, F, aD, aE, aF, aG, G, g, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, H, e, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, I, f, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var J, s, ba, bb, bc, bd, be, K, o, bf, bg, bh, bi, bj, bk, L int32
	var t, bl, bm, bn, bo, bp, N, i, bq, br, bs, bt, bu, bv, bw, bx int32
	var O, h, by, bz, bA, bB, bC, bD, bE, bF, bG, P, j, bH, bI, bJ int32
	var bK, bL, bM, bN, Q, p, bO, bP, bQ, bR, bS, bT, R, u, bU, bV int32
	var bW, bX, bY, S, v, bZ, b0, b1, b2, b3, T, k, b4, b5, b6, b7 int32
	var b8, b9, ca, U, w, cb, cc, cd, ce, cf, V, W, X, y, Y, z int32
	var Z, aa, x int32
	ab = m.G0
	b = ab - 112
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	q = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	B = Fn762(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5]))) = B
	if B == 0 {
		goto a
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	C = Fn762(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))) = C
	if C == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	D = Fn762(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	E = Fn762(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	G = Fn762(m, b+60, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	H = Fn762(m, b+56, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	I = Fn762(m, b+52, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = I
	if I == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	J = Fn762(m, b+48, b+80, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	K = Fn762(m, b+44, b+80, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43]))) = K
	if K == 0 {
		goto a
	}
	o = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	L = Fn762(m, b+40, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	N = Fn762(m, b+36, b+80, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	O = Fn762(m, b+32, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))) = O
	if O == 0 {
		goto a
	}
	h = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	P = Fn762(m, b+28, b+80, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))) = P
	if P == 0 {
		goto a
	}
	j = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	Q = Fn762(m, b+24, b+80, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	R = Fn762(m, b+20, b+80, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	S = Fn762(m, b+16, b+80, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	T = Fn762(m, b+12, b+80, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	U = Fn762(m, b+8, b+80, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	V = Fn762(m, b+4, b+80, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[87]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		x = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	y = 0
	if X == y {
		aa = y
		goto c
	}
	x = y
b:
	m.G0 = b + 112
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		x = A
		goto b
	}
	z = -1
	Z = Y + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		x = z
		goto b
	}
	aa = z
	goto c
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a6, b, D, E, F, X, G, Y, H, Z, I, aa, J, ab, a7 int32
	var a8, ac, a9, ad, ba, ae, h, bb, K, bc, L, bd, N, be, l, af int32
	var O, P, ag, Q, ah, R, ai, S, aj, bf, ak, bg, al, i, bh, am int32
	var an, bi, bj, bk, e, ao, n, T, U, V, W, ap, bl, aq, ar, d int32
	var bm, bn, as, at, au, av, c, aw, ax, ay, az, aA, bo, o, bp, bq int32
	var aB, br, p, aC, aD, j, aE, aF, aG, aH, aI, aJ, f, q, aK, aL int32
	var r, aM, aN, s, aO, aP, t, aQ, aR, u, aS, aT, v, w, bs, bt int32
	var bu, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, B, a2, a3 int32
	var a4, k int32
	var a5, bv, bw, bx, g int64
	_, _, _, _ = bh, bk, bm, bu
	C = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	D = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == C {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 15914
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	am = i + 6718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 4 {
		goto C
	}
	an = 5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, i+124398, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	a4 = m.G1
	Fn992(m, a4+15880, 79, a4+4056)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 15914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+124398, b+32)
	a = m.M
	goto f
a:
	ao = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
	if ap < 1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bl != 56 {
		goto v
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92]))) = ar
	d = *(*int32)(unsafe.Add(a, uint32(aq+954676+ar<<2)+908))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bm = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
J:
	bo = m.G2
	o = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	p = Fn1101(m, bp, bo+411, bq, c, aB, aB, br)
	a = m.M
	if p == 0 {
		j = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		f = p
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = p
		goto w
	}
	f = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = f
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		k = f
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = f
	goto c
p:
	switch l2 + -4 {
	case 0:
		O = C
		goto x
	case 1:
		goto K
	default:
		goto z
	}
q:
	a7 = m.G1
	a8 = Fn1090(m, l3, l1+l2<<2, b+64, b+96, l2, E, a7+15914)
	a = m.M
	if a8 < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		h = ac
		goto L
	}
	a9 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ad {
		goto M
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	h = ae
L:
	if 3 < uint32(l2) {
		e = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb != 0 {
		goto N
	}
	v = l2
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto q
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto r
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto s
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto t
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto u
N:
	K = l2 + 1
	if K == 4 {
		e = h
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bc == 0 {
		v = K
		goto d
	}
	L = l2 + 2
	if L == 4 {
		e = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bd == 0 {
		v = L
		goto d
	}
	N = l2 + 3
	if N == 4 {
		e = h
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if be == 0 {
		v = N
		goto d
	}
	e = h
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if O != 0 {
		e = O
		goto a
	}
	bf = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto X
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
X:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	e = al
	goto a
K:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	O = l
	goto x
A:
	am = i + 7192
	goto B
C:
	an = 4
	goto D
w:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	f = aJ
	goto e
k:
	aE = m.G1
	Fn992(m, aE+15880, 79, aE+4056)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		f = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 0
	if aG != 0 {
		f = aH
		goto e
	}
	aI = j
	aJ = aH
	goto w
v:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+152))
	as = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if as != 0 {
		c = as
		goto E
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto k
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, C, a3, n, D, U, a4, a5, E, V, F, G, H, W, X int32
	var I, Y, J, a6, Z, aa, a7, a8, K, ab, L, ac, a9, ad, ba, bb int32
	var ae, bc, af, bd, ag, o, ah, be, ai, bf, aj, p, ak, bg, al, bh int32
	var am, q, an, ao, N, O, bi, ap, aq, P, f, g, bj, bk, bl, bm int32
	var ar, Q, as, bn, h, bo, at, bp, au, bq, r, d, s, t, br, av int32
	var i, bs, aw, bt, u, bu, bv, bw, bx, c, R, ax, S, by, e, ay int32
	var bz, bA, az, aA, aB, aC, aD, aE, aF, T, aG, aH, aI, aJ, j, aK int32
	var aL, aM, aN, v, aO, aP, w, aQ, aR, k, x, bB, bC, bD, y, aS int32
	var aT, z, aU, aV, A, aW, aX, B, aY, aZ, a0, l int32
	var a1, bE, bF int64
	_, _ = bw, bD
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	C = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 71562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 124857
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+124398, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	a0 = m.G1
	Fn1382(m, a0+71429, 359, a0+4195)
	a = m.M
	l = 0
e:
	m.G0 = b + 128
	return l
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 71562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, x+124398, b+32)
	a = m.M
	goto c
w:
	k = g + 2
	goto b
x:
	k = g + 3
	goto b
m:
	if c == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		S = R
		goto y
	}
	ax = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	S = ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	by = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[100])))
	if e == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
A:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[101])))
	az = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483647), e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if az == 0 {
		goto a
	}
	j = az
B:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		l = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		l = j
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto e
C:
	bx = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	c = bx
	goto m
f:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto C
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	c = bt
	goto m
k:
	if l2 != 1 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	if h < 1073741824 {
		goto E
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
F:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
s:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	d = r
	s = r
	t = r
	goto f
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5&4 == 0 {
		goto G
	}
	E = l2 << 2
	V = l1 + E
	F = b + 64 + E
	G = 0
H:
	H = G << 2
	W = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X == 0 {
		goto I
	}
	I = b + 96 + E
	Y = X
	J = F + 4
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a6 == W {
		goto K
	}
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa != 0 {
		I = I + Z
		Y = aa
		J = J + Z
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a7 = m.G1
	a8 = Fn1429(m, W, b+64, F, b+124, a7+71562)
	a = m.M
	switch a8 + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto L
	}
t:
	ad = G + 1
	if ad != n {
		G = ad
		goto H
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae != 0 {
		o = ae
		goto N
	}
	bc = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < af {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = af + 1
O:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	o = ag
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		p = ah
		goto P
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
Q:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	p = aj
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		q = ak
		goto R
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto S
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
S:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	q = am
R:
	if 0 < l2 {
		d = o
		s = q
		t = p
		goto f
	}
	an = (1 - l2) & 3
	if an == 0 {
		P = l2
		goto T
	}
	ao = an
	N = b + 96 + l2<<2
	O = l2
U:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if bi == 0 {
		k = O
		goto b
	}
	ap = O + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		N = N + 4
		O = ap
		goto U
	}
	P = ap
T:
	if uint32(l2+2) < 3 {
		d = o
		s = q
		t = p
		goto f
	}
	f = b + 96 + P<<2
	g = P
V:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		k = g
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bk != 0 {
		goto W
	}
	k = g + 1
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
G:
	ba = m.G1
	bb = Fn1430(m, l3, b+64, b+96, l2, n, ba+71562, 1)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto M
L:
	L = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a9<<2))) = L
	goto t
K:
	K = *(*int32)(unsafe.Add(a, uint32(V+H)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	goto t
W:
	bl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bl == 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bm == 0 {
		goto x
	}
	ar = g + 4
	if ar != 1 {
		f = f + 16
		g = ar
		goto V
	}
	d = o
	s = q
	t = p
	goto f
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if 1073741821 < h {
		goto s
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = h + 3
	goto s
E:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if h != 1073741823 {
		goto aa
	}
	goto F
a:
	aJ = m.G1
	Fn1382(m, aJ+71429, 367, aJ+4195)
	a = m.M
	j = 0
	goto B
z:
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		aH = T
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ab:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, a2, b, z, i, A, W, B, X, C, Y, D, Z, a3, a4, E int32
	var aa, F, G, H, ab, ac, ad, I, J, a5, ae, af, a6, a7, K, ag int32
	var L, ah, a8, ai, a9, ba, aj, bb, j, ak, k, bc, bd, N, al, be int32
	var bf, am, bg, bh, an, O, P, ao, bi, ap, aq, Q, c, d, bj, bk int32
	var bl, bm, ar, as, R, at, au, l, av, aw, S, T, ax, U, ay, bn int32
	var n, az, aA, bo, V, aB, bp, aC, bq, br, e, bs, aD, bt, o, aE int32
	var aF, p, aG, aH, aI, aJ, q, aK, aL, bu, r, aM, bv, aN, bw, bx int32
	var f, by, aO, aP, bz, bA, bB, g, s, bC, bD, bE, t, aQ, aR, u int32
	var aS, aT, v, aU, aV, w, aW, aX, x, aY, aZ, a0, h int32
	var a1, bF, bG, bH int64
	_, _, _ = by, bB, bE
	y = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	z = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == y {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 40453
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27538
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	aO = f + 6718
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 2 {
		goto z
	}
	aP = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, f+124398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	a0 = m.G1
	Fn1486(m, a0+40415, 293, a0+4243)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 40453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+124398, b+32)
	a = m.M
	goto b
B:
	g = d + 2
	goto a
C:
	g = d + 3
	goto a
e:
	bs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aD {
		goto D
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD + 1
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bu = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = bu
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = m.G5
	if 1073741823 < aM {
		h = bv
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	bw = m.G5
	if aN != 0 {
		h = bw
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bx = m.G5
	h = bx
	goto d
m:
	as = 1
	switch l2 + -2 {
	case 0:
		aw = as
		S = y
		goto s
	case 1:
		au = as
		goto t
	case 2:
		goto E
	default:
		goto w
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&4 == 0 {
		goto F
	}
	E = l2 << 2
	aa = l1 + E
	F = b + 64 + E
	G = 0
G:
	H = G << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac == 0 {
		goto H
	}
	ad = ac
	I = F + 4
	J = b + 96 + E
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a5 == ab {
		goto J
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af != 0 {
		ad = af
		I = I + ae
		J = J + ae
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a6 = m.G1
	a7 = Fn1533(m, ab, b+64, F, b+124, a6+40453)
	a = m.M
	switch a7 + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto K
	}
u:
	ai = G + 1
	if ai != i {
		G = ai
		goto G
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		k = aj
		goto M
	}
	bb = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[106])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	k = j
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[106])))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be != 0 {
		goto Q
	}
	bf = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < am {
		goto R
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = am + 1
R:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
Q:
	if 1 < l2 {
		e = k
		goto e
	}
	an = (2 - l2) & 3
	if an == 0 {
		Q = l2
		goto S
	}
	O = b + 96 + l2<<2
	P = l2
	ao = an
T:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if bi == 0 {
		g = P
		goto a
	}
	ap = P + 1
	aq = ao + -1
	if aq != 0 {
		O = O + 4
		P = ap
		ao = aq
		goto T
	}
	Q = ap
S:
	if uint32(l2+1) < 3 {
		e = k
		goto e
	}
	c = b + 96 + Q<<2
	d = Q
U:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj == 0 {
		g = d
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bk != 0 {
		goto V
	}
	g = d + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
F:
	a9 = m.G1
	ba = Fn1534(m, l3, b+64, b+96, l2, i, a9+40453, 1)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto L
K:
	L = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a8<<2))) = L
	goto u
J:
	K = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto u
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bm == 0 {
		goto C
	}
	ar = d + 4
	if ar != 2 {
		c = c + 16
		d = ar
		goto U
	}
	e = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		aA = S
		goto ae
	}
	bn = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106])))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = n
ae:
	if aw == 0 {
		goto ag
	}
	bo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[106])))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
ag:
	bp = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aC {
		goto ai
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aC + 1
ai:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	e = aA
	goto e
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aw = au
	S = l
	goto s
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	au = 0
	goto t
x:
	aO = f + 7192
	goto y
z:
	aP = 2
	goto A
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, a2, b, z, i, A, W, B, X, C, Y, D, Z, a3, a4, E int32
	var aa, F, G, H, ab, ac, ad, I, J, a5, ae, af, a6, a7, K, ag int32
	var L, ah, a8, ai, a9, ba, aj, bb, j, ak, k, bc, bd, N, al, be int32
	var bf, am, bg, bh, an, O, P, ao, bi, ap, aq, Q, c, d, bj, bk int32
	var bl, bm, ar, as, R, at, au, l, av, aw, S, T, ax, U, ay, bn int32
	var n, az, aA, bo, V, aB, bp, aC, bq, br, e, bs, aD, bt, o, aE int32
	var aF, p, aG, aH, aI, aJ, q, aK, aL, bu, r, aM, bv, aN, bw, bx int32
	var f, by, aO, aP, bz, bA, bB, g, s, bC, bD, bE, t, aQ, aR, u int32
	var aS, aT, v, aU, aV, w, aW, aX, x, aY, aZ, a0, h int32
	var a1, bF, bG, bH int64
	_, _, _ = by, bB, bE
	y = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	z = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == y {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 40050
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27538
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	aO = f + 6718
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 2 {
		goto z
	}
	aP = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, f+124398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	a0 = m.G1
	Fn1486(m, a0+40012, 312, a0+4243)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 40050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+124398, b+32)
	a = m.M
	goto b
B:
	g = d + 2
	goto a
C:
	g = d + 3
	goto a
e:
	bs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aD {
		goto D
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aD + 1
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bu = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = bu
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = m.G5
	if 1073741823 < aM {
		h = bv
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	bw = m.G5
	if aN != 0 {
		h = bw
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bx = m.G5
	h = bx
	goto d
m:
	as = 1
	switch l2 + -2 {
	case 0:
		aw = as
		S = y
		goto s
	case 1:
		au = as
		goto t
	case 2:
		goto E
	default:
		goto w
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&4 == 0 {
		goto F
	}
	E = l2 << 2
	aa = l1 + E
	F = b + 64 + E
	G = 0
G:
	H = G << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac == 0 {
		goto H
	}
	ad = ac
	I = F + 4
	J = b + 96 + E
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a5 == ab {
		goto J
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af != 0 {
		ad = af
		I = I + ae
		J = J + ae
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a6 = m.G1
	a7 = Fn1533(m, ab, b+64, F, b+124, a6+40050)
	a = m.M
	switch a7 + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto K
	}
u:
	ai = G + 1
	if ai != i {
		G = ai
		goto G
	}
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		k = aj
		goto M
	}
	bb = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[106])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	k = j
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[106])))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be != 0 {
		goto Q
	}
	bf = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < am {
		goto R
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = am + 1
R:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
Q:
	if 1 < l2 {
		e = k
		goto e
	}
	an = (2 - l2) & 3
	if an == 0 {
		Q = l2
		goto S
	}
	O = b + 96 + l2<<2
	P = l2
	ao = an
T:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if bi == 0 {
		g = P
		goto a
	}
	ap = P + 1
	aq = ao + -1
	if aq != 0 {
		O = O + 4
		P = ap
		ao = aq
		goto T
	}
	Q = ap
S:
	if uint32(l2+1) < 3 {
		e = k
		goto e
	}
	c = b + 96 + Q<<2
	d = Q
U:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj == 0 {
		g = d
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bk != 0 {
		goto V
	}
	g = d + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
F:
	a9 = m.G1
	ba = Fn1534(m, l3, b+64, b+96, l2, i, a9+40050, 1)
	a = m.M
	if ba < 0 {
		goto b
	}
	goto L
K:
	L = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+a8<<2))) = L
	goto u
J:
	K = *(*int32)(unsafe.Add(a, uint32(aa+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto u
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bm == 0 {
		goto C
	}
	ar = d + 4
	if ar != 2 {
		c = c + 16
		d = ar
		goto U
	}
	e = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		aA = S
		goto ae
	}
	bn = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106])))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aA = n
ae:
	if aw == 0 {
		goto ag
	}
	bo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[106])))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
ag:
	bp = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aC {
		goto ai
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aC + 1
ai:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	e = aA
	goto e
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aw = au
	S = l
	goto s
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	au = 0
	goto t
x:
	aO = f + 7192
	goto y
z:
	aP = 2
	goto A
}
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, D, a4, E, F, V, G, W, H, X, I, Y, a5, a6, Z int32
	var a7, n, aa, o, ab, a8, p, ac, q, a9, J, ba, K, r, ad, ae int32
	var s, af, L, N, O, ag, P, ah, bb, t, ai, Q, bc, u, aj, h int32
	var bd, ak, al, be, bf, bg, i, d, j, k, e, bh, bi, bj, am, an int32
	var ao, v, R, bk, bl, bm, ap, aq, bn, bo, c, ar, as, S, at, T int32
	var bp, f, au, bq, br, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, U, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, x, aQ, aR int32
	var aS, y, bs, bt, bu, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, a1, l int32
	var a2, bv, bw int64
	_, _, _ = bd, bg, bu
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	D = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	bd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 6718
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, h+124398, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn1610(m, a1+90360, 248, a1+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+124398, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bh = m.G1
	bi = m.G6
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+51173)
	a = m.M
a:
	aJ = m.G1
	Fn1610(m, aJ+90360, 254, aJ+1428)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = g
	goto d
k:
	K = 0
	switch l2 + -2 {
	case 0:
		L = K
		N = K
		goto s
	case 1:
		ae = K
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, E, a5+93776)
	a = m.M
	if a6 < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		o = Z
		goto I
	}
	a7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = n
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto K
	}
	a8 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
K:
	if 1 < uint32(l2) {
		i = q
		d = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aS = l2
		goto p
	}
	J = l2 + 1
	if J == 2 {
		i = q
		d = o
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if ba == 0 {
		aS = J
		goto p
	}
	i = q
	d = o
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto S
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[110])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	Q = t
S:
	if L != 0 {
		i = L
		d = Q
		goto b
	}
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	i = u
	d = Q
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	L = ae
	N = s
	goto s
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto t
C:
	ak = h + 7192
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[112])))
	if R != bk {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	if aq == 0 {
		goto u
	}
	bn = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, an, -2147483646, 0)
	a = m.M
	c = bn
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		T = S
		goto ab
	}
	at = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	T = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	w = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bo = m.Env.PyObject_VectorcallDict(m, v, an, int32(-2147483646), int32(0))
	a = m.M
	c = bo
	goto aa
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ap = bm
	goto Z
ac:
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aH = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, D, a4, E, F, V, G, W, H, X, I, Y, a5, a6, Z int32
	var a7, n, aa, o, ab, a8, p, ac, q, a9, J, ba, K, r, ad, ae int32
	var s, af, L, N, O, ag, P, ah, bb, t, ai, Q, bc, u, aj, h int32
	var bd, ak, al, be, bf, bg, i, d, j, k, e, bh, bi, bj, am, an int32
	var ao, v, R, bk, bl, bm, ap, aq, bn, bo, c, ar, as, S, at, T int32
	var bp, f, au, bq, br, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, U, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, x, aQ, aR int32
	var aS, y, bs, bt, bu, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, a1, l int32
	var a2, bv, bw int64
	_, _, _ = bd, bg, bu
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	D = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	bd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 6718
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, h+124398, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn1610(m, a1+90424, 311, a1+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+124398, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bh = m.G1
	bi = m.G6
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+51173)
	a = m.M
a:
	aJ = m.G1
	Fn1610(m, aJ+90424, 317, aJ+1428)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = g
	goto d
k:
	K = 0
	switch l2 + -2 {
	case 0:
		L = K
		N = K
		goto s
	case 1:
		ae = K
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, E, a5+93776)
	a = m.M
	if a6 < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		o = Z
		goto I
	}
	a7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = n
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto K
	}
	a8 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
K:
	if 1 < uint32(l2) {
		i = q
		d = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aS = l2
		goto p
	}
	J = l2 + 1
	if J == 2 {
		i = q
		d = o
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if ba == 0 {
		aS = J
		goto p
	}
	i = q
	d = o
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto S
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[110])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	Q = t
S:
	if L != 0 {
		i = L
		d = Q
		goto b
	}
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	i = u
	d = Q
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	L = ae
	N = s
	goto s
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto t
C:
	ak = h + 7192
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[112])))
	if R != bk {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	if aq == 0 {
		goto u
	}
	bn = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, an, -2147483646, 0)
	a = m.M
	c = bn
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		T = S
		goto ab
	}
	at = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	T = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	w = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bo = m.Env.PyObject_VectorcallDict(m, v, an, int32(-2147483646), int32(0))
	a = m.M
	c = bo
	goto aa
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ap = bm
	goto Z
ac:
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aH = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, D, a4, E, F, V, G, W, H, X, I, Y, a5, a6, Z int32
	var a7, n, aa, o, ab, a8, p, ac, q, a9, J, ba, K, r, ad, ae int32
	var s, af, L, N, O, ag, P, ah, bb, t, ai, Q, bc, u, aj, h int32
	var bd, ak, al, be, bf, bg, i, d, j, k, e, bh, bi, bj, am, an int32
	var ao, v, R, bk, bl, bm, ap, aq, bn, bo, c, ar, as, S, at, T int32
	var bp, f, au, bq, br, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, U, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, x, aQ, aR int32
	var aS, y, bs, bt, bu, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, a1, l int32
	var a2, bv, bw int64
	_, _, _ = bd, bg, bu
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	D = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	bd = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 6718
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, h+124398, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn1610(m, a1+92936, 586, a1+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, y+124398, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bh = m.G1
	bi = m.G6
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+51173)
	a = m.M
a:
	aJ = m.G1
	Fn1610(m, aJ+92936, 592, aJ+1428)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = g
	goto d
k:
	K = 0
	switch l2 + -2 {
	case 0:
		L = K
		N = K
		goto s
	case 1:
		ae = K
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, E, a5+93776)
	a = m.M
	if a6 < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		o = Z
		goto I
	}
	a7 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = n
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		q = ab
		goto K
	}
	a8 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
K:
	if 1 < uint32(l2) {
		i = q
		d = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aS = l2
		goto p
	}
	J = l2 + 1
	if J == 2 {
		i = q
		d = o
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if ba == 0 {
		aS = J
		goto p
	}
	i = q
	d = o
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto l
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto n
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto o
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if N != 0 {
		Q = N
		goto S
	}
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[110])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	Q = t
S:
	if L != 0 {
		i = L
		d = Q
		goto b
	}
	bc = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	i = u
	d = Q
	goto b
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	L = ae
	N = s
	goto s
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto t
C:
	ak = h + 7192
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[112])))
	if R != bk {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	if aq == 0 {
		goto u
	}
	bn = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, an, -2147483646, 0)
	a = m.M
	c = bn
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		T = S
		goto ab
	}
	at = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	T = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	w = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if w == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bo = m.Env.PyObject_VectorcallDict(m, v, an, int32(-2147483646), int32(0))
	a = m.M
	c = bo
	goto aa
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ap = bm
	goto Z
ac:
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aH = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, bI, b, bJ, am, an, aF, bK, bL, p, O, bM, bN, bO, P, aG int32
	var z, aH, j, aI, Q, bP, bQ, bR, aJ, aK, bS, aL, bT, aM, bU, bV int32
	var f, aN, aO, bW, bX, aP, aQ, aR, R, bY, aS, aT, aU, bZ, ao, S int32
	var T, U, aV, V, c, A, aW, h, i, k, b0, b1, aX, b2, ap, aY int32
	var aq, aZ, a0, ar, as, a1, a2, b3, b4, b5, a3, a4, a5, a6, W, g int32
	var a7, a8, b6, a9, b7, ba, b8, b9, d, bb, ca, cb, bc, bd, be, bf int32
	var X, cc, bg, cd, Y, Z, at, aa, bh, e, ab, B, l, q, ce, cf int32
	var bi, cg, au, bj, av, bk, aw, bl, ax, bm, bn, ch, ci, cj, bo, bp int32
	var ac, bq, br, bs, ck, ay, C, az, aA, aB, aC, bt, bu, ad, ae, af int32
	var ag, ah, D, E, F, G, H, bv, bw, r, s, t, u, bx, by, I int32
	var J, K, bz, cl, aD, ai, aj, ak, bA, v, w, x, y, bB, bC, bD int32
	var bE, n, o, al, bF, bG, bH, L, N int32
	var cm int64
	_, _ = bO, bR
	aE = 0
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	bJ = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == aE {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 26918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 124857
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, Q+124398, b)
	a = m.M
a:
	bH = m.G1
	Fn1914(m, bH+26755, 58, bH+3356)
	a = m.M
	L = b
	N = 0
c:
	m.G0 = L + 80
	return N
b:
	al = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if al == 0 {
		L = n
		N = o
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		L = n
		N = o
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	if bG != 0 {
		L = n
		N = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	L = n
	N = o
	goto c
E:
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[116])))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aM == 0 {
		goto F
	}
	bU = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, z, aL)
	a = m.M
	f = bU
G:
	if f != 0 {
		goto H
	}
	aN = 0
	I = aN
	J = aN
	K = 67
d:
	bz = m.G1
	Fn1914(m, bz+26755, K, bz+3356)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = cl
	ai = I
	aj = J
	ak = 0
I:
	if 1073741823 < aD {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	bA = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		v = ai
		w = b
		x = aj
		y = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = ai
	w = b
	x = aj
	y = ak
g:
	if v == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	if x == 0 {
		n = w
		o = y
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		n = w
		o = y
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		n = w
		o = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = w
	o = y
	goto b
J:
	if p == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
i:
	aH = 0
	j = m.Env.PySet_New(m, aH)
	a = m.M
	if j != 0 {
		goto E
	}
	aI = m.G1
	Fn1914(m, aI+26755, 65, aI+3356)
	a = m.M
	n = b
	o = aH
	goto b
r:
	if l2 != 1 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	z = P
	goto i
s:
	bK = m.G1
	bL = Fn1960(m, l3, l1+l2<<2, b+64, b+76, l2, am, bK+26918)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL < 0 {
		goto J
	}
	if l2 != 0 {
		z = p
		goto i
	}
	if p != 0 {
		z = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 26918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 124857
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, O+124398, b+32)
	a = m.M
	goto a
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto s
F:
	bV = m.Env.PyObject_GetAttr(m, z, aL)
	a = m.M
	f = bV
	goto G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bW = m.G14
	if aO == bW {
		goto M
	}
	bX = m.G13
	if aO != bX {
		goto N
	}
M:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto O
	}
	V = 0
	c = f
	A = 0
j:
	aW = 0
	h = aW
	i = aW
	k = V
k:
	if A != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G14
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 != b1 {
		goto Q
	}
	if aX <= k {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b2+k<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aY < 1073741824 {
		a0 = aY
		ar = ap
		goto t
	}
	as = ap
u:
	W = k + 1
	g = as
R:
	if h == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	b6 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[117])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ba == 0 {
		goto S
	}
	b8 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, g, a9)
	a = m.M
	d = b8
T:
	if d != 0 {
		goto U
	}
	D = 0
	E = g
	F = i
	G = 68
	H = c
v:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		r = D
		s = E
		t = F
		u = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = D
	s = E
	t = F
	u = G
m:
	if r == 0 {
		I = s
		J = t
		K = u
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		I = s
		J = t
		K = u
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		I = s
		J = t
		K = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = s
	J = t
	K = u
	goto d
n:
	if ah == 0 {
		r = ad
		s = ae
		t = af
		u = ag
		goto m
	}
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	goto v
o:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	ad = ay
	ae = aC
	af = az
	ag = aA
	ah = aB
	goto n
x:
	if 1073741823 < ao {
		V = S
		c = T
		A = U
		goto j
	}
	aV = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		V = S
		c = T
		A = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	c = T
	A = U
	goto j
N:
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto V
	}
	aT = 0
W:
	aU = 0
	ay = 0
	C = f
	az = aU
	aA = 67
	aB = aT
	aC = aU
	goto o
O:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	aR = 0
	ao = aQ
	S = aR
	T = f
	U = aR
	goto x
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = bZ
	S = -1
	T = R
	U = aS
	goto x
V:
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	if aS != 0 {
		goto X
	}
	aT = R
	goto W
Y:
	ad = e
	ae = g
	af = ac
	ag = 69
	ah = c
	goto n
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5 <= 1073741823 {
		goto Z
	}
	v = h
	w = b
	x = i
	y = j
	goto g
P:
	a1 = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a1 != 0 {
		W = k
		g = a1
		goto R
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn1966(m, a2, b4)
	a = m.M
	if b5 != 0 {
		goto aa
	}
	D = 0
	E = h
	F = i
	G = 67
	H = c
	goto v
t:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
	as = ar
	goto u
Q:
	if aX <= k {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		as = aq
		goto u
	}
	a0 = aZ
	ar = aq
	goto t
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
Z:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	aD = a6
	ai = h
	aj = i
	ak = j
	goto I
S:
	b9 = m.Env.PyObject_GetAttr(m, g, a9)
	a = m.M
	d = b9
	goto T
U:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G14
	if bb == ca {
		goto ab
	}
	cb = m.G13
	if bb != cb {
		goto ac
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 1073741823 {
		goto ad
	}
	e = d
	ab = 0
	B = 0
p:
	l = i
	q = ab
ae:
	if B != 0 {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G14
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ce != cf {
		goto ag
	}
	if bi <= q {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cg+q<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	if bj < 1073741824 {
		aw = au
		bl = bj
		goto z
	}
	ax = au
A:
	ac = ax
	bq = q + 1
ah:
	if l == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ck = m.Env.PySet_Add(m, j, ac)
	a = m.M
	if ck != -1 {
		l = ac
		q = bq
		goto ae
	}
	goto Y
B:
	if 1073741823 < at {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	bh = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		e = Y
		ab = Z
		B = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = Y
	ab = Z
	B = aa
	goto p
ac:
	bf = 68
	X = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if X != 0 {
		goto ai
	}
	ay = 0
	C = d
	az = i
	aA = bf
	aB = c
	aC = g
	goto o
ad:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	be = 0
	Y = d
	Z = be
	at = bd
	aa = be
	goto B
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if bg == 0 {
		ay = X
		C = d
		az = i
		aA = bf
		aB = c
		aC = g
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = X
	Z = -1
	at = cd
	aa = bg
	goto B
f:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		h = g
		i = l
		k = W
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		h = g
		i = l
		k = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	i = l
	k = W
	goto k
af:
	bm = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bm != 0 {
		ac = bm
		bq = q
		goto ah
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto f
	}
	ch = m.G25
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn1966(m, bn, ci)
	a = m.M
	if cj != 0 {
		goto aj
	}
	ad = e
	ae = g
	af = l
	ag = 68
	ah = c
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl + 1
	ax = aw
	goto A
ag:
	if bi <= q {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+q<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		ax = av
		goto A
	}
	aw = av
	bl = bk
	goto z
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, aZ, a0, l, B, a1, a2, a3, C, S int32
	var s, T, D, U, a4, V, W, t, a5, E, a6, a7, a8, X, Y, a9 int32
	var Z, aa, ab, ac, ad, ae, c, af, ag, ba, J, bb, u, ah, ai, bc int32
	var bd, be, aj, h, bf, ak, bg, al, bh, bi, i, F, am, bj, bk, K int32
	var L, an, ao, ap, aq, o, v, ar, as, bl, g, at, au, av, aw, p int32
	var d, ax, bm, bn, bo, ay, bp, bq, br, az, bs, bt, bu, w, aA, bv int32
	var bw, bx, by, q, x, bz, bA, N, O, aB, aC, aD, aE, aF, y, r int32
	var aG, j, aH, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, P, aR, e int32
	var f, aS, k, n, aT, aU, G, aV, aW, A int32
	var bB int64
	_, _, _ = a3, a5, a8
	Q = 0
	aX = m.G0
	b = aX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aY = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == Q {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 43207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 124857
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, E+124398, b)
	a = m.M
b:
	ae = m.G1
	Fn2851(m, ae+43177, 60, ae+2605)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
c:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = k
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		A = k
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = k
	goto e
a:
	aS = m.G1
	Fn2851(m, aS+43177, e, aS+2605)
	a = m.M
	k = 0
	n = f
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
z:
	ag = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[121])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[122])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if u == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		h = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	h = u
n:
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto B
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	i = bh
C:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto D
	}
	if 1073741823 < F {
		goto o
	}
	am = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G12
	if bj == bk {
		goto E
	}
	o = 0
	v = i
	ar = b + 60
	as = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	g = Fn2843(m, v, ar, as)
	a = m.M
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
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	p = 63
	if g == 0 {
		e = p
		f = c
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	ax = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[124])))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	bo = m.Env.PyDict_SetItem(m, d, bm, bn)
	a = m.M
	if bo < 0 {
		goto d
	}
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[126])))
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[127])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < 0 {
		goto d
	}
	az = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[128])))
	bt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[129])))
	bu = m.Env.PyDict_SetItem(m, d, bs, bt)
	a = m.M
	if bu < 0 {
		goto d
	}
	w = m.G1
	aA = 0
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	q = Fn2848(m, w+808736, aA, bv, c, bw, bx, by)
	a = m.M
	if q == aA {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	if x == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G12
	if bz == bA {
		goto G
	}
	aF = b + 60
	y = g
	r = 0
	aG = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = Fn2843(m, y, aF, aG)
	a = m.M
	if r == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if j == 0 {
		e = p
		f = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= z {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		k = j
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = j
	n = c
	goto c
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+152))
	Z = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = 60
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		e = aa
		f = ab
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	e = aa
	f = ad
	goto a
I:
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	T = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[120])))
	if U < 1 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a4 != 12 {
		goto s
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[120]))) = W
	t = *(*int32)(unsafe.Add(a, uint32(V+969236+W<<2)+548))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	a5 = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto m
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto i
k:
	aZ = m.G1
	a0 = Fn2959(m, l3, l1+l2<<2, b+56, b+52, l2, H, aZ+43207)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto I
	}
	if l2 != 0 {
		s = l
		goto i
	}
	if l != 0 {
		s = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 43207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 124857
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, B+124398, b+32)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto k
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto t
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ai, bd)
	a = m.M
	if be != 0 {
		goto L
	}
	e = 63
	f = c
	goto a
t:
	aj = Fn2854(m, J)
	a = m.M
	if aj != 0 {
		h = aj
		goto n
	}
	e = 63
	f = c
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
B:
	bi = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	i = bi
	goto C
D:
	P = 63
	if 1073741823 < F {
		e = P
		f = c
		goto a
	}
	aR = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = P
	f = c
	goto a
E:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	o = L
	v = K
	ar = b + 56
	as = 2
	goto F
d:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if d == 0 {
		e = p
		f = c
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = p
		f = c
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = p
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
	f = c
	goto a
G:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
O:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
P:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aF = b + 56
	y = N
	r = O
	aG = 2
	goto H
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var g, h, aT, aU, aV, aW, ad, c, e, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, a7, ag, a8, l, J, a9, ah, K, ai int32
	var aj, ak, al, n, ba, am, L, N, O, bb, bc, P, an, bd, Q, be int32
	var bf, bg, ao, bh, bi, bj, bk, bl, bm, ap, bn, bo, bp, aq, bq, br int32
	var ar, bs, t, R, u, bt, bu, bv, S, as, bw, v, bx, at, by, bz int32
	var bA, bB, bC, au, bD, bE, bF, bG, bH, bI, av, aw, o, bJ, ax, ay int32
	var bK, bL, f, az, d, aA, aB, aC, aD, p, w, bM, bN, bO, x, aE int32
	var aF, y, aG, aH, aI, q int32
	var bP int64
	var bQ, bR, i, j float64
	_, _ = aP, bO
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124398, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn3188(m, aI+65791, 31, aI+2677)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, w+124398, b+32)
	a = m.M
	goto f
w:
	p = g + 2
	goto d
x:
	p = g + 3
	goto d
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G10
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G10
	if ae != aY {
		goto z
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aZ = m.G18
	if base.F64_le(bR, bQ) == 0 {
		goto b
	}
	d = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		q = d
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	goto h
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto i
	}
	g = H
	h = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		p = g
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto D
	}
	p = g + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn3302(m, l3, U, b+56, E, b+72, l2, r, aQ+65800, E)
	a = m.M
	if aR < E {
		goto f
	}
	goto o
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn3302(m, l3, U, b+56, B, b+72, l2, r, aL+65800, B)
	a = m.M
	if aM < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto o
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto x
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto C
	}
	goto i
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	d = f
	goto a
p:
	bL = m.G17
	f = bL
	goto e
q:
	bK = m.G18
	if ay < 1 {
		f = bK
		goto e
	}
	goto p
k:
	bJ = m.G18
	if o == 0 {
		f = bJ
		goto e
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn3188(m, aw+65791, 33, aw+2677)
	a = m.M
	d = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, e, c, int32(1))
	a = m.M
	if av != 0 {
		d = av
		goto a
	}
	goto r
K:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bH - bI
	goto k
L:
	bB = m.G32
	if k != bB {
		goto c
	}
	bC = m.G18
	if e == c {
		d = bC
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G32
	if au != bD {
		goto M
	}
	bE = Fn3313(m, e, c)
	a = m.M
	d = bE
	goto a
N:
	bz = m.G32
	if ar != bz {
		goto c
	}
	bA = Fn3312(m, e, c)
	a = m.M
	d = bA
	goto a
b:
	by = m.G17
	d = by
	goto a
y:
	a6 = m.G26
	if k != a6 {
		goto O
	}
	a7 = m.G18
	if e == c {
		d = a7
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G26
	if ag != a8 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto Q
	}
	n = int32(uint32(l) >> 3)
R:
	ba = m.G18
	if n == 0 {
		f = ba
		goto e
	}
	if n == 1 {
		goto K
	}
	am = n<<2 + 8
	L = n
	N = e + am
	O = c + am
S:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bb - bc
	if uint32(L) < 2 {
		o = P
		goto k
	}
	an = -4
	if P == 0 {
		L = L + -1
		N = N + an
		O = O + an
		goto S
	}
	o = P
	goto k
z:
	a0 = m.G26
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto T
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G18
	if base.F64_le(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	d = a2
	goto a
T:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto U
	}
	a3 = m.G18
	if base.F64_le(i, float64(0)) == 0 {
		goto b
	}
	d = a3
	goto a
U:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto V
	}
	if 1 < uint32(af) {
		goto b
	}
	a4 = m.G18
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	d = a4
	goto a
V:
	a5 = m.G18
	if af == 0 {
		d = a5
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bj = m.G27
	if k != bj {
		goto W
	}
	bk = m.G18
	if e == c {
		d = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G27
	if bl != bm {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if ap != -1 {
		goto X
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto r
	}
X:
	bo = m.G17
	bp = m.G18
	if ap < 1 {
		goto Y
	}
	aq = bo
Z:
	d = aq
	goto a
P:
	bd = m.G10
	if ag != bd {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(Q) {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = m.G18
	if base.F64_ge(j, base.F64_convert_i32_s(be*(1-Q&3))) == 0 {
		goto b
	}
	d = bf
	goto a
Q:
	a9 = m.G18
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		f = a9
		goto e
	}
	if uint32(K) < uint32(ai) {
		goto p
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto R
aa:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto ab
	}
	bg = m.G18
	if base.F64_ge(j, float64(0)) == 0 {
		goto b
	}
	d = bg
	goto a
ab:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	bh = m.G18
	if 1 < uint32(ao) {
		d = bh
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ac:
	if ao == 0 {
		goto b
	}
	bi = m.G18
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = bi
	goto a
W:
	bq = m.G31
	if k != bq {
		goto L
	}
	br = m.G18
	if e == c {
		d = br
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G31
	if ar != bs {
		goto N
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ad
	}
	u = R
ae:
	if u != 0 {
		goto af
	}
	bt = m.G18
	if t != 0 {
		goto b
	}
	d = bt
	goto a
Y:
	aq = bp
	goto Z
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bu - bv
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bw = m.Env.Memcmp(m, e+as, c+as, u)
	a = m.M
	v = bw
s:
	bx = m.G18
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if at < 1 {
		d = bx
		goto a
	}
	goto b
ad:
	u = t
	goto ae
ag:
	at = v
	goto ah
M:
	bF = m.G31
	if au != bF {
		goto c
	}
	bG = Fn3314(m, e, c)
	a = m.M
	d = bG
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn3323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var g, h, aT, aU, aV, aW, ad, c, e, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, a7, ag, a8, l, J, ah, K, ai, a9 int32
	var aj, ak, al, n, ba, am, L, N, O, bb, bc, P, an, bd, Q, be int32
	var bf, bg, ao, bh, bi, bj, bk, bl, bm, ap, bn, bo, bp, aq, bq, br int32
	var ar, bs, t, R, u, bt, bu, bv, S, as, bw, v, bx, at, by, bz int32
	var bA, bB, bC, au, bD, bE, bF, bG, bH, bI, av, aw, o, bJ, ax, ay int32
	var bK, bL, f, az, d, aA, aB, aC, aD, p, w, bM, bN, bO, x, aE int32
	var aF, y, aG, aH, aI, q int32
	var bP int64
	var bQ, bR, i, j float64
	_, _ = aP, bO
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 66711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124398, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn3188(m, aI+66702, 43, aI+2677)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 66711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, w+124398, b+32)
	a = m.M
	goto f
w:
	p = g + 2
	goto d
x:
	p = g + 3
	goto d
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G10
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G10
	if ae != aY {
		goto z
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aZ = m.G18
	if base.F64_ge(bR, bQ) == 0 {
		goto b
	}
	d = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		q = d
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	goto h
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto i
	}
	g = H
	h = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT == 0 {
		p = g
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aU != 0 {
		goto D
	}
	p = g + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn3302(m, l3, U, b+56, E, b+72, l2, r, aQ+66711, E)
	a = m.M
	if aR < E {
		goto f
	}
	goto o
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn3302(m, l3, U, b+56, B, b+72, l2, r, aL+66711, B)
	a = m.M
	if aM < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto o
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aV = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto x
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto C
	}
	goto i
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	d = f
	goto a
p:
	bL = m.G17
	f = bL
	goto e
q:
	bK = m.G18
	if -1 < ay {
		f = bK
		goto e
	}
	goto p
k:
	bJ = m.G18
	if o == 0 {
		f = bJ
		goto e
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn3188(m, aw+66702, 45, aw+2677)
	a = m.M
	d = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, e, c, int32(5))
	a = m.M
	if av != 0 {
		d = av
		goto a
	}
	goto r
K:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bH - bI
	goto k
L:
	bB = m.G32
	if k != bB {
		goto c
	}
	bC = m.G18
	if e == c {
		d = bC
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G32
	if au != bD {
		goto M
	}
	bE = Fn3325(m, e, c)
	a = m.M
	d = bE
	goto a
N:
	bz = m.G32
	if ar != bz {
		goto c
	}
	bA = Fn3324(m, e, c)
	a = m.M
	d = bA
	goto a
b:
	by = m.G17
	d = by
	goto a
y:
	a6 = m.G26
	if k != a6 {
		goto O
	}
	a7 = m.G18
	if e == c {
		d = a7
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G26
	if ag != a8 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto Q
	}
	n = int32(uint32(l) >> 3)
R:
	ba = m.G18
	if n == 0 {
		f = ba
		goto e
	}
	if n == 1 {
		goto K
	}
	am = n<<2 + 8
	L = n
	N = e + am
	O = c + am
S:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bb - bc
	if uint32(L) < 2 {
		o = P
		goto k
	}
	an = -4
	if P == 0 {
		L = L + -1
		N = N + an
		O = O + an
		goto S
	}
	o = P
	goto k
z:
	a0 = m.G26
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto T
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G18
	if base.F64_ge(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	d = a2
	goto a
T:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto U
	}
	a3 = m.G18
	if base.F64_ge(i, float64(0)) == 0 {
		goto b
	}
	d = a3
	goto a
U:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto V
	}
	a4 = m.G18
	if 1 < uint32(af) {
		d = a4
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
V:
	if af == 0 {
		goto b
	}
	a5 = m.G18
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	d = a5
	goto a
O:
	bj = m.G27
	if k != bj {
		goto W
	}
	bk = m.G18
	if e == c {
		d = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G27
	if bl != bm {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if ap != -1 {
		goto X
	}
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn != 0 {
		goto r
	}
X:
	bo = m.G17
	bp = m.G18
	if -1 < ap {
		goto Y
	}
	aq = bo
Z:
	d = aq
	goto a
P:
	bd = m.G10
	if ag != bd {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(Q) {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = m.G18
	if base.F64_le(j, base.F64_convert_i32_s(be*(1-Q&3))) == 0 {
		goto b
	}
	d = bf
	goto a
Q:
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		goto p
	}
	a9 = m.G18
	if uint32(K) < uint32(ai) {
		f = a9
		goto e
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto R
aa:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto ab
	}
	bg = m.G18
	if base.F64_le(j, float64(0)) == 0 {
		goto b
	}
	d = bg
	goto a
ab:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	if 1 < uint32(ao) {
		goto b
	}
	bh = m.G18
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		d = bh
		goto a
	}
	goto c
ac:
	bi = m.G18
	if ao == 0 {
		d = bi
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
W:
	bq = m.G31
	if k != bq {
		goto L
	}
	br = m.G18
	if e == c {
		d = br
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G31
	if ar != bs {
		goto N
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ad
	}
	u = R
ae:
	if u != 0 {
		goto af
	}
	bt = m.G18
	if t == 0 {
		goto b
	}
	d = bt
	goto a
Y:
	aq = bp
	goto Z
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bu - bv
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bw = m.Env.Memcmp(m, e+as, c+as, u)
	a = m.M
	v = bw
s:
	bx = m.G18
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if -1 < at {
		d = bx
		goto a
	}
	goto b
ad:
	u = t
	goto ae
ag:
	at = v
	goto ah
M:
	bF = m.G31
	if au != bF {
		goto c
	}
	bG = Fn3326(m, e, c)
	a = m.M
	d = bG
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn3391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 124857
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+124398, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn3188(m, a7+98115, 271, a7+2677)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 272
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn3163(m, j)
	a = m.M
	Fn3163(m, k)
	a = m.M
	Fn3163(m, l)
	a = m.M
	Fn3163(m, n)
	a = m.M
	Fn3163(m, i)
	a = m.M
	a3 = m.G1
	Fn3188(m, a3+98115, o, a3+2677)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[136])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn3302(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+99176, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 124857
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124398, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[137])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[138])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G27
	if bs == bt {
		c = z
		goto H
	}
	an = Fn3392(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[136])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 273
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[139])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[138])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G27
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn3392(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[140])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 274
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+71259, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[142])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 274
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[143])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12755)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[144])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+51292)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn3393(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 272
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
func Fn3400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a8, b, a9, H, I, ac, J, ba, bb, q, w, bc, bd, be, x int32
	var ad, e, bf, ae, bg, af, bh, y, bi, bj, bk, ag, ah, bl, g, K int32
	var ai, u, bm, aj, bn, ak, bo, bp, r, al, am, bq, z, br, bs, bt int32
	var an, c, ao, ap, bu, aq, bv, ar, bw, bx, h, L, by, as, bz, at int32
	var bA, bB, s, au, av, bC, A, bD, bE, bF, aw, d, ax, ay, az, bG int32
	var aA, bH, N, aB, bI, bJ, bK, bL, bM, bN, aC, bO, aD, bP, bQ, B int32
	var C, f, aE, bR, O, bS, aF, bT, bU, aG, P, aH, bV, bW, bX, bY int32
	var Q, aI, t, aJ, aK, bZ, b0, p, aL, aM, R, b1, b2, b3, aN, aO int32
	var b4, b5, b6, S, T, U, V, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var W, X, aY, aZ, Y, Z, aa, a0, D, a1, a2, E, i, j, k, l int32
	var n, o, a3, a4, F, G, a5, a6, a7, v int32
	var b7 int64
	_, _, _, _ = be, bk, bH, bM
	ab = 0
	a8 = m.G0
	b = a8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	a9 = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ab {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 124857
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+124398, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn3188(m, a7+98144, 302, a7+2677)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
h:
	K = 303
	ai = 0
	if g != 0 {
		goto z
	}
	u = 0
	i = u
	j = u
	k = u
	l = u
	n = u
	o = K
a:
	Fn3163(m, j)
	a = m.M
	Fn3163(m, k)
	a = m.M
	Fn3163(m, l)
	a = m.M
	Fn3163(m, n)
	a = m.M
	Fn3163(m, i)
	a = m.M
	a3 = m.G1
	Fn3188(m, a3+98144, o, a3+2677)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		v = ai
		goto c
	}
	F = a4
	G = ai
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		v = G
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		v = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = G
	goto c
B:
	bl = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bl
	goto h
C:
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
d:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[136])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto B
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bh
	goto h
f:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	e = x
	goto d
g:
	J = 0
	ba = m.G1
	bb = Fn3302(m, l3, l1+l2<<2, b+80, J, b+76, l2, H, ba+99176, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < J {
		goto C
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 0 {
		e = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 124857
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124398, b+48)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
z:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[137])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto F
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	r = bo
G:
	if r == 0 {
		a1 = g
		a2 = K
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bq = m.G1
	z = m.Env.PyObject_Str(m, r)
	a = m.M
	if z == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[138])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = m.G27
	if bs == bt {
		c = z
		goto H
	}
	an = Fn3392(m, z, br)
	a = m.M
	if an == 0 {
		goto k
	}
	c = an
H:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[136])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ar == 0 {
		goto I
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bw
J:
	L = 304
	if h == 0 {
		a1 = c
		a2 = L
		goto i
	}
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[148])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto K
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	s = bA
L:
	if s == 0 {
		aY = h
		aZ = L
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bC = m.G1
	A = m.Env.PyObject_Str(m, s)
	a = m.M
	if A == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[138])))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = m.G27
	if bE == bF {
		d = A
		goto M
	}
	aw = Fn3392(m, A, bD)
	a = m.M
	if aw == 0 {
		goto o
	}
	d = aw
M:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	az = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[140])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[141])))
	bH = m.Env.PyObject_GetOptionalAttr(m, bG, aA, b+108)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		goto N
	}
	aB = 305
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		aY = d
		aZ = aB
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bJ = m.G1
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+71259, b)
	a = m.M
	Y = d
	Z = 0
	aa = aB
q:
	a0 = 0
	i = a0
	j = c
	k = Y
	l = a0
	n = Z
	o = aa
	goto a
F:
	bp = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	r = bp
	goto G
i:
	E = 0
	i = E
	j = a1
	k = E
	l = E
	n = E
	o = a2
	goto a
k:
	D = 0
	i = D
	j = D
	k = r
	l = D
	n = D
	o = K
	goto a
I:
	bx = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bx
	goto J
K:
	bB = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	s = bB
	goto L
m:
	Y = aY
	Z = 0
	aa = aZ
	goto q
o:
	X = 0
	i = X
	j = c
	k = X
	l = s
	n = X
	o = L
	goto a
N:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[149])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto O
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	B = bP
P:
	C = 305
	if B != 0 {
		goto Q
	}
	aE = 0
R:
	i = 0
	j = c
	k = d
	l = N
	n = aE
	o = C
	goto a
O:
	bQ = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	B = bQ
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	bR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[143])))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if aF == 0 {
		goto T
	}
	bT = m.G1
	bU = m.Env.Py_EnterRecursiveCall(m, bT+12755)
	a = m.M
	if bU == 0 {
		goto U
	}
	aG = 0
	i = f
	j = c
	k = d
	l = aG
	n = aG
	o = C
	goto a
Q:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto S
	}
	aE = B
	goto R
e:
	i = f
	j = c
	k = d
	l = 0
	n = W
	o = C
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[144])))
	p = m.Env.PyUnicode_Join(m, b0, t)
	a = m.M
	if p != 0 {
		goto V
	}
	Y = d
	Z = t
	aa = C
	goto q
T:
	Q = 0
	aI = m.Env.PyObject_Call(m, O, f, Q)
	a = m.M
	if aI == Q {
		W = Q
		goto e
	}
	t = aI
	goto r
U:
	P = 0
	aH = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, O, f, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aH != 0 {
		t = aH
		goto r
	}
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV != 0 {
		W = P
		goto e
	}
	bW = m.G1
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+51292)
	a = m.M
	W = P
	goto e
V:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	R = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = 25
	T = 31
	U = 2
	V = 7
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = Fn3393(m, b+80, 6, b4+b5+b6+3, aO<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aO)>>(uint(U)%32))&V|(aN<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aN)>>(uint(U)%32))&V)|(aP<<(uint(S)%32)>>(uint(T)%32)+int32(uint32(aP)>>(uint(U)%32))&V))
	a = m.M
	if aQ == 0 {
		aR = 0
		i = p
		j = c
		k = d
		l = aR
		n = aR
		o = 303
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	F = e
	G = aQ
	goto A
}
func Fn5169(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, r, T, U, V, W, X, Y, x, o, Z, aa, ab int32
	var ac, ad, ae, af, y, l, ag, ah, ai, aj, ak, al, am, an, z, p int32
	var ao, ap, aq, ar, as, at, au, A, s, av, aw, ax, ay, az, aA, B int32
	var d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, C, g, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var D, q, a4, a5, a6, a7, a8, a9, ba, E, e, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, F, h, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, G, i, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, H, j, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, I, n, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, J, f, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, K, k, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, L, N, O, u, P, v, Q, R, t int32
	var cn int64
	S = m.G0
	b = S - 112
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	r = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	X = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	x = Fn5181(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	y = Fn5181(m, b+56, b+64, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	z = Fn5181(m, b+52, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169]))) = z
	if z == 0 {
		goto a
	}
	p = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	A = Fn5181(m, b+48, b+64, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	B = Fn5181(m, b+44, b+64, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	C = Fn5181(m, b+40, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	D = Fn5181(m, b+36, b+64, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = D
	if D == 0 {
		goto a
	}
	q = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	E = Fn5181(m, b+32, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203]))) = E
	if E == 0 {
		goto a
	}
	e = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	F = Fn5181(m, b+28, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	G = Fn5181(m, b+24, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	H = Fn5181(m, b+20, b+64, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	I = Fn5181(m, b+16, b+64, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	J = Fn5181(m, b+12, b+64, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	cn = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cn
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	K = Fn5181(m, b+8, b+64, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[245])))
	L = Fn5181(m, b+4, b+64, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[246]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = 0
	if O == u {
		R = u
		goto c
	}
	t = u
b:
	m.G0 = b + 112
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = w
		goto b
	}
	v = -1
	Q = P + v
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		t = v
		goto b
	}
	R = v
	goto c
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, T, a5, v, U, F, V, G, W, a6, a7, H, X, I, Y int32
	var w, a8, a9, ba, bb, bc, Z, J, K, aa, bd, ab, ac, L, p, q int32
	var be, bf, bg, bh, ad, bi, ae, bj, f, bk, af, bl, bm, c, ag, bn int32
	var N, bo, r, ah, ai, bp, bq, br, aj, g, bs, ak, bt, al, bu, bv int32
	var x, am, an, ao, h, ap, bw, bx, O, d, aq, ar, by, bz, as, at int32
	var au, bA, y, P, av, n, e, aw, ax, ay, az, bB, aA, bC, bD, Q int32
	var aB, bE, bF, bG, bH, aC, aD, z, aE, aF, aG, aH, aI, R, S, aJ int32
	var aK, aL, i, j, k, l, aM, aN, aO, aP, aQ, aR, aS, aT, s, aU int32
	var o, A, aV, aW, B, aX, aY, t, C, bI, bJ, bK, D, aZ, a0, E int32
	var a1, a2, a3, u int32
	var bL int64
	_, _ = ba, bK
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 111336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124398, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a3 = m.G1
	Fn5680(m, a3+111285, 500, a3+3791)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 111336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27538
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, C+124398, b+32)
	a = m.M
	goto c
G:
	t = p + 2
	goto a
H:
	t = p + 3
	goto a
f:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[249])))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if af == 0 {
		goto I
	}
	bl = m.T0[af].(func(*base.Module, int32, int32) int32)(m, f, ae)
	a = m.M
	c = bl
J:
	if c != 0 {
		goto K
	}
	s = 500
g:
	aU = m.G1
	Fn5680(m, aU+111285, s, aU+3791)
	a = m.M
	o = 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = o
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		u = o
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		u = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = o
	goto e
q:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto L
	}
	J = l2
	K = b + 72 + l2<<2
	aa = Z
M:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == 0 {
		t = J
		goto a
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto M
	}
	L = ab
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = L
	q = b + 72 + L<<2
N:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if be == 0 {
		t = p
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bf != 0 {
		goto O
	}
	t = p + 1
	goto a
D:
	bb = m.G1
	bc = Fn5882(m, l3, U, b+56, b+72, l2, v, bb+111336)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a6 = m.G1
	a7 = Fn5882(m, l3, U, b+56, b+72, l2, v, a6+111336)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
E:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto p
O:
	bg = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bg == 0 {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bh == 0 {
		goto H
	}
	ad = p + 4
	if ad != 2 {
		p = ad
		q = q + 16
		goto N
	}
	goto f
I:
	bm = m.Env.PyObject_GetAttr(m, f, ae)
	a = m.M
	c = bm
	goto J
K:
	ag = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[250])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[251])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if r == 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		g = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
	g = r
r:
	bs = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[252])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if al == 0 {
		goto U
	}
	bu = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	x = bu
V:
	am = 501
	if x == 0 {
		aJ = g
		aK = am
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		aI = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	O = 0
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), O)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if d != 0 {
		goto X
	}
	i = 0
	j = h
	k = O
	l = am
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if j == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if k == 0 {
		s = l
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		s = l
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		s = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = l
	goto g
s:
	aL = 0
	i = aL
	j = aJ
	k = aL
	l = aK
	goto b
x:
	aJ = 0
	aK = 501
	goto s
T:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto Y
	}
	bp = m.G22
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ai, bq)
	a = m.M
	if br == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aj = Fn5683(m, N)
	a = m.M
	if aj == 0 {
		goto x
	}
	g = aj
	goto r
U:
	bv = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	x = bv
	goto V
m:
	i = R
	j = S
	k = 0
	l = 500
	goto b
u:
	R = aI
	S = 0
	goto m
X:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G13
	if by != bz {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto aa
	}
	n = d
n:
	e = m.Env.PyNumber_Add(m, h, n)
	a = m.M
	if e != 0 {
		goto ab
	}
	i = 0
	j = h
	k = n
	l = 500
	goto b
y:
	if 1073741823 < P {
		n = y
		goto n
	}
	av = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		n = y
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = y
	goto n
Z:
	au = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if au != 0 {
		goto ac
	}
	i = d
	j = h
	k = O
	l = 500
	goto b
aa:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	y = d
	P = at
	goto y
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	y = au
	P = bA
	goto y
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+64))
	if aA == 0 {
		goto ad
	}
	bC = m.G1
	bD = m.Env.Py_EnterRecursiveCall(m, bC+12755)
	a = m.M
	if bD != 0 {
		aI = e
		goto u
	}
	Q = 0
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, e, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		z = aB
		goto B
	}
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE != 0 {
		R = e
		S = Q
		goto m
	}
	bF = m.G1
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+51292)
	a = m.M
	R = e
	S = Q
	goto m
B:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		o = z
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		o = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = z
	goto i
ad:
	aC = 0
	aD = m.Env.PyObject_Call(m, c, e, aC)
	a = m.M
	if aD != 0 {
		z = aD
		goto B
	}
	i = e
	j = 0
	k = aC
	l = 500
	goto b
}
func Fn6472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a3, b, a4, C, D, N, a5, a6, k, x, a7, a8, a9, y, O int32
	var c, ba, P, bb, Q, bc, bd, z, be, bf, bg, R, S, bh, bi, T int32
	var U, bj, V, bk, W, bl, bm, d, X, bn, bo, bp, bq, Y, Z, aa int32
	var ab, ac, ad, E, br, bs, p, ae, af, bt, ag, bu, bv, r, bw, g int32
	var bx, ah, by, ai, bz, bA, h, F, bB, aj, bC, ak, bD, bE, i, bF int32
	var bG, A, l, al, am, an, ao, bH, ap, G, bI, aq, ar, n, s, as int32
	var at, au, t, av, aw, ax, ay, az, aA, aB, aC, bJ, aD, bK, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, H, aN, aO, o, q, aP, aQ, aR, aS int32
	var bL, aT, bM, aU, aV, aW, I, J, K, e, f, aX, u, v, aY, aZ int32
	var j, B, a0, a1, a2, w int32
	var bN int64
	_, _ = a9, bg
	L = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	a4 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == L {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 69449
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 124857
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124398, b)
	a = m.M
b:
	a2 = m.G1
	Fn6377(m, a2+69401, 65, a2+2793)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
k:
	U = 0
	if U <= T {
		goto y
	}
	e = 0
	f = 66
a:
	aX = m.G1
	Fn6377(m, aX+69401, f, aX+2793)
	a = m.M
	u = U
	v = e
z:
	if v == 0 {
		j = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		j = u
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = j
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		w = j
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = j
	goto d
A:
	bh = m.G5
	bi = m.Env.PyObject_SetAttr(m, c, P, bh)
	a = m.M
	T = bi
	goto k
B:
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
f:
	ba = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[255])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if Q == 0 {
		goto A
	}
	bc = m.G5
	bd = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, bc)
	a = m.M
	T = bd
	goto k
i:
	if l2 != 1 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto f
j:
	a5 = m.G1
	a6 = Fn6461(m, l3, l1+l2<<2, b+64, b+60, l2, C, a5+69449)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 < 0 {
		goto B
	}
	if l2 != 0 {
		c = k
		goto f
	}
	if k != 0 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 69449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 124857
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+124398, b+32)
	a = m.M
	goto b
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto j
l:
	u = p
	v = p
	goto z
y:
	bj = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[256])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if W == 0 {
		goto E
	}
	bl = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = bl
F:
	X = 67
	if d != 0 {
		goto G
	}
	e = 0
	f = X
	goto a
E:
	bm = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = bm
	goto F
G:
	bn = m.G18
	if d == bn {
		goto m
	}
	bo = m.G17
	if d == bo {
		goto m
	}
	bp = m.G5
	if d != bp {
		goto H
	}
m:
	bq = m.G18
	aa = base.B2i32(d == bq)
I:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if aa == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
K:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483647), E)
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
	if p != 0 {
		goto L
	}
	e = E
	f = 68
	goto a
g:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = J
	f = K
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	bL = m.G5
	if o == 0 {
		e = bL
		f = r
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = m.G5
	if 1073741823 < aT {
		e = bM
		f = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	aV = 72
	aW = m.G5
	if aU != 0 {
		e = aW
		f = aV
		goto a
	}
	I = o
	J = aW
	K = aV
	goto g
M:
	o = i
	q = g
	goto e
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	o = i
	q = A
	goto e
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		e = Y
		f = X
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 67
	H = 0
	if aL == H {
		I = d
		J = H
		K = aM
		goto g
	}
	e = H
	f = aM
	goto a
H:
	Y = 0
	Z = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Z < Y {
		goto O
	}
	aa = Z
	goto I
J:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		j = aH
		goto c
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	j = aJ
	goto c
L:
	bt = m.G5
	if p == bt {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	goto l
P:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[257])))
	r = 72
	bw = m.G5
	g = Fn6368(m, bv)
	a = m.M
	if g == 0 {
		e = bw
		f = r
		goto a
	}
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[258])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == 0 {
		goto Q
	}
	bz = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	h = bz
R:
	F = 0
	if h == F {
		o = F
		q = g
		goto e
	}
	bB = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[259])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ak == 0 {
		goto S
	}
	bD = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	i = bD
T:
	if i == 0 {
		o = F
		q = g
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G12
	if bF != bG {
		goto U
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
W:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bH = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[260])))
	if ap == 0 {
		goto N
	}
	ar = b + 64
	n = ap
	s = A
	as = l
	at = 2
X:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
Y:
	t = m.Env.PyObject_Vectorcall(m, s, ar, at, n)
	a = m.M
	Fn6354(m, as)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	bJ = m.G5
	if t == 0 {
		e = bJ
		f = r
		goto a
	}
	Fn6471(m, t)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = m.G5
	if 1073741823 < aD {
		e = bK
		f = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	aF = 72
	aG = m.G5
	if aE == 0 {
		I = t
		J = aG
		K = aF
		goto g
	}
	e = aG
	f = aF
	goto a
Q:
	bA = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	h = bA
	goto R
S:
	bE = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	i = bE
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[260])))
	if aq == G {
		goto M
	}
	ar = b + 68
	n = aq
	s = g
	as = G
	at = -2147483647
	goto X
}
func Fn6706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, H, P, bg, bh, bi, p, af, Q, bj, bk, c, v, ag, ah, ai int32
	var bl, R, bm, w, aj, ak, bn, bo, bp, al, k, am, bq, S, br, x int32
	var an, ao, bs, bt, bu, ap, q, aq, bv, T, bw, y, ar, as, bx, by int32
	var bz, at, I, b, au, bA, U, av, bB, V, bC, W, aw, bD, X, bE int32
	var Y, ax, bF, J, ay, bG, Z, az, bH, aa, bI, z, aA, aB, bJ, bK int32
	var bL, aC, e, bM, aD, bN, aE, bO, bP, j, aF, aG, aH, bQ, bR, f int32
	var bS, bT, bU, bV, bW, ab, aI, aJ, aK, aL, aM, bX, ac, bY, A, aN int32
	var aO, bZ, b0, b1, aP, g, b2, aQ, b3, aR, b4, b5, d, aS, aT, aU int32
	var K, aV, b6, b7, L, N, aW, aX, aY, aZ, a0, h, i, a1, a2, a3 int32
	var r, B, C, l, a4, a5, a6, a7, ad, s, t, u, a8, a9, O, D int32
	var ba, ae, E, F, bb, bc, n, o, bd, be, G int32
	bf = m.G0
	H = bf - 16
	m.G0 = H
	P = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[262])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[263])))
	p = Fn6512(m, bh, H+12, 1, bi, 2)
	a = m.M
	if p != 0 {
		goto D
	}
	af = m.G1
	Fn6524(m, af+24791, 818, af+2958)
	a = m.M
	G = 0
b:
	m.G0 = H + 16
	return G
D:
	Q = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[261])))
	c = Fn6513(m, p, bk)
	a = m.M
	if c != 0 {
		goto E
	}
	a2 = p
	a3 = 818
F:
	r = a2
	B = Q
	C = a3
	l = 0
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if l == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ad = 0
	if B == ad {
		O = C
		D = ad
		goto f
	}
	s = B
	t = C
	u = ad
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		O = t
		D = u
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		O = t
		D = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = t
	D = u
f:
	ba = m.G1
	Fn6524(m, ba+24791, O, ba+2958)
	a = m.M
	ae = 0
	if c == ae {
		n = ae
		o = D
		goto h
	}
	E = ae
	F = D
k:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		n = E
		o = F
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		n = E
		o = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	o = F
h:
	if o == 0 {
		G = n
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		G = n
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		G = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = n
	goto b
E:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ai = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[264])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[265])))
	bm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bl, R, bm)
	a = m.M
	if w == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
	k = w
m:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[264])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[266])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if x == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		q = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
	q = x
n:
	aq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[264])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[267])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if y == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		I = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	I = y
o:
	b = m.Env.PyList_New(m, int32(7))
	a = m.M
	if b != 0 {
		goto J
	}
	r = k
	B = I
	C = 820
	l = q
	goto d
a:
	a1 = m.G1
	Fn6524(m, a1+24791, h, a1+2958)
	a = m.M
	E = 0
	F = i
	goto k
p:
	h = 821
	i = 0
	goto a
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto K
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ak, bo)
	a = m.M
	if bp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	al = Fn6527(m, R)
	a = m.M
	if al == 0 {
		goto p
	}
	k = al
	goto m
q:
	a2 = k
	a3 = 825
	goto F
H:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto L
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ap = Fn6527(m, S)
	a = m.M
	if ap == 0 {
		goto q
	}
	q = ap
	goto n
I:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto r
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, as, by)
	a = m.M
	if bz != 0 {
		goto M
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
r:
	at = Fn6527(m, T)
	a = m.M
	if at != 0 {
		I = at
		goto o
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
J:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	bA = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[268])))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		V = au
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = bB
N:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	bC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[269])))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		X = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = bD
O:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	bE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[270])))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		J = X
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = bF
P:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Y
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		Z = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = c
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[264])))
	aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[271])))
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bH, aa, bI)
	a = m.M
	if z == 0 {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		e = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
	e = z
s:
	bM = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[272])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aE == 0 {
		goto S
	}
	bO = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	j = bO
T:
	if j != 0 {
		goto U
	}
	L = e
	N = 830
V:
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		h = N
		i = b
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	if aX != 0 {
		h = N
		i = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = N
	i = b
	goto a
R:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto t
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aB, bK)
	a = m.M
	if bL != 0 {
		goto W
	}
	h = 830
	i = b
	goto a
t:
	aC = Fn6527(m, aa)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	h = 830
	i = b
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
S:
	bP = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	j = bP
	goto T
c:
	a0 = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if a0 != 0 {
		E = a0
		F = b
		goto k
	}
	h = 833
	i = b
	goto a
u:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
U:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aH = 830
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[273])))
	f = m.Env.PyObject_RichCompare(m, j, bR, int32(5))
	a = m.M
	if f == 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	bS = m.G18
	if f == bS {
		goto w
	}
	bT = m.G17
	if f == bT {
		goto w
	}
	bU = m.G5
	if f != bU {
		goto X
	}
w:
	bV = m.G18
	ab = base.B2i32(f == bV)
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if ab < 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if ab == 0 {
		goto c
	}
	aM = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[264])))
	ac = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[274])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if A == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	g = A
z:
	b2 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[267])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aR == 0 {
		goto aa
	}
	b4 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	d = b4
ab:
	if d != 0 {
		goto ac
	}
	s = g
	t = 831
	u = b
	goto g
X:
	bW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	ab = bW
	goto Y
Z:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto A
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aO, b0)
	a = m.M
	if b1 != 0 {
		goto ad
	}
	h = 831
	i = b
	goto a
A:
	aP = Fn6527(m, ac)
	a = m.M
	if aP != 0 {
		g = aP
		goto z
	}
	h = 831
	i = b
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aa:
	b5 = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	d = b5
	goto ab
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU <= K {
		goto C
	}
	if K <= aU>>1 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+K<<2))) = d
	goto u
C:
	b7 = m.Env.PyList_Append(m, b, d)
	a = m.M
	if b7 != -1 {
		goto u
	}
	L = d
	N = 831
	goto V
}
func Fn7431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a6, b, Z, t, aa, I, ab, J, ac, K, ad, L, a7, a8, N int32
	var ae, O, af, P, ag, u, a9, ba, bb, Q, bc, bd, ah, ai, R, S int32
	var be, T, U, j, k, bf, bg, bh, bi, aj, bj, l, bk, v, bl, bm int32
	var ak, bn, bo, V, W, bp, al, bq, br, h, e, bs, w, bt, bu, bv int32
	var am, c, an, ao, bw, ap, bx, aq, by, bz, f, bA, x, bB, bC, bD int32
	var ar, g, as, at, au, bE, bF, av, bG, bH, aw, ax, ay, az, aA, n int32
	var aB, aC, aD, aE, bI, bJ, o, aF, aG, aH, aI, y, p, aJ, aK, aL int32
	var q, z, aM, aN, aO, aP, aQ, d, aR, X, aS, A, B, aT, aU, i int32
	var C, aV, aW, D, aX, aY, r, E, bK, bL, bM, F, aZ, a0, G, a1 int32
	var a2, H, a3, a4, a5, s int32
	var bN, bO int64
	_, _ = bb, bM
	Y = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	if l3 == Y {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	aa = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+124398, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	Fn7328(m, a5+94271, 325, a5+2057)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27538
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+124398, b+32)
	a = m.M
	goto c
C:
	r = k + 2
	goto b
D:
	r = k + 3
	goto b
E:
	r = l2 + S
	goto b
f:
	bj = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bj != bl {
		goto F
	}
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[277])))
	if v == 0 {
		goto G
	}
	bn = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l, ak)
	a = m.M
	V = bn
H:
	if V != 0 {
		A = l
		B = V
		goto I
	}
	d = 327
a:
	aR = m.G1
	Fn7328(m, aR+94271, d, aR+2057)
	a = m.M
	X = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == X {
		i = X
		goto i
	}
	A = aS
	B = X
I:
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		i = B
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		i = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = i
	goto e
o:
	ah = 3
	ai = l2 & ah
	if ai == ah {
		U = l2
		goto J
	}
	R = b + 56 + l2<<2
	S = 0
K:
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	if be == 0 {
		goto E
	}
	T = S + 1
	if ai^T != 3 {
		R = R + 4
		S = T
		goto K
	}
	U = l2 + T
J:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 56 + U<<2
	k = U
L:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		r = k
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bg != 0 {
		goto M
	}
	r = k + 1
	goto b
z:
	Q = 0
	bc = m.G1
	bd = Fn7379(m, l3, aa, b+80, Q, b+56, l2, t, bc+94352, Q)
	a = m.M
	if bd < Q {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto f
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	a7 = m.G1
	a8 = Fn7379(m, l3, aa, b+80, L, b+56, l2, t, a7+94352, L)
	a = m.M
	if a8 < L {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
M:
	bh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bi == 0 {
		goto D
	}
	aj = k + 4
	if aj != 3 {
		j = j + 16
		k = aj
		goto L
	}
	goto f
F:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[278])))
	if v == 0 {
		goto T
	}
	bq = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l, al)
	a = m.M
	h = bq
U:
	e = 328
	if h == 0 {
		d = e
		goto a
	}
	bs = m.G1
	w = m.Env.PyObject_Repr(m, h)
	a = m.M
	if w == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[279])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bv = m.G27
	if bu == bv {
		c = w
		goto V
	}
	am = Fn7432(m, w, bt)
	a = m.M
	if am == 0 {
		goto p
	}
	c = am
V:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[280])))
	bx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aq == 0 {
		goto W
	}
	by = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, W, ap)
	a = m.M
	f = by
X:
	if f == 0 {
		aL = c
		goto r
	}
	bA = m.G1
	x = m.Env.PyObject_Repr(m, f)
	a = m.M
	if x == 0 {
		y = c
		p = f
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[279])))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bD = m.G27
	if bC == bD {
		g = x
		goto Y
	}
	ar = Fn7432(m, x, bB)
	a = m.M
	if ar == 0 {
		y = c
		p = f
		goto k
	}
	g = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	au = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = 25
	ay = 31
	az = 2
	aA = 7
	n = Fn7421(m, b+80, 4, bG+bH+28, aw<<(uint(ax)%32)>>(uint(ay)%32)+int32(uint32(aw)>>(uint(az)%32))&aA|(av<<(uint(ax)%32)>>(uint(ay)%32)+int32(uint32(av)>>(uint(az)%32))&aA))
	a = m.M
	if n == 0 {
		q = g
		z = c
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	bI = m.G4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	o = Fn7321(m, bJ, b+76, -2147483647)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		d = e
		goto a
	}
	Fn7420(m, o)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = e
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		d = e
		goto a
	}
	aQ = o
Z:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	d = e
	goto a
G:
	bo = m.Env.PyObject_GetAttr(m, l, ak)
	a = m.M
	V = bo
	goto H
T:
	br = m.Env.PyObject_GetAttr(m, l, al)
	a = m.M
	h = br
	goto U
t:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if q == 0 {
		d = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		d = e
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		d = e
		goto a
	}
	aQ = q
	goto Z
r:
	q = 0
	z = aL
	goto t
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if y == 0 {
		d = e
		goto a
	}
	aL = y
	goto r
p:
	y = 0
	p = h
	goto k
W:
	bz = m.Env.PyObject_GetAttr(m, W, ap)
	a = m.M
	f = bz
	goto X
}
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, S, T, ae, be, bf, l, B, bg, bh, bi, C, af int32
	var u, ag, d, ah, D, bj, bk, bl, ai, aj, bm, ak, bn, al, bo, bp int32
	var f, am, bq, br, an, ao, ap, aq, ar, E, bs, as, bt, F, U, G int32
	var H, at, I, e, v, h, g, bu, bv, au, bw, V, av, W, aw, X int32
	var ax, Y, ay, az, bx, by, bz, aA, aB, aC, aD, t, c, aE, aF, aG int32
	var bA, Z, bB, w, aH, aI, bC, bD, bE, aJ, n, aK, aL, aM, aN, aO int32
	var bF, bG, j, aP, aQ, aR, J, aS, bH, bI, i, aT, bJ, aU, K, aV int32
	var bK, bL, aW, aX, aY, aZ, a0, aa, ab, L, x, N, O, a1, a2, o int32
	var p, q, a3, a4, y, z, a5, bM, ac, P, Q, a6, r, s, a7, a8 int32
	var k, R, a9, ba, bb, A int32
	var bN int64
	_, _ = bi, bl
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == ad {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 24081
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 124857
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+124398, b)
	a = m.M
a:
	bb = m.G1
	Fn7724(m, bb+24005, 72, bb+2309)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		A = k
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		A = k
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = k
	goto d
E:
	bm = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[284])))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if al == 0 {
		goto F
	}
	bo = m.T0[al].(func(*base.Module, int32, int32) int32)(m, u, ak)
	a = m.M
	f = bo
G:
	if f != 0 {
		goto H
	}
	y = 79
	z = 0
e:
	a5 = m.G1
	Fn7724(m, a5+24005, y, a5+2309)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = bM
	P = z
	Q = 0
I:
	if 1073741823 < ac {
		r = P
		s = Q
		goto h
	}
	a6 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		r = P
		s = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = P
	s = Q
h:
	if r == 0 {
		k = s
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		k = s
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto b
J:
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
i:
	ag = 0
	d = m.Env.PyList_New(m, ag)
	a = m.M
	if d != 0 {
		goto E
	}
	ah = m.G1
	Fn7724(m, ah+24005, 78, ah+2309)
	a = m.M
	k = ag
	goto b
l:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	u = C
	goto i
m:
	be = m.G1
	bf = Fn7764(m, l3, l1+l2<<2, b+56, b+52, l2, S, be+24081)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto J
	}
	if l2 != 0 {
		u = l
		goto i
	}
	if l != 0 {
		u = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 24081
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 124857
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, B+124398, b+32)
	a = m.M
	goto a
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto m
F:
	bp = m.Env.PyObject_GetAttr(m, u, ak)
	a = m.M
	f = bp
	goto G
H:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G14
	if am == bq {
		goto M
	}
	br = m.G13
	if am != br {
		goto N
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an <= 1073741823 {
		goto O
	}
	I = 0
	e = f
	v = 0
j:
	h = I
	g = 0
c:
	if v != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G14
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu != bv {
		goto Q
	}
	if au <= h {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bw+h<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if av < 1073741824 {
		X = V
		ax = av
		goto n
	}
	Y = V
o:
	t = h + 1
	c = Y
R:
	if g == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aG = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[285])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[286])))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Z, bB)
	a = m.M
	if w == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		n = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
	n = w
p:
	aK = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if aK != -1 {
		goto T
	}
	aa = 80
	ab = n
q:
	L = aa
	x = ab
	N = c
	O = e
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if O == 0 {
		y = L
		z = N
		goto e
	}
	o = L
	p = N
	q = O
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		y = o
		z = p
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		y = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = o
	z = p
	goto e
t:
	o = 80
	p = c
	q = e
	goto g
u:
	if 1073741823 < U {
		I = F
		e = G
		v = H
		goto j
	}
	at = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		I = F
		e = G
		v = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = F
	e = G
	v = H
	goto j
N:
	aq = 0
	ar = 79
	E = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if E != 0 {
		goto U
	}
	L = ar
	x = f
	N = aq
	O = 0
	goto r
O:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	ap = 0
	F = ap
	U = ao
	G = f
	H = ap
	goto u
U:
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	if as == 0 {
		L = ar
		x = f
		N = aq
		O = E
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	F = -1
	U = bt
	G = E
	H = as
	goto u
f:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto V
	}
	r = g
	s = d
	goto h
P:
	ay = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ay != 0 {
		t = h
		c = ay
		goto R
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto f
	}
	bx = m.G25
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn7771(m, az, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	o = 79
	p = g
	q = e
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
	Y = X
	goto o
Q:
	if au <= h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		Y = W
		goto o
	}
	X = W
	ax = aw
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
V:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	ac = aD
	P = g
	Q = d
	goto I
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto X
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aI, bD)
	a = m.M
	if bE == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aJ = Fn7730(m, Z)
	a = m.M
	if aJ == 0 {
		goto t
	}
	n = aJ
	goto p
T:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if aK == 0 {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
Z:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j != 0 {
		goto aa
	}
	o = 81
	p = c
	q = e
	goto g
y:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	h = t
	g = c
	goto c
z:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		h = t
		g = c
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		h = t
		g = c
		goto c
	}
	a0 = j
	goto y
Y:
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto ab
	}
	o = 83
	p = c
	q = e
	goto g
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR <= J {
		goto A
	}
	if J <= aR>>1 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + 1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bH+J<<2))) = j
	goto z
A:
	bI = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bI != -1 {
		goto z
	}
	aa = 81
	ab = j
	goto q
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU <= K {
		goto B
	}
	if K <= aU>>1 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+K<<2))) = i
af:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		h = t
		g = c
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		h = t
		g = c
		goto c
	}
	a0 = i
	goto y
B:
	bL = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bL != -1 {
		goto af
	}
	aa = 83
	ab = i
	goto q
}
func Fn8365(m *base.Module, l0 int32) {
	a := m.M
	var a7, a8, a9, ba, bb, bc, bd, b, N, O, c, P, Q, d, R, S int32
	var e, T, U, f, V, W, g, X, Y, h, Z, aa, i, ab, ac, j int32
	var ad, ae, k, af, ag, l, ah, ai, n, aj, ak, o, al, am, p, an int32
	var ao, q, ap, aq, r, ar, as, s, at, au, t, av, aw, u, ax, ay int32
	var v, az, aA, w, aB, aC, x, aD, aE, y, aF, aG, z, aH, aI, A int32
	var aJ, aK, B, aL, aM, C, aN, aO, D, aP, aQ, E, aR, aS, F, aT int32
	var aU, G, aV, aW, H, aX, aY, I, aZ, a0, J, a1, a2, K, a3, a4 int32
	var L, a5, a6, be, bf int32
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+196))
	if a8 == 0 {
		goto a
	}
	a9 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a9 != 0 {
		goto a
	}
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if bc != ba+4472 {
		goto a
	}
	bd = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bd != 0 {
		goto L
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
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
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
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
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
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
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+160))
	m.T0[bf].(func(*base.Module, int32))(m, l0)
	a = m.M
L:
	return
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bc, b, bd, K, L, ab, be, bf, n, A, bg, bh, bi, B, ac int32
	var i, c, ad, bj, bk, ae, C, bl, bm, bn, af, ag, ah, ai, D, bo int32
	var aj, N, d, E, e, g, bp, bq, ak, br, O, al, P, am, an, Q int32
	var R, ao, ap, bs, bt, bu, aq, ar, as, at, bv, q, bw, S, bx, au int32
	var by, T, bz, bA, bB, bC, bD, bE, bF, U, bG, t, av, aw, bH, bI int32
	var ax, bJ, ay, V, bK, u, az, aA, bL, bM, aB, bN, aC, f, aD, W int32
	var aE, aF, F, aG, aH, j, G, aI, aJ, aK, bO, X, bP, v, aL, aM int32
	var bQ, bR, bS, aN, h, bT, bU, Y, Z, aO, aP, aQ, aR, aS, w, r int32
	var aT, s, aU, aV, aW, aX, bV, aY, aZ, x, y, a0, a1, k, l, a2 int32
	var a3, H, I, a4, a5, o, a6, a7, a8, p, J, a9, ba, bb, z int32
	var bW int64
	_, _ = bi, bn
	aa = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bd = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == aa {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 27203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 124857
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+124398, b)
	a = m.M
b:
	bb = m.G1
	Fn8736(m, bb+27182, 2976, bb+3760)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		z = p
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		z = p
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto e
d:
	a8 = m.G1
	Fn8736(m, a8+27182, 2977, a8+3760)
	a = m.M
	p = 0
	goto f
g:
	if o == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		o = H
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		o = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = H
	goto g
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if l == 0 {
		o = k
		goto g
	}
	H = k
	I = l
	goto r
i:
	e = 0
	g = N
j:
	if E != 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != bq {
		goto E
	}
	if ak <= g {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(br+g<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al < 1073741824 {
		an = al
		Q = O
		goto t
	}
	R = O
u:
	j = R
	G = g + 1
F:
	if e == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aK = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[289])))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[290])))
	bP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, X, bP)
	a = m.M
	if v == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		h = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	h = v
v:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bU = m.G12
	if bT == bU {
		goto H
	}
	aS = -2147483647
	w = h
	r = 0
	aT = b + 60
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = Fn8729(m, w, aT, aS)
	a = m.M
	if r == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if s == 0 {
		goto m
	}
	bV = m.Env.PyDict_SetItem(m, c, s, j)
	a = m.M
	if bV == 0 {
		goto J
	}
	x = s
	y = j
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		k = x
		l = d
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		k = x
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = x
	l = d
	goto a
K:
	ai = 0
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D != 0 {
		goto L
	}
	k = ai
	l = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	ah = 0
	N = ah
	d = i
	E = ah
	goto i
N:
	if n == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G14
	if ad == bj {
		goto O
	}
	bk = m.G13
	if ad != bk {
		goto K
	}
O:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 1073741823 {
		goto M
	}
	N = 0
	d = i
	E = 0
	goto i
p:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	i = B
	goto n
q:
	be = m.G1
	bf = Fn8873(m, l3, l1+l2<<2, b+56, b+52, l2, K, be+27203)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto N
	}
	if l2 != 0 {
		i = n
		goto n
	}
	if n != 0 {
		i = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 27203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 124857
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+124398, b+32)
	a = m.M
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto q
L:
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if aj == 0 {
		k = ai
		l = D
		goto a
	}
	N = -1
	d = D
	E = aj
	goto i
R:
	x = 0
	y = j
	goto x
S:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	F = m.Env.PySequence_List(m, f)
	a = m.M
	if F != 0 {
		goto T
	}
	H = 0
	I = f
	goto r
U:
	W = 0
	if e == W {
		k = W
		l = d
		goto a
	}
	x = W
	y = e
	goto x
h:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[291])))
	if q == 0 {
		goto V
	}
	bw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[292])))
	if S == 4 {
		goto W
	}
	switch S + -128 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	switch S + -1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
Y:
	U = m.G1
	bG = m.G0
	t = bG - 16
	m.G0 = t
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	if av != 0 {
		ax = av
		goto ac
	}
	aw = 0
	bH = Fn8997(m, U+1028648)
	a = m.M
	if bH < aw {
		ay = aw
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	ax = bI
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	bJ = Fn8729(m, ax, t+12, -2147483647)
	a = m.M
	ay = bJ
ad:
	m.G0 = t + 16
	f = ay
c:
	if f != 0 {
		goto S
	}
	aD = 0
	k = aD
	l = aD
	goto a
D:
	ao = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		j = ao
		G = g
		goto F
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto h
	}
	bs = m.G25
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn8760(m, ap, bt)
	a = m.M
	if bu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
	R = Q
	goto u
E:
	if ak <= g {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		R = P
		goto u
	}
	an = am
	Q = P
	goto t
V:
	V = m.G1
	bK = m.G0
	u = bK - 16
	m.G0 = u
	az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[293])))
	if az != 0 {
		aB = az
		goto ae
	}
	aA = 0
	bL = Fn8997(m, V+1028648)
	a = m.M
	if bL < aA {
		aC = aA
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[293])))
	aB = bM
ae:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	bN = Fn8729(m, aB, u+12, -2147483647)
	a = m.M
	aC = bN
af:
	m.G0 = u + 16
	f = aC
	goto c
aa:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[294])))
	bF = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	f = bF
	goto c
ab:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[294])))
	bC = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, 0)
	a = m.M
	f = bC
	goto c
Z:
	T = 0
	bz = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, T, T, T)
	a = m.M
	f = bz
	goto c
X:
	au = 0
	by = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, au, au)
	a = m.M
	f = by
	goto c
W:
	bx = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	f = bx
	goto c
T:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		p = F
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		p = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = F
	goto f
m:
	goto R
G:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ag
	}
	bQ = m.G22
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aM, bR)
	a = m.M
	if bS == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aN = Fn8739(m, X)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto v
H:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aS = 2
	w = Y
	r = Z
	aT = b + 56
	goto I
J:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		e = j
		g = G
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		e = j
		g = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = j
	g = G
	goto j
}
func Fn9096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ak, b, E, h, F, r, G, s, H, t, I, al, am, u, J int32
	var v, K, w, L, i, an, ao, ap, aq, ar, N, O, x, y, as, z int32
	var A, c, d, at, au, av, aw, P, Q, ax, B, ay, f, R, S, az int32
	var aA, aB, T, e, C, U, V, W, j, X, Y, k, Z, aa, l, ab int32
	var ac, g, n, aC, aD, aE, o, ad, ae, p, af, ag, q, ah, ai, aj int32
	var aF, aG int64
	_, _ = ap, aE
	D = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == D {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto k
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, i+124398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aj = m.G1
	Fn8736(m, aj+106958, 3230, aj+3760)
	a = m.M
d:
	m.G0 = b + 96
	return 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27538
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+124398, b+32)
	a = m.M
	goto b
s:
	g = d + 2
	goto a
t:
	g = d + 3
	goto a
u:
	g = l2 + y
	goto a
e:
	Q = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[297])))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ax, B, ay)
	a = m.M
	if f == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		e = f
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	e = f
n:
	C = 0
	Fn8771(m, e, C, C, C)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	W = m.G1
	Fn8736(m, W+106958, 3233, W+3760)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
o:
	N = 3
	O = l2 & N
	if O == N {
		A = l2
		goto w
	}
	x = b + 80 + l2<<2
	y = 0
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		goto u
	}
	z = y + 1
	if O^z != 3 {
		x = x + 4
		y = z
		goto x
	}
	A = l2 + z
w:
	if uint32(l2) < 3 {
		goto e
	}
	c = b + 80 + A<<2
	d = A
y:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		g = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if au != 0 {
		goto z
	}
	g = d + 1
	goto a
p:
	aq = m.G1
	ar = Fn8873(m, l3, F, b+64, b+80, l2, h, aq+107059)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	al = m.G1
	am = Fn8873(m, l3, F, b+64, b+80, l2, h, al+107059)
	a = m.M
	if am < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto m
z:
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aw == 0 {
		goto t
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto y
	}
	goto e
v:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	az = m.G22
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, S, aA)
	a = m.M
	if aB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn8739(m, B)
	a = m.M
	if T == 0 {
		goto f
	}
	e = T
	goto n
}
func Fn9098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a2, b, a3, F, G, T, a4, a5, j, t, a6, a7, a8, u, U int32
	var v, a9, h, ba, H, k, bb, V, I, w, bc, bd, be, W, X, Y int32
	var J, Z, bf, x, c, d, aa, bg, K, bh, o, ab, ac, bi, bj, bk int32
	var ad, e, bl, ae, bm, af, bn, bo, g, y, ag, bp, bq, L, N, ah int32
	var ai, aj, ak, al, p, n, am, br, bs, q, an, ao, ap, aq, ar, z int32
	var as, at, au, av, aw, ax, ay, r, bt, l, i, bu, az, bv, bw, bx int32
	var by, bz, O, aA, aB, P, bA, aC, Q, aD, bB, bC, R, bD, A, aE int32
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D int32
	var aS, aT, aU, aV, aW, aX, aY, f, E, aZ, a0, a1, s int32
	var bE int64
	_, _ = a8, be
	S = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	a3 = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == S {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 55989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124398, b)
	a = m.M
b:
	a1 = m.G1
	Fn8736(m, a1+55968, 3239, a1+3760)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		s = f
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		s = f
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		s = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = f
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = x
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if c == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = m.G1
	Fn8736(m, aY+55968, 3244, aY+3760)
	a = m.M
	f = 0
	goto a
d:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		f = aO
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	f = aQ
	goto a
t:
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[289])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[299])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if o == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		e = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	e = o
u:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[300])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto D
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bn
E:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto F
	}
	if 1073741823 < y {
		goto v
	}
	ag = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G12
	if bp == bq {
		goto G
	}
	al = -2147483646
	p = g
	n = 0
	am = b + 68
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	q = Fn8729(m, p, am, al)
	a = m.M
	if n == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+92))
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	if z == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		f = q
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = q
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto a
I:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
J:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
K:
	bf = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	x = k
	c = J
	d = bf
	goto t
L:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
n:
	a9 = m.G5
	if v == a9 {
		goto d
	}
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+92))
	H = ba
M:
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == 0 {
		goto N
	}
	bb = m.G5
	if k != bb {
		goto I
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if V != 0 {
		H = V
		goto M
	}
	I = 0
	x = I
	c = I
	d = I
	goto t
r:
	if l2 != 1 {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto n
s:
	a4 = m.G1
	a5 = Fn8873(m, l3, l1+l2<<2, b+64, b+60, l2, F, a4+55989)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 < 0 {
		goto L
	}
	if l2 != 0 {
		v = j
		goto n
	}
	if j != 0 {
		v = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 55989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 124857
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+124398, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto s
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bt = m.G4
	if r == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	if l != i {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	B = r
R:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	if C == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bi = m.G22
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ac, bj)
	a = m.M
	if bk == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn8739(m, K)
	a = m.M
	if ad == 0 {
		goto c
	}
	e = ad
	goto u
D:
	bo = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bo
	goto E
F:
	if 1073741823 < y {
		goto c
	}
	ay = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto x
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	al = 3
	p = L
	n = N
	am = b + 64
	goto H
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if az&67108864 == 0 {
		goto V
	}
	bv = Fn8912(m, l, i)
	a = m.M
	R = bv
y:
	if R == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+88))
	A = bD
z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aE
	if A == aE {
		goto o
	}
	B = A
	goto R
V:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if -1 < bx {
		goto g
	}
	if -1 < az {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if by&1073741824 == 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bz&64 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if O == 0 {
		goto W
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aA < 1 {
		goto f
	}
	aB = aA
	P = O + 16
X:
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if bA == i {
		A = r
		goto z
	}
	aC = aB + -1
	if aC == 0 {
		goto f
	}
	aB = aC
	P = P + 4
	goto X
g:
	bC = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	R = bC
	goto y
W:
	Q = l
Y:
	if Q == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if aD != i {
		Q = aD
		goto Y
	}
	A = r
	goto z
Z:
	bB = m.G24
	R = base.B2i32(i == bB)
	goto y
}
func Fn9765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b, Q, a0, r, R, E, S, F, T, a1, a2, G, U, H, V int32
	var s, a3, a4, a5, a6, a7, W, I, J, X, a8, Y, Z, K, i, j int32
	var a9, ba, bb, bc, aa, c, ab, ac, bd, be, f, ad, ae, bf, bg, bh int32
	var bi, af, ag, ah, ai, bj, bk, k, bl, bm, n, aj, ak, al, am, bn int32
	var an, bo, ao, bp, bq, e, ap, aq, ar, br, bs, g, as, L, at, au int32
	var av, bt, bu, bv, bw, aw, ax, ay, az, aA, aB, bx, by, l, bz, bA int32
	var o, aC, aD, aE, aF, aG, aH, aI, aJ, t, u, aK, aL, v, w, aM int32
	var aN, d, aO, x, y, aP, aQ, N, bB, O, z, P, aR, h, A, aS int32
	var aT, p, B, bC, bD, bE, C, aU, aV, D, aW, aX, aY, q int32
	var bF int64
	_, _ = a5, bE
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	bF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 5863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+124398, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	aY = m.G1
	Fn9626(m, aY+5839, 1338, aY+2429)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 5863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+124398, b+32)
	a = m.M
	goto c
A:
	p = i + 2
	goto b
B:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f != 0 {
		goto D
	}
	d = 1340
a:
	aO = m.G1
	Fn9626(m, aO+5839, d, aO+2429)
	a = m.M
	N = c
E:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	z = 0
	P = bB
F:
	if 1073741823 < P {
		h = z
		goto g
	}
	aR = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aR
	if aR != 0 {
		h = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = h
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		q = h
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = h
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto G
	}
	I = l2
	J = b + 72 + l2<<2
	X = W
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == 0 {
		p = I
		goto b
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto H
	}
	K = Y
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = K
	j = b + 72 + K<<2
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 0 {
		p = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ba != 0 {
		goto J
	}
	p = i + 1
	goto b
x:
	a6 = m.G1
	a7 = Fn9730(m, l3, R, b+56, b+72, l2, r, a6+5863)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a1 = m.G1
	a2 = Fn9730(m, l3, R, b+56, b+72, l2, r, a1+5863)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
J:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bb == 0 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bc == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto I
	}
	goto f
h:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9626(m, aP+5839, x, aP+2429)
	a = m.M
	if aQ != 0 {
		N = aQ
		goto E
	}
	h = 0
	goto g
D:
	bf = m.G18
	if f == bf {
		goto o
	}
	bg = m.G17
	if f == bg {
		goto o
	}
	bh = m.G5
	if f != bh {
		goto O
	}
o:
	bi = m.G18
	ag = base.B2i32(f == bi)
P:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if ag == 0 {
		goto Q
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[305])))
	k = Fn9611(m, bk)
	a = m.M
	if k != 0 {
		goto R
	}
	d = 1341
	goto a
q:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		d = v
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN == 0 {
		x = v
		y = w
		goto h
	}
	d = v
	goto a
O:
	af = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= af {
		ag = af
		goto P
	}
	v = 1340
	w = f
	goto q
r:
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		d = t
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		d = t
		goto a
	}
	x = t
	y = u
	goto h
s:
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
	if az != 0 {
		goto S
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[305])))
	l = Fn9611(m, by)
	a = m.M
	if l != 0 {
		goto T
	}
	d = 1343
	goto a
U:
	ax = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	ay = 1341
	if ax != 0 {
		d = ay
		goto a
	}
	x = ay
	y = n
	goto h
Q:
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[306])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ao == 0 {
		goto V
	}
	bp = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	e = bp
W:
	ap = 1342
	if e == 0 {
		d = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
X:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	L = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		au = L
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto j
	}
	au = at
Y:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if g == 0 {
		d = ap
		goto a
	}
	bt = m.G18
	if g == bt {
		goto u
	}
	bu = m.G17
	if g == bu {
		goto u
	}
	bv = m.G5
	if g != bv {
		goto Z
	}
u:
	bw = m.G18
	az = base.B2i32(g == bw)
	goto s
R:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[307])))
	n = Fn9624(m, k, bm, 0)
	a = m.M
	if n == 0 {
		v = 1341
		w = k
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	al = 0
	Fn9667(m, n, al, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if am <= 1073741823 {
		goto U
	}
	d = 1341
	goto a
V:
	bq = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	e = bq
	goto W
Z:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		az = aw
		goto s
	}
	t = 1342
	u = g
	goto r
S:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto aa
	}
	h = c
	goto g
T:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[308])))
	o = Fn9624(m, l, bA, 0)
	a = m.M
	if o == 0 {
		t = 1343
		u = l
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aE = 0
	Fn9667(m, o, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aF <= 1073741823) {
		d = 1343
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	aH = 1343
	if aG != 0 {
		d = aH
		goto a
	}
	x = aH
	y = o
	goto h
aa:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	O = c
	z = c
	P = aJ
	goto F
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, O, aV, t, P, A, Q, B, R, aW, aX, C, S, D, T int32
	var u, aY, aZ, a0, a1, a2, U, E, F, V, a3, W, X, G, i, j int32
	var a4, a5, a6, a7, Y, a8, Z, e, H, a9, aa, ba, bb, c, ab, bc int32
	var l, bd, be, I, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, J, ac int32
	var ad, n, ae, af, ag, bo, K, bp, o, ah, ai, bq, br, bs, aj, ak int32
	var al, am, an, d, ao, ap, bt, bu, p, aq, ar, bv, bw, L, N, as int32
	var at, au, av, aw, k, q, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, g, aK, h, v, aL, aM, w, aN, aO, r, x, bx, by int32
	var bz, y, aP, aQ, z, aR, aS, aT, s int32
	var bA int64
	_, _ = a0, bz
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto n
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 69806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+124398, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aT = m.G1
	Fn9626(m, aT+69791, 1753, aT+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 69806
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+124398, b+32)
	a = m.M
	goto c
D:
	r = i + 2
	goto b
E:
	r = i + 3
	goto b
f:
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[311])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto F
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, H, Z)
	a = m.M
	c = ba
G:
	ab = 1756
	if c == 0 {
		g = ab
		goto a
	}
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[312])))
	bd = m.G5
	if l != bd {
		goto H
	}
	be = m.G5
	if c != be {
		goto g
	}
	n = 1
h:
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
	if n == 0 {
		goto I
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[313])))
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[314])))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bo, K, bp)
	a = m.M
	if o == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	d = o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
K:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	p = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if p == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G12
	if bv == bw {
		goto M
	}
	aw = b + 60
	k = 0
	q = d
	ax = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = Fn9612(m, q, aw, ax)
	a = m.M
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if ay != 0 {
		h = ay
		goto k
	}
	g = 1759
a:
	aK = m.G1
	Fn9626(m, aK+69791, g, aK+2429)
	a = m.M
	h = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = h
	goto e
t:
	U = (2 - l2) & 3
	if U == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	V = U
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		r = E
		goto b
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		E = W
		F = F + 4
		V = X
		goto P
	}
	G = W
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == 0 {
		r = i
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 0 {
		goto R
	}
	r = i + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn9730(m, l3, P, b+56, b+72, l2, t, a1+69806)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn9730(m, l3, P, b+56, b+72, l2, t, aW+69806)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a7 == 0 {
		goto E
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto Q
	}
	goto f
F:
	bb = m.Env.PyObject_GetAttr(m, H, Z)
	a = m.M
	c = bb
	goto G
u:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	g = aJ
	goto a
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = ab
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 1756
	if am == 0 {
		aI = c
		aJ = an
		goto u
	}
	g = an
	goto a
g:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bj = m.G18
	if f == bj {
		goto w
	}
	bk = m.G17
	if f == bk {
		goto w
	}
	bl = m.G5
	if f != bl {
		goto W
	}
w:
	bm = m.G18
	J = base.B2i32(f == bm)
X:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if J < 0 {
		goto v
	}
	n = J
	goto h
H:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G10
	if I == bf {
		goto g
	}
	bg = m.G26
	if I != bg {
		goto Y
	}
	if c != l {
		goto g
	}
	n = 1
	goto h
Y:
	bh = m.G27
	if I != bh {
		goto g
	}
	if c == l {
		n = 1
		goto h
	}
	bi = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bi != 0)
	goto h
W:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bn
	goto X
I:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
	h = e
	goto k
J:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	g = 1759
	goto a
y:
	aj = Fn9629(m, K)
	a = m.M
	if aj != 0 {
		d = aj
		goto p
	}
	g = 1759
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
L:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF <= 1073741823 {
		goto aa
	}
	g = 1759
	goto a
M:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aw = b + 56
	k = N
	q = L
	ax = 2
	goto N
aa:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 1759
	if aG != 0 {
		g = aH
		goto a
	}
	aI = d
	aJ = aH
	goto u
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bf, b, bg, U, V, ak, bh, bi, k, D, bj, bk, bl, E, al int32
	var i, am, F, bm, bn, an, bo, W, c, bp, ao, bq, ap, br, G, bs int32
	var bt, bu, aq, ar, bv, d, X, bw, as, at, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, Y, I, au, f, av, bJ, bK, aw, ax int32
	var ay, az, bL, v, Z, aA, aB, q, bM, J, bN, aa, bO, aC, aD, bP int32
	var bQ, g, bR, aE, bS, aF, bT, bU, e, aG, ab, ac, bV, aH, aI, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, K, b7, L, ad, aJ, h int32
	var aK, aL, b8, b9, ca, ae, af, ag, ah, aM, N, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, w, r, x, y, z, A, a1 int32
	var a2, O, P, Q, R, S, a3, a4, l, n, o, p, a5, a6, a7, a8 int32
	var s, B, a9, ai, t, u, ba, bb, j, T, bc, bd, be, C int32
	var cb int64
	_, _ = bl, bu
	aj = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bg = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == aj {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 71603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 124857
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, G+124398, b)
	a = m.M
a:
	be = m.G1
	Fn9626(m, be+71570, 1997, be+2429)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		C = j
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bc {
		C = j
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	if bd != 0 {
		C = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = j
	goto d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		j = t
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		j = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
	goto b
c:
	a9 = m.G1
	Fn9626(m, a9+71570, B, a9+2429)
	a = m.M
	ai = 0
	if s == ai {
		j = ai
		goto b
	}
	t = ai
	u = s
	goto e
f:
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if n == 0 {
		s = l
		B = o
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		s = l
		B = o
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		s = l
		B = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	B = o
	goto c
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		l = O
		n = P
		o = R
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = O
	n = P
	o = R
	p = S
	goto f
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if y == 0 {
		l = w
		n = x
		o = z
		p = A
		goto f
	}
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto o
q:
	a0 = 0
	w = aW
	r = aX
	x = aY
	y = a0
	z = aZ
	A = a0
	goto g
r:
	aV = 0
	O = c
	P = aV
	Q = f
	R = 2005
	S = aV
	goto o
s:
	j = 0
	goto b
t:
	aU = m.G1
	Fn9626(m, aU+71570, 2004, aU+2429)
	a = m.M
	goto s
F:
	if W == 0 {
		goto G
	}
	aW = an
	aX = W
	aY = 0
	aZ = 2004
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto H
	}
	s = c
	B = 2005
	goto c
I:
	bv = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	d = bv
	goto u
J:
	if k == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	am = m.Env.PyObject_Size(m, i)
	a = m.M
	if am == -1 {
		goto t
	}
	F = m.Env.PyLong_FromSsize_t(m, am+-10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	if F == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = m.G26
	if bm == bn {
		c = F
		goto K
	}
	an = 0
	bo = Fn9809(m, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo < an {
		goto F
	}
	c = W
K:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[317])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto I
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	d = br
	goto u
m:
	if l2 != 1 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	i = E
	goto j
n:
	bh = m.G1
	bi = Fn9730(m, l3, l1+l2<<2, b+64, b+60, l2, U, bh+71603)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto J
	}
	if l2 != 0 {
		i = k
		goto j
	}
	if k != 0 {
		i = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 71603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 124857
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+124398, b+32)
	a = m.M
	goto a
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	if X != bw {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto O
	}
	f = d
k:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&1 == av {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(uint32(aw) >> 3)
	switch ax {
	case 0:
		J = ax
		goto v
	case 1:
		goto Q
	default:
	}
	bL = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	q = bL
h:
	if q != -1 {
		J = q
		goto v
	}
R:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM != 0 {
		goto r
	}
	J = -1
v:
	bN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[318])))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	if aC == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		goto w
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aa, J)
	a = m.M
	g = bP
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		goto r
	}
	bR = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[319])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aF == 0 {
		goto T
	}
	bT = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	e = bT
U:
	aG = 0
	ab = 2005
	if e != 0 {
		goto V
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = aG
	goto g
x:
	if 1073741823 < Y {
		f = I
		goto k
	}
	au = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = I
	goto k
N:
	bx = m.G26
	if X != bx {
		goto W
	}
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bA
y:
	if H != 0 {
		goto X
	}
	aW = c
	aX = d
	aY = 0
	aZ = 2005
	goto q
O:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	Y = at
	I = d
	goto x
W:
	bB = m.G10
	if X == bB {
		bC = m.G10
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bE
		goto y
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[320])))
	bH = m.Env.PyObject_Format(m, d, bG)
	a = m.M
	H = bH
	goto y
X:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bI
	I = H
	goto x
P:
	v = m.Env.PyNumber_Index(m, c)
	a = m.M
	if v == 0 {
		goto R
	}
	Z = Fn9735(m, v)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		q = Z
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		q = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = Z
	goto h
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw&2 != 0 {
		goto Y
	}
	az = ay
Z:
	q = az
	goto h
Y:
	az = 0 - ay
	goto Z
w:
	bQ = Fn9810(m, aa, J)
	a = m.M
	g = bQ
	goto S
T:
	bU = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	e = bU
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G27
	if ac != bV {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH <= 1073741823 {
		goto ab
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = 25
	af = 31
	ag = 2
	ah = 7
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = Fn9751(m, b+64, 3, b8+b9+ca, aL<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aL)>>(uint(ag)%32))&ah|(aK<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aK)>>(uint(ag)%32))&ah)|(aM<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(aM)>>(uint(ag)%32))&ah))
	a = m.M
	if N == 0 {
		w = c
		r = g
		x = h
		y = f
		z = ab
		A = aG
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		t = N
		u = c
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		t = N
		u = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = N
	u = c
	goto e
B:
	if 1073741823 < ad {
		h = L
		goto l
	}
	aJ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		h = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = L
	goto l
aa:
	bW = m.G26
	if ac != bW {
		goto ac
	}
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = bZ
C:
	if K != 0 {
		goto ad
	}
	w = c
	r = g
	x = 0
	y = f
	z = ab
	A = e
	goto g
ab:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	L = e
	ad = aI
	goto B
ac:
	b0 = m.G10
	if ac == b0 {
		b1 = m.G10
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		K = b3
		goto C
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[320])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	K = b6
	goto C
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K
	ad = b7
	goto B
G:
	aT = m.G1
	Fn9626(m, aT+71570, 2004, aT+2429)
	a = m.M
	goto s
}
func Fn10856(m *base.Module) int32 {
	a := m.M
	var V, b, w, d, p, W, X, Y, Z, aa, ab, x, l, ac, ad, y int32
	var ae, af, ag, ah, z, q, ai, aj, ak, al, am, an, A, h, ao, ap int32
	var aq, ar, as, at, au, av, B, i, aw, ax, ay, az, aA, aB, aC, aD int32
	var C, j, aE, aF, aG, aH, aI, aJ, aK, aL, D, r, aM, aN, aO, aP int32
	var aQ, aR, E, s, aS, aT, aU, aV, aW, F, n, aX, aY, G, aZ, a0 int32
	var a1, a2, H, e, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, I, k, bk, bl, bm, bn, bo, bp, bq, br, J int32
	var o, bs, bt, bu, bv, bw, bx, K, c, by, bz, bA, bB, bC, bD, L int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, N int32
	var f, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var O, g, b8, b9, ca, cb, cc, cd, ce, cf, P, Q, R, u, S, v int32
	var T, U, t int32
	var cg, ch, ci, cj int64
	V = m.G0
	b = V - 144
	m.G0 = b
	w = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		t = w
		goto b
	}
	p = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[324])))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	x = Fn10870(m, b+60, b+64, Z, aa, ab, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[327]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[324])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[331])))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[332])))
	z = Fn10870(m, b+56, b+64, af, ag, ah, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[333]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[324])))
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338])))
	A = Fn10870(m, b+52, b+64, al, am, an, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[343])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[344])))
	B = Fn10870(m, b+48, b+64, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[345]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[324])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[347])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[348])))
	C = Fn10870(m, b+44, b+64, aB, aC, aD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[324])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[351])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[352])))
	D = Fn10870(m, b+40, b+64, aJ, aK, aL, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[353]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[357])))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[358])))
	E = Fn10870(m, b+36, b+64, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[359]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[324])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[357])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[361])))
	F = Fn10870(m, b+32, b+64, aU, aV, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[362]))) = F
	if F == 0 {
		goto a
	}
	n = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[357])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[364])))
	H = Fn10870(m, b+28, b+64, a0, a1, a2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[365]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	cg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cg
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	I = Fn10870(m, b+24, b+64, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[324])))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[385])))
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[386])))
	J = Fn10870(m, b+20, b+64, bp, bq, br, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[387]))) = J
	if J == 0 {
		goto a
	}
	o = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	ch = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[324])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[389])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[390])))
	K = Fn10870(m, b+16, b+64, bv, bw, bx, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[391]))) = K
	if K == 0 {
		goto a
	}
	c = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[403])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[404])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	N = Fn10870(m, b+12, b+64, bR, bQ, bP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[406]))) = N
	if N == 0 {
		goto a
	}
	f = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[324])))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[413])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[414])))
	O = Fn10870(m, b+8, b+64, b5, b6, b7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[415]))) = O
	if O == 0 {
		goto a
	}
	g = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	ci = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	cj = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[419])))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[420])))
	P = Fn10870(m, b+4, b+64, cd, ce, cf, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[421]))) = P
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		t = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	u = 0
	if R == u {
		U = u
		goto c
	}
	t = u
b:
	m.G0 = b + 144
	return t
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = U
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		t = w
		goto b
	}
	v = -1
	T = S + v
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		t = v
		goto b
	}
	U = v
	goto c
}
func Fn11332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bd, b, be, J, K, af, bf, bg, i, x, bh, bi, bj, y, ag int32
	var j, L, k, bk, N, l, bl, ah, O, z, bm, bn, bo, ai, aj, ak int32
	var P, al, bp, q, e, f, am, bq, Q, br, r, an, ao, bs, bt, bu int32
	var ap, c, aq, ar, as, at, bv, bw, bx, by, n, au, av, aw, A, ax int32
	var ay, az, aA, aB, aC, aD, R, bz, bA, bB, aE, S, bC, g, bD, bE int32
	var s, t, aF, aG, T, U, aH, aI, o, B, C, u, h, aJ, aK, V int32
	var aL, bF, bG, p, bH, aM, aN, aO, W, aP, aQ, X, aR, aS, Y, aT int32
	var aU, aV, Z, aa, ab, D, aW, aX, v, ac, aY, E, aZ, a0, F, a1 int32
	var a2, a3, a4, a5, ad, G, H, a6, a7, a8, a9, d, I, ba, bb, bc int32
	var w int32
	var bI int64
	_, _ = bj, bo
	ae = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	be = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == ae {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 61958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 124857
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+124398, b)
	a = m.M
a:
	bc = m.G1
	Fn11198(m, bc+61931, 139, bc+1772)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
n:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[423])))
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[424])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if r == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		c = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	c = r
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto p
	}
	bv = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	n = bv
q:
	if n == 0 {
		aD = c
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = q
	if A == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	if e == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if f == 0 {
		d = n
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		d = n
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC == 0 {
		a8 = n
		a9 = f
		goto t
	}
	d = n
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		w = d
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		w = d
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		w = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = d
	goto c
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
G:
	bp = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	q = l
	e = P
	f = bp
	goto n
H:
	if i == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(k)+92))
	N = bk
I:
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == 0 {
		goto J
	}
	bl = m.G5
	if l != bl {
		goto E
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto I
	}
	O = 0
	q = O
	e = O
	f = O
	goto n
l:
	if l2 != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	j = y
	goto f
m:
	bf = m.G1
	bg = Fn11299(m, l3, l1+l2<<2, b+56, b+52, l2, J, bf+61958)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg < 0 {
		goto H
	}
	if l2 != 0 {
		j = i
		goto f
	}
	if i != 0 {
		j = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 61958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 124857
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+124398, b+32)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
t:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	d = a8
	goto b
r:
	Fn11178(m, aD)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	bz = m.G36
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn11308(m, k, bA)
	a = m.M
	if bB != 0 {
		goto M
	}
	Fn11310(m, k, e, q, f)
	a = m.M
	aE = 0
	v = aE
	ac = aE
	aY = 142
N:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	a5 = m.G1
	Fn11198(m, a5+61931, aY, a5+1772)
	a = m.M
	ad = 0
	if ac == ad {
		d = ad
		goto b
	}
	G = ad
	H = ac
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		d = G
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		d = G
		goto b
	}
	a8 = G
	a9 = H
	goto t
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto P
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ap = Fn11201(m, Q)
	a = m.M
	if ap != 0 {
		c = ap
		goto o
	}
Q:
	aD = 0
	goto r
p:
	if ar == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bw != 0 {
		bx = Fn11202(m, c, j)
		a = m.M
		n = bx
		goto q
	}
R:
	by = Fn11203(m, c, j)
	a = m.M
	n = by
	goto q
M:
	S = m.G1
	Fn11198(m, S+61931, 142, S+1772)
	a = m.M
	Fn11309(m, k, b+72, b+76, b+68)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[425])))
	g = Fn11190(m, bC)
	a = m.M
	if g == 0 {
		aV = R
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G12
	if bD == bE {
		goto S
	}
	o = g
	B = b + 60
	C = -2147483647
	u = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	h = Fn11204(m, o, B, C, 0)
	a = m.M
	Fn11178(m, u)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	V = 0
	if h == V {
		aV = V
		goto u
	}
	aL = 145
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[424])))
	p = Fn11190(m, bG)
	a = m.M
	if p == 0 {
		Z = V
		aa = h
		ab = aL
		goto w
	}
	bH = m.Env.PyObject_SetItem(m, p, j, h)
	a = m.M
	if 0 <= bH {
		goto T
	}
	Z = p
	aa = h
	ab = aL
w:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11310(m, k, e, q, f)
	a = m.M
	if D == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	v = Z
	ac = aa
	aY = ab
	goto N
u:
	Z = aV
	aa = 0
	ab = 144
	goto w
S:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
U:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 1
V:
	T = 2
	U = b + 56
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		o = s
		B = U
		C = T
		u = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = s
	B = U
	C = T
	u = t
	goto j
T:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
W:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn11310(m, k, e, q, f)
	a = m.M
	G = h
	H = h
	goto O
}
