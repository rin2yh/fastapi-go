//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p36"
	"unsafe"
)

func Fn3131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aV, cm, b, bA, L, cn, co, cp, cq, aW, d, c, N, p, cr, Z int32
	var aX, cs, ct, aY, O, cu, cv, aZ, a0, bB, u, bC, g, aa, a1, cw int32
	var cx, cy, ab, a2, cz, cA, cB, ac, a3, cC, cD, cE, ad, a4, cF, cG int32
	var cH, ae, a5, cI, cJ, cK, af, a6, cL, cM, cN, ag, a7, cO, cP, cQ int32
	var ah, a8, cR, cS, cT, ai, a9, cU, cV, cW, aj, ba, cX, cY, cZ, ak int32
	var bD, bE, bb, al, bF, v, c0, e, c1, am, bc, c2, c3, bd, P, c4 int32
	var c5, be, bG, h, bf, bg, Q, bH, an, ao, A, ap, R, S, B, aq int32
	var ar, as, C, at, T, U, D, au, av, aw, E, ax, ay, az, F, aA int32
	var aB, aC, G, aD, aE, i, aF, c6, aG, bh, c7, c8, bi, V, c9, da int32
	var bj, bI, bJ, W, db, s, dc, bk, aH, dd, f, H, bl, de, bK, bL int32
	var df, dg, dh, di, bM, bN, bm, dj, bO, bP, dk, dl, dm, dn, aI, bQ int32
	var bR, do, dp, dq, I, aJ, dr, bS, w, j, ds, bT, aK, J, bU, bV int32
	var dt, bW, bX, bn, bY, bZ, du, dv, q, dw, aL, bo, dx, dy, aM, bp int32
	var dz, dA, dB, dC, aN, bq, dD, dE, br, X, dF, dG, bs, r, dH, dI int32
	var b0, dJ, dK, K, bt, dL, dM, bu, b1, n, k, o, bv, bw, bx, x int32
	var t, y, dN, dO, dP, b2, b3, aO, b4, b5, aP, b6, b7, by, l, bz int32
	var b8, b9, dQ, ca, dR, dS, cb, cc, cd, ce, dT, aQ, cf, aR, cg, ch int32
	var aS, ci, cj, Y, aT, ck, cl, z int32
	var aU int64
	_, _, _ = dh, dn, dq
	aV = 0
	cm = m.G0
	b = cm - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	if l1 != 0 {
		goto M
	}
	bA = 20276568
	if l3 == 0 {
		z = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	z = bA
g:
	m.G0 = b + 80
	return z
M:
	L = b + 36
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(L))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(cn) < 127 {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l1 <= co-cp {
		goto O
	}
N:
	cq = Fn2995(m, b+36, l1, 127)
	a = m.M
	if cq < 0 {
		goto c
	}
O:
	aW = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	if uint32(aW) <= uint32(l0) {
		goto i
	}
	d = l0
	c = aW
P:
	N = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 92 {
		goto Q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(cr) < uint32(p) {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cs + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aX+Z<<2))) = p
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(b2) < uint32(b3) {
		d = b2
		c = b3
		goto P
	}
U:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = b5
	if b5 != 0 {
		goto i
	}
	Fn2143(m, aO)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7
	if b7 != 0 {
		goto j
	}
	Fn2143(m, aP)
	a = m.M
j:
	by = b + 36
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if bz != 0 {
		goto V
	}
	if l == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto k
	}
	Fn2143(m, l)
	a = m.M
k:
	dQ = Fn3035(m)
	a = m.M
	aQ = dQ
l:
	z = aQ
	goto g
c:
	cf = b + 36
	aR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if aR == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ch
	if ch != 0 {
		goto m
	}
	Fn2143(m, aR)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aS == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cj
	if cj != 0 {
		goto n
	}
	Fn2143(m, aS)
	a = m.M
n:
	Y = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == Y {
		z = Y
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		z = Y
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cl
	if cl != 0 {
		z = Y
		goto g
	}
	Fn2143(m, aT)
	a = m.M
	z = Y
	goto g
e:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t - dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x - t + dO
	dP = Fn3086(m, l2, b+28, 16919934, y, b+72, b+32, b+16, b+12, b+24, b+76, b+36)
	a = m.M
	if dP != 0 {
		goto c
	}
	goto a
o:
	if l3 == 0 {
		x = bv
		t = bw
		y = bx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bB
	goto U
b:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bv = n
	bw = k
	bx = o
	goto o
S:
	*(*uint8)(unsafe.Add(a, uint32(aX+Z))) = uint8(p)
	goto a
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bB = a0 ^ -1 + N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	if uint32(N) < uint32(c) {
		goto W
	}
	bv = c
	bw = N
	bx = 16903419
	goto o
R:
	ct = Fn2995(m, b+36, 1, p)
	a = m.M
	if ct < 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cu + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aY+O<<2))) = p
	aZ = O
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ + 1
	goto a
T:
	*(*uint16)(unsafe.Add(a, uint32(aX+Z<<1))) = uint16(p)
	goto a
Y:
	*(*uint16)(unsafe.Add(a, uint32(aY+O<<1))) = uint16(p)
	aZ = O
	goto r
X:
	*(*uint8)(unsafe.Add(a, uint32(aY+O))) = uint8(p)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = cv
	goto r
W:
	u = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	bC = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+bC))))
	switch g + -10 {
	case 0:
		goto a
	default:
	case 24:
		goto Z
	case 29:
		goto aa
	case 38, 39, 40, 41, 42, 43, 44, 45:
		goto ab
	case 68:
		goto ac
	case 75:
		goto ad
	case 82:
		goto ae
	case 87:
		goto af
	case 88:
		goto ag
	case 92:
		goto ah
	case 100:
		goto ai
	case 104:
		goto aj
	case 106:
		goto ak
	case 107:
		goto al
	case 108:
		goto am
	case 110:
		h = 16920023
		bf = bC
		bg = 0
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dy != -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	if a0 != l0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = N
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM + 1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dz + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bp+aM<<2))) = 92
t:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(dC) < uint32(g) {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dD + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bq+aN<<2))) = g
	goto a
as:
	dH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if uint32(dH) < uint32(q) {
		goto at
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+52)))
	b0 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if 0 < dI-b0 {
		K = b0
		goto u
	}
at:
	dJ = Fn2995(m, b+36, 1, q)
	a = m.M
	if 0 <= dJ {
		goto au
	}
	b1 = -1
av:
	if b1 < 0 {
		goto c
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	x = c
	t = r
	y = h
	goto e
ac:
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	if bJ != 0 {
		bS = bJ
		goto v
	}
	W = 16988830
	db = m.G0
	s = db - 48
	m.G0 = s
	dc = Fn12684(m, W)
	a = m.M
	bk = dc + 1
	aH = Fn2361(m, bk)
	a = m.M
	if aH != 0 {
		goto aw
	}
	dd = Fn4136(m)
	a = m.M
	aJ = dd
ax:
	m.G0 = s + 48
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1]))) = aJ
	if aJ != 0 {
		bS = aJ
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, dr, 17033646)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if uint32(c) <= uint32(u) {
		n = c
		k = u
		o = h
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bH = Q + -48
	if uint32(bH&255) <= 9 {
		an = bH
		goto w
	}
	if 5 < uint32((Q+-97)&255) {
		goto ay
	}
	an = Q + -87
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	ao = d + 3
	if uint32(c) <= uint32(ao) {
		n = c
		k = ao
		o = h
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = an << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	if uint32((A+-48)&255) < 10 {
		goto az
	}
	if uint32((A+-97)&255) < 6 {
		goto aA
	}
	if 5 < uint32((A+-65)&255) {
		r = ao
		goto d
	}
	R = ap + A + -55
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = d + 4
	if bf != 0 {
		i = R
		aF = S
		goto y
	}
	if uint32(c) <= uint32(S) {
		n = c
		k = S
		o = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aq = R << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	if uint32((B+-48)&255) < 10 {
		goto aB
	}
	if uint32((B+-97)&255) < 6 {
		goto aC
	}
	if 5 < uint32((B+-65)&255) {
		r = S
		goto d
	}
	ar = aq + B + -55
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = d + 5
	if uint32(c) <= uint32(as) {
		n = c
		k = as
		o = h
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = ar << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	if uint32((C+-48)&255) < 10 {
		goto aD
	}
	if uint32((C+-97)&255) < 6 {
		goto aE
	}
	if 5 < uint32((C+-65)&255) {
		r = as
		goto d
	}
	T = at + C + -55
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = d + 6
	if bg != 0 {
		i = T
		aF = U
		goto y
	}
	if uint32(c) <= uint32(U) {
		n = c
		k = U
		o = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	au = T << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	if uint32((D+-48)&255) < 10 {
		goto aF
	}
	if uint32((D+-97)&255) < 6 {
		goto aG
	}
	if 5 < uint32((D+-65)&255) {
		r = U
		goto d
	}
	av = au + D + -55
B:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = d + 7
	if uint32(c) <= uint32(aw) {
		n = c
		k = aw
		o = h
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = av << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	if uint32((E+-48)&255) < 10 {
		goto aH
	}
	if uint32((E+-97)&255) < 6 {
		goto aI
	}
	if 5 < uint32((E+-65)&255) {
		r = aw
		goto d
	}
	ay = ax + E + -55
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = d + 8
	if uint32(c) <= uint32(az) {
		n = c
		k = az
		o = h
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = ay << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if uint32((F+-48)&255) < 10 {
		goto aJ
	}
	if uint32((F+-97)&255) < 6 {
		goto aK
	}
	if 5 < uint32((F+-65)&255) {
		r = az
		goto d
	}
	aB = aA + F + -55
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	aC = d + 9
	if uint32(c) <= uint32(aC) {
		n = c
		k = aC
		o = h
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = aB << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	if uint32((G+-48)&255) < 10 {
		goto aL
	}
	if uint32((G+-97)&255) < 6 {
		goto aM
	}
	if 5 < uint32((G+-65)&255) {
		r = aC
		goto d
	}
	aE = aD + G + -55
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	i = aE
	aF = d + 10
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if uint32(i) <= 1114111 {
		goto aN
	}
	x = c
	t = aF
	y = 16868336
	goto e
ad:
	bG = 0
	h = 16920091
	bf = bG
	bg = bG
	goto p
al:
	h = 16920067
	bf = 0
	bg = 1
	goto p
ab:
	ak = g + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	if uint32(c) <= uint32(u) {
		e = ak
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bD&248 != 48 {
		e = ak
		goto f
	}
	bE = 3
	bb = d + bE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	al = ak<<(uint(bE)%32) + bD + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	if uint32(c) <= uint32(bb) {
		e = al
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bF&248 != 48 {
		e = al
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 4
	v = al<<3 + bF + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if uint32(v) < 256 {
		e = v
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c0 != -1 {
		e = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	if a0 != l0 {
		e = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = d + 1
	e = v
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(c1) < uint32(e) {
		goto aO
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c2 + -1 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bc+am<<2))) = e
	goto a
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cX + -1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ba+aj<<2))) = 7
	goto a
am:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cU + -1 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a9+ai<<2))) = 11
	goto a
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cR + -1 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a8+ah<<2))) = 13
	goto a
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cO + -1 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a7+ag<<2))) = 10
	goto a
ak:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cL + -1 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a6+af<<2))) = 9
	goto a
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cI + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a5+ae<<2))) = 12
	goto a
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cF + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a4+ad<<2))) = 8
	goto a
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cC + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a3+ac<<2))) = 34
	goto a
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cz + -1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a2+ab<<2))) = 39
	goto a
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cw + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a1+aa<<2))) = 92
	goto a
ba:
	cy = 92
	*(*uint16)(unsafe.Add(a, uint32(a1+aa<<1))) = uint16(cy)
	goto a
a9:
	cx = 92
	*(*uint8)(unsafe.Add(a, uint32(a1+aa))) = uint8(cx)
	goto a
a8:
	cB = 39
	*(*uint16)(unsafe.Add(a, uint32(a2+ab<<1))) = uint16(cB)
	goto a
a7:
	cA = 39
	*(*uint8)(unsafe.Add(a, uint32(a2+ab))) = uint8(cA)
	goto a
a6:
	cE = 34
	*(*uint16)(unsafe.Add(a, uint32(a3+ac<<1))) = uint16(cE)
	goto a
a5:
	cD = 34
	*(*uint8)(unsafe.Add(a, uint32(a3+ac))) = uint8(cD)
	goto a
a4:
	cH = 8
	*(*uint16)(unsafe.Add(a, uint32(a4+ad<<1))) = uint16(cH)
	goto a
a3:
	cG = 8
	*(*uint8)(unsafe.Add(a, uint32(a4+ad))) = uint8(cG)
	goto a
a2:
	cK = 12
	*(*uint16)(unsafe.Add(a, uint32(a5+ae<<1))) = uint16(cK)
	goto a
a1:
	cJ = 12
	*(*uint8)(unsafe.Add(a, uint32(a5+ae))) = uint8(cJ)
	goto a
a0:
	cN = 9
	*(*uint16)(unsafe.Add(a, uint32(a6+af<<1))) = uint16(cN)
	goto a
aZ:
	cM = 9
	*(*uint8)(unsafe.Add(a, uint32(a6+af))) = uint8(cM)
	goto a
aY:
	cQ = 10
	*(*uint16)(unsafe.Add(a, uint32(a7+ag<<1))) = uint16(cQ)
	goto a
aX:
	cP = 10
	*(*uint8)(unsafe.Add(a, uint32(a7+ag))) = uint8(cP)
	goto a
aW:
	cT = 13
	*(*uint16)(unsafe.Add(a, uint32(a8+ah<<1))) = uint16(cT)
	goto a
aV:
	cS = 13
	*(*uint8)(unsafe.Add(a, uint32(a8+ah))) = uint8(cS)
	goto a
aU:
	cW = 11
	*(*uint16)(unsafe.Add(a, uint32(a9+ai<<1))) = uint16(cW)
	goto a
aT:
	cV = 11
	*(*uint8)(unsafe.Add(a, uint32(a9+ai))) = uint8(cV)
	goto a
aS:
	cZ = 7
	*(*uint16)(unsafe.Add(a, uint32(ba+aj<<1))) = uint16(cZ)
	goto a
aR:
	cY = 7
	*(*uint8)(unsafe.Add(a, uint32(ba+aj))) = uint8(cY)
	goto a
aO:
	c3 = Fn2995(m, b+36, 1, e)
	a = m.M
	if c3 < 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c4 + -1 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bd+P<<2))) = e
	be = P
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be + 1
	goto a
aQ:
	*(*uint16)(unsafe.Add(a, uint32(bc+am<<1))) = uint16(e)
	goto a
aP:
	*(*uint8)(unsafe.Add(a, uint32(bc+am))) = uint8(e)
	goto a
bc:
	*(*uint16)(unsafe.Add(a, uint32(bd+P<<1))) = uint16(e)
	be = P
	goto F
bb:
	*(*uint8)(unsafe.Add(a, uint32(bd+P))) = uint8(e)
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = c5
	goto F
ay:
	if 5 < uint32((Q+-65)&255) {
		r = u
		goto d
	}
	an = Q + -55
	goto w
az:
	R = A + ap + -48
	goto x
aA:
	R = ap + A + -87
	goto x
aB:
	ar = B + aq + -48
	goto z
aC:
	ar = aq + B + -87
	goto z
aD:
	T = C + at + -48
	goto A
aE:
	T = at + C + -87
	goto A
aF:
	av = D + au + -48
	goto B
aG:
	av = au + D + -87
	goto B
aH:
	ay = E + ax + -48
	goto C
aI:
	ay = ax + E + -87
	goto C
aJ:
	aB = F + aA + -48
	goto D
aK:
	aB = aA + F + -87
	goto D
aL:
	aE = G + aD + -48
	goto E
aM:
	aE = aD + G + -87
	goto E
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(c6) < uint32(i) {
		goto bd
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG + 1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c7 + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bh+aG<<2))) = i
	goto a
bd:
	c8 = Fn2995(m, b+36, 1, i)
	a = m.M
	if c8 < 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c9 + -1 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bi+V<<2))) = i
	bj = V
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj + 1
	goto a
bf:
	*(*uint16)(unsafe.Add(a, uint32(bh+aG<<1))) = uint16(i)
	goto a
be:
	*(*uint8)(unsafe.Add(a, uint32(bh+aG))) = uint8(i)
	goto a
bh:
	*(*uint16)(unsafe.Add(a, uint32(bi+V<<1))) = uint16(i)
	bj = V
	goto G
bg:
	*(*uint8)(unsafe.Add(a, uint32(bi+V))) = uint8(i)
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = da
	goto G
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(w) < uint32(j) {
		goto bi
	}
	bv = j
	bw = w
	bx = 16919964
	goto o
aw:
	if bk == 0 {
		goto bj
	}
	base.MemoryCopy(m, aH, W, bk)
bj:
	f = 0
	H = aH
bk:
	if H == 0 {
		goto bl
	}
	bl = Fn12676(m, H, 46)
	a = m.M
	if bl != 0 {
		goto bm
	}
	bK = 0
bn:
	if f != 0 {
		goto bo
	}
	bL = Fn4394(m, H)
	a = m.M
	if bL != 0 {
		bm = bL
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = H
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	dh = Fn4102(m, dg, 17052772, s+32)
	a = m.M
	I = df
h:
	Fn2364(m, aH)
	a = m.M
	aJ = I
	goto ax
bl:
	if f == 0 {
		goto bp
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dj != 20156548 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bO == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bP == 0 {
		goto q
	}
	dk = Fn12678(m, bP, W)
	a = m.M
	if dk == 0 {
		aI = bO
		goto bq
	}
q:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = W
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[4]))
	dn = Fn4102(m, dm, 16947566, s+16)
	a = m.M
	aI = dl
bq:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		I = aI
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		I = aI
		goto h
	}
	Fn2143(m, f)
	a = m.M
	I = aI
	goto h
br:
	I = 0
	goto h
bm:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(de)
	bK = bl + 1
	goto bn
H:
	if bm != 0 {
		f = bm
		H = bK
		goto bk
	}
	goto br
bo:
	di = Fn2165(m, f, H)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto I
	}
	Fn2143(m, f)
	a = m.M
I:
	bm = di
	goto H
bp:
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[4]))
	dq = Fn4102(m, dp, 16947566, s)
	a = m.M
	I = do
	goto h
bi:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ds != 123 {
		x = j
		t = w
		y = 16919964
		goto e
	}
	bT = 16919964
	aK = w + 1
	if !(uint32(aK) < uint32(j)) {
		n = j
		k = aK
		o = bT
		goto b
	}
	J = 0
bs:
	bU = w + J
	bV = bU + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if dt == 125 {
		goto bt
	}
	bW = 1
	bX = J + bW
	if w+bX+bW != j {
		J = bX
		goto bs
	}
	n = j
	k = j
	o = bT
	goto b
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	if J == 0 {
		x = j
		t = aK
		y = 16919964
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	bn = bU + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	bY = 16923187
	if J < 0 {
		x = j
		t = bn
		y = bY
		goto e
	}
	bZ = 0
	du = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	dv = m.T0[du].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, J, b+20, bZ)
	a = m.M
	if dv == bZ {
		x = j
		t = bn
		y = bY
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(dw) < uint32(q) {
		goto as
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dx + -1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bo+aL<<2))) = q
	goto a
bv:
	*(*uint16)(unsafe.Add(a, uint32(bo+aL<<1))) = uint16(q)
	goto a
bu:
	*(*uint8)(unsafe.Add(a, uint32(bo+aL))) = uint8(q)
	goto a
ao:
	dB = 92
	*(*uint16)(unsafe.Add(a, uint32(bp+aM<<1))) = uint16(dB)
	goto t
an:
	dA = 92
	*(*uint8)(unsafe.Add(a, uint32(bp+aM))) = uint8(dA)
	goto t
ap:
	dE = Fn2995(m, b+36, 1, g)
	a = m.M
	if dE < 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dF + -1 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(br+X<<2))) = g
	bs = X
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs + 1
	goto a
ar:
	*(*uint16)(unsafe.Add(a, uint32(bq+aN<<1))) = uint16(g)
	goto a
aq:
	*(*uint8)(unsafe.Add(a, uint32(bq+aN))) = uint8(g)
	goto a
bx:
	*(*uint16)(unsafe.Add(a, uint32(br+X<<1))) = uint16(g)
	bs = X
	goto J
bw:
	*(*uint8)(unsafe.Add(a, uint32(br+X))) = uint8(g)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = dG
	goto J
u:
	bt = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dL = *(*int32)(unsafe.Add(a, uint32(b+44)))
	switch dL + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bt+K<<2))) = q
	bu = K
K:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = bu + 1
	b1 = 0
	goto av
au:
	dK = *(*int32)(unsafe.Add(a, uint32(b+56)))
	K = dK
	goto u
bz:
	*(*uint16)(unsafe.Add(a, uint32(bt+K<<1))) = uint16(q)
	bu = K
	goto K
by:
	*(*uint8)(unsafe.Add(a, uint32(bt+K))) = uint8(q)
	dM = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bu = dM
	goto K
V:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = ca
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+69))))
	if dR != ca {
		aQ = l
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if dS != bz {
		goto bA
	}
	ce = l
bB:
	dT = Fn3039(m, ce)
	a = m.M
	aQ = dT
	goto l
bA:
	cb = Fn3040(m, l, bz)
	a = m.M
	if cb != 0 {
		ce = cb
		goto bB
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto L
	}
	Fn2143(m, l)
	a = m.M
L:
	aQ = 0
	goto l
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, Y, s, Z, t, aa, u, v, ab, w, e, ac, k, l, x, y int32
	var z, A, c, B, C, D, E, o, F, G, H, p, I, J, K, ad int32
	var ae, q, L, r, N, h, af, O, ag, P, ah, Q, R, ai, S, i int32
	var j, T, U, f, aj, n, V, ak, al, W, am, an, ao, b, X, d int32
	_ = aj
	g = 0
	if l0 == g {
		e = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		e = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z != 25 {
		e = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa != 22 {
		e = g
		goto b
	}
	u = 4
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	ab = *(*int32)(unsafe.Add(a, uint32(v+u)))
	if ab == 20226624 {
		goto g
	}
	w = 0
h:
	e = w
b:
	if e == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ac < 2 {
		goto e
	}
	k = 0
	if l0 == k {
		d = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 1 {
		goto i
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y+32)))
	A = *(*int32)(unsafe.Add(a, uint32(y+36)))
	c = Fn4697(m, l1, 48)
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 26
	*(*int32)(unsafe.Add(a, uint32(c+44))) = A + 4
	*(*int32)(unsafe.Add(a, uint32(c+40))) = z
	*(*int32)(unsafe.Add(a, uint32(c+36))) = A
	*(*int32)(unsafe.Add(a, uint32(c+32))) = z
j:
	if c == 0 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	o = 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F < 1 {
		r = o
		goto d
	}
	G = F
	H = o
l:
	p = l0 + 8
	I = 0
	J = G
m:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K == 0 {
		q = J
		goto f
	}
	ad = Fn3628(m, K, l1, l2)
	a = m.M
	if ad != 0 {
		goto n
	}
	return 0
a:
	return d
d:
	N = 1
	if r != 0 {
		d = N
		goto a
	}
	h = 0
	if l0 == h {
		i = h
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if ag != 25 {
		i = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if ah != 22 {
		i = h
		goto c
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	ai = *(*int32)(unsafe.Add(a, uint32(R+Q)))
	if ai == 20226624 {
		goto o
	}
	S = 0
p:
	i = S
c:
	if i == 0 {
		d = N
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = 0
	U = 12
	f = Fn4697(m, l1, U)
	a = m.M
	if f != 0 {
		goto q
	}
	aj = Fn4136(m)
	a = m.M
	n = 0
r:
	if n == 0 {
		d = T
		goto a
	}
	V = j + 4
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j+32)))
	W = 36
	am = *(*int32)(unsafe.Add(a, uint32(j+W)))
	an = *(*int32)(unsafe.Add(a, uint32(j+40)))
	ao = *(*int32)(unsafe.Add(a, uint32(j+44)))
	b = Fn4697(m, l1, W)
	a = m.M
	if b == 0 {
		goto s
	}
	X = 20
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+28))) = an
	*(*int32)(unsafe.Add(a, uint32(b+24))) = am
	*(*int32)(unsafe.Add(a, uint32(b+X))) = al
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
s:
	if b == 0 {
		d = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b
	d = 1
	goto a
e:
	D = 0
	E = base.B2i32(e != D)
	if l0 == D {
		r = E
		goto d
	}
	o = E
	goto k
g:
	w = v
	goto h
i:
	if l < 1 {
		d = k
		goto a
	}
	B = l<<2 + -4
	if B == 0 {
		goto t
	}
	base.MemoryCopy(m, l0+8, l0+12, B)
t:
	C = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	G = C
	H = 0
	goto l
u:
	r = H
	goto d
f:
	L = I + 1
	if L < q {
		p = p + 4
		I = L
		J = q
		goto m
	}
	goto u
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = ae
	goto f
o:
	S = R
	goto p
q:
	base.MemoryFill(m, f, int32(0), U)
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	n = f
	goto r
}
func Fn3628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, cy, hu, d, n, cz, hv, K, cA, hw, hx, hy, hz, hA, aH, hB int32
	var hC, cB, hD, hE, L, cC, cD, aI, cE, o, hF, cF, hG, cG, hH, cH int32
	var hI, cI, hJ, v, hK, aJ, cJ, hL, hM, k, cK, cL, aK, hN, hO, hP int32
	var aL, cM, hQ, aM, cN, e, cO, hR, N, O, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, aN, cY, cZ, c0, aO, c1, c2, c3, hS, hT, aP, c4, aQ int32
	var c5, hU, w, aR, aS, c6, hV, hW, hX, hY, hZ, c7, h, c8, c9, h0 int32
	var P, da, db, aT, dc, dd, h1, h2, aU, de, h3, df, h4, Q, dg, dh int32
	var aV, di, p, h5, dj, h6, dk, h7, dl, h8, dm, h9, x, ia, aW, dn int32
	var ib, ic, l, do, dp, aX, id, ie, ig, aY, dq, ih, aZ, dr, f, ds int32
	var ii, R, S, dt, du, dv, dw, dx, dy, dz, dA, dB, a0, dC, dD, dE int32
	var a1, dF, dG, dH, ij, ik, a2, dI, a3, dJ, il, y, a4, a5, dK, im int32
	var in, io, ip, iq, dL, i, dM, dN, ir, T, dO, dP, a6, dQ, dR, is int32
	var it, a7, dS, iu, dT, iv, U, dU, dV, a8, dW, q, iw, dX, ix, dY int32
	var iy, dZ, iz, d0, iA, z, iB, a9, d1, V, d2, d3, ba, d4, d5, iC int32
	var iD, bb, d6, W, d7, d8, bc, d9, ea, iE, iF, iG, bd, eb, g, ec int32
	var iH, X, Y, ed, ee, ef, eg, eh, ei, ej, ek, el, be, em, en, eo int32
	var bf, ep, eq, er, iI, iJ, bg, es, bh, et, iK, A, bi, bj, eu, iL int32
	var iM, iN, iO, iP, ev, j, ew, Z, ex, ey, bk, ez, eA, iQ, iR, bl int32
	var eB, iS, aa, iT, eC, eD, eE, iU, eF, iV, eG, iW, B, bm, iX, iY int32
	var iZ, i0, i1, i2, i3, eH, eI, r, eJ, i4, ab, eK, eL, bn, eM, eN int32
	var i5, i6, bo, eO, ac, eP, eQ, bp, eR, eS, i7, i8, bq, eT, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, eU, jk, jl, jm, ad, eV, eW int32
	var br, eX, s, jn, eY, jo, eZ, jp, e0, jq, e1, jr, C, js, bs, e2 int32
	var jt, ju, jv, jw, jx, jy, D, e3, e4, bt, jz, jA, jB, bu, e5, jC int32
	var bv, e6, ae, e7, bw, e8, e9, fa, jD, jE, bx, fb, fc, jF, af, fd int32
	var fe, by, ff, fg, jG, jH, bz, fh, jI, jJ, jK, jL, E, fi, fj, bA int32
	var jM, jN, jO, bB, fk, jP, bC, fl, ag, fm, bD, fn, fo, fp, jQ, jR int32
	var bE, fq, fr, jS, ah, fs, ft, bF, fu, fv, jT, jU, bG, fw, jV, jW int32
	var F, fx, fy, bH, jX, jY, jZ, bI, fz, j0, bJ, fA, ai, fB, bK, fC int32
	var fD, fE, j1, j2, bL, fF, fG, j3, aj, fH, fI, bM, fJ, fK, j4, j5 int32
	var bN, fL, j6, j7, ak, fM, bO, fN, fO, fP, j8, j9, bP, fQ, al, fR int32
	var fS, bQ, fT, fU, ka, kb, bR, fV, am, kc, fW, bS, bT, bU, kd, ke int32
	var fX, kf, fY, kg, an, fZ, f0, bV, f1, f2, kh, ki, bW, f3, ao, kj int32
	var f4, bX, bY, bZ, kk, kl, f5, km, f6, kn, ap, f7, f8, b0, f9, ga int32
	var ko, kp, b1, gb, gc, kq, gd, kr, aq, ge, b2, gf, gg, gh, ks, kt int32
	var b3, gi, gj, b4, ar, gk, ku, gl, as, kv, gm, kw, at, gn, b5, gp int32
	var gq, gr, kx, ky, b6, gs, au, gt, b7, gu, gv, gw, kz, kA, b8, gx int32
	var G, gy, gz, b9, kB, kC, kD, ca, gA, kE, cb, gB, av, gC, gD, cc int32
	var gE, gF, kF, kG, cd, gG, aw, gH, ce, gI, gJ, gK, kH, kI, cf, gL int32
	var gM, cg, ax, gN, kJ, gO, ay, kK, gP, kL, az, gQ, ch, gR, gS, gT int32
	var kM, kN, ci, gU, aA, gV, cj, gW, gX, gY, kO, kP, ck, gZ, H, g0 int32
	var g1, cl, kQ, kR, kS, cm, g2, kT, cn, g3, aB, g4, g5, co, g6, g7 int32
	var kU, kV, cp, g8, g9, kW, kX, kY, ha, kZ, k0, k1, k2, k3, hb, cq int32
	var aC, hc, k4, hd, aD, cr, k5, k6, he, k7, aE, hf, hg, cs, hh, hi int32
	var k8, k9, ct, hj, la, aF, lb, hk, hl, cu, lc, hm, ld, le, I, cv int32
	var lf, lg, lh, li, lj, lk, ll, hn, ho, t, lm, aG, ln, hp, hq, cw int32
	var lo, hr, lp, lq, J, cx, lr, ls, lt, lu, lv, lw, lx, hs, ht, u int32
	var b int32
	_, _ = hz, hD
	c = 0
	cy = 16887476
	hu = m.G0
	d = hu - 112
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = *(*int32)(unsafe.Add(a, uint32(n+788)))
	if uint32(cz) <= uint32(d) {
		aH = c
		goto O
	}
	if uint32(d) < uint32(cz+-16384) {
		aH = c
		goto O
	}
	hv = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if uint32(d) < uint32(hv) {
		goto aI
	}
	K = n + 44
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if cA != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	hw = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cy
	hx = base.I32_div_s(hw-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hx
	hy = *(*int32)(unsafe.Add(a, _consts[6]))
	hz = Fn4107(m, n, hy, 16858369, d+16)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = hA + -1
aJ:
	aH = base.B2i32(cA == 0)
O:
	m.G0 = d + 112
	if aH != 0 {
		b = c
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch hE + -1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	case 11:
		goto aV
	case 12:
		goto aW
	case 13:
		goto aX
	case 14:
		goto aY
	case 15:
		goto aZ
	case 16:
		goto a0
	case 17:
		goto a1
	case 18:
		goto a2
	case 19:
		goto a3
	default:
	case 24:
		goto a4
	case 26:
		goto a5
	case 27:
		goto a6
	}
a:
	b = 1
b:
	return b
aI:
	hB = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cy
	hC = base.I32_div_s(hB-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = hC
	cB = d + 32
	hD = Fn12656(m, cB, 80, 16858325, d)
	a = m.M
	Fn4733(m, 16894494, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	lm = m.G0
	aG = lm - 16
	m.G0 = aG
	ln = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if ln != 0 {
		goto a7
	}
	u = 1
k:
	m.G0 = aG + 16
	if u == 0 {
		b = c
		goto b
	}
	goto a
a5:
	la = m.G0
	aF = la - 16
	m.G0 = aF
	lb = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if lb != 0 {
		goto a8
	}
	t = 1
l:
	m.G0 = aF + 16
	if t != 0 {
		goto a
	}
	b = c
	goto b
aZ:
	k2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k3 = Fn3629(m, k2, l1, l2)
	a = m.M
	if k3 == 0 {
		b = c
		goto b
	}
	hb = 8
	cq = *(*int32)(unsafe.Add(a, uint32(l0+hb)))
	aC = 0
a9:
	hc = 0
	if cq == hc {
		hd = hc
		goto ba
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	hd = k4
ba:
	if hd <= aC {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(cq+hb+aC<<2)))
	if aD == 0 {
		goto p
	}
	cr = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	k6 = Fn3634(m, k5, l1, l2)
	a = m.M
	if k6 == cr {
		b = cr
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if he == 0 {
		goto bb
	}
	k7 = Fn3629(m, he, l1, l2)
	a = m.M
	if k7 == 0 {
		b = cr
		goto b
	}
bb:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if aE == 0 {
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if hf < 1 {
		goto p
	}
	hg = 0
	cs = aE + 8
	hh = hf
bc:
	hi = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hi == 0 {
		ct = hh
		goto P
	}
	k8 = Fn3628(m, hi, l1, l2)
	a = m.M
	if k8 != 0 {
		goto bd
	}
	return 0
a4:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k1 = Fn3629(m, k0, l1, l2)
	a = m.M
	if k1 != 0 {
		goto a
	}
	b = c
	goto b
a3:
	kX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kY = Fn3629(m, kX, l1, l2)
	a = m.M
	if kY == 0 {
		b = c
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ha == 0 {
		goto a
	}
	kZ = Fn3629(m, ha, l1, l2)
	a = m.M
	if kZ != 0 {
		goto a
	}
	b = c
	goto b
f:
	g9 = l2 + 40
	kW = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = kW + -1
	goto a
a2:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aw == 0 {
		goto u
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gH < 1 {
		goto u
	}
	ce = aw + 8
	gI = 0
	gJ = gH
be:
	gK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if gK == 0 {
		cf = gJ
		goto Q
	}
	kH = Fn3628(m, gK, l1, l2)
	a = m.M
	if kH != 0 {
		goto bf
	}
	return 0
a1:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aq == 0 {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ge < 1 {
		goto v
	}
	b2 = aq + 8
	gf = 0
	gg = ge
bg:
	gh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gh == 0 {
		b3 = gg
		goto R
	}
	ks = Fn3628(m, gh, l1, l2)
	a = m.M
	if ks != 0 {
		goto bh
	}
	return 0
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gc == 0 {
		goto bi
	}
	kq = Fn3629(m, gc, l1, l2)
	a = m.M
	if kq == 0 {
		b = c
		goto b
	}
bi:
	gd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if gd == 0 {
		goto a
	}
	kr = Fn3629(m, gd, l1, l2)
	a = m.M
	if kr != 0 {
		goto a
	}
	b = c
	goto b
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ao == 0 {
		goto S
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if kj < 1 {
		goto S
	}
	f4 = 0
	bX = ao + 8
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY == 0 {
		goto T
	}
	bZ = 0
	kk = *(*int32)(unsafe.Add(a, uint32(bY)))
	kl = Fn3629(m, kk, l1, l2)
	a = m.M
	if kl == bZ {
		b = bZ
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	if f5 == 0 {
		goto T
	}
	km = Fn3629(m, f5, l1, l2)
	a = m.M
	if km == 0 {
		b = bZ
		goto b
	}
T:
	f6 = f4 + 1
	kn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if f6 < kn {
		f4 = f6
		bX = bX + 4
		goto bj
	}
S:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ap == 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if f7 < 1 {
		goto a
	}
	f8 = 0
	b0 = ap + 8
	f9 = f7
bk:
	ga = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ga == 0 {
		b1 = f9
		goto U
	}
	ko = Fn3628(m, ga, l1, l2)
	a = m.M
	if ko != 0 {
		goto bl
	}
	return 0
aX:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if am == 0 {
		goto V
	}
	kc = *(*int32)(unsafe.Add(a, uint32(am)))
	if kc < 1 {
		goto V
	}
	fW = 0
	bS = am + 8
bm:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT == 0 {
		goto W
	}
	bU = 0
	kd = *(*int32)(unsafe.Add(a, uint32(bT)))
	ke = Fn3629(m, kd, l1, l2)
	a = m.M
	if ke == bU {
		b = bU
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if fX == 0 {
		goto W
	}
	kf = Fn3629(m, fX, l1, l2)
	a = m.M
	if kf == 0 {
		b = bU
		goto b
	}
W:
	fY = fW + 1
	kg = *(*int32)(unsafe.Add(a, uint32(am)))
	if fY < kg {
		fW = fY
		bS = bS + 4
		goto bm
	}
V:
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if an == 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if fZ < 1 {
		goto a
	}
	f0 = 0
	bV = an + 8
	f1 = fZ
bn:
	f2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if f2 == 0 {
		bW = f1
		goto X
	}
	kh = Fn3628(m, f2, l1, l2)
	a = m.M
	if kh != 0 {
		goto bo
	}
	return 0
aW:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j7 = Fn3629(m, j6, l1, l2)
	a = m.M
	if j7 == 0 {
		b = c
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fM < 1 {
		goto w
	}
	bO = ak + 8
	fN = 0
	fO = fM
bp:
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fP == 0 {
		bP = fO
		goto Y
	}
	j8 = Fn3628(m, fP, l1, l2)
	a = m.M
	if j8 != 0 {
		goto bq
	}
	return 0
aV:
	jV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jW = Fn3629(m, jV, l1, l2)
	a = m.M
	if jW == 0 {
		b = c
		goto b
	}
	F = 0
	fx = 1
	fy = l2 + 24
	bH = l2 + 40
	jX = *(*int32)(unsafe.Add(a, uint32(bH)))
	jY = Fn3827(m, fy, jX+fx)
	a = m.M
	if jY < F {
		fA = F
		goto br
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = 1
	fz = jZ + bI
	*(*int32)(unsafe.Add(a, uint32(bH))) = fz
	j0 = *(*int32)(unsafe.Add(a, uint32(fy)))
	bJ = j0 + fz*3
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(bJ+2))) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint32(bJ+bI))) = uint8(F)
	fA = bI
br:
	if fA == 0 {
		b = F
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ai == 0 {
		goto x
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fB < 1 {
		goto x
	}
	bK = ai + 8
	fC = 0
	fD = fB
bs:
	fE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if fE == 0 {
		bL = fD
		goto Z
	}
	j1 = Fn3628(m, fE, l1, l2)
	a = m.M
	if j1 != 0 {
		goto bt
	}
	return 0
aU:
	jI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jJ = Fn3629(m, jI, l1, l2)
	a = m.M
	if jJ == 0 {
		b = c
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jL = Fn3629(m, jK, l1, l2)
	a = m.M
	if jL == 0 {
		b = c
		goto b
	}
	E = 0
	fi = 1
	fj = l2 + 24
	bA = l2 + 40
	jM = *(*int32)(unsafe.Add(a, uint32(bA)))
	jN = Fn3827(m, fj, jM+fi)
	a = m.M
	if jN < E {
		fl = E
		goto bu
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 1
	fk = jO + bB
	*(*int32)(unsafe.Add(a, uint32(bA))) = fk
	jP = *(*int32)(unsafe.Add(a, uint32(fj)))
	bC = jP + fk*3
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(bC+2))) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(bC+bB))) = uint8(E)
	fl = bB
bu:
	if fl == 0 {
		b = E
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag == 0 {
		goto y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fm < 1 {
		goto y
	}
	bD = ag + 8
	fn = 0
	fo = fm
bv:
	fp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if fp == 0 {
		bE = fo
		goto aa
	}
	jQ = Fn3628(m, fp, l1, l2)
	a = m.M
	if jQ != 0 {
		goto bw
	}
	return 0
aT:
	jv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jw = Fn3629(m, jv, l1, l2)
	a = m.M
	if jw == 0 {
		b = c
		goto b
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jy = Fn3629(m, jx, l1, l2)
	a = m.M
	if jy == 0 {
		b = c
		goto b
	}
	D = 0
	e3 = 1
	e4 = l2 + 24
	bt = l2 + 40
	jz = *(*int32)(unsafe.Add(a, uint32(bt)))
	jA = Fn3827(m, e4, jz+e3)
	a = m.M
	if jA < D {
		e6 = D
		goto bx
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 1
	e5 = jB + bu
	*(*int32)(unsafe.Add(a, uint32(bt))) = e5
	jC = *(*int32)(unsafe.Add(a, uint32(e4)))
	bv = jC + e5*3
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(bv+2))) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(bv+bu))) = uint8(D)
	e6 = bu
bx:
	if e6 == 0 {
		b = D
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if e7 < 1 {
		goto z
	}
	bw = ae + 8
	e8 = 0
	e9 = e7
by:
	fa = *(*int32)(unsafe.Add(a, uint32(bw)))
	if fa == 0 {
		bx = e9
		goto ab
	}
	jD = Fn3628(m, fa, l1, l2)
	a = m.M
	if jD != 0 {
		goto bz
	}
	return 0
aQ:
	jl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jm = Fn3629(m, jl, l1, l2)
	a = m.M
	if jm == 0 {
		b = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad == 0 {
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if eV < 1 {
		goto A
	}
	eW = eV
	br = ad + 8
	eX = 0
bA:
	s = *(*int32)(unsafe.Add(a, uint32(br)))
	if s == 0 {
		bs = eW
		goto ac
	}
	jn = *(*int32)(unsafe.Add(a, uint32(s)))
	switch jn + -1 {
	case 0:
		goto bB
	case 1:
		goto bC
	case 2:
		goto bD
	default:
	}
g:
	C = 1
q:
	if C != 0 {
		goto bE
	}
	return 0
aS:
	jf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jg = Fn3629(m, jf, l1, l2)
	a = m.M
	if jg == 0 {
		b = c
		goto b
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if jh&1 != 0 {
		goto bF
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jj = Fn3629(m, ji, l1, l2)
	a = m.M
	if jj == 0 {
		b = c
		goto b
	}
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eU == 0 {
		goto a
	}
	jk = Fn3629(m, eU, l1, l2)
	a = m.M
	if jk != 0 {
		goto a
	}
	b = c
	goto b
aR:
	jb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jc = Fn3629(m, jb, l1, l2)
	a = m.M
	if jc == 0 {
		b = c
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	je = Fn3629(m, jd, l1, l2)
	a = m.M
	if je != 0 {
		goto a
	}
	b = c
	goto b
aP:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 0 {
		goto B
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eP < 1 {
		goto B
	}
	eQ = eP
	bp = ac + 8
	eR = 0
bG:
	eS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if eS == 0 {
		bq = eQ
		goto ad
	}
	i7 = Fn3629(m, eS, l1, l2)
	a = m.M
	if i7 != 0 {
		goto bH
	}
	return 0
aO:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab == 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eK < 1 {
		goto a
	}
	eL = 0
	bn = ab + 8
	eM = eK
bI:
	eN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if eN == 0 {
		bo = eM
		goto ae
	}
	i5 = Fn3629(m, eN, l1, l2)
	a = m.M
	if i5 != 0 {
		goto bJ
	}
	return 0
aN:
	iS = m.G0
	aa = iS - 16
	m.G0 = aa
	iT = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if iT != 0 {
		goto bK
	}
	r = 1
m:
	m.G0 = aa + 16
	if r == 0 {
		b = c
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eJ == 0 {
		goto a
	}
	i4 = Fn3629(m, eJ, l1, l2)
	a = m.M
	if i4 != 0 {
		goto a
	}
	b = c
	goto b
aM:
	U = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if U == 0 {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	if dU < 1 {
		goto C
	}
	dV = dU
	a8 = U + 8
	dW = 0
bL:
	q = *(*int32)(unsafe.Add(a, uint32(a8)))
	if q == 0 {
		a9 = dV
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(q)))
	switch iw + -1 {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	default:
	}
h:
	z = 1
r:
	if z != 0 {
		goto bP
	}
	return 0
aL:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if Q == 0 {
		goto D
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dg < 1 {
		goto D
	}
	dh = dg
	aV = Q + 8
	di = 0
bQ:
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	if p == 0 {
		aW = dh
		goto ag
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(p)))
	switch h5 + -1 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
i:
	x = 1
s:
	if x != 0 {
		goto bU
	}
	return 0
aK:
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if L == 0 {
		goto E
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	if cC < 1 {
		goto E
	}
	cD = cC
	aI = L + 8
	cE = 0
bV:
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	if o == 0 {
		aJ = cD
		goto ah
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)))
	switch hF + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	case 2:
		goto bY
	default:
	}
j:
	v = 1
t:
	if v != 0 {
		goto bZ
	}
	return 0
E:
	hL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hM = Fn3631(m, hL, l1, l2)
	a = m.M
	if hM == 0 {
		b = c
		goto b
	}
	k = 0
	cK = 1
	cL = l2 + 24
	aK = l2 + 40
	hN = *(*int32)(unsafe.Add(a, uint32(aK)))
	hO = Fn3827(m, cL, hN+cK)
	a = m.M
	if hO < k {
		cN = k
		goto b0
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = 1
	cM = hP + aL
	*(*int32)(unsafe.Add(a, uint32(aK))) = cM
	hQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	aM = hQ + cM*3
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(aM+2))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(aM+aL))) = uint8(cK)
	cN = aL
b0:
	if cN == 0 {
		b = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cO = Fn3621(m, e)
	a = m.M
	if cO == 0 {
		goto ai
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if hR < 2 {
		goto ai
	}
	N = 0
	if e == N {
		h = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O != 1 {
		goto b1
	}
	cP = e + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+32)))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ+36)))
	cT = Fn3481(m, cR, cS, cR, cS+4, l1)
	a = m.M
	if cT == 0 {
		h = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = cT
	aN = 0
b2:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if cY < 1 {
		aQ = aN
		goto F
	}
	cZ = cY
	c0 = aN
b3:
	aO = e + 8
	c1 = 0
	c2 = cZ
b4:
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if c3 == 0 {
		aP = c2
		goto aj
	}
	hS = Fn3628(m, c3, l1, l2)
	a = m.M
	if hS != 0 {
		goto b5
	}
	c8 = 0
b6:
	if c8 == 0 {
		b = k
		goto b
	}
	c9 = l2 + 40
	h0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = h0 + -1
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if P == 0 {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if da < 1 {
		goto G
	}
	db = da
	aT = P + 8
	dc = 0
b7:
	dd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dd == 0 {
		aU = db
		goto ak
	}
	h1 = Fn3629(m, dd, l1, l2)
	a = m.M
	if h1 != 0 {
		goto b8
	}
	return 0
ah:
	cJ = cE + 1
	if cJ < aJ {
		cD = aJ
		aI = aI + 4
		cE = cJ
		goto bV
	}
	goto E
bZ:
	hK = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = hK
	goto ah
bY:
	cI = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cI == 0 {
		goto j
	}
	hJ = Fn3629(m, cI, l1, l2)
	a = m.M
	if hJ != 0 {
		goto j
	}
	v = 0
	goto t
bX:
	cH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cH == 0 {
		goto j
	}
	hI = Fn3629(m, cH, l1, l2)
	a = m.M
	if hI != 0 {
		goto j
	}
	v = 0
	goto t
bW:
	cF = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cF == 0 {
		goto b9
	}
	hG = Fn3629(m, cF, l1, l2)
	a = m.M
	if hG == 0 {
		v = 0
		goto t
	}
b9:
	cG = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cG == 0 {
		goto j
	}
	hH = Fn3629(m, cG, l1, l2)
	a = m.M
	if hH != 0 {
		goto j
	}
	v = 0
	goto t
c:
	c8 = h
	goto b6
F:
	c5 = 1
	if aQ != 0 {
		h = c5
		goto c
	}
	hU = Fn3621(m, e)
	a = m.M
	if hU == 0 {
		h = c5
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aR = 0
	aS = Fn3441(m, 1, l1)
	a = m.M
	if aS == aR {
		h = aR
		goto c
	}
	c6 = w + 4
	hV = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(w+32)))
	hX = *(*int32)(unsafe.Add(a, uint32(w+36)))
	hY = *(*int32)(unsafe.Add(a, uint32(w+40)))
	hZ = *(*int32)(unsafe.Add(a, uint32(w+44)))
	c7 = Fn3503(m, aS, hW, hX, hY, hZ, l1)
	a = m.M
	if c7 == 0 {
		h = aR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	h = 1
	goto c
ai:
	cW = 0
	cX = base.B2i32(cO != cW)
	if e == cW {
		aQ = cX
		goto F
	}
	aN = cX
	goto b2
b1:
	if O < 1 {
		h = N
		goto c
	}
	cU = O<<2 + -4
	if cU == 0 {
		goto ca
	}
	base.MemoryCopy(m, e+8, e+12, cU)
ca:
	cV = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	cZ = cV
	c0 = 0
	goto b3
cb:
	aQ = c0
	goto F
aj:
	c4 = c1 + 1
	if c4 < aP {
		aO = aO + 4
		c1 = c4
		c2 = aP
		goto b4
	}
	goto cb
b5:
	hT = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = hT
	goto aj
G:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if h3&1 != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if df == 0 {
		goto a
	}
	h4 = Fn3629(m, df, l1, l2)
	a = m.M
	if h4 != 0 {
		goto a
	}
	b = k
	goto b
ak:
	de = dc + 1
	if de < aU {
		db = aU
		aT = aT + 4
		dc = de
		goto b7
	}
	goto G
b8:
	h2 = *(*int32)(unsafe.Add(a, uint32(P)))
	aU = h2
	goto ak
D:
	ib = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ic = Fn3631(m, ib, l1, l2)
	a = m.M
	if ic == 0 {
		b = c
		goto b
	}
	l = 0
	do = 1
	dp = l2 + 24
	aX = l2 + 40
	id = *(*int32)(unsafe.Add(a, uint32(aX)))
	ie = Fn3827(m, dp, id+do)
	a = m.M
	if ie < l {
		dr = l
		goto cc
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 1
	dq = ig + aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	ih = *(*int32)(unsafe.Add(a, uint32(dp)))
	aZ = ih + dq*3
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(aZ+2))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(aZ+aY))) = uint8(do)
	dr = aY
cc:
	if dr == 0 {
		b = l
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ds = Fn3621(m, f)
	a = m.M
	if ds == 0 {
		goto al
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ii < 2 {
		goto al
	}
	R = 0
	if f == R {
		i = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S != 1 {
		goto cd
	}
	dt = f + 8
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+32)))
	dw = *(*int32)(unsafe.Add(a, uint32(du+36)))
	dx = Fn3481(m, dv, dw, dv, dw+4, l1)
	a = m.M
	if dx == 0 {
		i = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = dx
	a0 = 0
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if dC < 1 {
		a3 = a0
		goto H
	}
	dD = dC
	dE = a0
cf:
	a1 = f + 8
	dF = 0
	dG = dD
cg:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dH == 0 {
		a2 = dG
		goto am
	}
	ij = Fn3628(m, dH, l1, l2)
	a = m.M
	if ij != 0 {
		goto ch
	}
	dM = 0
ci:
	if dM == 0 {
		b = l
		goto b
	}
	dN = l2 + 40
	ir = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ir + -1
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T == 0 {
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, uint32(T)))
	if dO < 1 {
		goto I
	}
	dP = dO
	a6 = T + 8
	dQ = 0
cj:
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dR == 0 {
		a7 = dP
		goto an
	}
	is = Fn3629(m, dR, l1, l2)
	a = m.M
	if is != 0 {
		goto ck
	}
	return 0
ag:
	dn = di + 1
	if dn < aW {
		dh = aW
		aV = aV + 4
		di = dn
		goto bQ
	}
	goto D
bU:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	aW = ia
	goto ag
bT:
	dm = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dm == 0 {
		goto i
	}
	h9 = Fn3629(m, dm, l1, l2)
	a = m.M
	if h9 != 0 {
		goto i
	}
	x = 0
	goto s
bS:
	dl = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dl == 0 {
		goto i
	}
	h8 = Fn3629(m, dl, l1, l2)
	a = m.M
	if h8 != 0 {
		goto i
	}
	x = 0
	goto s
bR:
	dj = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dj == 0 {
		goto cl
	}
	h6 = Fn3629(m, dj, l1, l2)
	a = m.M
	if h6 == 0 {
		x = 0
		goto s
	}
cl:
	dk = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dk == 0 {
		goto i
	}
	h7 = Fn3629(m, dk, l1, l2)
	a = m.M
	if h7 != 0 {
		goto i
	}
	x = 0
	goto s
d:
	dM = i
	goto ci
H:
	dJ = 1
	if a3 != 0 {
		i = dJ
		goto d
	}
	il = Fn3621(m, f)
	a = m.M
	if il == 0 {
		i = dJ
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a4 = 0
	a5 = Fn3441(m, 1, l1)
	a = m.M
	if a5 == a4 {
		i = a4
		goto d
	}
	dK = y + 4
	im = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a5+8))) = im
	in = *(*int32)(unsafe.Add(a, uint32(y+32)))
	io = *(*int32)(unsafe.Add(a, uint32(y+36)))
	ip = *(*int32)(unsafe.Add(a, uint32(y+40)))
	iq = *(*int32)(unsafe.Add(a, uint32(y+44)))
	dL = Fn3503(m, a5, in, io, ip, iq, l1)
	a = m.M
	if dL == 0 {
		i = a4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	i = 1
	goto d
al:
	dA = 0
	dB = base.B2i32(ds != dA)
	if f == dA {
		a3 = dB
		goto H
	}
	a0 = dB
	goto ce
cd:
	if S < 1 {
		i = R
		goto d
	}
	dy = S<<2 + -4
	if dy == 0 {
		goto cm
	}
	base.MemoryCopy(m, f+8, f+12, dy)
cm:
	dz = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	dD = dz
	dE = 0
	goto cf
cn:
	a3 = dE
	goto H
am:
	dI = dF + 1
	if dI < a2 {
		a1 = a1 + 4
		dF = dI
		dG = a2
		goto cg
	}
	goto cn
ch:
	ik = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = ik
	goto am
I:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if iu&1 != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dT == 0 {
		goto a
	}
	iv = Fn3629(m, dT, l1, l2)
	a = m.M
	if iv != 0 {
		goto a
	}
	b = l
	goto b
an:
	dS = dQ + 1
	if dS < a7 {
		dP = a7
		a6 = a6 + 4
		dQ = dS
		goto cj
	}
	goto I
ck:
	it = *(*int32)(unsafe.Add(a, uint32(T)))
	a7 = it
	goto an
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if d2 < 1 {
		goto J
	}
	d3 = d2
	ba = V + 8
	d4 = 0
co:
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if d5 == 0 {
		bb = d3
		goto ao
	}
	iC = Fn3629(m, d5, l1, l2)
	a = m.M
	if iC != 0 {
		goto cp
	}
	return 0
af:
	d1 = dW + 1
	if d1 < a9 {
		dV = a9
		a8 = a8 + 4
		dW = d1
		goto bL
	}
	goto C
bP:
	iB = *(*int32)(unsafe.Add(a, uint32(U)))
	a9 = iB
	goto af
bO:
	d0 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if d0 == 0 {
		goto h
	}
	iA = Fn3629(m, d0, l1, l2)
	a = m.M
	if iA != 0 {
		goto h
	}
	z = 0
	goto r
bN:
	dZ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dZ == 0 {
		goto h
	}
	iz = Fn3629(m, dZ, l1, l2)
	a = m.M
	if iz != 0 {
		goto h
	}
	z = 0
	goto r
bM:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto cq
	}
	ix = Fn3629(m, dX, l1, l2)
	a = m.M
	if ix == 0 {
		z = 0
		goto r
	}
cq:
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto h
	}
	iy = Fn3629(m, dY, l1, l2)
	a = m.M
	if iy != 0 {
		goto h
	}
	z = 0
	goto r
J:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W == 0 {
		goto K
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d7 < 1 {
		goto K
	}
	d8 = d7
	bc = W + 8
	d9 = 0
cr:
	ea = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ea == 0 {
		bd = d8
		goto ap
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ea+4)))
	iF = Fn3629(m, iE, l1, l2)
	a = m.M
	if iF != 0 {
		goto cs
	}
	return 0
ao:
	d6 = d4 + 1
	if d6 < bb {
		d3 = bb
		ba = ba + 4
		d4 = d6
		goto co
	}
	goto J
cp:
	iD = *(*int32)(unsafe.Add(a, uint32(V)))
	bb = iD
	goto ao
K:
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ec = Fn3621(m, g)
	a = m.M
	if ec == 0 {
		goto aq
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if iH < 2 {
		goto aq
	}
	X = 0
	if g == X {
		j = X
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 1 {
		goto ct
	}
	ed = g + 8
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+32)))
	eg = *(*int32)(unsafe.Add(a, uint32(ee+36)))
	eh = Fn3481(m, ef, eg, ef, eg+4, l1)
	a = m.M
	if eh == 0 {
		j = X
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = eh
	be = 0
cu:
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if em < 1 {
		bh = be
		goto L
	}
	en = em
	eo = be
cv:
	bf = g + 8
	ep = 0
	eq = en
cw:
	er = *(*int32)(unsafe.Add(a, uint32(bf)))
	if er == 0 {
		bg = eq
		goto ar
	}
	iI = Fn3628(m, er, l1, l2)
	a = m.M
	if iI != 0 {
		goto cx
	}
	ew = 0
cy:
	if ew == 0 {
		b = c
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if Z == 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ex < 1 {
		goto a
	}
	ey = 0
	bk = Z + 8
	ez = ex
cz:
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if eA == 0 {
		bl = ez
		goto as
	}
	iQ = Fn3629(m, eA, l1, l2)
	a = m.M
	if iQ != 0 {
		goto cA
	}
	return 0
ap:
	eb = d9 + 1
	if eb < bd {
		d8 = bd
		bc = bc + 4
		d9 = eb
		goto cr
	}
	goto K
cs:
	iG = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = iG
	goto ap
e:
	ew = j
	goto cy
L:
	et = 1
	if bh != 0 {
		j = et
		goto e
	}
	iK = Fn3621(m, g)
	a = m.M
	if iK == 0 {
		j = et
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bi = 0
	bj = Fn3441(m, 1, l1)
	a = m.M
	if bj == bi {
		j = bi
		goto e
	}
	eu = A + 4
	iL = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bj+8))) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(A+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(A+36)))
	iO = *(*int32)(unsafe.Add(a, uint32(A+40)))
	iP = *(*int32)(unsafe.Add(a, uint32(A+44)))
	ev = Fn3503(m, bj, iM, iN, iO, iP, l1)
	a = m.M
	if ev == 0 {
		j = bi
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	j = 1
	goto e
aq:
	ek = 0
	el = base.B2i32(ec != ek)
	if g == ek {
		bh = el
		goto L
	}
	be = el
	goto cu
ct:
	if Y < 1 {
		j = X
		goto e
	}
	ei = Y<<2 + -4
	if ei == 0 {
		goto cB
	}
	base.MemoryCopy(m, g+8, g+12, ei)
cB:
	ej = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ej
	en = ej
	eo = 0
	goto cv
cC:
	bh = eo
	goto L
ar:
	es = ep + 1
	if es < bg {
		bf = bf + 4
		ep = es
		eq = bg
		goto cw
	}
	goto cC
cx:
	iJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = iJ
	goto ar
as:
	eB = ey + 1
	if eB < bl {
		ey = eB
		bk = bk + 4
		ez = bl
		goto cz
	}
	goto a
cA:
	iR = *(*int32)(unsafe.Add(a, uint32(Z)))
	bl = iR
	goto as
bK:
	eC = 1
	eD = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	if eD < eC {
		r = eC
		goto m
	}
	eE = 1
	iU = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	eF = iU + eD*3
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if iV != eE {
		r = eE
		goto m
	}
	eG = 1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(eF+eG))))
	if iW != 0 {
		r = eG
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16878082
	B = Fn3069(m, 16897363, aa)
	a = m.M
	if B == 0 {
		goto cD
	}
	bm = 1
	iX = *(*int32)(unsafe.Add(a, uint32(l2)))
	iY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	i2 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i3 = Fn4161(m, B, iX, iY, iZ+bm, i0, i1+bm, i2)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		goto at
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		goto at
	}
	Fn2143(m, B)
	a = m.M
at:
	if -1 < i3 {
		r = bm
		goto m
	}
cD:
	r = 0
	goto m
ae:
	eO = eL + 1
	if eO < bo {
		eL = eO
		bn = bn + 4
		eM = bo
		goto bI
	}
	goto a
bJ:
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	bo = i6
	goto ae
B:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ja = Fn3629(m, i9, l1, l2)
	a = m.M
	if ja != 0 {
		goto a
	}
	b = c
	goto b
ad:
	eT = eR + 1
	if eT < bq {
		eQ = bq
		bp = bp + 4
		eR = eT
		goto bG
	}
	goto B
bH:
	i8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = i8
	goto ad
A:
	jt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ju = Fn3629(m, jt, l1, l2)
	a = m.M
	if ju != 0 {
		goto a
	}
	b = c
	goto b
ac:
	e2 = eX + 1
	if e2 < bs {
		eW = bs
		br = br + 4
		eX = e2
		goto bA
	}
	goto A
bE:
	js = *(*int32)(unsafe.Add(a, uint32(ad)))
	bs = js
	goto ac
bD:
	e1 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e1 == 0 {
		goto g
	}
	jr = Fn3629(m, e1, l1, l2)
	a = m.M
	if jr != 0 {
		goto g
	}
	C = 0
	goto q
bC:
	e0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e0 == 0 {
		goto g
	}
	jq = Fn3629(m, e0, l1, l2)
	a = m.M
	if jq != 0 {
		goto g
	}
	C = 0
	goto q
bB:
	eY = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if eY == 0 {
		goto cE
	}
	jo = Fn3629(m, eY, l1, l2)
	a = m.M
	if jo == 0 {
		C = 0
		goto q
	}
cE:
	eZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if eZ == 0 {
		goto g
	}
	jp = Fn3629(m, eZ, l1, l2)
	a = m.M
	if jp != 0 {
		goto g
	}
	C = 0
	goto q
z:
	fc = l2 + 40
	jF = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = jF + -1
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if af == 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(af)))
	if fd < 1 {
		goto a
	}
	fe = 0
	by = af + 8
	ff = fd
cF:
	fg = *(*int32)(unsafe.Add(a, uint32(by)))
	if fg == 0 {
		bz = ff
		goto au
	}
	jG = Fn3628(m, fg, l1, l2)
	a = m.M
	if jG != 0 {
		goto cG
	}
	return 0
ab:
	fb = e8 + 1
	if fb < bx {
		bw = bw + 4
		e8 = fb
		e9 = bx
		goto by
	}
	goto z
bz:
	jE = *(*int32)(unsafe.Add(a, uint32(ae)))
	bx = jE
	goto ab
au:
	fh = fe + 1
	if fh < bz {
		fe = fh
		by = by + 4
		ff = bz
		goto cF
	}
	goto a
cG:
	jH = *(*int32)(unsafe.Add(a, uint32(af)))
	bz = jH
	goto au
y:
	fr = l2 + 40
	jS = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = jS + -1
	ah = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ah == 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fs < 1 {
		goto a
	}
	ft = 0
	bF = ah + 8
	fu = fs
cH:
	fv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if fv == 0 {
		bG = fu
		goto av
	}
	jT = Fn3628(m, fv, l1, l2)
	a = m.M
	if jT != 0 {
		goto cI
	}
	return 0
aa:
	fq = fn + 1
	if fq < bE {
		bD = bD + 4
		fn = fq
		fo = bE
		goto bv
	}
	goto y
bw:
	jR = *(*int32)(unsafe.Add(a, uint32(ag)))
	bE = jR
	goto aa
av:
	fw = ft + 1
	if fw < bG {
		ft = fw
		bF = bF + 4
		fu = bG
		goto cH
	}
	goto a
cI:
	jU = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = jU
	goto av
x:
	fG = l2 + 40
	j3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = j3 + -1
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj == 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fH < 1 {
		goto a
	}
	fI = 0
	bM = aj + 8
	fJ = fH
cJ:
	fK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fK == 0 {
		bN = fJ
		goto aw
	}
	j4 = Fn3628(m, fK, l1, l2)
	a = m.M
	if j4 != 0 {
		goto cK
	}
	return 0
Z:
	fF = fC + 1
	if fF < bL {
		bK = bK + 4
		fC = fF
		fD = bL
		goto bs
	}
	goto x
bt:
	j2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = j2
	goto Z
aw:
	fL = fI + 1
	if fL < bN {
		fI = fL
		bM = bM + 4
		fJ = bN
		goto cJ
	}
	goto a
cK:
	j5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bN = j5
	goto aw
w:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al == 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if fR < 1 {
		goto a
	}
	fS = 0
	bQ = al + 8
	fT = fR
cL:
	fU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if fU == 0 {
		bR = fT
		goto ax
	}
	ka = Fn3628(m, fU, l1, l2)
	a = m.M
	if ka != 0 {
		goto cM
	}
	return 0
Y:
	fQ = fN + 1
	if fQ < bP {
		bO = bO + 4
		fN = fQ
		fO = bP
		goto bp
	}
	goto w
bq:
	j9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bP = j9
	goto Y
ax:
	fV = fS + 1
	if fV < bR {
		fS = fV
		bQ = bQ + 4
		fT = bR
		goto cL
	}
	goto a
cM:
	kb = *(*int32)(unsafe.Add(a, uint32(al)))
	bR = kb
	goto ax
X:
	f3 = f0 + 1
	if f3 < bW {
		f0 = f3
		bV = bV + 4
		f1 = bW
		goto bn
	}
	goto a
bo:
	ki = *(*int32)(unsafe.Add(a, uint32(an)))
	bW = ki
	goto X
U:
	gb = f8 + 1
	if gb < b1 {
		f8 = gb
		b0 = b0 + 4
		f9 = b1
		goto bk
	}
	goto a
bl:
	kp = *(*int32)(unsafe.Add(a, uint32(ap)))
	b1 = kp
	goto U
v:
	gj = 8
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+gj)))
	ar = 0
cN:
	gk = 0
	if b4 == gk {
		gl = gk
		goto cO
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b4)))
	gl = ku
cO:
	if gl <= ar {
		goto cP
	}
	as = *(*int32)(unsafe.Add(a, uint32(b4+gj+ar<<2)))
	if as == 0 {
		goto n
	}
	kv = *(*int32)(unsafe.Add(a, uint32(as)))
	if kv != 1 {
		goto n
	}
	gm = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if gm == 0 {
		goto ay
	}
	kw = Fn3629(m, gm, l1, l2)
	a = m.M
	if kw != 0 {
		goto ay
	}
	return 0
R:
	gi = gf + 1
	if gi < b3 {
		b2 = b2 + 4
		gf = gi
		gg = b3
		goto bg
	}
	goto v
bh:
	kt = *(*int32)(unsafe.Add(a, uint32(aq)))
	b3 = kt
	goto R
cP:
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au == 0 {
		goto M
	}
	gt = *(*int32)(unsafe.Add(a, uint32(au)))
	if gt < 1 {
		goto M
	}
	b7 = au + 8
	gu = 0
	gv = gt
cQ:
	gw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if gw == 0 {
		b8 = gv
		goto az
	}
	kz = Fn3628(m, gw, l1, l2)
	a = m.M
	if kz != 0 {
		goto cR
	}
	return 0
n:
	ar = ar + 1
	goto cN
ay:
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if at == 0 {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(at)))
	if gn < 1 {
		goto n
	}
	b5 = at + 8
	gp = gn
	gq = 0
cS:
	gr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if gr == 0 {
		b6 = gp
		goto aA
	}
	kx = Fn3628(m, gr, l1, l2)
	a = m.M
	if kx != 0 {
		goto cT
	}
	return 0
aA:
	gs = gq + 1
	if gs < b6 {
		b5 = b5 + 4
		gp = b6
		gq = gs
		goto cS
	}
	goto n
cT:
	ky = *(*int32)(unsafe.Add(a, uint32(at)))
	b6 = ky
	goto aA
M:
	G = 0
	gy = 1
	gz = l2 + 24
	b9 = l2 + 40
	kB = *(*int32)(unsafe.Add(a, uint32(b9)))
	kC = Fn3827(m, gz, kB+gy)
	a = m.M
	if kC < G {
		gB = G
		goto cU
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = 1
	gA = kD + ca
	*(*int32)(unsafe.Add(a, uint32(b9))) = gA
	kE = *(*int32)(unsafe.Add(a, uint32(gz)))
	cb = kE + gA*3
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(gy)
	*(*uint8)(unsafe.Add(a, uint32(cb+2))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(cb+ca))) = uint8(G)
	gB = ca
cU:
	if gB == 0 {
		b = G
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if av == 0 {
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(av)))
	if gC < 1 {
		goto f
	}
	gD = 0
	cc = av + 8
	gE = gC
cV:
	gF = *(*int32)(unsafe.Add(a, uint32(cc)))
	if gF == 0 {
		cd = gE
		goto aB
	}
	kF = Fn3628(m, gF, l1, l2)
	a = m.M
	if kF != 0 {
		goto cW
	}
	return 0
az:
	gx = gu + 1
	if gx < b8 {
		b7 = b7 + 4
		gu = gx
		gv = b8
		goto cQ
	}
	goto M
cR:
	kA = *(*int32)(unsafe.Add(a, uint32(au)))
	b8 = kA
	goto az
aB:
	gG = gD + 1
	if gG < cd {
		gD = gG
		cc = cc + 4
		gE = cd
		goto cV
	}
	goto f
cW:
	kG = *(*int32)(unsafe.Add(a, uint32(av)))
	cd = kG
	goto aB
u:
	gM = 8
	cg = *(*int32)(unsafe.Add(a, uint32(l0+gM)))
	ax = 0
cX:
	gN = 0
	if cg == gN {
		gO = gN
		goto cY
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	gO = kJ
cY:
	if gO <= ax {
		goto cZ
	}
	ay = *(*int32)(unsafe.Add(a, uint32(cg+gM+ax<<2)))
	if ay == 0 {
		goto o
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if kK != 1 {
		goto o
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if gP == 0 {
		goto aC
	}
	kL = Fn3629(m, gP, l1, l2)
	a = m.M
	if kL != 0 {
		goto aC
	}
	return 0
Q:
	gL = gI + 1
	if gL < cf {
		ce = ce + 4
		gI = gL
		gJ = cf
		goto be
	}
	goto u
bf:
	kI = *(*int32)(unsafe.Add(a, uint32(aw)))
	cf = kI
	goto Q
cZ:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA == 0 {
		goto N
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gV < 1 {
		goto N
	}
	cj = aA + 8
	gW = 0
	gX = gV
c0:
	gY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gY == 0 {
		ck = gX
		goto aD
	}
	kO = Fn3628(m, gY, l1, l2)
	a = m.M
	if kO != 0 {
		goto c1
	}
	return 0
o:
	ax = ax + 1
	goto cX
aC:
	az = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if az == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if gQ < 1 {
		goto o
	}
	ch = az + 8
	gR = gQ
	gS = 0
c2:
	gT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if gT == 0 {
		ci = gR
		goto aE
	}
	kM = Fn3628(m, gT, l1, l2)
	a = m.M
	if kM != 0 {
		goto c3
	}
	return 0
aE:
	gU = gS + 1
	if gU < ci {
		ch = ch + 4
		gR = ci
		gS = gU
		goto c2
	}
	goto o
c3:
	kN = *(*int32)(unsafe.Add(a, uint32(az)))
	ci = kN
	goto aE
N:
	H = 0
	g0 = 1
	g1 = l2 + 24
	cl = l2 + 40
	kQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	kR = Fn3827(m, g1, kQ+g0)
	a = m.M
	if kR < H {
		g3 = H
		goto c4
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 1
	g2 = kS + cm
	*(*int32)(unsafe.Add(a, uint32(cl))) = g2
	kT = *(*int32)(unsafe.Add(a, uint32(g1)))
	cn = kT + g2*3
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(g0)
	*(*uint8)(unsafe.Add(a, uint32(cn+2))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cn+cm))) = uint8(H)
	g3 = cm
c4:
	if g3 == 0 {
		b = H
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aB == 0 {
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if g4 < 1 {
		goto f
	}
	g5 = 0
	co = aB + 8
	g6 = g4
c5:
	g7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if g7 == 0 {
		cp = g6
		goto aF
	}
	kU = Fn3628(m, g7, l1, l2)
	a = m.M
	if kU != 0 {
		goto c6
	}
	return 0
aD:
	gZ = gW + 1
	if gZ < ck {
		cj = cj + 4
		gW = gZ
		gX = ck
		goto c0
	}
	goto N
c1:
	kP = *(*int32)(unsafe.Add(a, uint32(aA)))
	ck = kP
	goto aD
aF:
	g8 = g5 + 1
	if g8 < cp {
		g5 = g8
		co = co + 4
		g6 = cp
		goto c5
	}
	goto f
c6:
	kV = *(*int32)(unsafe.Add(a, uint32(aB)))
	cp = kV
	goto aF
p:
	aC = aC + 1
	goto a9
P:
	hj = hg + 1
	if hj < ct {
		hg = hj
		cs = cs + 4
		hh = ct
		goto bc
	}
	goto p
bd:
	k9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ct = k9
	goto P
a8:
	hk = 1
	hl = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	if hl < hk {
		t = hk
		goto l
	}
	cu = 1
	lc = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	hm = lc + hl*3
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if ld != cu {
		t = cu
		goto l
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(hm+2))))
	if le != 0 {
		t = cu
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 16898749
	I = Fn3069(m, 16897363, aF)
	a = m.M
	if I == 0 {
		goto c7
	}
	cv = 1
	lf = *(*int32)(unsafe.Add(a, uint32(l2)))
	lg = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	lh = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	li = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	lj = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	lk = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ll = Fn4161(m, I, lf, lg, lh+cv, li, lj+cv, lk)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hn {
		goto aG
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ho
	if ho != 0 {
		goto aG
	}
	Fn2143(m, I)
	a = m.M
aG:
	if -1 < ll {
		t = cv
		goto l
	}
c7:
	t = 0
	goto l
a7:
	hp = 1
	hq = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	if hq < hp {
		u = hp
		goto k
	}
	cw = 1
	lo = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	hr = lo + hq*3
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if lp != cw {
		u = cw
		goto k
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(hr+2))))
	if lq != 0 {
		u = cw
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 16910656
	J = Fn3069(m, 16897363, aG)
	a = m.M
	if J == 0 {
		goto c8
	}
	cx = 1
	lr = *(*int32)(unsafe.Add(a, uint32(l2)))
	ls = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	lt = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	lu = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	lv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	lw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	lx = Fn4161(m, J, lr, ls, lt+cx, lu, lv+cx, lw)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hs {
		goto aH
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ht
	if ht != 0 {
		goto aH
	}
	Fn2143(m, J)
	a = m.M
aH:
	if -1 < lx {
		u = cx
		goto k
	}
c8:
	u = 0
	goto k
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g5, b, f, x, ba, bb, g6, y, U, g7, cj, bc, ck, cl, V, g8 int32
	var cm, ao, ap, g9, bd, c, cn, co, be, z, cp, cq, cr, bf, cs, ct int32
	var ha, cu, e, hb, cv, i, hc, hd, aq, ar, he, hf, cw, q, cx, cy int32
	var cz, cA, cB, bg, cC, hg, cD, hh, W, cE, bh, as, hi, cF, cG, hj int32
	var hk, hl, at, A, k, cH, cI, au, cJ, av, aw, hm, cK, hn, ho, hp int32
	var bi, cL, cM, bj, cN, bk, hq, cO, cP, hr, cQ, r, hs, ht, ax, ay int32
	var hu, hv, cR, cS, bl, E, cT, X, az, cU, bm, aA, cV, Y, hw, hx int32
	var cW, cX, cY, cZ, c0, bn, c1, hy, c2, hz, c3, F, c4, bo, aB, hA int32
	var c5, c6, c7, bp, aC, hB, c8, c9, hC, da, db, dc, dd, hD, hE, hF int32
	var hG, de, bq, aD, hH, df, dg, dh, di, br, aE, hI, dj, dk, hJ, hK int32
	var bs, hL, Z, dl, dm, bt, aF, bu, dn, l, hM, hN, hO, do, hP, dp int32
	var hQ, bv, dq, aG, dr, ds, aa, dt, du, G, bw, aH, dv, bx, by, hR int32
	var dw, bz, bA, hS, dx, bB, dy, dz, hT, hU, dA, dB, aI, aJ, hV, hW int32
	var dC, B, dD, dE, dF, dG, bC, dH, hX, dI, hY, d, dJ, hZ, dK, bD int32
	var dL, h0, dM, bE, dN, bF, n, dO, h1, h2, dP, h3, dQ, bG, h4, h5 int32
	var bH, h6, h7, dR, h8, dS, bI, h9, ia, bJ, aK, dT, dU, ib, dV, dW int32
	var ic, id, dX, ie, s, t, ig, ih, ii, dY, ij, ik, dZ, d0, u, d1 int32
	var d2, d3, il, im, in, io, d4, ip, d5, iq, bK, d6, aL, d7, d8, ab int32
	var d9, ea, eb, ec, ed, ir, is, it, iu, ee, ef, eg, iv, iw, ix, iy int32
	var eh, ac, ei, aM, aN, iz, iA, ej, o, ek, el, em, iB, en, eo, ep int32
	var eq, er, bL, es, iC, et, iD, p, eu, iE, ev, aO, ew, ex, C, ey int32
	var bM, bN, bO, ez, iF, eA, eB, bP, eC, eD, H, I, eE, iG, iH, eF int32
	var iI, iJ, eG, eH, iK, J, bQ, eI, ad, eJ, iL, eK, bR, ae, eL, K int32
	var iM, bS, iN, eM, eN, eO, eP, eQ, eR, bT, bU, eS, eT, eU, v, bV int32
	var eV, eW, g, eX, eY, eZ, iO, iP, iQ, iR, iS, e0, iT, e1, iU, bW int32
	var e2, aP, e3, e4, af, e5, e6, e7, e8, e9, iV, iW, iX, iY, bX, bY int32
	var iZ, i0, i1, fa, fb, i2, bZ, i3, fc, i4, fd, i5, fe, i6, b0, ff int32
	var aQ, fg, fh, ag, fi, fj, fk, fl, fm, i7, i8, i9, ja, jb, jc, fn int32
	var fo, fp, jd, je, fq, jf, fr, jg, b1, fs, aR, ft, fu, ah, fv, fw int32
	var fx, b2, aS, jh, fy, fz, fA, h, ji, fB, aT, fC, fD, fE, fF, L int32
	var fG, jj, aU, jk, jl, jm, b3, fH, fI, fJ, fK, fL, fM, b4, jn, fN int32
	var fO, ai, jo, fP, fQ, jp, N, fR, jq, jr, fS, fT, fU, fV, js, O int32
	var fW, jt, ju, fX, fY, j, fZ, f0, f1, jv, P, f2, jw, jx, b5, f3 int32
	var f4, f5, jy, jz, jA, Q, f6, f7, f8, jB, jC, b6, f9, aV, ga, gb int32
	var aj, gc, gd, ge, gf, gg, jD, jE, jF, jG, gh, gi, gj, jH, jI, aW int32
	var jJ, jK, b7, jL, w, R, gk, gl, gm, gn, gp, S, jM, aX, jN, jO int32
	var jP, b8, gq, gr, gs, gt, gu, gv, b9, jQ, gw, gx, ca, jR, aY, gy int32
	var cb, gz, aZ, jS, a0, gA, gB, gC, gD, jT, cc, gE, a1, a2, gF, jU int32
	var a3, jV, ak, cd, jW, D, ce, jX, jY, jZ, gG, gH, T, j0, gI, gJ int32
	var j1, gK, j2, gL, gM, j3, gN, gO, gP, j4, al, gQ, gR, gS, a4, a5 int32
	var cf, cg, j5, am, gT, j6, j7, gU, gV, ch, a6, j8, gW, gX, gY, j9 int32
	var ka, gZ, kb, a7, g0, kc, g1, g2, a8, an, g3, kd, ke, g4, ci, kf int32
	var a9 int32
	var kg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hE, hK, im, is, iw, iP, iW, i8, jz, jE, jI, jR, j3
	g5 = m.G0
	b = g5 - 160
	m.G0 = b
	f = l1 & -2
	x = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ba = *(*int32)(unsafe.Add(a, uint32(x+52)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if bb == 0 {
		goto ax
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if ba < (g6-bb)>>2 {
		bd = bb
		goto ay
	}
ax:
	y = 16384
az:
	if y < ba<<2+4000 {
		y = y << 1
		goto az
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if U == 0 {
		goto D
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(g7) < uint32(y) {
		goto D
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = cj
	*(*int32)(unsafe.Add(a, uint32(U+8))) = cj
	bc = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	cm = bc
	ao = U
	ap = bc
aA:
	if ap == 0 {
		goto aB
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = (g9 - ap + -12) >> 2
aB:
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = ao + y
	*(*int32)(unsafe.Add(a, uint32(l0+160))) = ao
	bd = ao + base.B2i32(cm == 0)<<2 + 12
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = bd + ba<<2
	c = bd
aC:
	if c == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l6
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if cn < 1073741824 {
		goto aE
	}
	co = x | 1
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l2
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c+36))) = be
	*(*int32)(unsafe.Add(a, uint32(c+28))) = x + 128
	*(*int32)(unsafe.Add(a, uint32(c+24))) = be
	kg = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = kg
	z = c + 40
	cp = x + 48
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = z + cq<<2
	if cq < 1 {
		goto aG
	}
	cr = 0
	bf = z
aH:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cs
	ct = cr + cs
	ha = *(*int32)(unsafe.Add(a, uint32(cp)))
	if ct < ha {
		cr = ct
		bf = bf + 4
		goto aH
	}
aG:
	cu = 24
	e = *(*int32)(unsafe.Add(a, uint32(f+cu)))
	hb = *(*int32)(unsafe.Add(a, uint32(e+36)))
	cv = *(*int32)(unsafe.Add(a, uint32(e+28)))
	i = hb + cv
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(e+cu))))
	if hc&8 == 0 {
		at = be
		A = cv
		goto E
	}
	hd = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	if ar == hd {
		goto aI
	}
	he = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7]))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8]))) = hf + -1
	Fn2196(m, ar)
	a = m.M
	q = ar
aJ:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+3836)))
	cA = cz + 4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bg = q + -8
	*(*int32)(unsafe.Add(a, uint32(cB))) = bg
	cC = q + -4
	hg = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB | hg&3
	*(*int32)(unsafe.Add(a, uint32(q+28))) = cx
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = cx
	cD = cy + 3824
	hh = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = hh + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cz
	*(*int32)(unsafe.Add(a, uint32(cA))) = bg
	W = q
aK:
	if W != 0 {
		goto aL
	}
	if l4 < 1 {
		goto F
	}
	cE = l4
	bh = l3
aM:
	as = *(*int32)(unsafe.Add(a, uint32(bh)))
	if as&1 != 0 {
		goto G
	}
	hi = *(*int32)(unsafe.Add(a, uint32(as)))
	cF = hi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cF
	if cF != 0 {
		goto G
	}
	Fn2143(m, as)
	a = m.M
G:
	cG = cE + -1
	if cG != 0 {
		cE = cG
		bh = bh + 4
		goto aM
	}
F:
	if l5 == 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if gU+l4 <= l4 {
		goto a
	}
	gV = gU
	ch = l3 + l4<<2
aN:
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if a6&1 != 0 {
		goto H
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	gW = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gW
	if gW != 0 {
		goto H
	}
	Fn2143(m, a6)
	a = m.M
H:
	gX = gV + -1
	if gX != 0 {
		gV = gX
		ch = ch + 4
		goto aN
	}
a:
	gY = l0 + 64
	j9 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if j9 != c {
		goto aO
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = ka
	gZ = l0 + 68
	kb = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = kb + 1
aO:
	Fn4187(m, c)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	g0 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g0
	if a7&g0 != 0 {
		goto I
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a7)))
	g1 = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g1
	if g1 != 0 {
		goto I
	}
	Fn2143(m, a7)
	a = m.M
I:
	g2 = l0 + 160
	a8 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if c != a8+12 {
		goto aP
	}
	an = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = an
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3
	kd = *(*int32)(unsafe.Add(a, uint32(an+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = an + kd
	ke = *(*int32)(unsafe.Add(a, uint32(an+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = an + ke<<2 + 12
	g4 = l0 + 172
	ci = *(*int32)(unsafe.Add(a, uint32(g4)))
	if ci == g3 {
		goto aQ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	Fn2356(m, ci, kf)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(g4))) = a8
J:
	a9 = 0
h:
	m.G0 = b + 160
	return a9
i:
	if l5 == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if Z < 1 {
		goto j
	}
	dl = l5 + 16
	dm = l3 + l4<<2
	bt = Z
	aF = 0
	bu = dm
aR:
	dn = aF << 2
	l = *(*int32)(unsafe.Add(a, uint32(dl+dn)))
	if l == 0 {
		goto aS
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM+87))))
	if hN&16 != 0 {
		goto aT
	}
aS:
	hO = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hO
	do = 0
	hP = *(*int32)(unsafe.Add(a, _consts[9]))
	dp = b + 80
	hQ = m.G0
	bv = hQ - 16
	m.G0 = bv
	dq = l0 + 88
	aG = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = do
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = dp
	if aG == do {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dr {
		goto k
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ds
	if ds != 0 {
		goto k
	}
	Fn2143(m, aG)
	a = m.M
k:
	aa = Fn3063(m, 16840434, dp)
	a = m.M
	if aa == 0 {
		goto l
	}
	Fn4106(m, l0, hP, aa)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	if du != 0 {
		goto l
	}
	Fn2143(m, aa)
	a = m.M
l:
	m.G0 = bv + 16
b:
	if Z <= aF {
		goto a
	}
	fx = bt
	b2 = bu
aU:
	aS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if aS&1 != 0 {
		goto K
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aS)))
	fy = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fy
	if fy != 0 {
		goto K
	}
	Fn2143(m, aS)
	a = m.M
K:
	fz = fx + -1
	if fz != 0 {
		fx = fz
		b2 = b2 + 4
		goto aU
	}
	goto a
L:
	hL = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(z+i<<2))) = base.B2i32(1073741823 < hL) | bs
	goto i
aD:
	if l1&1 != 0 {
		goto M
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = hC + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = da
	if da != 0 {
		goto M
	}
	Fn2143(m, l1)
	a = m.M
M:
	if l2 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dc
	if dc != 0 {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, _consts[10]))
	if dd == 0 {
		goto aV
	}
	hD = *(*int32)(unsafe.Add(a, _consts[11]))
	hE = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, l2, 1, hD)
	a = m.M
aV:
	hF = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+24)))
	m.T0[hG].(func(*base.Module, int32))(m, l2)
	a = m.M
m:
	if l4 == 0 {
		goto aW
	}
	de = l4
	bq = l3
aX:
	aD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if aD&1 != 0 {
		goto N
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aD)))
	df = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto N
	}
	Fn2143(m, aD)
	a = m.M
N:
	dg = de + -1
	if dg != 0 {
		de = dg
		bq = bq + 4
		goto aX
	}
aW:
	if l5 == 0 {
		goto O
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if dh < 1 {
		goto O
	}
	di = dh
	br = l3 + l4<<2
aY:
	aE = *(*int32)(unsafe.Add(a, uint32(br)))
	if aE&1 != 0 {
		goto P
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aE)))
	dj = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto P
	}
	Fn2143(m, aE)
	a = m.M
P:
	dk = di + -1
	if dk != 0 {
		di = dk
		br = br + 4
		goto aY
	}
O:
	hJ = *(*int32)(unsafe.Add(a, _consts[5]))
	hK = Fn1131(m, hJ)
	a = m.M
	goto J
D:
	ck = l0 + 160
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	V = Fn2355(m, y)
	a = m.M
	if V == 0 {
		c = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+4))) = y
	g8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = cl
	ao = V
	ap = g8
	goto aA
aE:
	*(*int32)(unsafe.Add(a, uint32(x))) = cn + 1
	co = x
	goto aF
E:
	if l4 < A {
		goto aZ
	}
	k = A
a0:
	if k < 1 {
		goto Q
	}
	cH = k & 3
	if uint32(k) < 4 {
		cL = 0
		goto a1
	}
	cI = 0
	au = cI
	cJ = cI
a2:
	av = c + au
	aw = l3 + au
	hm = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av+40))) = hm
	cK = 4
	hn = *(*int32)(unsafe.Add(a, uint32(aw+cK)))
	*(*int32)(unsafe.Add(a, uint32(av+44))) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	*(*int32)(unsafe.Add(a, uint32(av+48))) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(av+52))) = hp
	bi = cJ + cK
	if k&2147483644 != bi {
		au = au + 16
		cJ = bi
		goto a2
	}
	if cH == 0 {
		goto Q
	}
	cL = bi
a1:
	cM = cL << 2
	bj = cM + c + 40
	cN = cH
	bk = l3 + cM
a3:
	hq = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = hq
	cO = 4
	cP = cN + -1
	if cP != 0 {
		bj = bj + cO
		cN = cP
		bk = bk + cO
		goto a3
	}
Q:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if hr&4 == 0 {
		goto a4
	}
	if A < l4 {
		goto a5
	}
	bs = 20310604
	goto L
aL:
	hj = *(*int32)(unsafe.Add(a, uint32(e+24)))
	hk = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(z+i<<2+hj&4))) = base.B2i32(1073741823 < hk) | W
	hl = *(*int32)(unsafe.Add(a, uint32(e+28)))
	at = W
	A = hl
	goto E
aI:
	cw = Fn4219(m, 20191392)
	a = m.M
	if cw != 0 {
		q = cw
		goto aJ
	}
	Fn1776(m, 20194596)
	a = m.M
	W = 0
	goto aK
aZ:
	k = l4
	goto a0
a4:
	if l4 <= A {
		goto i
	}
	c7 = l4 - A
	bp = l3 + A<<2
a6:
	aC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if aC&1 != 0 {
		goto R
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aC)))
	c8 = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c8
	if c8 != 0 {
		goto R
	}
	Fn2143(m, aC)
	a = m.M
R:
	c9 = c7 + -1
	if c9 != 0 {
		c7 = c9
		bp = bp + 4
		goto a6
	}
	goto i
a5:
	cQ = l3 + k<<2
	r = l4 - k
	if r != 0 {
		goto a7
	}
	F = 20310604
e:
	if F != 0 {
		bs = F
		goto L
	}
	c4 = r
	bo = cQ
a8:
	aB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if aB&1 != 0 {
		goto S
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aB)))
	c5 = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c5
	if c5 != 0 {
		goto S
	}
	Fn2143(m, aB)
	a = m.M
S:
	c6 = c4 + -1
	if c6 == 0 {
		goto F
	}
	c4 = c6
	bo = bo + 4
	goto a8
a7:
	if !(-1 < r) {
		Fn4146(m, 16962061, 40)
		a = m.M
		F = 0
		goto e
	}
	if 20 < uint32(r) {
		goto a9
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = ht + r<<3
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[12])))
	if ay == hs {
		goto T
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[12]))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13]))) = hv + -1
	Fn2196(m, ay)
	a = m.M
	bl = ay
ba:
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = -1
	E = bl
bb:
	cT = 0
	X = cT
	az = r + -1
	cU = cT
bc:
	bm = *(*int32)(unsafe.Add(a, uint32(cQ+X)))
	if bm&1 == 0 {
		Y = bm
		goto U
	}
	aA = bm & -2
	cV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cV {
		Y = aA
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cV + 1
	Y = aA
U:
	if cU&1 != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(E+X+16))) = Y
	hw = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+84)))
	cW = hx & 16384
	if az == 0 {
		goto be
	}
	c3 = int32(uint32(cW) >> 14)
bf:
	X = X + 4
	az = az + -1
	cU = c3
	goto bc
bg:
	cS = Fn4136(m)
	a = m.M
	if cS != 0 {
		E = cS
		goto bb
	}
	F = 0
	goto e
T:
	cR = Fn4221(m, 20217248, r)
	a = m.M
	if cR != 0 {
		bl = cR
		goto ba
	}
	F = 0
	goto e
a9:
	if 536870907 < uint32(r) {
		goto bg
	}
	goto T
V:
	F = E
	goto e
W:
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+3836)))
	cZ = cY + 4
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bn = E + -8
	*(*int32)(unsafe.Add(a, uint32(c0))) = bn
	c1 = E + -4
	hy = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 | hy&3
	c2 = cX + 3824
	hz = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = hz + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cY
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bn
	goto V
bd:
	*(*int32)(unsafe.Add(a, uint32(E+X+16))) = Y
	if az == 0 {
		goto W
	}
	c3 = 1
	goto bf
be:
	if cW == 0 {
		goto V
	}
	goto W
j:
	h = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if l4 <= h {
		goto X
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if ji&4 != 0 {
		goto X
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if aT+h <= h {
		ai = 0
		goto Y
	}
	fC = 3
	fD = aT & fC
	if uint32(aT+-1) < uint32(fC) {
		fJ = 0
		fK = h
		goto bh
	}
	fE = 0
	fF = h
	L = c + h<<2
	fG = aT & -4
bi:
	jj = *(*int32)(unsafe.Add(a, uint32(L+40)))
	aU = 1
	jk = *(*int32)(unsafe.Add(a, uint32(L+44)))
	jl = *(*int32)(unsafe.Add(a, uint32(L+48)))
	jm = *(*int32)(unsafe.Add(a, uint32(L+52)))
	b3 = fE + base.B2i32(uint32(aU) < uint32(jj)) + base.B2i32(uint32(aU) < uint32(jk)) + base.B2i32(uint32(aU) < uint32(jl)) + base.B2i32(uint32(aU) < uint32(jm))
	fH = fF + 4
	fI = fG + -4
	if fI != 0 {
		fE = b3
		fF = fH
		L = L + 16
		fG = fI
		goto bi
	}
	if fD == 0 {
		ai = b3
		goto Y
	}
	fJ = b3
	fK = fH
bh:
	fL = fJ
	fM = fD
	b4 = fK<<2 + c + 40
bj:
	jn = *(*int32)(unsafe.Add(a, uint32(b4)))
	fN = fL + base.B2i32(1 < uint32(jn))
	fO = fM + -1
	if fO != 0 {
		fL = fN
		fM = fO
		b4 = b4 + 4
		goto bj
	}
	ai = fN
Y:
	jo = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if fB == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fB+8)))
	if fP == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h - fP
	fQ = b + 64
	jp = m.G0
	N = jp - 48
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = fQ
	fR = N + 12
	Fn2993(m, fR)
	a = m.M
	jq = Fn3064(m, fR, 16939298, fQ)
	a = m.M
	if -1 < jq {
		goto bk
	}
	Fn2997(m, N+12)
	a = m.M
	fS = 0
bl:
	m.G0 = N + 48
	fY = 16860558
	j = fS
bm:
	if j == 0 {
		goto a
	}
	if ai == 0 {
		goto bn
	}
	if l4 == 1 {
		goto bo
	}
	fZ = 16860558
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	if ai == 1 {
		goto bq
	}
	f0 = 16860558
br:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f0
	f1 = b + 32
	jv = m.G0
	P = jv - 48
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f1
	f2 = P + 12
	Fn2993(m, f2)
	a = m.M
	jw = Fn3064(m, f2, 17028490, f1)
	a = m.M
	if -1 < jw {
		goto bs
	}
	Fn2997(m, P+12)
	a = m.M
	b5 = 0
bt:
	m.G0 = P + 48
	if b5 != 0 {
		Q = b5
		f6 = 16917536
		goto aa
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f3 {
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f4
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if f5 == 0 {
		aW = j
		goto ab
	}
	jy = *(*int32)(unsafe.Add(a, _consts[11]))
	jz = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, jy)
	a = m.M
	aW = j
ab:
	jJ = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ+24)))
	m.T0[jK].(func(*base.Module, int32))(m, aW)
	a = m.M
	goto a
f:
	fA = aF + 1
	if fA != Z {
		bt = bt + -1
		aF = fA
		bu = bu + 4
		goto aR
	}
	goto j
bu:
	*(*int32)(unsafe.Add(a, uint32(fp))) = G
	goto f
aT:
	G = *(*int32)(unsafe.Add(a, uint32(dm+dn)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+72)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if i <= aH {
		goto ac
	}
	dv = bw + aH<<2 + 16
	bx = aH
	by = dv
bv:
	hR = *(*int32)(unsafe.Add(a, uint32(by)))
	if hR != l {
		goto bw
	}
	fn = bx
bx:
	fo = 2
	fp = z + fn<<(uint(fo)%32)
	jd = *(*int32)(unsafe.Add(a, uint32(fp)))
	if uint32(jd) < uint32(fo) {
		goto bu
	}
	je = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	fq = 0
	jf = *(*int32)(unsafe.Add(a, _consts[9]))
	fr = b + 96
	jg = m.G0
	b1 = jg - 16
	m.G0 = b1
	fs = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fq
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fr
	if aR == fq {
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ft {
		goto n
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fu
	if fu != 0 {
		goto n
	}
	Fn2143(m, aR)
	a = m.M
n:
	ah = Fn3063(m, 17051268, fr)
	a = m.M
	if ah == 0 {
		goto o
	}
	Fn4106(m, l0, jf, ah)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fv {
		goto o
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fw
	if fw != 0 {
		goto o
	}
	Fn2143(m, ah)
	a = m.M
o:
	m.G0 = b1 + 16
	goto b
c:
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fk {
		goto b
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fl
	if fl != 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, _consts[10]))
	if fm == 0 {
		goto by
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[11]))
	i8 = m.T0[fm].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, i7)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+24)))
	m.T0[ja].(func(*base.Module, int32))(m, d)
	a = m.M
	goto b
p:
	i4 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	fd = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[9]))
	fe = b + 112
	i6 = m.G0
	b0 = i6 - 16
	m.G0 = b0
	ff = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fd
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = fe
	if aQ == fd {
		goto q
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fg {
		goto q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fh
	if fh != 0 {
		goto q
	}
	Fn2143(m, aQ)
	a = m.M
q:
	ag = Fn3063(m, 17051409, fe)
	a = m.M
	if ag == 0 {
		goto r
	}
	Fn4106(m, l0, i5, ag)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fi {
		goto r
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fj
	if fj != 0 {
		goto r
	}
	Fn2143(m, ag)
	a = m.M
r:
	m.G0 = b0 + 16
	goto b
bz:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if at != 0 {
		goto bA
	}
	dz = e + 32
	hT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hT == 0 {
		goto g
	}
	hU = *(*int32)(unsafe.Add(a, uint32(f+20)))
	dA = 0
	dB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[14])))
	if aJ == dB {
		goto bB
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[14]))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15]))) = hW + -1
	Fn2196(m, aJ)
	a = m.M
	B = aJ
bC:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = 0
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+3836)))
	dF = dE + 4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bC = B + -8
	*(*int32)(unsafe.Add(a, uint32(dG))) = bC
	dH = B + -4
	hX = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dG | hX&3
	*(*int32)(unsafe.Add(a, uint32(B+16))) = dA
	*(*int32)(unsafe.Add(a, uint32(B+8))) = dA
	dI = dD + 3824
	hY = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dE
	*(*int32)(unsafe.Add(a, uint32(dF))) = bC
	d = B
bD:
	if d == 0 {
		goto b
	}
	dJ = e + 32
	hZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hZ < 1 {
		goto ad
	}
	dK = 0
	bD = dK
	dL = dK
bE:
	h0 = *(*int32)(unsafe.Add(a, uint32(e+72)))
	dM = *(*int32)(unsafe.Add(a, uint32(h0+bD<<2+16)))
	bE = dl
	dN = Z
	bF = dL
bF:
	n = *(*int32)(unsafe.Add(a, uint32(bE)))
	if n == dM {
		goto bG
	}
	dO = Fn2161(m, dM, n, 2)
	a = m.M
	if 0 < dO {
		goto bH
	}
	if 0 <= dO {
		aK = bF
		goto ae
	}
	goto c
bI:
	bz = dv
	bA = aH
bJ:
	hS = *(*int32)(unsafe.Add(a, uint32(bz)))
	dx = Fn2161(m, l, hS, 2)
	a = m.M
	if 0 < dx {
		goto bK
	}
	bB = int32(uint32(dx)>>27) & 16
bL:
	if bB == 0 {
		goto bM
	}
	switch bB + -16 {
	default:
		goto b
	case 1, 2, 3:
		goto bz
	case 4:
		fn = bA
		goto bx
	}
bw:
	dw = bx + 1
	if i != dw {
		bx = dw
		by = by + 4
		goto bv
	}
	goto bI
bM:
	dy = bA + 1
	if i != dy {
		bz = bz + 4
		bA = dy
		goto bJ
	}
	goto ac
bK:
	bB = 20
	goto bL
bA:
	bX = G & -2
	bY = *(*int32)(unsafe.Add(a, uint32(at+4)))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if iZ&32 != 0 {
		goto bN
	}
	if bY == 20194384 {
		goto bO
	}
	i0 = Fn2626(m, bY, 20194384)
	a = m.M
	if i0 == 0 {
		goto bP
	}
bO:
	i1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, i1, 16792923)
	a = m.M
	bZ = -1
af:
	if bZ == -1 {
		goto b
	}
	if G&1 != 0 {
		goto f
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(G)))
	fc = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto f
	}
	Fn2143(m, G)
	a = m.M
	goto f
g:
	eh = *(*int32)(unsafe.Add(a, uint32(dz)))
	if i <= eh {
		goto p
	}
	ac = i - eh
	if -1 < ac {
		goto bQ
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	p = 0
ag:
	if p != 0 {
		goto bR
	}
	eu = 0
	iE = *(*int32)(unsafe.Add(a, _consts[5]))
	ev = iE + 88
	aO = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu
	if aO == eu {
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto s
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto s
	}
	Fn2143(m, aO)
	a = m.M
s:
	goto p
bS:
	d = dB
	goto bD
bB:
	dC = Fn4219(m, 20188816)
	a = m.M
	if dC == 0 {
		goto bS
	}
	B = dC
	goto bC
ad:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ee {
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ef
	if ef != 0 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, _consts[10]))
	if eg == 0 {
		goto bT
	}
	iv = *(*int32)(unsafe.Add(a, _consts[11]))
	iw = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, iv)
	a = m.M
bT:
	ix = *(*int32)(unsafe.Add(a, uint32(d+4)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix+24)))
	m.T0[iy].(func(*base.Module, int32))(m, d)
	a = m.M
	goto g
bU:
	if aK == 0 {
		goto ad
	}
	dV = 17054454
	dW = Fn12684(m, dV)
	a = m.M
	if -1 < dW {
		goto bV
	}
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4115(m, id, 16901505)
	a = m.M
	s = ic
bW:
	if s == 0 {
		goto c
	}
	t = Fn573(m, d, 16928623)
	a = m.M
	if t != 0 {
		goto bX
	}
	u = 0
bY:
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d2
	if d2 != 0 {
		goto ah
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if d3 == 0 {
		goto bZ
	}
	il = *(*int32)(unsafe.Add(a, _consts[11]))
	im = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, s, 1, il)
	a = m.M
bZ:
	in = *(*int32)(unsafe.Add(a, uint32(s+4)))
	io = *(*int32)(unsafe.Add(a, uint32(in+24)))
	m.T0[io].(func(*base.Module, int32))(m, s)
	a = m.M
ah:
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	d4 = 0
	ip = *(*int32)(unsafe.Add(a, _consts[9]))
	d5 = b + 144
	iq = m.G0
	bK = iq - 16
	m.G0 = bK
	d6 = l0 + 88
	aL = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d4
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = d5
	if aL == d4 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto t
	}
	Fn2143(m, aL)
	a = m.M
t:
	ab = Fn3063(m, 17051047, d5)
	a = m.M
	if ab == 0 {
		goto u
	}
	Fn4106(m, l0, ip, ab)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto u
	}
	Fn2143(m, ab)
	a = m.M
u:
	m.G0 = bK + 16
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, _consts[10]))
	if ed == 0 {
		goto b0
	}
	ir = *(*int32)(unsafe.Add(a, _consts[11]))
	is = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, u, 1, ir)
	a = m.M
b0:
	it = *(*int32)(unsafe.Add(a, uint32(u+4)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+24)))
	m.T0[iu].(func(*base.Module, int32))(m, u)
	a = m.M
	goto c
b1:
	dU = bD + 1
	ib = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dU < ib {
		bD = dU
		dL = aK
		goto bE
	}
	goto bU
ae:
	dT = dN + -1
	if dT != 0 {
		bE = bE + 4
		dN = dT
		bF = aK
		goto bF
	}
	goto b1
ai:
	aK = bF + 1
	goto ae
bG:
	if n == 0 {
		goto aj
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+84)))
	if h7&33554432 == 0 {
		goto aj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
b2:
	h8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dS = d + 8
	bI = *(*int32)(unsafe.Add(a, uint32(dS)))
	if h8 <= bI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = bI + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(h9+bI<<2))) = n
	bJ = 0
ak:
	if bJ != 0 {
		goto c
	}
	goto ai
bH:
	if n == 0 {
		goto al
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+84)))
	if h2&33554432 == 0 {
		goto al
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dP {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dP + 1
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dQ = d + 8
	bG = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if h3 <= bG {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bG + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(h4+bG<<2))) = n
	bH = 0
am:
	if bH != 0 {
		goto c
	}
	goto ai
al:
	Fn4146(m, 16961758, 569)
	a = m.M
	bH = -1
	goto am
b5:
	h5 = Fn1565(m, d, n)
	a = m.M
	bH = h5
	goto am
aj:
	Fn4146(m, 16961758, 569)
	a = m.M
	bJ = -1
	goto ak
b3:
	ia = Fn1565(m, d, n)
	a = m.M
	bJ = ia
	goto ak
bV:
	dX = 0
	ie = Fn3049(m, dV, dW, 1, dX, dX)
	a = m.M
	s = ie
	goto bW
bX:
	ig = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig+87))))
	if ih&2 == 0 {
		goto b6
	}
	ii = *(*int32)(unsafe.Add(a, uint32(t+12)))
	dY = ii
b7:
	ij = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ik = Fn3162(m, s, dY, ij)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d0
	if d0 != 0 {
		goto an
	}
	Fn2143(m, t)
	a = m.M
an:
	u = ik
	goto bY
b6:
	dY = t + 16
	goto b7
bR:
	C = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if i <= C {
		goto ao
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bM = (i - C) & 3
	if bM == 0 {
		bP = C
		goto b8
	}
	bN = ey
	bO = C<<2 + bw + 16
	ez = bM
b9:
	iF = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = iF
	eA = 4
	eB = ez + -1
	if eB != 0 {
		bN = bN + eA
		bO = bO + eA
		ez = eB
		goto b9
	}
	bP = C + bM
b8:
	if 4294967292 < uint32(C-i) {
		goto ao
	}
	eC = 2
	eD = bP << (uint(eC) % 32)
	H = eD + bw + 28
	I = ey + (eD - C<<(uint(eC)%32))
	eE = i - bP
ca:
	iG = *(*int32)(unsafe.Add(a, uint32(H+-12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	*(*int32)(unsafe.Add(a, uint32(I+4))) = iH
	eF = -4
	iI = *(*int32)(unsafe.Add(a, uint32(H+eF)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = iJ
	eG = 16
	eH = eE + eF
	if eH != 0 {
		H = H + eG
		I = I + eG
		eE = eH
		goto ca
	}
ao:
	iK = m.G0
	J = iK - 16
	m.G0 = J
	bQ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if 749 < bQ {
		g = 0
		goto d
	}
	eI = Fn3113(m, l, J+12)
	a = m.M
	if eI != 0 {
		goto cb
	}
	g = 0
d:
	m.G0 = J + 16
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= eX {
		goto ap
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto ap
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if eZ == 0 {
		goto cc
	}
	iO = *(*int32)(unsafe.Add(a, _consts[11]))
	iP = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, p, 1, iO)
	a = m.M
cc:
	iQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+24)))
	m.T0[iR].(func(*base.Module, int32))(m, p)
	a = m.M
ap:
	if g == 0 {
		goto p
	}
	iS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	e0 = 0
	iT = *(*int32)(unsafe.Add(a, _consts[9]))
	e1 = b + 128
	iU = m.G0
	bW = iU - 16
	m.G0 = bW
	e2 = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e0
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = e1
	if aP == e0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e4
	if e4 != 0 {
		goto v
	}
	Fn2143(m, aP)
	a = m.M
v:
	af = Fn3063(m, 16997633, e1)
	a = m.M
	if af == 0 {
		goto w
	}
	Fn4106(m, l0, iT, af)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto w
	}
	Fn2143(m, af)
	a = m.M
w:
	m.G0 = bW + 16
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e7 {
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 != 0 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[10]))
	if e9 == 0 {
		goto cd
	}
	iV = *(*int32)(unsafe.Add(a, _consts[11]))
	iW = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, iV)
	a = m.M
cd:
	iX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX+24)))
	m.T0[iY].(func(*base.Module, int32))(m, g)
	a = m.M
	goto b
bQ:
	ei = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[14])))
	if aN == ei {
		goto ce
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[14]))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[15]))) = iA + -1
	Fn2196(m, aN)
	a = m.M
	o = aN
cf:
	if ac != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
ch:
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+3836)))
	eq = ep + 4
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bL = o + -8
	*(*int32)(unsafe.Add(a, uint32(er))) = bL
	es = o + -4
	iC = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = er | iC&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ac
	et = eo + 3824
	iD = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = iD + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ep
	*(*int32)(unsafe.Add(a, uint32(eq))) = bL
	p = o
	goto ag
aq:
	p = en
	goto ag
ce:
	ej = Fn4219(m, 20188816)
	a = m.M
	if ej == 0 {
		en = ei
		goto aq
	}
	o = ej
	goto cf
cg:
	ek = Fn2362(m, ac, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = ek
	if ek != 0 {
		goto ch
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < el {
		goto ar
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = em
	if em != 0 {
		goto ar
	}
	Fn2143(m, o)
	a = m.M
ar:
	iB = Fn4136(m)
	a = m.M
	en = iB
	goto aq
cb:
	ad = Fn2361(m, 160)
	a = m.M
	if ad == 0 {
		goto ci
	}
	eJ = 0
	if !(eJ < bQ) {
		Fn2364(m, ad)
		a = m.M
		g = eJ
		goto d
	}
	eK = 0
	bR = eK
	ae = eK
	eL = bQ
	K = 2147483647
cj:
	iM = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bS = *(*int32)(unsafe.Add(a, uint32(iM+bR)))
	iN = Fn3165(m, l, bS)
	a = m.M
	if iN != 0 {
		v = ae
		bV = K
		goto as
	}
	eM = Fn3113(m, bS, J+8)
	a = m.M
	if eM == 0 {
		goto ck
	}
	eN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eP = 6
	eQ = base.I32_div_s((eO+eN)<<1+eP, eP)
	eR = K + -1
	if eQ < eR {
		goto cl
	}
	bT = eR
cm:
	bU = Fn5260(m, eI, eN, eM, eO, bT, ad)
	a = m.M
	if bT < bU {
		v = ae
		bV = K
		goto as
	}
	eS = base.B2i32(ae == 0) | base.B2i32(bU < K)
	if eS != 0 {
		goto cn
	}
	eT = K
co:
	if eS != 0 {
		goto cp
	}
	eU = ae
cq:
	v = eU
	bV = eT
as:
	eV = eL + -1
	if eV != 0 {
		bR = bR + 4
		ae = v
		eL = eV
		K = bV
		goto cj
	}
	Fn2364(m, ad)
	a = m.M
	if v != 0 {
		goto cr
	}
	g = 0
	goto d
ci:
	iL = Fn4136(m)
	a = m.M
	g = iL
	goto d
ck:
	Fn2364(m, ad)
	a = m.M
	g = 0
	goto d
cl:
	bT = eQ
	goto cm
cn:
	eT = bU
	goto co
cp:
	eU = bS
	goto cq
cr:
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		g = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
	g = v
	goto d
bN:
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fa + 1
cs:
	fb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fb {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fb + 1
ct:
	i2 = Fn1791(m, at, l, bX)
	a = m.M
	bZ = i2
	goto af
bP:
	Fn4146(m, 16961811, 2799)
	a = m.M
	bZ = -1
	goto af
by:
	jb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+24)))
	m.T0[jc].(func(*base.Module, int32))(m, d)
	a = m.M
	goto b
X:
	if h <= l4 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if b7 != 0 {
		goto cu
	}
	w = 0
cv:
	R = h - w
	if R <= l4 {
		goto cw
	}
	gk = h - (w + l4)
	gl = gk & 3
	if 4294967292 < uint32(w-h+l4) {
		gs = 0
		gt = l4
		goto cx
	}
	gm = 0
	gn = l4
	gp = gk & -4
	S = c + l4<<2
cy:
	jM = *(*int32)(unsafe.Add(a, uint32(S+40)))
	aX = 1
	jN = *(*int32)(unsafe.Add(a, uint32(S+44)))
	jO = *(*int32)(unsafe.Add(a, uint32(S+48)))
	jP = *(*int32)(unsafe.Add(a, uint32(S+52)))
	b8 = gm + base.B2i32(jM == aX) + base.B2i32(jN == aX) + base.B2i32(jO == aX) + base.B2i32(jP == aX)
	gq = gn + 4
	gr = gp + -4
	if gr != 0 {
		gm = b8
		gn = gq
		gp = gr
		S = S + 16
		goto cy
	}
	if gl == 0 {
		ca = b8
		goto cz
	}
	gs = b8
	gt = gq
cx:
	gu = gs
	gv = gl
	b9 = gt<<2 + c + 40
cA:
	jQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	gw = gu + base.B2i32(jQ == 1)
	gx = gv + -1
	if gx != 0 {
		gu = gw
		gv = gx
		b9 = b9 + 4
		goto cA
	}
	ca = gw
cz:
	if ca != 0 {
		goto cB
	}
cw:
	if w == 0 {
		goto x
	}
	jR = base.B2i32(R < k)
	if R < k {
		goto cC
	}
	aY = 0
cD:
	if w <= aY {
		goto x
	}
	if R < k {
		goto cE
	}
	gy = R
cF:
	cb = aY<<2 + b7 + 16
	gz = aY
	aZ = gy<<2 + c + 40
cG:
	jS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1 < uint32(jS) {
		goto cH
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gA < 1073741824 {
		goto cI
	}
	gB = a0 | 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gB
cH:
	gC = 4
	gD = gz + 1
	if gD < w {
		cb = cb + gC
		gz = gD
		aZ = aZ + gC
		goto cG
	}
x:
	jT = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if jT < 1 {
		a9 = c
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if i <= cc {
		a9 = c
		goto h
	}
	gE = i - cc
	a1 = cc<<2 + 40
	a2 = 0
cK:
	gF = c + a1
	jU = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1 < uint32(jU) {
		am = a2
		goto at
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if a3 == 0 {
		goto cL
	}
	jV = *(*int32)(unsafe.Add(a, uint32(e+72)))
	ak = *(*int32)(unsafe.Add(a, uint32(jV+a1+-24)))
	cd = b + 156
	jW = m.G0
	D = jW - 16
	m.G0 = D
	ce = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if ce == 20194384 {
		goto y
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ce+84)))
	if jX&536870912 != 0 {
		goto y
	}
	jY = Fn2626(m, ce, 20194384)
	a = m.M
	if jY != 0 {
		goto y
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	cf = -1
au:
	m.G0 = D + 16
	if cf <= -1 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cg != 0 {
		goto cM
	}
cL:
	am = a2 + 1
at:
	gT = gE + -1
	if gT != 0 {
		gE = gT
		a1 = a1 + 4
		a2 = am
		goto cK
	}
	if am == 0 {
		a9 = c
		goto h
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	Fn3760(m, l0, e, am, -1, z, j6)
	a = m.M
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if h == 1 {
		goto cN
	}
	fT = 16860558
cO:
	fU = 48
	fV = b + fU
	js = m.G0
	O = js - fU
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fV
	fW = O + 12
	Fn2993(m, fW)
	a = m.M
	jt = Fn3064(m, fW, 16944033, fV)
	a = m.M
	if -1 < jt {
		goto cP
	}
	Fn2997(m, O+12)
	a = m.M
	fX = 0
cQ:
	m.G0 = O + 48
	fY = fT
	j = fX
	goto bm
bk:
	jr = Fn3010(m, N+12)
	a = m.M
	fS = jr
	goto bl
cN:
	fT = 17064835
	goto cO
cP:
	ju = Fn3010(m, O+12)
	a = m.M
	fX = ju
	goto cQ
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	if l4 == 1 {
		goto cR
	}
	f7 = 16917536
cS:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f7
	*(*int32)(unsafe.Add(a, uint32(b))) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f8 = 0
	jB = *(*int32)(unsafe.Add(a, _consts[9]))
	jC = m.G0
	b6 = jC - 16
	m.G0 = b6
	f9 = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = f8
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b
	if aV == f8 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb
	if gb != 0 {
		goto z
	}
	Fn2143(m, aV)
	a = m.M
z:
	aj = Fn3063(m, 16890805, b)
	a = m.M
	if aj == 0 {
		goto A
	}
	Fn4106(m, l0, jB, aj)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto A
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto A
	}
	Fn2143(m, aj)
	a = m.M
A:
	m.G0 = b6 + 16
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto av
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto av
	}
	gg = *(*int32)(unsafe.Add(a, _consts[10]))
	if gg == 0 {
		goto cT
	}
	jD = *(*int32)(unsafe.Add(a, _consts[11]))
	jE = m.T0[gg].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, jD)
	a = m.M
cT:
	jF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF+24)))
	m.T0[jG].(func(*base.Module, int32))(m, j)
	a = m.M
av:
	gh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gh {
		goto a
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gi
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, _consts[10]))
	if gj == 0 {
		goto cU
	}
	jH = *(*int32)(unsafe.Add(a, _consts[11]))
	jI = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, Q, 1, jH)
	a = m.M
cU:
	aW = Q
	goto ab
bn:
	jA = *(*int32)(unsafe.Add(a, _consts[17]))
	Q = jA
	f6 = 16848317
	goto aa
bo:
	fZ = 17064835
	goto bp
bq:
	f0 = 17064835
	goto br
bs:
	jx = Fn3010(m, P+12)
	a = m.M
	b5 = jx
	goto bt
cR:
	f7 = f6
	goto cS
cB:
	j7 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	Fn3760(m, l0, e, ca, w, z, j7)
	a = m.M
	goto a
cu:
	jL = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	w = jL
	goto cv
cC:
	aY = k - R
	goto cD
cE:
	gy = k
	goto cF
cI:
	*(*int32)(unsafe.Add(a, uint32(a0))) = gA + 1
	gB = a0
	goto cJ
cM:
	j5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = base.B2i32(1073741823 < j5) | cg
	am = a2
	goto at
y:
	jZ = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if jZ != 20226624 {
		goto cV
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if gG != -1 {
		gP = gG
		goto aw
	}
cV:
	gH = Fn2164(m, ak)
	a = m.M
	if gH != -1 {
		gP = gH
		goto aw
	}
	T = Fn4124(m)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	gI = *(*int32)(unsafe.Add(a, _consts[9]))
	if j0 == gI {
		goto cW
	}
	Fn4104(m, T)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	cf = -1
	goto au
aw:
	j4 = Fn1780(m, a3, ak, gP, D+12)
	a = m.M
	if j4 != -3 {
		goto cX
	}
	a4 = 0
	a5 = -1
C:
	*(*int32)(unsafe.Add(a, uint32(cd))) = a4
	cf = a5
	goto au
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if gJ != 20194384 {
		goto cY
	}
	gL = 17038132
	gM = gI
cZ:
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	j3 = Fn4102(m, gM, gL, D)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gN {
		goto B
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gO
	if gO != 0 {
		goto B
	}
	Fn2143(m, T)
	a = m.M
	goto B
cY:
	j1 = Fn2626(m, gJ, 20194384)
	a = m.M
	if j1 != 0 {
		goto c0
	}
	gK = 17038173
c1:
	j2 = *(*int32)(unsafe.Add(a, _consts[9]))
	gL = gK
	gM = j2
	goto cZ
c0:
	gK = 17038132
	goto c1
cX:
	al = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if al == 0 {
		gQ = 0
		a4 = gQ
		a5 = gQ
		goto C
	}
	gR = 1
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		a4 = al
		a5 = gR
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gS + 1
	a4 = al
	a5 = gR
	goto C
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = c
	goto J
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dp, hj, b, dq, R, s, dr, f, ai, bT, h, ds, dt, t, du, dv int32
	var dw, dx, dy, dz, dA, dB, hk, dC, S, bU, dD, dE, dF, hl, dG, hm int32
	var aj, dH, bV, dI, hn, ak, ho, dJ, al, dK, am, an, hp, ao, dL, hq int32
	var k, ap, bW, aq, dM, dN, ar, as, dO, bX, dP, bY, at, bZ, b0, b1 int32
	var dQ, au, b2, av, hr, dR, aw, ax, dS, hs, dT, u, ht, hu, dU, hv int32
	var T, b3, dV, dW, dX, hw, dY, hx, ay, dZ, b4, d0, hy, az, hz, d1 int32
	var aA, d2, aB, aC, hA, aD, d3, hB, l, aE, d4, d5, aF, aG, d6, b5 int32
	var d7, b6, aH, b7, b8, b9, d8, aI, ca, aJ, hC, d9, aK, aL, ea, hD int32
	var eb, v, hE, cb, ec, ed, ee, hF, ef, eg, hG, eh, cc, hH, hI, w int32
	var hJ, cd, e, ei, ej, G, ce, aM, ek, cf, cg, ch, el, ci, em, en int32
	var cj, hK, hL, ck, U, eo, cl, hM, x, cm, hN, hO, hP, ep, eq, H int32
	var hQ, er, es, hR, et, hS, eu, ev, hT, ew, ex, ey, hU, V, ez, eA int32
	var eB, aN, aO, cn, eC, hV, aP, hW, hX, hY, co, cp, eD, eE, eF, hZ int32
	var eG, h0, eH, h1, h2, aQ, h3, h4, h5, cq, eI, h6, eJ, h7, eK, h8 int32
	var h9, i, ia, y, ib, ic, j, eL, z, I, id, J, eM, ie, ig, ih int32
	var eN, cr, cs, eO, ct, ii, eP, eQ, K, eR, cu, cv, n, eS, ij, ik int32
	var eT, il, W, cw, eU, eV, eW, im, eX, in, aR, eY, cx, eZ, io, aS int32
	var ip, e0, aT, e1, aU, aV, iq, aW, e2, ir, o, aX, e3, e4, aY, aZ int32
	var e5, cy, a0, cz, e6, cA, cB, cC, e7, a1, cD, a2, is, e8, a3, a4 int32
	var e9, it, fa, X, cE, fb, iu, fc, iv, fd, cF, iw, Y, cG, fe, ff int32
	var fg, ix, fh, iy, a5, fi, cH, fj, iz, a6, iA, fk, a7, fl, a8, a9 int32
	var iB, ba, fm, iC, p, bb, fn, fo, bc, bd, fp, cI, fq, be, cJ, fr int32
	var cK, cL, cM, fs, bf, cN, bg, iD, ft, bh, bi, fu, iE, L, fv, iF int32
	var fw, iG, iH, iI, bj, iJ, iK, iL, fx, fy, fz, Z, cO, bk, fA, fB int32
	var bl, fC, fD, bm, cP, iM, iN, cQ, bn, fE, fF, aa, bo, bp, fG, N int32
	var fH, cR, fI, fJ, iO, iP, cS, fK, fL, iQ, iR, cT, fM, fN, cU, fO int32
	var fP, iS, iT, fQ, fR, fS, fT, bq, br, fU, A, fV, fW, bs, fX, cV int32
	var fY, bt, fZ, f0, f1, f2, f3, f4, B, ab, f5, iU, cW, cX, f6, f7 int32
	var bu, iV, f8, iW, f9, bv, iX, ga, gb, q, gc, gd, ge, gf, cY, gg int32
	var cZ, c0, gh, iY, iZ, gi, C, c1, i0, i1, c2, c3, gj, gk, O, c4 int32
	var gl, gm, bw, i2, bx, i3, i4, i5, i6, i7, gn, i8, gp, ac, c5, gq int32
	var gr, gs, i9, gt, ja, by, gu, c6, gv, jb, bz, jc, gw, bA, gx, bB int32
	var bC, jd, bD, gy, je, c7, P, g, jf, jg, gz, gA, jh, gB, ji, r int32
	var jj, jk, jl, jm, ad, jn, bE, jo, gC, D, jp, ae, c8, gD, gE, gF int32
	var jq, gG, jr, bF, gH, c9, gI, js, bG, jt, gJ, bH, gK, bI, bJ, ju int32
	var bK, gL, jv, da, bL, Q, gM, jw, jx, jy, jz, jA, db, gN, jB, jC int32
	var jD, jE, gO, af, dc, gP, gQ, gR, jF, gS, jG, bM, gT, dd, gU, jH int32
	var bN, jI, gV, bO, gW, bP, bQ, jJ, bR, gX, jK, de, gY, E, df, gZ int32
	var jL, jM, g0, jN, dg, jO, g1, jP, jQ, jR, jS, g2, jT, g3, g4, jU int32
	var jV, ag, dh, di, dj, g5, ah, jW, jX, g6, jY, g7, dk, g8, jZ, F int32
	var dl, j0, j1, g9, j2, ha, hb, hc, j3, j4, j5, dm, hd, bS, j6, j7 int32
	var j8, he, j9, hf, ka, dn, do, hg, c, d int32
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, hh, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV int64
	var kW, hi, kX, kY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hm, ho, hp, hx, hz, hA, hT, in, ip, iq, iy, iA, iB, iK, iN, ja
	_, _, _, _, _, _, _, _, _ = jc, jd, jg, jr, jt, ju, jG, jI, jJ
	dp = 0
	hj = m.G0
	b = hj - 32
	m.G0 = b
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dq == dp {
		ef = dp
		goto B
	}
	R = dq
V:
	s = R + 20
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if dr < 1 {
		goto C
	}
	f = R + 12
	ai = R + 24
	bT = dr
	h = 0
W:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	dt = h << 5
	t = ds + dt
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	if du&-2 != 258 {
		cb = bT
		ec = h
		goto D
	}
	if du == 258 {
		goto X
	}
	dv = 102
Y:
	*(*int32)(unsafe.Add(a, uint32(t))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(t+20)))
	dx = 16
	dy = *(*int32)(unsafe.Add(a, uint32(t+dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(t+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(t+8)))
	dB = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	hk = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hk
	dC = b + dx
	S = bT + 1
	bU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if bU != 0 {
		goto Z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if S < dD {
		goto aa
	}
	dE = S
ab:
	dF = dE + dD
	hl = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dG = Fn2362(m, dF, hl)
	a = m.M
	if dG != 0 {
		am = dG
		an = dF
		goto f
	}
	hm = Fn4136(m)
	a = m.M
	ao = -1
m:
	if ao != -1 {
		goto ac
	}
	c = b
	d = -1
a:
	m.G0 = c + 32
	return d
B:
	eg = Fn4181(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = eg
	if 0 <= eg {
		goto ad
	}
	c = b
	d = -1
	goto a
ae:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = hF
	goto B
C:
	ee = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if ee != 0 {
		R = ee
		goto V
	}
	goto ae
D:
	ed = ec + 1
	if ed < cb {
		bT = cb
		h = ed
		goto W
	}
	goto C
X:
	dv = 99
	goto Y
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	hq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hq
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = k + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	bW = -1
	if ap == 0 {
		c = b
		d = bW
		goto a
	}
	aq = h + 1
	if k <= h {
		dT = dL
		goto af
	}
	if (k-h)&1 != 0 {
		goto ag
	}
	dO = ap
	bX = k
ah:
	if k == aq {
		goto ai
	}
	bY = dO
	bZ = bX << 5
	b1 = bX
	dP = bY
	at = bZ
	b0 = b1
aj:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	au = dQ + at
	b2 = -64
	av = dQ + dP<<5 + b2
	kf = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = ki
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = hr + at
	aw = dR + -32
	ax = dR + b2
	kj = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = km
	dS = b0 + -2
	if h < dS {
		bY = b0 + -1
		bZ = at + b2
		b1 = dS
		dP = bY
		at = bZ
		b0 = b1
		goto aj
	}
ai:
	hs = *(*int32)(unsafe.Add(a, uint32(f)))
	dT = hs
af:
	u = dT + dt
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = dy
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967353
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hu
	dU = b + 16
	hv = *(*int32)(unsafe.Add(a, uint32(s)))
	T = hv + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if b3 != 0 {
		goto ak
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if T < dV {
		goto al
	}
	dW = T
am:
	dX = dW + dV
	hw = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dY = Fn2362(m, dX, hw)
	a = m.M
	if dY != 0 {
		aB = dY
		aC = dX
		goto g
	}
	hx = Fn4136(m)
	a = m.M
	aD = -1
n:
	if aD == -1 {
		c = b
		d = bW
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	hB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hB
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = l + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE == 0 {
		c = b
		d = bW
		goto a
	}
	if l <= aq {
		eb = d3
		goto an
	}
	if (h-l)&1 == 0 {
		goto ao
	}
	d6 = aE
	b5 = l
ap:
	if l+-2 == h {
		goto aq
	}
	b6 = d6
	b7 = b5 << 5
	b9 = b5
	d7 = b6
	aH = b7
	b8 = b9
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = d8 + aH
	ca = -64
	aJ = d8 + d7<<5 + ca
	kr = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = ku
	hC = *(*int32)(unsafe.Add(a, uint32(f)))
	d9 = hC + aH
	aK = d9 + -32
	aL = d9 + ca
	kv = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = ky
	ea = b8 + -2
	if aq < ea {
		b6 = b8 + -1
		b7 = aH + ca
		b9 = ea
		d7 = b6
		aH = b7
		b8 = b9
		goto ar
	}
aq:
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = hD
an:
	v = eb + aq<<5
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dy
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(v))) = 37
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = hE
	ec = h + 2
	goto D
as:
	hp = Fn4136(m)
	a = m.M
	ao = -1
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(dC))) = am
	*(*int32)(unsafe.Add(a, uint32(b+20))) = an
	ao = 0
	goto m
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if S < aj {
		am = bU
		an = aj
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bV = dH * aj
	dI = aj << 1
	if S < dI {
		ak = dI
		goto at
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ak = hn + S
at:
	if -1 < bV {
		goto au
	}
	ho = Fn4136(m)
	a = m.M
	ao = -1
	goto m
aa:
	dE = 0
	goto ab
au:
	dJ = ak * dH
	al = Fn2363(m, bU, dJ)
	a = m.M
	if al == 0 {
		goto as
	}
	dK = dJ - bV
	if dK == 0 {
		am = al
		an = ak
		goto f
	}
	base.MemoryFill(m, al+bV, int32(0), dK)
	am = al
	an = ak
	goto f
ag:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	dN = 5
	ar = dM + k<<(uint(dN)%32)
	as = dM + ap<<(uint(dN)%32) + -64
	kb = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = ke
	dO = k
	bX = k + -1
	goto ah
av:
	hA = Fn4136(m)
	a = m.M
	aD = -1
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(dU))) = aB
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aC
	aD = 0
	goto n
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if T < ay {
		aB = b3
		aC = ay
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	b4 = dZ * ay
	d0 = ay << 1
	if T < d0 {
		az = d0
		goto aw
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	az = hy + T
aw:
	if -1 < b4 {
		goto ax
	}
	hz = Fn4136(m)
	a = m.M
	aD = -1
	goto n
al:
	dW = 0
	goto am
ax:
	d1 = az * dZ
	aA = Fn2363(m, b3, d1)
	a = m.M
	if aA == 0 {
		goto av
	}
	d2 = d1 - b4
	if d2 == 0 {
		aB = aA
		aC = az
		goto g
	}
	base.MemoryFill(m, aA+b4, int32(0), d2)
	aB = aA
	aC = az
	goto g
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	d5 = 5
	aF = d4 + l<<(uint(d5)%32)
	aG = d4 + aE<<(uint(d5)%32) + -64
	kn = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = kq
	d6 = l
	b5 = l + -1
	goto ap
ad:
	hG = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	eh = 8
	cc = *(*int32)(unsafe.Add(a, uint32(hG+eh)))
	hH = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+eh)))
	w = cc + hI
	if 536870911 < uint32(w) {
		goto E
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	cd = *(*int32)(unsafe.Add(a, uint32(hJ+8)))
	e = Fn2361(m, w<<2)
	a = m.M
	if e == 0 {
		goto E
	}
	if w == 0 {
		goto F
	}
	ei = 3
	ej = w & ei
	if uint32(w+-1) < uint32(ei) {
		cg = 0
		goto ay
	}
	G = e
	ce = 0
az:
	aM = cd + ce
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(G+12))) = aM + 3
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aM + 2
	ek = 4
	*(*int32)(unsafe.Add(a, uint32(G+ek))) = aM + 1
	cf = ce + ek
	if w&536870908 != cf {
		G = G + 16
		ce = cf
		goto az
	}
	if ej == 0 {
		goto F
	}
	cg = cf
ay:
	ch = cg + cd
	el = ej
	ci = e + cg<<2
aA:
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	em = el + -1
	if em != 0 {
		ch = ch + 1
		el = em
		ci = ci + 4
		goto aA
	}
F:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	cj = l1 + 20
	hK = *(*int32)(unsafe.Add(a, uint32(cj)))
	hL = Fn1784(m, hK, b+8, b+16, b+12, en)
	a = m.M
	if hL == 0 {
		goto aB
	}
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eo = 4
	cl = b + eo
	hM = m.G0
	x = hM - 16
	m.G0 = x
	cm = *(*int32)(unsafe.Add(a, uint32(ck+eo)))
	if cm == 20194384 {
		goto o
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cm+84)))
	if hN&536870912 != 0 {
		goto o
	}
	hO = Fn2626(m, cm, 20194384)
	a = m.M
	if hO != 0 {
		goto o
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cn = -1
G:
	m.G0 = x + 16
	if cn < 0 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eC == 0 {
		goto aD
	}
	hV = m.G0
	aP = hV - 16
	m.G0 = aP
	hW = Fn1652(m, eC, aP+12)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if hX == 0 {
		co = hW
		goto aE
	}
	hY = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4115(m, hY, 16791302)
	a = m.M
	co = -1
aE:
	m.G0 = aP + 16
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eE
	if eE != 0 {
		goto H
	}
	Fn2143(m, cp)
	a = m.M
H:
	if co != -1 {
		goto aF
	}
	eF = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[5]))
	eG = *(*int32)(unsafe.Add(a, uint32(hZ+88)))
	if eG == eF {
		eH = eF
		goto aG
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(eG+4)))
	eH = h0
aG:
	if eH != 0 {
		goto b
	}
aF:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h2 = m.G0
	aQ = h2 - 16
	m.G0 = aQ
	h3 = Fn1652(m, h1, aQ+12)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if h4 == 0 {
		cq = h3
		goto aH
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4115(m, h5, 16791302)
	a = m.M
	cq = -1
aH:
	m.G0 = aQ + 16
	if cq != -1 {
		goto aI
	}
	eI = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[5]))
	eJ = *(*int32)(unsafe.Add(a, uint32(h6+88)))
	if eJ == eI {
		eK = eI
		goto aJ
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(eJ+4)))
	eK = h7
aJ:
	if eK != 0 {
		goto b
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(e+cq<<2))) = co
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	h9 = Fn1784(m, h8, b+8, b+16, b+12, 0)
	a = m.M
	if h9 != 0 {
		goto aC
	}
aB:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	ia = *(*int32)(unsafe.Add(a, uint32(cj)))
	y = *(*int32)(unsafe.Add(a, uint32(ia+8)))
	if y == 0 {
		goto aK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+8)))
	j = Fn2358(m, ic+y, 4)
	a = m.M
	if j == 0 {
		goto aL
	}
	if y < 1 {
		goto aM
	}
	eL = y & 3
	if uint32(y) < 4 {
		cr = 0
		goto aN
	}
	z = 2
	I = e
aO:
	id = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 2
	*(*int32)(unsafe.Add(a, uint32(j+id<<(uint(J)%32)))) = z + -1
	eM = 4
	ie = *(*int32)(unsafe.Add(a, uint32(I+eM)))
	*(*int32)(unsafe.Add(a, uint32(j+ie<<(uint(J)%32)))) = z
	ig = *(*int32)(unsafe.Add(a, uint32(I+8)))
	*(*int32)(unsafe.Add(a, uint32(j+ig<<(uint(J)%32)))) = z + 1
	ih = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(j+ih<<(uint(J)%32)))) = z + J
	eN = z + eM
	if 0-y&2147483644+eN != J {
		z = eN
		I = I + 16
		goto aO
	}
	if eL == 0 {
		goto aP
	}
	cr = z + 2
aN:
	cs = cr + 1
	eO = eL
	ct = e + cr<<2
aQ:
	ii = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(j+ii<<2))) = cs
	eP = eO + -1
	if eP != 0 {
		cs = cs + 1
		eO = eP
		ct = ct + 4
		goto aQ
	}
aP:
	eQ = 0
	K = i + 12
	eR = i + 24
	cu = i + 20
	cv = eQ
	n = eQ
aR:
	eS = *(*int32)(unsafe.Add(a, uint32(j+cv<<2)))
	if eS == 0 {
		cE = n
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	ij = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ik
	eT = b + 16
	il = *(*int32)(unsafe.Add(a, uint32(cu)))
	W = il + 1
	cw = *(*int32)(unsafe.Add(a, uint32(eT)))
	if cw != 0 {
		goto aT
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if W < eU {
		goto aU
	}
	eV = W
aV:
	eW = eV + eU
	im = *(*int32)(unsafe.Add(a, uint32(b+24)))
	eX = Fn2362(m, eW, im)
	a = m.M
	if eX != 0 {
		aU = eX
		aV = eW
		goto h
	}
	in = Fn4136(m)
	a = m.M
	aW = -1
p:
	if aW == -1 {
		goto I
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	ir = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(eR))) = ir
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	aX = o + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = aX
	if aX == 0 {
		goto I
	}
	if o <= n {
		fa = e2
		goto aW
	}
	if (o-n)&1 != 0 {
		goto aX
	}
	e5 = aX
	cy = o
aY:
	if o == n+1 {
		goto aZ
	}
	cz = cy << 5
	cA = e5
	cC = cy
	a0 = cz
	e6 = cA
	cB = cC
a0:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a1 = e7 + a0
	cD = -64
	a2 = e7 + e6<<5 + cD
	kD = *(*int64)(unsafe.Add(a, uint32(a2)+24))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = kG
	is = *(*int32)(unsafe.Add(a, uint32(K)))
	e8 = is + a0
	a3 = e8 + -32
	a4 = e8 + cD
	kH = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = kK
	e9 = cB + -2
	if n < e9 {
		cz = a0 + cD
		cA = cB + -1
		cC = e9
		a0 = cz
		e6 = cA
		cB = cC
		goto a0
	}
aZ:
	it = *(*int32)(unsafe.Add(a, uint32(K)))
	fa = it
aW:
	X = fa + n<<5
	hh = -1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = 96
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = hh
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = 0
	cE = n + 1
aS:
	if cE < y {
		cv = cv + 1
		n = cE
		goto aR
	}
aM:
	Fn2360(m, j)
	a = m.M
aK:
	if cc == 0 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	fb = i + 12
	iu = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iu
	fc = i + 24
	iv = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv
	fd = b + 16
	cF = i + 20
	iw = *(*int32)(unsafe.Add(a, uint32(cF)))
	Y = iw + 1
	cG = *(*int32)(unsafe.Add(a, uint32(fd)))
	if cG != 0 {
		goto a2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if Y < fe {
		goto a3
	}
	ff = Y
a4:
	fg = ff + fe
	ix = *(*int32)(unsafe.Add(a, uint32(b+24)))
	fh = Fn2362(m, fg, ix)
	a = m.M
	if fh != 0 {
		a8 = fh
		a9 = fg
		goto i
	}
	iy = Fn4136(m)
	a = m.M
	ba = -1
q:
	if ba == -1 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fm
	iC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(fc))) = iC
	p = *(*int32)(unsafe.Add(a, uint32(cF)))
	bb = p + 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = bb
	if bb == 0 {
		goto b
	}
	if p < 1 {
		L = fm
		goto a5
	}
	if p&1 != 0 {
		goto a6
	}
	fp = bb
	cI = p
a7:
	if p == 1 {
		goto a8
	}
	fq = i + 12
	cJ = cI << 5
	cK = fp
	cM = cI + -1
	be = cJ
	fr = cK
	cL = cM
a9:
	fs = *(*int32)(unsafe.Add(a, uint32(fq)))
	bf = fs + be
	cN = -64
	bg = fs + fr<<5 + cN
	kP = *(*int64)(unsafe.Add(a, uint32(bg)+24))
	*(*int64)(unsafe.Add(a, uint32(bf)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = kS
	iD = *(*int32)(unsafe.Add(a, uint32(fq)))
	ft = iD + be
	bh = ft + -32
	bi = ft + cN
	kT = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(bi)+24))
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = kW
	fu = cL + -2
	if fu != -1 {
		cJ = be + cN
		cK = cL
		cM = fu
		be = cJ
		fr = cK
		cL = cM
		goto a9
	}
a8:
	iE = *(*int32)(unsafe.Add(a, uint32(i+12)))
	L = iE
a5:
	hi = -1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = hi
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(L))) = 58
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = hi
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = 0
a1:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	iF = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	fw = 8
	iG = *(*int32)(unsafe.Add(a, uint32(iF+fw)))
	iH = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH+fw)))
	bj = iG + iI
	if 1 <= bj {
		goto ba
	}
	aa = 0
r:
	if fv == 0 {
		goto bb
	}
	bo = fv
bc:
	bp = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	if bp < 1 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if bp == 1 {
		fM = 0
		goto bd
	}
	N = fG
	fH = 0
be:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	fI = cR + -82
	if 28 < uint32(fI) {
		goto bf
	}
	if int32(1)<<(uint(fI)%32)&268451969 != 0 {
		goto J
	}
bf:
	if cR == 261 {
		goto J
	}
	if cR != 60 {
		goto bg
	}
J:
	fJ = N + 4
	iO = *(*int32)(unsafe.Add(a, uint32(fJ)))
	iP = *(*int32)(unsafe.Add(a, uint32(e+iO<<2)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = iP
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(N+32)))
	fK = cS + -82
	if 28 < uint32(fK) {
		goto bh
	}
	if int32(1)<<(uint(fK)%32)&268451969 != 0 {
		goto K
	}
bh:
	if cS == 261 {
		goto K
	}
	if cS != 60 {
		goto bi
	}
K:
	fL = N + 36
	iQ = *(*int32)(unsafe.Add(a, uint32(fL)))
	iR = *(*int32)(unsafe.Add(a, uint32(e+iQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = iR
bi:
	cT = fH + 2
	if bp&2147483646 != cT {
		N = N + 64
		fH = cT
		goto be
	}
	if bp&1 == 0 {
		goto s
	}
	fM = cT
bd:
	fN = fG + fM<<5
	cU = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = cU + -82
	if 28 < uint32(fO) {
		goto bj
	}
	if int32(1)<<(uint(fO)%32)&268451969 != 0 {
		goto L
	}
bj:
	if cU == 261 {
		goto L
	}
	if cU != 60 {
		goto s
	}
L:
	fP = fN + 4
	iS = *(*int32)(unsafe.Add(a, uint32(fP)))
	iT = *(*int32)(unsafe.Add(a, uint32(e+iS<<2)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = iT
s:
	fQ = *(*int32)(unsafe.Add(a, uint32(bo+16)))
	if fQ != 0 {
		bo = fQ
		goto bc
	}
bb:
	Fn2364(m, e)
	a = m.M
	fR = -1
	if aa <= fR {
		do = b
		goto t
	}
	fS = w + cd - aa
	*(*int32)(unsafe.Add(a, uint32(l3))) = fS
	if fS < 0 {
		c = b
		d = fR
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fT == 0 {
		goto M
	}
	bq = fT
bk:
	br = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	if br < 1 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	if br == 1 {
		fY = 0
		goto bl
	}
	A = fU
	fV = 0
bm:
	fW = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(fW+-266) < 4294967293 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 25
u:
	bs = A + 32
	fX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(fX+-266) < 4294967293 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(bs))) = 25
v:
	cV = fV + 2
	if br&2147483646 != cV {
		A = A + 64
		fV = cV
		goto bm
	}
	if br&1 == 0 {
		goto c
	}
	fY = cV
bl:
	bt = fU + fY<<5
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(fZ+-266) < 4294967293 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(bt))) = 25
c:
	f0 = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	if f0 != 0 {
		bq = f0
		goto bk
	}
M:
	f1 = -1
	f2 = Fn4177(m, l0)
	a = m.M
	if f2 == f1 {
		cY = f1
		goto N
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f4 == f3 {
		ge = f3
		goto bq
	}
	B = 0
	ab = f4
br:
	f5 = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	if f5 < 1 {
		q = B
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	cW = iU + f5<<5
	cX = cW + -32
	if cX == 0 {
		q = B
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uint32(f6+-74) < 3 {
		goto O
	}
	switch f6 + -257 {
	case 0, 3:
		goto O
	default:
		q = B
	}
d:
	gc = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if gc != 0 {
		B = q
		ab = gc
		goto br
	}
	gd = -1
	if q == gd {
		cY = gd
		goto N
	}
	ge = q
bq:
	gf = 0
	if gf < ge+f2 {
		goto M
	}
	cY = gf
N:
	gg = cY
bs:
	if gg == -1 {
		c = b
		d = -1
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cZ != 0 {
		goto bt
	}
	g3 = 0
bu:
	g4 = -1
	jU = Fn4182(m, g3)
	a = m.M
	if jU == g4 {
		c = b
		d = g4
		goto a
	}
	jV = m.G0
	ag = jV - 16
	m.G0 = ag
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dh == 0 {
		goto P
	}
	di = 0
	dj = dh
bv:
	*(*int32)(unsafe.Add(a, uint32(dj+4))) = di
	g5 = *(*int32)(unsafe.Add(a, uint32(dj+16)))
	if g5 != 0 {
		di = di + 1
		dj = g5
		goto bv
	}
	ah = dh
bw:
	jW = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	jX = Fn4539(m, l4, jW)
	a = m.M
	if jX != -1 {
		goto bx
	}
	dn = -1
Q:
	m.G0 = ag + 16
	c = b
	d = dn
	goto a
t:
	hg = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hg
	c = do
	d = hg
	goto a
b:
	Fn2364(m, e)
	a = m.M
	do = b
	goto t
R:
	fE = e + cQ<<2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if fF == cQ+fx {
		goto by
	}
	aa = bn + 1
	goto r
bz:
	if bj&1 == 0 {
		aa = bm
		goto r
	}
	cQ = cP
	bn = bm
	goto R
E:
	iM = *(*int32)(unsafe.Add(a, _consts[5]))
	iN = Fn1131(m, iM)
	a = m.M
	do = b
	goto t
o:
	hP = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if hP != 20226624 {
		goto bA
	}
	ep = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if ep != -1 {
		ey = ep
		goto S
	}
bA:
	eq = Fn2164(m, U)
	a = m.M
	if eq != -1 {
		ey = eq
		goto S
	}
	H = Fn4124(m)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	er = *(*int32)(unsafe.Add(a, _consts[9]))
	if hQ == er {
		goto bB
	}
	Fn4104(m, H)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cn = -1
	goto G
S:
	hU = Fn1780(m, ck, U, ey, x+12)
	a = m.M
	if hU != -3 {
		goto bC
	}
	aN = 0
	aO = -1
x:
	*(*int32)(unsafe.Add(a, uint32(cl))) = aN
	cn = aO
	goto G
bB:
	es = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	if es != 20194384 {
		goto bD
	}
	eu = 17038132
	ev = er
bE:
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = H
	hT = Fn4102(m, ev, eu, x)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ew {
		goto w
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ex
	if ex != 0 {
		goto w
	}
	Fn2143(m, H)
	a = m.M
	goto w
bD:
	hR = Fn2626(m, es, 20194384)
	a = m.M
	if hR != 0 {
		goto bF
	}
	et = 17038173
bG:
	hS = *(*int32)(unsafe.Add(a, _consts[9]))
	eu = et
	ev = hS
	goto bE
bF:
	et = 17038132
	goto bG
bC:
	V = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if V == 0 {
		ez = 0
		aN = ez
		aO = ez
		goto x
	}
	eA = 1
	eB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eB {
		aN = V
		aO = eA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eB + 1
	aN = V
	aO = eA
	goto x
I:
	Fn2360(m, j)
	a = m.M
	goto b
ba:
	iL = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(iL+8)))
	fy = 0
	if bj == 1 {
		cQ = fy
		bn = fy
		goto R
	}
	fz = 0
	Z = e
	cO = fz
	bk = fz
bH:
	fA = fx + cO
	fB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fA != fB {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fB - bk
	bl = bk
bJ:
	fC = Z + 4
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if fA+1 == fD {
		goto bK
	}
	bm = bl + 1
bL:
	cP = cO + 2
	if bj&2147483646 == cP {
		goto bz
	}
	Z = Z + 8
	cO = cP
	bk = bm
	goto bH
aL:
	iJ = *(*int32)(unsafe.Add(a, _consts[5]))
	iK = Fn1131(m, iJ)
	a = m.M
	goto b
bM:
	iq = Fn4136(m)
	a = m.M
	aW = -1
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(eT))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aV
	aW = 0
	goto p
aT:
	aR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if W < aR {
		aU = cw
		aV = aR
		goto h
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cx = eY * aR
	eZ = aR << 1
	if W < eZ {
		aS = eZ
		goto bN
	}
	io = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aS = io + W
bN:
	if -1 < cx {
		goto bO
	}
	ip = Fn4136(m)
	a = m.M
	aW = -1
	goto p
aU:
	eV = 0
	goto aV
bO:
	e0 = aS * eY
	aT = Fn2363(m, cw, e0)
	a = m.M
	if aT == 0 {
		goto bM
	}
	e1 = e0 - cx
	if e1 == 0 {
		aU = aT
		aV = aS
		goto h
	}
	base.MemoryFill(m, aT+cx, int32(0), e1)
	aU = aT
	aV = aS
	goto h
aX:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	e4 = 5
	aY = e3 + o<<(uint(e4)%32)
	aZ = e3 + aX<<(uint(e4)%32) + -64
	kz = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = kC
	e5 = o
	cy = o + -1
	goto aY
bP:
	iB = Fn4136(m)
	a = m.M
	ba = -1
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(fd))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a9
	ba = 0
	goto q
a2:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if Y < a5 {
		a8 = cG
		a9 = a5
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cH = fi * a5
	fj = a5 << 1
	if Y < fj {
		a6 = fj
		goto bQ
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a6 = iz + Y
bQ:
	if -1 < cH {
		goto bR
	}
	iA = Fn4136(m)
	a = m.M
	ba = -1
	goto q
a3:
	ff = 0
	goto a4
bR:
	fk = a6 * fi
	a7 = Fn2363(m, cG, fk)
	a = m.M
	if a7 == 0 {
		goto bP
	}
	fl = fk - cH
	if fl == 0 {
		a8 = a7
		a9 = a6
		goto i
	}
	base.MemoryFill(m, a7+cH, int32(0), fl)
	a8 = a7
	a9 = a6
	goto i
a6:
	fn = *(*int32)(unsafe.Add(a, uint32(i+12)))
	fo = 5
	bc = fn + p<<(uint(fo)%32)
	bd = fn + bb<<(uint(fo)%32) + -64
	kL = *(*int64)(unsafe.Add(a, uint32(bd)+24))
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = kO
	fp = p
	cI = p + -1
	goto a7
bI:
	bl = bk + 1
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD - bl
	bm = bl
	goto bL
by:
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF - bn
	aa = bn
	goto r
bn:
	switch fW + -261 {
	case 0:
		goto bS
	default:
		goto u
	case 5:
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 111
	goto u
bS:
	*(*int32)(unsafe.Add(a, uint32(A))) = 83
	goto u
bo:
	switch fX + -261 {
	case 0:
	default:
		goto v
	case 5:
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 83
	goto v
bT:
	*(*int32)(unsafe.Add(a, uint32(bs))) = 111
	goto v
bp:
	switch fZ + -261 {
	case 0:
	default:
		goto c
	case 5:
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 83
	goto c
bU:
	*(*int32)(unsafe.Add(a, uint32(bt))) = 111
	goto c
O:
	f7 = *(*int32)(unsafe.Add(a, uint32(cW+-8)))
	if f7 == 0 {
		goto bV
	}
	bu = f7
bW:
	iV = *(*int32)(unsafe.Add(a, uint32(bu+20)))
	if iV != 0 {
		goto bX
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	if f8 != 0 {
		bu = f8
		goto bW
	}
bV:
	iW = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, iW, 16797867)
	a = m.M
	gg = -1
	goto bs
bX:
	f9 = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if f9 == 0 {
		q = B
		goto d
	}
	bv = f9
bY:
	iX = *(*int32)(unsafe.Add(a, uint32(bv+20)))
	if iX != 0 {
		gb = bv
		goto bZ
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	if ga != 0 {
		bv = ga
		goto bY
	}
	gb = 0
bZ:
	if bu != gb {
		q = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = 25
	*(*int32)(unsafe.Add(a, uint32(cW+-28))) = 0
	q = B + 1
	goto d
bt:
	c0 = cZ
b0:
	gh = c0 + 48
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	iZ = iY & 253
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(iZ)
	gi = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	if gi != 0 {
		c0 = gi
		goto b0
	}
	C = cZ
b1:
	c1 = C + 48
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	i1 = i0 | 2
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(i1)
	c2 = C + 20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 < 1 {
		goto e
	}
	gj = C + 12
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	O = gk + c3<<5
	c4 = O + -32
	if c4 == 0 {
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 3 < uint32(gl+-99) {
		goto e
	}
	gm = O + -8
	bw = *(*int32)(unsafe.Add(a, uint32(gm)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+48))))
	if i2&2 != 0 {
		goto b2
	}
	bx = O + -24
	i3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	i7 = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	gn = C + 24
	i8 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8
	gp = b + 16
	ac = c3 + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if c5 != 0 {
		goto b3
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ac < gq {
		goto b4
	}
	gr = ac
b5:
	gs = gr + gq
	i9 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	gt = Fn2362(m, gs, i9)
	a = m.M
	if gt != 0 {
		bB = gt
		bC = gs
		goto j
	}
	ja = Fn4136(m)
	a = m.M
	bD = -1
y:
	if bD != -1 {
		goto b6
	}
	c = b
	d = -1
	goto a
b7:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = jT
	goto bu
e:
	g2 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if g2 != 0 {
		C = g2
		goto b1
	}
	goto b7
b2:
	g = Fn2362(m, 1, 56)
	a = m.M
	if g != 0 {
		goto b8
	}
	jf = *(*int32)(unsafe.Add(a, _consts[5]))
	jg = Fn1131(m, jf)
	a = m.M
	c = b
	d = -1
	goto a
b6:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gy
	je = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(gn))) = je
	c7 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c7 + 1
	if 0 <= c7 {
		goto b9
	}
	c = b
	d = -1
	goto a
ca:
	jd = Fn4136(m)
	a = m.M
	bD = -1
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(gp))) = bB
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bC
	bD = 0
	goto y
b3:
	by = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ac < by {
		bB = c5
		bC = by
		goto j
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c6 = gu * by
	gv = by << 1
	if ac < gv {
		bz = gv
		goto cb
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bz = jb + ac
cb:
	if -1 < c6 {
		goto cc
	}
	jc = Fn4136(m)
	a = m.M
	bD = -1
	goto y
b4:
	gr = 0
	goto b5
cc:
	gw = bz * gu
	bA = Fn2363(m, c5, gw)
	a = m.M
	if bA == 0 {
		goto ca
	}
	gx = gw - c6
	if gx == 0 {
		bB = bA
		bC = bz
		goto j
	}
	base.MemoryFill(m, bA+c6, int32(0), gx)
	bB = bA
	bC = bz
	goto j
b9:
	P = gy + c7<<5
	*(*int64)(unsafe.Add(a, uint32(P))) = 26
	*(*int32)(unsafe.Add(a, uint32(P+20))) = i3
	*(*int32)(unsafe.Add(a, uint32(P+16))) = i4
	*(*int32)(unsafe.Add(a, uint32(P+12))) = i5
	*(*int32)(unsafe.Add(a, uint32(P+8))) = i6
	*(*int32)(unsafe.Add(a, uint32(P+28))) = i7
	goto e
b8:
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(g+gz))) = -1
	gA = l0 + gz
	jh = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jh
	*(*int32)(unsafe.Add(a, uint32(gA))) = g
	gB = O + -4
	ji = *(*int32)(unsafe.Add(a, uint32(gB)))
	r = O + -24
	jj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	ad = g + 12
	jn = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jn
	bE = g + 24
	jo = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo
	gC = b + 16
	D = g + 20
	jp = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = jp + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if c8 != 0 {
		goto cd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ae < gD {
		goto ce
	}
	gE = ae
cf:
	gF = gE + gD
	jq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	gG = Fn2362(m, gF, jq)
	a = m.M
	if gG != 0 {
		bI = gG
		bJ = gF
		goto k
	}
	jr = Fn4136(m)
	a = m.M
	bK = -1
z:
	if bK == -1 {
		c = b
		d = -1
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ad))) = gL
	jv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bE))) = jv
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = da + 1
	bL = -1
	if da < 0 {
		c = b
		d = bL
		goto a
	}
	Q = gL + da<<5
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = jj
	*(*int32)(unsafe.Add(a, uint32(Q+16))) = jk
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = jl
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = jm
	*(*int64)(unsafe.Add(a, uint32(Q))) = 26
	*(*int32)(unsafe.Add(a, uint32(Q+28))) = ji
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	jw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(r)))
	jA = *(*int32)(unsafe.Add(a, uint32(gB)))
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if db < 1 {
		goto T
	}
	gN = gM + db<<5 + -32
	if gN == 0 {
		goto T
	}
	jB = *(*int32)(unsafe.Add(a, uint32(gN)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB<<3)+uint32(_consts[19]))))
	if jC&8 != 0 {
		c = b
		d = bL
		goto a
	}
T:
	jD = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68719476768
	jE = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jE
	gO = b + 16
	af = db + 1
	dc = *(*int32)(unsafe.Add(a, uint32(gO)))
	if dc != 0 {
		goto cg
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if af < gP {
		goto ch
	}
	gQ = af
ci:
	gR = gQ + gP
	jF = *(*int32)(unsafe.Add(a, uint32(b+24)))
	gS = Fn2362(m, gR, jF)
	a = m.M
	if gS != 0 {
		bP = gS
		bQ = gR
		goto l
	}
	jG = Fn4136(m)
	a = m.M
	bR = -1
A:
	if bR == -1 {
		c = b
		d = bL
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ad))) = gX
	jK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bE))) = jK
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = de + 1
	if de < 0 {
		c = b
		d = bL
		goto a
	}
	gY = 5
	E = gX + de<<(uint(gY)%32)
	*(*int32)(unsafe.Add(a, uint32(E+20))) = jw
	df = 16
	*(*int32)(unsafe.Add(a, uint32(E+df))) = jx
	*(*int32)(unsafe.Add(a, uint32(E+12))) = jy
	gZ = 8
	*(*int32)(unsafe.Add(a, uint32(E+gZ))) = jz
	*(*int32)(unsafe.Add(a, uint32(E))) = 257
	jL = *(*int32)(unsafe.Add(a, uint32(ad)))
	jM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(jL+jM<<(uint(gY)%32)+-8))) = bw
	*(*int32)(unsafe.Add(a, uint32(E+4))) = jD
	*(*int32)(unsafe.Add(a, uint32(E+28))) = jA
	*(*int32)(unsafe.Add(a, uint32(c4))) = 201 - gl
	g0 = 44
	jN = *(*int32)(unsafe.Add(a, uint32(bw+g0)))
	*(*int32)(unsafe.Add(a, uint32(g+g0))) = jN
	dg = C + df
	jO = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = jO
	g1 = g + 48
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	jR = jP&247 | jQ&gZ
	*(*uint8)(unsafe.Add(a, uint32(g1))) = uint8(jR)
	jS = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(g+df))) = jS
	*(*int32)(unsafe.Add(a, uint32(dg))) = g
	goto e
cj:
	ju = Fn4136(m)
	a = m.M
	bK = -1
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(gC))) = bI
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bJ
	bK = 0
	goto z
cd:
	bF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ae < bF {
		bI = c8
		bJ = bF
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c9 = gH * bF
	gI = bF << 1
	if ae < gI {
		bG = gI
		goto ck
	}
	js = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bG = js + ae
ck:
	if -1 < c9 {
		goto cl
	}
	jt = Fn4136(m)
	a = m.M
	bK = -1
	goto z
ce:
	gE = 0
	goto cf
cl:
	gJ = bG * gH
	bH = Fn2363(m, c8, gJ)
	a = m.M
	if bH == 0 {
		goto cj
	}
	gK = gJ - c9
	if gK == 0 {
		bI = bH
		bJ = bG
		goto k
	}
	base.MemoryFill(m, bH+c9, int32(0), gK)
	bI = bH
	bJ = bG
	goto k
cm:
	jJ = Fn4136(m)
	a = m.M
	bR = -1
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(gO))) = bP
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bQ
	bR = 0
	goto A
cg:
	bM = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if af < bM {
		bP = dc
		bQ = bM
		goto l
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dd = gT * bM
	gU = bM << 1
	if af < gU {
		bN = gU
		goto cn
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bN = jH + af
cn:
	if -1 < dd {
		goto co
	}
	jI = Fn4136(m)
	a = m.M
	bR = -1
	goto A
ch:
	gQ = 0
	goto ci
co:
	gV = bN * gT
	bO = Fn2363(m, dc, gV)
	a = m.M
	if bO == 0 {
		goto cm
	}
	gW = gV - dd
	if gW == 0 {
		bP = bO
		bQ = bN
		goto l
	}
	base.MemoryFill(m, bO+dd, int32(0), gW)
	bP = bO
	bQ = bN
	goto l
P:
	ka = Fn4540(m, l4)
	a = m.M
	dn = ka >> 31
	goto Q
bx:
	g6 = ah + 20
	jY = *(*int32)(unsafe.Add(a, uint32(g6)))
	if jY < 1 {
		goto cp
	}
	g7 = 0
	dk = g7
	g8 = g7
cq:
	jZ = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	F = jZ + dk
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(dl+-263) < 3 {
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dl<<3)+uint32(_consts[19])))
	if j0&8 != 0 {
		goto U
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	hb = j1
cr:
	kX = *(*int64)(unsafe.Add(a, uint32(F+16)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(F+8)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = kY
	hc = -1
	j3 = Fn4541(m, l4, dl, hb, ag)
	a = m.M
	if j3 == hc {
		dn = hc
		goto Q
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	j5 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	dm = j4 + j5*44
	hd = dm + -20
	bS = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if bS == 0 {
		goto cs
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(bS+44)))
	*(*int32)(unsafe.Add(a, uint32(dm+-16))) = j7
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(bS+48))))
	*(*int32)(unsafe.Add(a, uint32(dm+-12))) = j8 & 1
ct:
	he = g8 + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if he < j9 {
		dk = dk + 32
		g8 = he
		goto cq
	}
cp:
	hf = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	if hf != 0 {
		ah = hf
		goto bw
	}
	goto P
U:
	g9 = 4
	j2 = *(*int32)(unsafe.Add(a, uint32(F+24)))
	ha = *(*int32)(unsafe.Add(a, uint32(j2+g9)))
	*(*int32)(unsafe.Add(a, uint32(F+g9))) = ha
	hb = ha
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(hd))) = -1
	goto ct
}
func Fn4622(m *base.Module, l0 int32) int32 {
	a := m.M
	var ik, c, a0, il, im, a1, bC, in, io, ip, bD, iq, cw, cx, ir, bE int32
	var cy, bF, cz, cA, is, it, d, bG, au, a2, cB, cC, cD, cE, iu, cF int32
	var iv, cG, cH, aa, iw, ix, cI, cJ, cK, cL, cM, iy, O, iz, iA, cN int32
	var cO, cP, ab, iB, iC, cQ, cR, cS, iD, aE, a3, iE, iF, iG, cT, iH int32
	var cU, cV, iI, aF, cW, bH, cX, iJ, cY, iK, cZ, iL, a4, bI, iM, iN int32
	var a5, iO, c0, aG, P, iP, iQ, c1, c2, c3, c4, c5, iR, c6, iS, c7 int32
	var iT, a6, bJ, iU, iV, a7, iW, c8, aH, Q, iX, iY, c9, da, db, iZ int32
	var aI, a8, i0, i1, i2, dc, i3, dd, de, i4, aJ, df, bK, dg, i5, dh int32
	var i6, di, i7, aK, a9, i8, i9, ja, dj, jb, dk, dl, jc, aL, dm, bL int32
	var dn, jd, do, je, dp, jf, ba, bM, jg, jh, bb, ji, dq, av, R, jj int32
	var jk, dr, ds, dt, du, dv, jl, dw, jm, dx, dy, dz, jn, dA, jo, dB int32
	var dC, jp, bc, bN, jq, jr, bd, js, dD, aw, S, jt, ju, dE, dF, dG int32
	var dH, w, dI, jv, dJ, jw, dK, jx, jy, aM, jz, jA, jB, jC, jD, ac int32
	var dL, jE, dM, aN, bO, s, jF, jG, dN, dO, dP, dQ, dR, dS, dT, jH int32
	var dU, jI, dV, jJ, jK, bP, be, jL, jM, bf, bQ, jN, jO, jP, bR, jQ int32
	var jR, dW, dX, dY, bg, dZ, jS, d0, jT, d1, jU, jV, d2, jW, jX, bh int32
	var jY, d3, jZ, j0, j1, T, j2, j3, d4, d5, d6, bi, j4, j5, j6, j7 int32
	var d7, j8, d8, j9, d9, bj, ea, eb, ec, ka, ed, kb, ee, kc, kd, C int32
	var ke, kf, bk, bl, kg, kh, ef, eg, bS, aO, eh, ei, ej, ek, el, bT int32
	var em, ki, en, kj, x, kk, kl, eo, ep, bU, eq, bV, er, es, et, km int32
	var eu, kn, ev, ko, bW, ew, ex, kp, kq, ey, kr, ez, U, eA, ks, eB int32
	var kt, eC, ku, kv, eD, bm, bn, kw, kx, eE, y, eF, eG, eH, ky, eI int32
	var eJ, eK, eL, eM, bX, eN, kz, eO, kA, D, kB, kC, eP, eQ, bY, eR int32
	var bZ, eS, eT, eU, kD, eV, kE, eW, kF, b0, eX, eY, kG, kH, kI, eZ int32
	var kJ, kK, bo, bp, kL, kM, e0, V, e1, e2, e3, e4, e5, b1, e6, kN int32
	var e7, kO, t, kP, kQ, e8, e9, b2, fa, fb, fc, kR, fd, kS, fe, bq int32
	var br, ff, fg, fh, bs, fi, kT, fj, kU, fk, kV, kW, W, kX, kY, fl int32
	var fm, fn, aP, E, fo, fp, fq, fr, b3, fs, kZ, ft, k0, J, k1, k2 int32
	var fu, fv, b4, fw, aQ, fx, fy, k3, fz, k4, fA, bt, fB, fC, fD, k5 int32
	var b5, b6, fE, F, fF, k6, fG, k7, fH, k8, b7, fI, fJ, u, fK, k9 int32
	var la, fL, lb, lc, ld, le, lf, fM, fN, fO, fP, b8, fQ, lg, fR, lh int32
	var li, b9, fS, fT, fU, fV, fW, fX, fY, ax, lj, fZ, f0, f1, ca, f2 int32
	var lk, f3, f4, f5, ll, lm, ln, f6, f7, lo, f8, lp, f9, bu, cb, ga int32
	var gb, z, lq, gc, lr, gd, ge, gf, gg, gh, ls, gi, lt, gj, gk, gl int32
	var gm, gn, lu, gp, lv, gq, gr, gs, gt, gu, lw, gv, lx, gw, gx, gy int32
	var gz, gA, ly, gB, lz, gC, gD, e, f, K, r, X, v, ad, A, ay int32
	var G, aR, L, bv, Y, cc, gE, gF, gG, lA, gH, lB, gI, gJ, ae, az int32
	var lC, af, lD, gK, gL, gM, cd, gN, lE, gO, gP, gQ, lF, gR, ce, gS int32
	var lG, gT, lH, gU, lI, gV, lJ, lK, lL, aA, lM, lN, gW, gX, gY, lO int32
	var gZ, lP, g0, bw, cf, ag, aS, bx, by, bz, g1, g2, g3, aT, lQ, g4 int32
	var g5, g6, cg, g7, lR, g8, g9, ha, lS, lT, hb, ch, aB, aC, hc, hd int32
	var he, hf, hg, hh, hi, H, g, h, i, j, k, l, n, o, p, q int32
	var hj, lU, hk, lV, hl, lW, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, lX, ci, I, ar, hG, hH, hI, cj, lY, lZ, l1, hJ int32
	var hK, l2, ck, hL, hM, hN, hO, hP, l3, hQ, l4, hR, bA, hS, hT, as int32
	var l5, hU, hV, aU, l6, hW, hX, hY, cl, hZ, l7, h0, h1, h2, h3, l8 int32
	var B, cm, cn, at, l9, ma, h4, h5, h6, co, aV, h7, aW, h8, mb, cp int32
	var mc, cq, aD, h9, ia, md, ib, me, mf, mg, mh, cr, N, mi, ic, mj int32
	var mk, ml, Z, mm, mn, id, ie, ig, b, ih, mo, cs, mp, mq, ii, mr int32
	var ij, ms, mt, mu, bB int32
	var mv, aX, mw, ct, mx, aY, my, aZ, mz, cu, mA, cv float64
	var mB, mC, mD, mE, mF, mG, mH, mI int64
	ik = m.G0
	c = ik - 112
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 == 0 {
		goto a2
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(il) <= uint32(a0) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a0 + 1
	cx = a0
a3:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	bE = ir
a4:
	cy = 1
	bF = l0 + 4
	cz = *(*int32)(unsafe.Add(a, uint32(bF)))
	cA = cz + cy
	*(*int32)(unsafe.Add(a, uint32(bF))) = cA
	if cA < 1501 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cz
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, it, 16956014)
	a = m.M
	bB = is
D:
	m.G0 = c + 112
	return bB
ac:
	cs = 0
	mp = *(*int32)(unsafe.Add(a, _consts[21]))
	mq = *(*int32)(unsafe.Add(a, _consts[5]))
	ii = *(*int32)(unsafe.Add(a, uint32(mq+88)))
	if ii == cs {
		ij = cs
		goto a6
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ii+4)))
	ij = mr
a6:
	ms = Fn4117(m, ij, mp)
	a = m.M
	if ms == 0 {
		bB = cs
		goto D
	}
	mt = 0
	mu = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4115(m, mu, 16951083)
	a = m.M
	bB = mt
	goto D
a7:
	cw = Fn4617(m, 1, l0)
	a = m.M
	if cw == 0 {
		goto ac
	}
	cx = cw
	goto a3
ab:
	iq = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4115(m, iq, 16951041)
	a = m.M
	goto ac
a2:
	im = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if im != 0 {
		goto a7
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	in = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if bC == in {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bC + 1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = io
a9:
	if bD != -1 {
		bE = bD
		goto a4
	}
	goto ab
a8:
	ip = Fn12622(m, a1)
	a = m.M
	bD = ip
	goto a9
a5:
	d = bE & -128
	bG = 0
	au = bE & 127
	switch au + -40 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	case 6:
		goto bc
	case 8:
		b = bG
		goto a
	case 18:
		goto bd
	case 20, 22:
		goto be
	case 25:
		goto bf
	case 30:
		goto bg
	case 33:
		goto bh
	case 38:
		goto bi
	case 43:
		goto bj
	case 44:
		goto bk
	case 50:
		goto bl
	case 51:
		goto bm
	case 57:
		dQ = bG
		goto ad
	case 59:
		goto bn
	case 62:
		goto bo
	case 63:
		goto bp
	case 65:
		goto bq
	case 68:
		goto br
	case 74:
		goto bs
	case 75:
		goto bt
	case 76:
		goto bu
	case 77:
		dX = cy
		goto ae
	case 80:
		goto bv
	case 81:
		goto bw
	case 82:
		bP = bG
		goto af
	case 83, 85:
		goto bx
	}
	lS = 0
	lT = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, lT, 17034193)
	a = m.M
	b = lS
a:
	ih = l0 + 4
	mo = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = mo + -1
	bB = b
	goto D
E:
	cn = 0
	at = Fn4617(m, B, l0)
	a = m.M
	if at == cn {
		b = cn
		goto a
	}
	if -1 < B {
		goto by
	}
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, ma, 16909409)
	a = m.M
	N = l9
c:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	if N == 0 {
		b = cn
		goto a
	}
	if cm == 0 {
		Z = N
		goto bz
	}
	mi = *(*int32)(unsafe.Add(a, _consts[0]))
	ic = c + 96
	mj = *(*int32)(unsafe.Add(a, uint32(ic)))
	mk = Fn3052(m, mi, mj, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic))) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Z = ml
bz:
	if d != 0 {
		goto bA
	}
	b = Z
	goto a
ag:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	B = l8
	cm = bP
	goto E
g:
	I = Fn4622(m, l0)
	a = m.M
	if I == 0 {
		goto h
	}
	ar = Fn4622(m, l0)
	a = m.M
	if ar != 0 {
		goto bB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto h
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hH
	if hH != 0 {
		goto h
	}
	Fn2143(m, I)
	a = m.M
h:
	hP = 0
	l3 = *(*int32)(unsafe.Add(a, _consts[5]))
	hQ = *(*int32)(unsafe.Add(a, uint32(l3+88)))
	if hQ == hP {
		hR = hP
		goto bC
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(hQ+4)))
	hR = l4
bC:
	if hR == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bA == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hS {
		goto i
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hT
	if hT != 0 {
		goto i
	}
	Fn2143(m, bA)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if au == 125 {
		goto bD
	}
	b = as
	goto a
j:
	if ai == 0 {
		goto F
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hm {
		goto F
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hn
	if hn != 0 {
		goto F
	}
	Fn2143(m, ai)
	a = m.M
F:
	if ak == 0 {
		goto G
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto G
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto G
	}
	Fn2143(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hq {
		goto H
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hr
	if hr != 0 {
		goto H
	}
	Fn2143(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	hs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hs {
		goto I
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ht
	if ht != 0 {
		goto I
	}
	Fn2143(m, al)
	a = m.M
I:
	if am == 0 {
		goto J
	}
	hu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hu {
		goto J
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hv
	if hv != 0 {
		goto J
	}
	Fn2143(m, am)
	a = m.M
J:
	if aq == 0 {
		goto K
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto K
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto K
	}
	Fn2143(m, aq)
	a = m.M
K:
	if ap == 0 {
		goto L
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto L
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto L
	}
	Fn2143(m, ap)
	a = m.M
L:
	if ao == 0 {
		goto M
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hA {
		goto M
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hB
	if hB != 0 {
		goto M
	}
	Fn2143(m, ao)
	a = m.M
M:
	if an == 0 {
		goto N
	}
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto N
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto N
	}
	Fn2143(m, an)
	a = m.M
N:
	if ah == 0 {
		goto O
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hE {
		goto O
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hF
	if hF != 0 {
		goto O
	}
	Fn2143(m, ah)
	a = m.M
O:
	lX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = lX
	goto a
b:
	hj = 0
	lU = *(*int32)(unsafe.Add(a, _consts[5]))
	hk = *(*int32)(unsafe.Add(a, uint32(lU+88)))
	if hk == hj {
		hl = hj
		goto bE
	}
	lV = *(*int32)(unsafe.Add(a, uint32(hk+4)))
	hl = lV
bE:
	if hl != 0 {
		ah = g
		ai = h
		aj = i
		ak = j
		al = k
		am = l
		an = n
		ao = o
		ap = p
		aq = q
		goto j
	}
	lW = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, lW, 16800994)
	a = m.M
	ah = g
	ai = h
	aj = i
	ak = j
	al = k
	am = l
	an = n
	ao = o
	ap = p
	aq = q
	goto j
d:
	H = 0
	g = H
	h = H
	i = H
	j = H
	k = H
	l = H
	n = H
	o = H
	p = H
	q = H
	goto b
ah:
	hi = 0
	g = hi
	h = e
	i = r
	j = f
	k = v
	l = A
	n = hi
	o = Y
	p = L
	q = G
	goto b
P:
	if ag == 0 {
		goto Q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hc {
		goto Q
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hd
	if hd != 0 {
		goto Q
	}
	Fn2143(m, ag)
	a = m.M
Q:
	if aB == 0 {
		goto R
	}
	he = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < he {
		goto R
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hf
	if hf != 0 {
		goto R
	}
	Fn2143(m, aB)
	a = m.M
R:
	if aC == 0 {
		goto S
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hg {
		goto S
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hh
	if hh != 0 {
		goto S
	}
	Fn2143(m, aC)
	a = m.M
S:
	b = ch
	goto a
ai:
	hb = 0
	ch = cf
	aB = hb
	aC = hb
	goto P
bd:
	if d != 0 {
		goto bF
	}
	bw = 0
aj:
	if bw < 0 {
		b = 0
		goto a
	}
	cf = 0
	ag = Fn4622(m, l0)
	a = m.M
	if ag == cf {
		goto ai
	}
	aS = Fn4622(m, l0)
	a = m.M
	if aS == 0 {
		goto ai
	}
	bx = Fn4622(m, l0)
	a = m.M
	if bx != 0 {
		goto bG
	}
	ch = cf
	aB = aS
	aC = 0
	goto P
bs:
	gR = Fn4617(m, 4, l0)
	a = m.M
	if gR == 0 {
		goto ak
	}
	ce = *(*int32)(unsafe.Add(a, uint32(gR)))
	if ce < 0 {
		goto ak
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	lG = *(*int32)(unsafe.Add(a, uint32(gS+8)))
	if ce < lG {
		goto bH
	}
ak:
	gT = 0
	lH = *(*int32)(unsafe.Add(a, _consts[5]))
	gU = *(*int32)(unsafe.Add(a, uint32(lH+88)))
	if gU == gT {
		gV = gT
		goto bI
	}
	lI = *(*int32)(unsafe.Add(a, uint32(gU+4)))
	gV = lI
bI:
	if gV == 0 {
		goto bJ
	}
	b = 0
	goto a
bn:
	ll = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ll != 0 {
		goto bK
	}
	lm = 0
	ln = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, ln, 16948439)
	a = m.M
	b = lm
	goto a
be:
	fh = Fn4617(m, 4, l0)
	a = m.M
	if fh == 0 {
		goto bL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(fh)))
	if -1 < bs {
		goto bM
	}
bL:
	fi = 0
	kT = *(*int32)(unsafe.Add(a, _consts[5]))
	fj = *(*int32)(unsafe.Add(a, uint32(kT+88)))
	if fj == fi {
		fk = fi
		goto bN
	}
	kU = *(*int32)(unsafe.Add(a, uint32(fj+4)))
	fk = kU
bN:
	if fk == 0 {
		goto bO
	}
	b = 0
	goto a
bx:
	kK = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	if bp == kK {
		goto bP
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7]))) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8]))) = kM + -1
	Fn2196(m, bp)
	a = m.M
	V = bp
bQ:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+3836)))
	e4 = e3 + 4
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	b1 = V + -8
	*(*int32)(unsafe.Add(a, uint32(e5))) = b1
	e6 = V + -4
	kN = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e5 | kN&3
	*(*int32)(unsafe.Add(a, uint32(V+28))) = e1
	*(*int32)(unsafe.Add(a, uint32(V+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(V+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+8))) = e1
	e7 = e2 + 3824
	kO = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = kO + 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = e3
	*(*int32)(unsafe.Add(a, uint32(e4))) = b1
	t = V
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = t
	if t != 0 {
		goto bS
	}
	b = 0
	goto a
bm:
	ez = Fn4617(m, 4, l0)
	a = m.M
	if ez == 0 {
		goto bT
	}
	U = *(*int32)(unsafe.Add(a, uint32(ez)))
	if -1 < U {
		goto bU
	}
bT:
	eA = 0
	ks = *(*int32)(unsafe.Add(a, _consts[5]))
	eB = *(*int32)(unsafe.Add(a, uint32(ks+88)))
	if eB == eA {
		eC = eA
		goto bV
	}
	kt = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	eC = kt
bV:
	if eC == 0 {
		goto bW
	}
	b = 0
	goto a
al:
	if C != 0 {
		goto bX
	}
	x = 20310604
T:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = x
	if d == 0 {
		eq = x
		goto bY
	}
	if x == 0 {
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kl = Fn1566(m, kk, x)
	a = m.M
	if kl <= -1 {
		goto bZ
	}
	bU = x
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bU
	eq = bU
bY:
	if eq != 0 {
		goto b1
	}
	b = 0
	goto a
ba:
	ea = Fn4617(m, 4, l0)
	a = m.M
	if ea == 0 {
		goto b2
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if -1 < eb {
		C = eb
		goto al
	}
b2:
	ec = 0
	ka = *(*int32)(unsafe.Add(a, _consts[5]))
	ed = *(*int32)(unsafe.Add(a, uint32(ka+88)))
	if ed == ec {
		ee = ec
		goto b3
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	ee = kb
b3:
	if ee == 0 {
		goto b4
	}
	b = 0
	goto a
bb:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bi == 0 {
		goto b5
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(j4) <= uint32(bi) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bi + 1
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = j5
an:
	if bj != -1 {
		C = bj
		goto al
	}
	b = 0
	goto a
ae:
	dY = Fn4617(m, 4, l0)
	a = m.M
	if dY == 0 {
		goto b6
	}
	bg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if -1 < bg {
		goto b7
	}
b6:
	dZ = 0
	jS = *(*int32)(unsafe.Add(a, _consts[5]))
	d0 = *(*int32)(unsafe.Add(a, uint32(jS+88)))
	if d0 == dZ {
		d1 = dZ
		goto b8
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	d1 = jT
b8:
	if d1 == 0 {
		goto b9
	}
	b = 0
	goto a
bu:
	dX = 0
	goto ae
af:
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be == 0 {
		goto ca
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(jL) <= uint32(be) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = be + 1
	h3 = be
	goto ag
bl:
	bP = 1
	goto af
ad:
	dR = Fn4617(m, 4, l0)
	a = m.M
	if dR == 0 {
		goto cb
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if -1 < dS {
		B = dS
		cm = dQ
		goto E
	}
cb:
	dT = 0
	jH = *(*int32)(unsafe.Add(a, _consts[5]))
	dU = *(*int32)(unsafe.Add(a, uint32(jH+88)))
	if dU == dT {
		dV = dT
		goto cc
	}
	jI = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	dV = jI
cc:
	if dV == 0 {
		goto cd
	}
	b = 0
	goto a
bf:
	dQ = 1
	goto ad
bt:
	dH = Fn4617(m, 4, l0)
	a = m.M
	if dH == 0 {
		goto ce
	}
	w = *(*int32)(unsafe.Add(a, uint32(dH)))
	if -1 < w {
		goto cf
	}
ce:
	dI = 0
	jv = *(*int32)(unsafe.Add(a, _consts[5]))
	dJ = *(*int32)(unsafe.Add(a, uint32(jv+88)))
	if dJ == dI {
		dK = dI
		goto cg
	}
	jw = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	dK = jw
cg:
	if dK == 0 {
		goto ch
	}
	b = 0
	goto a
bw:
	du = Fn4617(m, 8, l0)
	a = m.M
	if du != 0 {
		goto ci
	}
	cu = float64(-1)
cj:
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = cu
	if base.F64_ne(cu, float64(-1)) != 0 {
		goto ap
	}
	dv = 0
	jl = *(*int32)(unsafe.Add(a, _consts[5]))
	dw = *(*int32)(unsafe.Add(a, uint32(jl+88)))
	if dw == dv {
		dx = dv
		goto ck
	}
	jm = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	dx = jm
ck:
	if dx == 0 {
		goto ap
	}
	b = 0
	goto a
bv:
	iZ = m.G0
	aI = iZ - 256
	m.G0 = aI
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a8 == 0 {
		goto cl
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(i0) <= uint32(a8) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a8 + 1
	de = a8
cm:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	aJ = i4
cn:
	df = Fn4617(m, aJ, l0)
	a = m.M
	if df != 0 {
		goto co
	}
	aY = float64(-1)
U:
	m.G0 = aI + 256
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = aY
	if base.F64_ne(aY, float64(-1)) != 0 {
		goto ar
	}
	dg = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[5]))
	dh = *(*int32)(unsafe.Add(a, uint32(i5+88)))
	if dh == dg {
		di = dg
		goto cp
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	di = i6
cp:
	if di == 0 {
		goto ar
	}
	b = 0
	goto a
bp:
	c4 = Fn4617(m, 8, l0)
	a = m.M
	if c4 != 0 {
		goto cq
	}
	ct = float64(-1)
cr:
	if base.F64_ne(ct, float64(-1)) != 0 {
		goto as
	}
	c5 = 0
	iR = *(*int32)(unsafe.Add(a, _consts[5]))
	c6 = *(*int32)(unsafe.Add(a, uint32(iR+88)))
	if c6 == c5 {
		c7 = c5
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	c7 = iS
cs:
	if c7 == 0 {
		goto as
	}
	b = 0
	goto a
bo:
	iD = m.G0
	aE = iD - 256
	m.G0 = aE
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a3 == 0 {
		goto ct
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(iE) <= uint32(a3) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a3 + 1
	cV = a3
cu:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	aF = iI
cv:
	cW = Fn4617(m, aF, l0)
	a = m.M
	if cW != 0 {
		goto cw
	}
	aX = float64(-1)
V:
	m.G0 = aE + 256
	if base.F64_ne(aX, float64(-1)) != 0 {
		goto au
	}
	cX = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cY = *(*int32)(unsafe.Add(a, uint32(iJ+88)))
	if cY == cX {
		cZ = cX
		goto cx
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	cZ = iK
cx:
	if cZ == 0 {
		goto au
	}
	b = 0
	goto a
br:
	ab = Fn4633(m, l0)
	a = m.M
	if d == 0 {
		b = ab
		goto a
	}
	if ab == 0 {
		goto l
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iC = Fn1566(m, iB, ab)
	a = m.M
	if iC <= -1 {
		goto cy
	}
	cS = ab
cz:
	b = cS
	goto a
bh:
	cL = Fn4617(m, 8, l0)
	a = m.M
	if cL != 0 {
		goto cA
	}
	O = 0
cB:
	if d == 0 {
		b = O
		goto a
	}
	if O == 0 {
		goto m
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iA = Fn1566(m, iz, O)
	a = m.M
	if iA <= -1 {
		goto cC
	}
	cP = O
cD:
	b = cP
	goto a
bq:
	cC = Fn4617(m, 4, l0)
	a = m.M
	if cC == 0 {
		goto cE
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD != -1 {
		cH = cD
		goto av
	}
cE:
	cE = 0
	iu = *(*int32)(unsafe.Add(a, _consts[5]))
	cF = *(*int32)(unsafe.Add(a, uint32(iu+88)))
	if cF == cE {
		cG = cE
		goto cF
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	cG = iv
cF:
	if cG == 0 {
		goto cG
	}
	b = 0
	goto a
bk:
	b = 20151768
	goto a
bg:
	b = 20151784
	goto a
bc:
	b = 20215988
	goto a
bj:
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cB {
		b = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cB + 1
	b = a2
	goto a
bi:
	b = 20199788
	goto a
av:
	aa = Fn1647(m, cH)
	a = m.M
	if d == 0 {
		b = aa
		goto a
	}
	if aa == 0 {
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ix = Fn1566(m, iw, aa)
	a = m.M
	if ix <= -1 {
		goto cH
	}
	cK = aa
cI:
	b = cK
	goto a
cG:
	cH = -1
	goto av
n:
	cK = 0
	goto cI
cH:
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cJ
	if cJ != 0 {
		goto n
	}
	Fn2143(m, aa)
	a = m.M
	goto n
cA:
	cM = 1
	iy = Fn1660(m, cL, 8, cM, cM)
	a = m.M
	O = iy
	goto cB
m:
	cP = 0
	goto cD
cC:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto m
	}
	Fn2143(m, O)
	a = m.M
	goto m
l:
	cS = 0
	goto cz
cy:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		goto l
	}
	Fn2143(m, ab)
	a = m.M
	goto l
au:
	iL = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[23])))
	if bI == iL {
		goto cJ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[23]))) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24]))) = iN + -1
	aG = bI
aw:
	Fn2196(m, aG)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aG+8))) = aX
	P = aG
cK:
	if d == 0 {
		b = P
		goto a
	}
	if P == 0 {
		goto o
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iQ = Fn1566(m, iP, P)
	a = m.M
	if iQ <= -1 {
		goto cL
	}
	c3 = P
cM:
	b = c3
	goto a
cN:
	cU = Fn4617(m, 1, l0)
	a = m.M
	if cU != 0 {
		cV = cU
		goto cu
	}
	aX = float64(-1)
	goto V
at:
	iH = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4115(m, iH, 16951041)
	a = m.M
	aX = float64(-1)
	goto V
ct:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if iF != 0 {
		goto cN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = Fn12646(m, iG)
	a = m.M
	if cT != -1 {
		aF = cT
		goto cv
	}
	goto at
cw:
	if aF == 0 {
		goto cO
	}
	base.MemoryCopy(m, aE, cW, aF)
cO:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+aF))) = uint8(bH)
	mv = Fn5194(m, aE, bH, bH)
	a = m.M
	aX = mv
	goto V
cJ:
	a5 = Fn2371(m, 16)
	a = m.M
	if a5 == 0 {
		iO = Fn4136(m)
		a = m.M
		P = iO
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = 20184012
	c0 = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < c0 {
		aG = a5
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c0 + 1
	aG = a5
	goto aw
o:
	c3 = 0
	goto cM
cL:
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto o
	}
	Fn2143(m, P)
	a = m.M
	goto o
as:
	iT = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23])))
	if bJ == iT {
		goto cP
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23]))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[24]))) = iV + -1
	aH = bJ
ax:
	Fn2196(m, aH)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aH+8))) = ct
	Q = aH
cQ:
	if d == 0 {
		b = Q
		goto a
	}
	if Q == 0 {
		goto p
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	iY = Fn1566(m, iX, Q)
	a = m.M
	if iY <= -1 {
		goto cR
	}
	db = Q
cS:
	b = db
	goto a
cq:
	mw = Fn1357(m, c4, 1)
	a = m.M
	ct = mw
	goto cr
cP:
	a7 = Fn2371(m, 16)
	a = m.M
	if a7 == 0 {
		iW = Fn4136(m)
		a = m.M
		Q = iW
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = 20184012
	c8 = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < c8 {
		aH = a7
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c8 + 1
	aH = a7
	goto ax
p:
	db = 0
	goto cS
cR:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		goto p
	}
	Fn2143(m, Q)
	a = m.M
	goto p
cT:
	dd = Fn4617(m, 1, l0)
	a = m.M
	if dd != 0 {
		de = dd
		goto cm
	}
	aY = float64(-1)
	goto U
aq:
	i3 = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4115(m, i3, 16951041)
	a = m.M
	aY = float64(-1)
	goto U
cl:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i1 != 0 {
		goto cT
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = Fn12646(m, i2)
	a = m.M
	if dc != -1 {
		aJ = dc
		goto cn
	}
	goto aq
co:
	if aJ == 0 {
		goto cU
	}
	base.MemoryCopy(m, aI, df, aJ)
cU:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ))) = uint8(bK)
	mx = Fn5194(m, aI, bK, bK)
	a = m.M
	aY = mx
	goto U
ar:
	i7 = m.G0
	aK = i7 - 256
	m.G0 = aK
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a9 == 0 {
		goto cV
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(i8) <= uint32(a9) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = a9 + 1
	dl = a9
cW:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	aL = jc
cX:
	dm = Fn4617(m, aL, l0)
	a = m.M
	if dm != 0 {
		goto cY
	}
	aZ = float64(-1)
W:
	m.G0 = aK + 256
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aZ
	if base.F64_ne(aZ, float64(-1)) != 0 {
		goto az
	}
	dn = 0
	jd = *(*int32)(unsafe.Add(a, _consts[5]))
	do = *(*int32)(unsafe.Add(a, uint32(jd+88)))
	if do == dn {
		dp = dn
		goto cZ
	}
	je = *(*int32)(unsafe.Add(a, uint32(do+4)))
	dp = je
cZ:
	if dp == 0 {
		goto az
	}
	b = 0
	goto a
c0:
	dk = Fn4617(m, 1, l0)
	a = m.M
	if dk != 0 {
		dl = dk
		goto cW
	}
	aZ = float64(-1)
	goto W
ay:
	jb = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4115(m, jb, 16951041)
	a = m.M
	aZ = float64(-1)
	goto W
cV:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i9 != 0 {
		goto c0
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = Fn12646(m, ja)
	a = m.M
	if dj != -1 {
		aL = dj
		goto cX
	}
	goto ay
cY:
	if aL == 0 {
		goto c1
	}
	base.MemoryCopy(m, aK, dm, aL)
c1:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(aK+aL))) = uint8(bL)
	my = Fn5194(m, aK, bL, bL)
	a = m.M
	aZ = my
	goto W
az:
	mB = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c))) = mC
	jf = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[26])))
	if bM == jf {
		goto c2
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[26]))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[27]))) = jh + -1
	av = bM
aA:
	Fn2196(m, av)
	a = m.M
	mD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(av+16))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = mE
	R = av
c3:
	if d == 0 {
		b = R
		goto a
	}
	if R == 0 {
		goto q
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	jk = Fn1566(m, jj, R)
	a = m.M
	if jk <= -1 {
		goto c4
	}
	dt = R
c5:
	b = dt
	goto a
c2:
	bb = Fn2371(m, 24)
	a = m.M
	if bb == 0 {
		ji = Fn4136(m)
		a = m.M
		R = ji
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = 20159388
	dq = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < dq {
		av = bb
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = dq + 1
	av = bb
	goto aA
q:
	dt = 0
	goto c5
c4:
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ds
	if ds != 0 {
		goto q
	}
	Fn2143(m, R)
	a = m.M
	goto q
ci:
	mz = Fn1357(m, du, 1)
	a = m.M
	cu = mz
	goto cj
ap:
	dy = Fn4617(m, 8, l0)
	a = m.M
	if dy != 0 {
		goto c6
	}
	cv = float64(-1)
c7:
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = cv
	if base.F64_ne(cv, float64(-1)) != 0 {
		goto aB
	}
	dz = 0
	jn = *(*int32)(unsafe.Add(a, _consts[5]))
	dA = *(*int32)(unsafe.Add(a, uint32(jn+88)))
	if dA == dz {
		dB = dz
		goto c8
	}
	jo = *(*int32)(unsafe.Add(a, uint32(dA+4)))
	dB = jo
c8:
	if dB == 0 {
		goto aB
	}
	b = 0
	goto a
c6:
	mA = Fn1357(m, dy, 1)
	a = m.M
	cv = mA
	goto c7
aB:
	mF = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mG
	dC = c + 16
	jp = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
	if bN == jp {
		goto c9
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26]))) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[27]))) = jr + -1
	aw = bN
aC:
	Fn2196(m, aw)
	a = m.M
	mH = *(*int64)(unsafe.Add(a, uint32(dC)+8))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = mI
	S = aw
da:
	if d == 0 {
		b = S
		goto a
	}
	if S == 0 {
		goto r
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ju = Fn1566(m, jt, S)
	a = m.M
	if ju <= -1 {
		goto db
	}
	dG = S
dc:
	b = dG
	goto a
c9:
	bd = Fn2371(m, 24)
	a = m.M
	if bd == 0 {
		js = Fn4136(m)
		a = m.M
		S = js
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = 20159388
	dD = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < dD {
		aw = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = dD + 1
	aw = bd
	goto aC
r:
	dG = 0
	goto dc
db:
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dE {
		goto r
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dF
	if dF != 0 {
		goto r
	}
	Fn2143(m, S)
	a = m.M
	goto r
cf:
	aM = Fn4617(m, w, l0)
	a = m.M
	if aM != 0 {
		goto dd
	}
	b = 0
	goto a
ch:
	jx = 0
	jy = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, jy, 17033891)
	a = m.M
	b = jx
	goto a
dd:
	if -1 < w {
		goto de
	}
	jz = 0
	jA = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, jA, 16908936)
	a = m.M
	s = jz
e:
	if d == 0 {
		b = s
		goto a
	}
	if s == 0 {
		goto s
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	jG = Fn1566(m, jF, s)
	a = m.M
	if jG <= -1 {
		goto df
	}
	dP = s
dg:
	b = dP
	goto a
de:
	if aM == 0 {
		goto dh
	}
	if w == 1 {
		jB = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
		s = jB*24 + 20270004
		goto e
	}
dh:
	if w == 0 {
		s = 20269984
		goto e
	}
	if !(uint32(w) < 2147483631) {
		jC = 0
		jD = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4115(m, jD, 16930143)
		a = m.M
		s = jC
		goto e
	}
	ac = Fn2371(m, w+17)
	a = m.M
	if ac == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 20155376
	dL = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < dL {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = dL + 1
dj:
	Fn2196(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = w
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+w+16))) = uint8(jE)
	aN = ac
dk:
	if aM == 0 {
		bO = aN
		goto X
	}
	if w == 0 {
		bO = aN
		goto X
	}
	base.MemoryCopy(m, aN+16, aM, w)
	s = aN
	goto e
X:
	s = bO
	goto e
di:
	dM = Fn4136(m)
	a = m.M
	if dM != 0 {
		aN = dM
		goto dk
	}
	bO = 0
	goto X
s:
	dP = 0
	goto dg
df:
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto s
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto s
	}
	Fn2143(m, s)
	a = m.M
	goto s
cd:
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, jK, 17033983)
	a = m.M
	b = jJ
	goto a
dl:
	dW = Fn4617(m, 1, l0)
	a = m.M
	if dW != 0 {
		h3 = dW
		goto ag
	}
	b = 0
	goto a
ao:
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4115(m, jR, 16951041)
	a = m.M
	b = jQ
	goto a
ca:
	jM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if jM != 0 {
		goto dl
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if bQ == jN {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bQ + 1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bR = jO
dn:
	if bR != -1 {
		B = bR
		cm = bP
		goto E
	}
	goto ao
dm:
	jP = Fn12622(m, bf)
	a = m.M
	bR = jP
	goto dn
b7:
	if bg == 0 {
		goto do
	}
	d2 = Fn4617(m, bg, l0)
	a = m.M
	if d2 != 0 {
		goto dp
	}
	b = 0
	goto a
b9:
	jU = 0
	jV = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, jV, 17033983)
	a = m.M
	b = jU
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bh
	if bh != 0 {
		goto dq
	}
	b = 0
	goto a
do:
	jX = *(*int32)(unsafe.Add(a, _consts[17]))
	bh = jX
	goto aD
dp:
	jW = Fn3049(m, d2, bg, 0, 16809078, 0)
	a = m.M
	bh = jW
	goto aD
dq:
	if dX != 0 {
		T = bh
		goto dr
	}
	jY = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = c + 96
	jZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	j0 = Fn3052(m, jY, jZ, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3))) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	T = j1
dr:
	if d == 0 {
		b = T
		goto a
	}
	if T == 0 {
		goto t
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j3 = Fn1566(m, j2, T)
	a = m.M
	if j3 <= -1 {
		goto ds
	}
	d6 = T
dt:
	b = d6
	goto a
t:
	d6 = 0
	goto dt
ds:
	d4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d4 {
		goto t
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d5
	if d5 != 0 {
		goto t
	}
	Fn2143(m, T)
	a = m.M
	goto t
aE:
	bj = -1
	goto an
aF:
	bj = d9
	goto an
du:
	d8 = Fn4617(m, 1, l0)
	a = m.M
	if d8 == 0 {
		goto aE
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	d9 = j9
	goto aF
am:
	j8 = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4115(m, j8, 16951041)
	a = m.M
	goto aE
b5:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j6 != 0 {
		goto du
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = Fn12646(m, j7)
	a = m.M
	if d7 != -1 {
		d9 = d7
		goto aF
	}
	goto am
b4:
	kc = 0
	kd = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, kd, 17034027)
	a = m.M
	b = kc
	goto a
bX:
	if !(-1 < C) {
		Fn4146(m, 16962061, 40)
		a = m.M
		x = 0
		goto T
	}
	if 20 < uint32(C) {
		goto dv
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = kf + C<<3
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[12])))
	if bl == ke {
		goto aG
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[12]))) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[13]))) = kh + -1
	Fn2196(m, bl)
	a = m.M
	bS = bl
dw:
	*(*int32)(unsafe.Add(a, uint32(bS+12))) = -1
	aO = bS
dx:
	eh = C << 2
	if eh == 0 {
		goto dy
	}
	base.MemoryFill(m, aO+16, int32(0), eh)
dy:
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+3836)))
	ek = ej + 4
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bT = aO + -8
	*(*int32)(unsafe.Add(a, uint32(el))) = bT
	em = aO + -4
	ki = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = el | ki&3
	en = ei + 3824
	kj = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = kj + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ej
	*(*int32)(unsafe.Add(a, uint32(ek))) = bT
	x = aO
	goto T
aH:
	x = 0
	goto T
dz:
	eg = Fn4136(m)
	a = m.M
	if eg != 0 {
		aO = eg
		goto dx
	}
	goto aH
aG:
	ef = Fn4221(m, 20217248, C)
	a = m.M
	if ef != 0 {
		bS = ef
		goto dw
	}
	goto aH
dv:
	if 536870907 < uint32(C) {
		goto dz
	}
	goto aG
k:
	bU = 0
	goto b0
bZ:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto k
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto k
	}
	Fn2143(m, x)
	a = m.M
	goto k
b1:
	if C < 1 {
		goto Y
	}
	bV = 16
	er = C
dA:
	es = Fn4622(m, l0)
	a = m.M
	if es != 0 {
		goto dB
	}
	et = 0
	km = *(*int32)(unsafe.Add(a, _consts[5]))
	eu = *(*int32)(unsafe.Add(a, uint32(km+88)))
	if eu == et {
		ev = et
		goto dC
	}
	kn = *(*int32)(unsafe.Add(a, uint32(eu+4)))
	ev = kn
dC:
	if ev != 0 {
		goto dD
	}
	ko = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, ko, 16925064)
	a = m.M
dD:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ex
	if ex == 0 {
		Fn2143(m, bW)
		a = m.M
		kp = *(*int32)(unsafe.Add(a, uint32(c)+96))
		b = kp
		goto a
	}
Y:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = kr
	goto a
dB:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(kq+bV))) = es
	ey = er + -1
	if ey != 0 {
		bV = bV + 4
		er = ey
		goto dA
	}
	goto Y
bU:
	if -1 < U {
		goto dE
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	D = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	if d == 0 {
		eR = D
		goto dF
	}
	if D == 0 {
		goto u
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kC = Fn1566(m, kB, D)
	a = m.M
	if kC <= -1 {
		goto dG
	}
	bY = D
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bY
	eR = bY
dF:
	if eR != 0 {
		goto dI
	}
	b = 0
	goto a
bW:
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, kv, 17033808)
	a = m.M
	b = ku
	goto a
dE:
	eD = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[14])))
	if bn == eD {
		goto dJ
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[14]))) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[15]))) = kx + -1
	Fn2196(m, bn)
	a = m.M
	y = bn
dK:
	if U != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(y+12))) = 0
dM:
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+3836)))
	eL = eK + 4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bX = y + -8
	*(*int32)(unsafe.Add(a, uint32(eM))) = bX
	eN = y + -4
	kz = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eM | kz&3
	*(*int32)(unsafe.Add(a, uint32(y+16))) = U
	*(*int32)(unsafe.Add(a, uint32(y+8))) = U
	eO = eJ + 3824
	kA = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = kA + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eK
	*(*int32)(unsafe.Add(a, uint32(eL))) = bX
	D = y
	goto aI
aJ:
	D = eI
	goto aI
dJ:
	eE = Fn4219(m, 20188816)
	a = m.M
	if eE == 0 {
		eI = eD
		goto aJ
	}
	y = eE
	goto dK
dL:
	eF = Fn2362(m, U, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+12))) = eF
	if eF != 0 {
		goto dM
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eG {
		goto aK
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eH
	if eH != 0 {
		goto aK
	}
	Fn2143(m, y)
	a = m.M
aK:
	ky = Fn4136(m)
	a = m.M
	eI = ky
	goto aJ
u:
	bY = 0
	goto dH
dG:
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto u
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto u
	}
	Fn2143(m, D)
	a = m.M
	goto u
dI:
	if U == 0 {
		goto Z
	}
	bZ = 0
	eS = U
dN:
	eT = Fn4622(m, l0)
	a = m.M
	if eT != 0 {
		goto dO
	}
	eU = 0
	kD = *(*int32)(unsafe.Add(a, _consts[5]))
	eV = *(*int32)(unsafe.Add(a, uint32(kD+88)))
	if eV == eU {
		eW = eU
		goto dP
	}
	kE = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	eW = kE
dP:
	if eW != 0 {
		goto dQ
	}
	kF = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, kF, 16788086)
	a = m.M
dQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eX {
		goto Z
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = eY
	if eY == 0 {
		Fn2143(m, b0)
		a = m.M
		kG = *(*int32)(unsafe.Add(a, uint32(c)+96))
		b = kG
		goto a
	}
Z:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = kJ
	goto a
dO:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+12)))
	*(*int32)(unsafe.Add(a, uint32(kI+bZ))) = eT
	eZ = eS + -1
	if eZ != 0 {
		bZ = bZ + 4
		eS = eZ
		goto dN
	}
	goto Z
bP:
	e0 = Fn4219(m, 20191392)
	a = m.M
	if e0 != 0 {
		V = e0
		goto bQ
	}
	Fn1776(m, 20194596)
	a = m.M
	t = 0
	goto bR
bS:
	if au != 123 {
		goto dR
	}
	if d != 0 {
		goto dS
	}
	ci = 0
	goto g
dR:
	if d != 0 {
		goto dT
	}
	bq = 0
aL:
	if -1 < bq {
		ci = bq
		goto g
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = br
	ff = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ff {
		b = br
		goto a
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fg
	if fg != 0 {
		b = br
		goto a
	}
	Fn2143(m, t)
	a = m.M
	b = br
	goto a
dS:
	if t == 0 {
		goto v
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kQ = Fn1566(m, kP, t)
	a = m.M
	if kQ <= -1 {
		goto dU
	}
	b2 = t
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b2
	fa = 0
	if b2 != 0 {
		ci = fa
		goto g
	}
	b = fa
	goto a
v:
	b2 = 0
	goto dV
dU:
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e8 {
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e9
	if e9 != 0 {
		goto v
	}
	Fn2143(m, t)
	a = m.M
	goto v
dT:
	fb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+8)))
	if !(fc < 2147483646) {
		kR = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, kR, 17033768)
		a = m.M
		bq = -1
		goto aL
	}
	fd = -1
	kS = Fn1566(m, fb, 20199788)
	a = m.M
	if fd < kS {
		goto dW
	}
	fe = fd
dX:
	bq = fe
	goto aL
dW:
	fe = fc
	goto dX
bM:
	if au != 62 {
		goto aM
	}
	if bs != 0 {
		goto aM
	}
	W = Fn4638(m)
	a = m.M
	if W != 0 {
		goto dY
	}
	b = 0
	goto a
bO:
	kV = 0
	kW = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, kW, 17033850)
	a = m.M
	b = kV
	goto a
aM:
	if au != 60 {
		goto dZ
	}
	aP = 0
	E = Fn2623(m, 20214736, aP)
	a = m.M
	if E == aP {
		J = aP
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(E+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(E+20))) = E + 32
	*(*int32)(unsafe.Add(a, uint32(E+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(E+8))) = 0
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+3836)))
	fq = fp + 4
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b3 = E + -8
	*(*int32)(unsafe.Add(a, uint32(fr))) = b3
	fs = E + -4
	kZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fr | kZ&3
	ft = fo + 3824
	k0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = k0 + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fp
	*(*int32)(unsafe.Add(a, uint32(fq))) = b3
	J = E
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = J
	if d == 0 {
		b5 = J
		b6 = aP
		goto aN
	}
	if J == 0 {
		goto w
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	k2 = Fn1566(m, k1, J)
	a = m.M
	if k2 <= -1 {
		goto d1
	}
	b4 = J
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b4
	b5 = b4
	b6 = aP
aN:
	if b5 != 0 {
		goto d3
	}
	b = 0
	goto a
dY:
	if d == 0 {
		b = W
		goto a
	}
	if W == 0 {
		goto x
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	kY = Fn1566(m, kX, W)
	a = m.M
	if kY <= -1 {
		goto d4
	}
	fn = W
d5:
	b = fn
	goto a
x:
	fn = 0
	goto d5
d4:
	fl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fl {
		goto x
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fm
	if fm != 0 {
		goto x
	}
	Fn2143(m, W)
	a = m.M
	goto x
dZ:
	fw = 0
	aQ = Fn2460(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aQ
	if d != 0 {
		goto d6
	}
	bt = 0
aO:
	if -1 < bt {
		goto aP
	}
	if aQ == 0 {
		b = fw
		goto a
	}
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fC {
		b = fB
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD
	if fD != 0 {
		goto aP
	}
	Fn2143(m, aQ)
	a = m.M
aP:
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b5 = k5
	b6 = bt
	goto aN
w:
	b4 = 0
	goto d2
d1:
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto w
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto w
	}
	Fn2143(m, J)
	a = m.M
	goto w
d6:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+8)))
	if !(fy < 2147483646) {
		k3 = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, k3, 17033768)
		a = m.M
		bt = -1
		goto aO
	}
	fz = -1
	k4 = Fn1566(m, fx, 20199788)
	a = m.M
	if fz < k4 {
		goto d7
	}
	fA = fz
d8:
	bt = fA
	goto aO
d7:
	fA = fy
	goto d8
d3:
	if bs == 0 {
		goto f
	}
	fE = bs
d9:
	F = Fn4622(m, l0)
	a = m.M
	if F != 0 {
		goto ea
	}
	fF = 0
	k6 = *(*int32)(unsafe.Add(a, _consts[5]))
	fG = *(*int32)(unsafe.Add(a, uint32(k6+88)))
	if fG == fF {
		fH = fF
		goto eb
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(fG+4)))
	fH = k7
eb:
	if fH != 0 {
		goto ec
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, k8, 16797317)
	a = m.M
ec:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fI {
		goto f
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fJ
	if fJ != 0 {
		goto f
	}
	Fn2143(m, b7)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if au == 60 {
		b = ax
		goto a
	}
	if ax == 0 {
		goto y
	}
	if d == 0 {
		goto y
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fZ = lj + 12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = b6 << 2
	ca = *(*int32)(unsafe.Add(a, uint32(f0+f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f2 {
		f3 = f0
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2 + 1
	lk = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f3 = lk
ed:
	*(*int32)(unsafe.Add(a, uint32(f3+f1))) = ax
	f4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = f5
	if f5 != 0 {
		goto y
	}
	Fn2143(m, ca)
	a = m.M
y:
	b = ax
	goto a
ea:
	u = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if fK == 20214736 {
		goto ee
	}
	k9 = Fn2626(m, fK, 20214736)
	a = m.M
	if k9 == 0 {
		goto ef
	}
ee:
	la = Fn2469(m, u, F)
	a = m.M
	b9 = la
aQ:
	if b9 != -1 {
		goto eg
	}
	fS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fT
	if fT != 0 {
		goto aR
	}
	Fn2143(m, u)
	a = m.M
aR:
	fU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fV
	if fV != 0 {
		goto aS
	}
	Fn2143(m, F)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	goto f
eg:
	fW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fW {
		goto aT
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fX
	if fX != 0 {
		goto aT
	}
	Fn2143(m, F)
	a = m.M
aT:
	fY = fE + -1
	if fY != 0 {
		fE = fY
		goto d9
	}
	goto f
ef:
	fL = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if fL == 20215312 {
		goto eh
	}
	lb = Fn2626(m, fL, 20215312)
	a = m.M
	if lb == 0 {
		goto aU
	}
eh:
	lc = *(*int32)(unsafe.Add(a, uint32(u)))
	if lc != 1 {
		goto aU
	}
	ld = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ld != 20215312 {
		goto aa
	}
	le = Fn4224(m, u)
	a = m.M
	if le != 0 {
		goto aa
	}
	lf = Fn4224(m, F)
	a = m.M
	if lf == 0 {
		goto aa
	}
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+3836)))
	fO = fN + 4
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	b8 = u + -8
	*(*int32)(unsafe.Add(a, uint32(fP))) = b8
	fQ = u + -4
	lg = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fP | lg&3
	fR = fM + 3824
	lh = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = lh + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fN
	*(*int32)(unsafe.Add(a, uint32(fO))) = b8
aa:
	li = Fn2469(m, u, F)
	a = m.M
	b9 = li
	goto aQ
aU:
	Fn4146(m, 16961785, 3121)
	a = m.M
	b9 = -1
	goto aQ
bK:
	if d != 0 {
		goto ei
	}
	bu = 0
aV:
	if bu < 0 {
		b = 0
		goto a
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cb
	ga = Fn4617(m, 4, l0)
	a = m.M
	if ga == cb {
		goto ej
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if gb != -1 {
		ge = gb
		goto ek
	}
ej:
	z = 0
	lq = *(*int32)(unsafe.Add(a, _consts[5]))
	gc = *(*int32)(unsafe.Add(a, uint32(lq+88)))
	if gc == z {
		gd = z
		goto el
	}
	lr = *(*int32)(unsafe.Add(a, uint32(gc+4)))
	gd = lr
el:
	if gd != 0 {
		g = cb
		h = z
		i = z
		j = z
		k = z
		l = z
		n = z
		o = z
		p = z
		q = z
		goto b
	}
	ge = -1
ek:
	gf = Fn4617(m, 4, l0)
	a = m.M
	if gf == 0 {
		goto em
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if gg != -1 {
		gk = gg
		goto en
	}
em:
	gh = 0
	ls = *(*int32)(unsafe.Add(a, _consts[5]))
	gi = *(*int32)(unsafe.Add(a, uint32(ls+88)))
	if gi == gh {
		gj = gh
		goto eo
	}
	lt = *(*int32)(unsafe.Add(a, uint32(gi+4)))
	gj = lt
eo:
	if gj != 0 {
		goto d
	}
	gk = -1
en:
	gl = Fn4617(m, 4, l0)
	a = m.M
	if gl == 0 {
		goto ep
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if gm != -1 {
		gr = gm
		goto eq
	}
ep:
	gn = 0
	lu = *(*int32)(unsafe.Add(a, _consts[5]))
	gp = *(*int32)(unsafe.Add(a, uint32(lu+88)))
	if gp == gn {
		gq = gn
		goto er
	}
	lv = *(*int32)(unsafe.Add(a, uint32(gp+4)))
	gq = lv
er:
	if gq != 0 {
		goto d
	}
	gr = -1
eq:
	gs = Fn4617(m, 4, l0)
	a = m.M
	if gs == 0 {
		goto es
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if gt != -1 {
		gx = gt
		goto et
	}
es:
	gu = 0
	lw = *(*int32)(unsafe.Add(a, _consts[5]))
	gv = *(*int32)(unsafe.Add(a, uint32(lw+88)))
	if gv == gu {
		gw = gu
		goto eu
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gv+4)))
	gw = lx
eu:
	if gw != 0 {
		goto d
	}
	gx = -1
et:
	gy = Fn4617(m, 4, l0)
	a = m.M
	if gy == 0 {
		goto ev
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	if gz != -1 {
		gD = gz
		goto ew
	}
ev:
	gA = 0
	ly = *(*int32)(unsafe.Add(a, _consts[5]))
	gB = *(*int32)(unsafe.Add(a, uint32(ly+88)))
	if gB == gA {
		gC = gA
		goto ex
	}
	lz = *(*int32)(unsafe.Add(a, uint32(gB+4)))
	gC = lz
ex:
	if gC != 0 {
		goto d
	}
	gD = -1
ew:
	e = Fn4622(m, l0)
	a = m.M
	if e == 0 {
		goto d
	}
	f = Fn4622(m, l0)
	a = m.M
	if f != 0 {
		goto ey
	}
	K = 0
	g = K
	h = e
	i = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	q = K
	goto b
ei:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+8)))
	if !(f7 < 2147483646) {
		lo = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, lo, 17033768)
		a = m.M
		bu = -1
		goto aV
	}
	f8 = -1
	lp = Fn1566(m, f6, 20199788)
	a = m.M
	if f8 < lp {
		goto ez
	}
	f9 = f8
eA:
	bu = f9
	goto aV
ez:
	f9 = f7
	goto eA
ey:
	r = Fn4622(m, l0)
	a = m.M
	if r == 0 {
		X = 0
		g = X
		h = e
		i = X
		j = f
		k = X
		l = X
		n = X
		o = X
		p = X
		q = X
		goto b
	}
	v = Fn4622(m, l0)
	a = m.M
	if v == 0 {
		ad = 0
		g = ad
		h = e
		i = r
		j = f
		k = ad
		l = ad
		n = ad
		o = ad
		p = ad
		q = ad
		goto b
	}
	A = Fn4622(m, l0)
	a = m.M
	if A == 0 {
		ay = 0
		g = ay
		h = e
		i = r
		j = f
		k = v
		l = ay
		n = ay
		o = ay
		p = ay
		q = ay
		goto b
	}
	G = Fn4622(m, l0)
	a = m.M
	if G == 0 {
		aR = 0
		g = aR
		h = e
		i = r
		j = f
		k = v
		l = A
		n = aR
		o = aR
		p = aR
		q = aR
		goto b
	}
	L = Fn4622(m, l0)
	a = m.M
	if L == 0 {
		bv = 0
		g = bv
		h = e
		i = r
		j = f
		k = v
		l = A
		n = bv
		o = bv
		p = bv
		q = G
		goto b
	}
	Y = Fn4622(m, l0)
	a = m.M
	if Y == 0 {
		cc = 0
		g = cc
		h = e
		i = r
		j = f
		k = v
		l = A
		n = cc
		o = cc
		p = L
		q = G
		goto b
	}
	gE = Fn4617(m, 4, l0)
	a = m.M
	if gE == 0 {
		goto eB
	}
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF != -1 {
		gJ = gF
		goto eC
	}
eB:
	gG = 0
	lA = *(*int32)(unsafe.Add(a, _consts[5]))
	gH = *(*int32)(unsafe.Add(a, uint32(lA+88)))
	if gH == gG {
		gI = gG
		goto eD
	}
	lB = *(*int32)(unsafe.Add(a, uint32(gH+4)))
	gI = lB
eD:
	if gI != 0 {
		goto ah
	}
	gJ = -1
eC:
	ae = Fn4622(m, l0)
	a = m.M
	if ae == 0 {
		goto ah
	}
	az = Fn4622(m, l0)
	a = m.M
	if az == 0 {
		g = 0
		h = e
		i = r
		j = f
		k = v
		l = A
		n = ae
		o = Y
		p = L
		q = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gr
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ge
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	lC = Fn918(m, c+32)
	a = m.M
	if lC < 0 {
		goto eE
	}
	af = Fn920(m, c+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = af
	if af == 0 {
		g = az
		h = e
		i = r
		j = f
		k = v
		l = A
		n = ae
		o = Y
		p = L
		q = G
		goto b
	}
	if af == 0 {
		goto z
	}
	if d == 0 {
		goto z
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gK = lD + 12
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = bu << 2
	cd = *(*int32)(unsafe.Add(a, uint32(gL+gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gN {
		gO = gL
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gN + 1
	lE = *(*int32)(unsafe.Add(a, uint32(gK)))
	gO = lE
eF:
	*(*int32)(unsafe.Add(a, uint32(gO+gM))) = af
	gP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gP {
		goto z
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gQ
	if gQ != 0 {
		goto z
	}
	Fn2143(m, cd)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = af
	ah = az
	ai = e
	aj = r
	ak = f
	al = v
	am = A
	an = ae
	ao = Y
	ap = L
	aq = G
	goto j
eE:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if lF != 0 {
		ah = az
		ai = e
		aj = r
		ak = f
		al = v
		am = A
		an = ae
		ao = Y
		ap = L
		aq = G
		goto j
	}
	g = az
	h = e
	i = r
	j = f
	k = v
	l = A
	n = ae
	o = Y
	p = L
	q = G
	goto b
bH:
	lL = *(*int32)(unsafe.Add(a, uint32(gS+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(lL+ce<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aA
	if aA != 20199788 {
		goto eG
	}
	lM = 0
	lN = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, lN, 17034230)
	a = m.M
	b = lM
	goto a
bJ:
	lJ = 0
	lK = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, lK, 17034230)
	a = m.M
	b = lJ
	goto a
eG:
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gW {
		b = aA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW + 1
	b = aA
	goto a
bF:
	gX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX+8)))
	if !(gY < 2147483646) {
		lO = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, lO, 17033768)
		a = m.M
		bw = -1
		goto aj
	}
	gZ = -1
	lP = Fn1566(m, gX, 20199788)
	a = m.M
	if gZ < lP {
		goto eH
	}
	g0 = gZ
eI:
	bw = g0
	goto aj
eH:
	g0 = gY
	goto eI
bG:
	if aS != 0 {
		goto eJ
	}
	by = 20199788
eK:
	if ag != 0 {
		goto eL
	}
	bz = 20199788
eM:
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g1 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g1 + 1
eN:
	g2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g2 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = g2 + 1
eO:
	if bx != 0 {
		goto eP
	}
	g3 = 20199788
eQ:
	aT = Fn2523(m, bz, by, g3)
	a = m.M
	if aT == 0 {
		goto A
	}
	if d == 0 {
		goto A
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g4 = lQ + 12
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = bw << 2
	cg = *(*int32)(unsafe.Add(a, uint32(g5+g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g7 {
		g8 = g5
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = g7 + 1
	lR = *(*int32)(unsafe.Add(a, uint32(g4)))
	g8 = lR
eR:
	*(*int32)(unsafe.Add(a, uint32(g8+g6))) = aT
	g9 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g9 {
		goto A
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ha
	if ha != 0 {
		goto A
	}
	Fn2143(m, cg)
	a = m.M
A:
	ch = aT
	aB = aS
	aC = bx
	goto P
eJ:
	by = aS
	goto eK
eL:
	bz = ag
	goto eM
eP:
	g3 = bx
	goto eQ
bB:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cj = *(*int32)(unsafe.Add(a, uint32(hI+4)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(cj+87))))
	if lY&32 != 0 {
		goto eS
	}
	if cj == 20194384 {
		goto eT
	}
	lZ = Fn2626(m, cj, 20194384)
	a = m.M
	if lZ == 0 {
		goto eU
	}
eT:
	l1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, l1, 16792923)
	a = m.M
	ck = -1
aW:
	hL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hL {
		goto aX
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hM
	if hM != 0 {
		goto aX
	}
	Fn2143(m, I)
	a = m.M
aX:
	hN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hN {
		goto aY
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hO
	if hO != 0 {
		goto aY
	}
	Fn2143(m, ar)
	a = m.M
aY:
	if -1 < ck {
		goto g
	}
	goto h
eS:
	hJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hJ {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hJ + 1
eV:
	hK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hK {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hK + 1
eW:
	l2 = Fn1791(m, hI, I, ar)
	a = m.M
	ck = l2
	goto aW
eU:
	Fn4146(m, 16961811, 2799)
	a = m.M
	ck = -1
	goto aW
bD:
	if as == 0 {
		b = as
		goto a
	}
	l5 = Fn1912(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l5
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		goto aZ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		goto aZ
	}
	Fn2143(m, as)
	a = m.M
aZ:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aU == 0 {
		goto B
	}
	if d == 0 {
		goto B
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	hW = l6 + 12
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = ci << 2
	cl = *(*int32)(unsafe.Add(a, uint32(hX+hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hZ {
		h0 = hX
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hZ + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(hW)))
	h0 = l7
eX:
	*(*int32)(unsafe.Add(a, uint32(h0+hY))) = aU
	h1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < h1 {
		goto B
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = h2
	if h2 != 0 {
		goto B
	}
	Fn2143(m, cl)
	a = m.M
B:
	b = aU
	goto a
by:
	switch int32(0) {
	case 0:
		goto eY
	case 1:
		goto eZ
	default:
	case 3:
		goto e0
	}
	mg = 0
	mh = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, mh, 16945959)
	a = m.M
	cr = mg
a0:
	N = cr
	goto c
e0:
	mf = Fn3057(m, at, B)
	a = m.M
	N = mf
	goto c
eZ:
	me = Fn3056(m, at, B)
	a = m.M
	N = me
	goto c
eY:
	switch B {
	case 0:
		cr = 20276568
		goto a0
	case 1:
		goto e1
	default:
	}
	co = at + B
	aV = at
e2:
	h7 = 127
	if uint32(co) <= uint32(aV) {
		cq = h7
		goto a1
	}
	if aV&3 == 0 {
		goto e3
	}
	cp = aV
e4:
	mc = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	if -1 < mc {
		aV = cp + 1
		goto e2
	}
e5:
	cq = 255
a1:
	aD = Fn3041(m, B, cq)
	a = m.M
	if aD != 0 {
		goto e6
	}
	N = 0
	goto c
e1:
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	h5 = h4 & 255
	if h4 < 0 {
		goto e7
	}
	h6 = h5*24 + 20303428
e8:
	N = h6
	goto c
e7:
	h6 = h5<<5 + 20302404
	goto e8
e3:
	aW = aV
e9:
	h8 = aW + 4
	if uint32(co) < uint32(h8) {
		goto fa
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if mb&-2139062144 == 0 {
		aW = h8
		goto e9
	}
	goto e5
fa:
	if aW == co {
		cq = h7
		goto a1
	}
	cp = aW
	goto e4
e6:
	h9 = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	if h9&32 == 0 {
		goto fb
	}
	if h9&64 != 0 {
		goto fc
	}
	ia = 28
fd:
	ib = aD + ia
fe:
	if B == 0 {
		cr = aD
		goto a0
	}
	base.MemoryCopy(m, ib, at, B)
	N = aD
	goto c
fb:
	md = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	ib = md
	goto fe
fc:
	ia = 20
	goto fd
bA:
	if Z == 0 {
		goto C
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	mn = Fn1566(m, mm, Z)
	a = m.M
	if mn <= -1 {
		goto ff
	}
	ig = Z
fg:
	b = ig
	goto a
C:
	ig = 0
	goto fg
ff:
	id = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < id {
		goto C
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ie
	if ie != 0 {
		goto C
	}
	Fn2143(m, Z)
	a = m.M
	goto C
}
func Fn9218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dM, b, aL, dN, dO, dP, dQ, ar, aM, bt, dR, bu, bv, bw, bx, by int32
	var bz, dS, aN, aO, bA, bB, bC, dT, bD, dU, dV, dW, n, dX, dY, bE int32
	var bF, as, bG, dZ, d0, d1, bH, aP, Z, d2, d3, bI, ah, bJ, at, bK int32
	var d4, K, d5, r, bL, bM, d6, bN, d7, d8, bO, bP, d9, aQ, ea, eb int32
	var bQ, ec, aa, ed, ee, ef, eg, eh, bR, bS, au, ei, ej, ek, el, bT int32
	var bU, bV, av, aR, bW, aS, bX, aT, aU, bY, aV, bZ, b0, aW, b1, aX int32
	var b2, b3, b4, em, b5, b6, b7, en, b8, b9, ca, eo, cb, cc, ep, ai int32
	var aj, cd, aY, aZ, ce, a0, cf, cg, ch, ci, a1, cj, ck, eq, er, aw int32
	var es, ax, a2, cl, a3, cm, a4, a5, cn, a6, co, cp, a7, cq, a8, cr int32
	var cs, ct, et, cu, cv, cw, eu, cx, cy, cz, ev, cA, cB, ew, cC, ex int32
	var ey, ez, a9, ba, bb, cD, am, cE, eA, o, eB, j, eC, eD, eE, cF int32
	var eF, eG, eH, eI, ab, cG, eJ, eK, eL, cH, cI, eM, cJ, cK, eN, eO int32
	var eP, eQ, eR, eS, p, eT, k, eU, eV, eW, cL, eX, eY, eZ, e0, ac int32
	var cM, e1, e2, e3, cN, cO, e4, cP, cQ, e5, e6, e7, e8, q, e9, l int32
	var fa, fb, fc, cR, fd, fe, ff, fg, ad, cS, fh, fi, fj, cT, cU, fk int32
	var cV, cW, fl, fm, fn, ak, cX, cY, cZ, ay, bc, c0, bd, c1, be, bf int32
	var c2, bg, c3, c4, bh, c5, bi, c6, c7, c8, fo, c9, da, db, fp, dc int32
	var dd, de, fq, df, dg, fr, dh, an, di, fs, dj, bj, az, ft, dk, bk int32
	var fu, fv, fw, dl, aA, bl, bm, bn, dm, dn, fx, fy, fz, aB, do, dp int32
	var aC, fA, fB, dq, dr, ao, fC, fD, ds, dt, fE, bo, ae, af, ag, du int32
	var dv, y, s, t, fF, fG, dw, aD, dx, dy, fH, al, fI, fJ, dz, fK int32
	var fL int32
	var fM, fN, fO, ap, aq, c, d, e, f, g, h, i, z, L, A, aE int64
	var dA, B, N, dB, C, O, u, D, aF, P, aG, dC, E, Q, dD, F int64
	var R, v, S, G, T, H, U, w, V, I, W, J, X, x, Y, fP int64
	var bp, fQ, dE, dF, aH, fR, bq, fS, dG, dH, aI, fT, fU, br, fV, dI int64
	var dJ, aJ, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var bs, gr, dK, dL, aK, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	_, _, _, _, _, _ = dR, ef, eC, eU, fa, fK
	dM = m.G0
	b = dM - 448
	m.G0 = b
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	if aL <= -1 {
		goto x
	}
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aL + 1
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dO == dN {
		goto y
	}
	dP = 0
	dQ = m.G0
	ar = dQ - 16
	m.G0 = ar
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aM == 1 {
		goto z
	}
	bt = aM
A:
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(bt)
	if aM != 1 {
		goto h
	}
	dR = 0
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bv = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(ar)+15)) = uint8(bu)
	if bu == bv {
		goto B
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	if bx == bw {
		goto C
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	dS = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[33])) = by
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(by)
	aN = bw
D:
	aO = *(*int32)(unsafe.Add(a, uint32(bz+aN)))
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bB
	if bB != 0 {
		goto l
	}
	Fn2143(m, aO)
	a = m.M
l:
	bC = aN + 4
	if bx<<2 != bC {
		aN = bC
		goto D
	}
	if dS == 0 {
		goto h
	}
	Fn12724(m, bz)
	a = m.M
h:
	m.G0 = ar + 16
y:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn8604(m, b+40, 19593980, l1, l2, b+8, 3)
	a = m.M
	fM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if fM != 1 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = dW
	s = dU
	t = dV
a:
	if y != 1 {
		goto F
	}
	if t != 0 {
		goto G
	}
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[5]))
	dw = fG + 88
	aD = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = s
	if aD == fF {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dy
	if dy != 0 {
		goto f
	}
	Fn2143(m, aD)
	a = m.M
f:
	dz = 0
H:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fL + -1
	m.G0 = b + 448
	return dz
e:
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		y = ae
		s = af
		t = ag
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dv
	if dv != 0 {
		y = ae
		s = af
		t = ag
		goto a
	}
	Fn2143(m, n)
	a = m.M
	y = ae
	s = af
	t = ag
	goto a
I:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fE = m.G0
	bo = fE - 16
	m.G0 = bo
	if aL != -1 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, bo+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bt = dP
	goto A
C:
	dT = 0
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(dT)
	goto h
B:
	Fn10196(m, ar+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto M
	}
	dX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+87)))
	if dY&32 != 0 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < bE {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = bE + 1
O:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bF + 1
P:
	as = Fn12722(m, 8)
	a = m.M
	if as == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 20191392
	*(*int32)(unsafe.Add(a, uint32(as))) = n
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bG)
	Fn8637(m, b+120, 19593935, 6, b+40)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	y = d1
	s = dZ
	t = d0
	goto a
Q:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aB = b + 40
	do = *(*int32)(unsafe.Add(a, uint32(aB)+56))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp + -1
	if dp != 1 {
		goto R
	}
	Fn8858(m, b+96)
	a = m.M
R:
	Fn9217(m, aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+60))
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[30]))
	if fA < fB {
		goto S
	}
	Fn8596(m, aC)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if ao == 0 {
		goto g
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[30]))
	if fC < fD {
		goto T
	}
	Fn8596(m, ao)
	a = m.M
U:
	y = fz
	s = fx
	t = fy
	goto a
m:
	bl = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dm {
		y = bn
		s = bl
		t = bm
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dn
	if dn != 0 {
		y = bn
		s = bl
		t = bm
		goto a
	}
	Fn2143(m, n)
	a = m.M
	y = bn
	s = bl
	t = bm
	goto a
j:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bM == bL {
		goto V
	}
	Fn8682(m, b+40, bM)
	a = m.M
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if d6 != 0 {
		goto W
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(bN)
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(d7)
	bO = bN
X:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = n
	bP = *(*int32)(unsafe.Add(a, _consts[37]))
	if bP != 0 {
		aQ = bP
		goto Y
	}
	d9 = Fn8639(m)
	a = m.M
	aQ = d9
Y:
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bQ = *(*int32)(unsafe.Add(a, _consts[38]))
	if bQ != 0 {
		aa = bQ
		goto Z
	}
	ec = Fn8640(m)
	a = m.M
	aa = ec
Z:
	ed = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	ee = m.T0[ed].(func(*base.Module, int32) int32)(m, eb)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(bO)
	ef = 0
	fN = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fN
	fO = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fO
	ap = *(*int64)(unsafe.Add(a, uint32(aa+8)))
	aq = ap ^ base.I64_extend_i32_u(ee)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	z = -6364136223846793006
	L = (aq<<(uint(c)%64) | aq&d<<(uint(e)%64) | (aq&f<<(uint(g)%64) | aq&h<<(uint(i)%64)) | (int64(uint64(ap)>>(uint(i)%64))&h | int64(uint64(ap)>>(uint(g)%64))&f | (int64(uint64(ap)>>(uint(e)%64))&d | int64(uint64(ap)>>(uint(c)%64))))) * z
	A = 3278503208170049880
	aE = L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64)))) ^ aq*A
	dA = *(*int64)(unsafe.Add(a, uint32(aa)+56))
	B = aE ^ dA
	N = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * z
	dB = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	C = B*A ^ (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) ^ dB
	O = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * z
	u = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ C*A
	D = *(*int64)(unsafe.Add(a, uint32(aa)))
	aF = D ^ -1
	P = (u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))) * aF
	aG = D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(P<<(uint(c)%64)|P&d<<(uint(e)%64)|(P&f<<(uint(g)%64)|P&h<<(uint(i)%64))|(int64(uint64(P)>>(uint(i)%64))&h|int64(uint64(P)>>(uint(g)%64))&f|(int64(uint64(P)>>(uint(e)%64))&d|int64(uint64(P)>>(uint(c)%64))))^u*aG, u)
	dC = *(*int64)(unsafe.Add(a, uint32(aa)+48))
	E = aE ^ dC
	Q = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * z
	dD = *(*int64)(unsafe.Add(a, uint32(aa)+40))
	F = E*A ^ (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) ^ dD
	R = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * z
	v = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ F*A
	S = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^v*aG, v)
	G = aE ^ dD
	T = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * z
	H = dA ^ (G*A ^ (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))))
	U = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * z
	w = U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64)))) ^ H*A
	V = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(V<<(uint(c)%64)|V&d<<(uint(e)%64)|(V&f<<(uint(g)%64)|V&h<<(uint(i)%64))|(int64(uint64(V)>>(uint(i)%64))&h|int64(uint64(V)>>(uint(g)%64))&f|(int64(uint64(V)>>(uint(e)%64))&d|int64(uint64(V)>>(uint(c)%64))))^w*aG, w)
	I = aE ^ dB
	W = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * z
	J = dC ^ (I*A ^ (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))))
	X = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * z
	x = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64)))) ^ J*A
	Y = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * aF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(Y<<(uint(c)%64)|Y&d<<(uint(e)%64)|(Y&f<<(uint(g)%64)|Y&h<<(uint(i)%64))|(int64(uint64(Y)>>(uint(i)%64))&h|int64(uint64(Y)>>(uint(g)%64))&f|(int64(uint64(Y)>>(uint(e)%64))&d|int64(uint64(Y)>>(uint(c)%64))))^x*aG, x)
	eg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+87)))
	if eh&32 != 0 {
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < bR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = bR + 1
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
ac:
	au = Fn12722(m, 8)
	a = m.M
	if au == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 20191392
	*(*int32)(unsafe.Add(a, uint32(au))) = n
	bT = 1
	bU = 19767084
	bV = au
ad:
	av = b + 40
	aR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aR == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bW == 0 {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	fP = *(*int64)(unsafe.Add(a, uint32(aS)))
	bX = bW
	aT = aS
	aU = aS + 8
	bp = (fP ^ -1) & -9187201950435737472
af:
	if bp != 0 {
		aW = aT
		b1 = aU
		aH = bp
		goto ag
	}
	bY = aT
	aV = aU
ah:
	bZ = aV + 8
	b0 = bY + -96
	fQ = *(*int64)(unsafe.Add(a, uint32(aV)))
	dE = -9187201950435737472
	dF = fQ & dE
	if dF == dE {
		bY = b0
		aV = bZ
		goto ah
	}
	aW = b0
	b1 = bZ
	aH = dF ^ -9187201950435737472
ag:
	aX = aW + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(aH)))>>3))*12
	b2 = aX + -12
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 + -1
	if b4 != 1 {
		goto ai
	}
	em = *(*int32)(unsafe.Add(a, uint32(b2)))
	Fn8870(m, em)
	a = m.M
ai:
	b5 = aX + -8
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7 + -1
	if b7 != 1 {
		goto aj
	}
	en = *(*int32)(unsafe.Add(a, uint32(b5)))
	Fn8920(m, en)
	a = m.M
aj:
	b8 = aX + -4
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca + -1
	if ca != 1 {
		goto ak
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b8)))
	Fn8871(m, eo)
	a = m.M
ak:
	cb = bX + -1
	if cb != 0 {
		bX = cb
		aT = aW
		aU = b1
		bp = (aH + -1) & aH
		goto af
	}
ae:
	cc = aR * 12 & -8
	if cc+aR == -25 {
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn12724(m, ep-cc+-16)
	a = m.M
n:
	ae = bT
	af = bU
	ag = bV
	goto e
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	r = b + 4
	goto j
M:
	d4 = m.G0
	K = d4 - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 19760532
	d5 = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+28)) = uint16(d5)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19760612
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = K + 12
	Fn11141(m, K+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bH + 1
am:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == aP {
		r = aP
		goto j
	}
	if Z == 20199788 {
		r = 0
		goto j
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+87)))
	if d3&32 != 0 {
		goto al
	}
	bI = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < bI {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = bI + 1
an:
	ah = b + 40
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bJ + 1
ao:
	at = Fn12721(m, 8)
	a = m.M
	if at != 0 {
		goto ap
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8637(m, b+160, 19778076, 6, b+40)
	a = m.M
	aA = b + 152
	goto m
ap:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 20191392
	*(*int32)(unsafe.Add(a, uint32(at))) = Z
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(ah)+28)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bK)
	goto aq
W:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gC
	Fn8637(m, b+200, 19593941, 13, b+240)
	a = m.M
	aA = b + 192
	goto m
V:
	d8 = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(d8)
	bO = 1
	goto X
ar:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd == 0 {
		goto o
	}
	fR = *(*int64)(unsafe.Add(a, uint32(aj)))
	aY = aj + 8
	aZ = aj
	ce = cd
	bq = (fR ^ -1) & -9187201950435737472
as:
	if bq != 0 {
		ci = aY
		a1 = aZ
		aI = bq
		goto at
	}
	a0 = aY
	cf = aZ
au:
	cg = a0 + 8
	ch = cf + -96
	fS = *(*int64)(unsafe.Add(a, uint32(a0)))
	dG = -9187201950435737472
	dH = fS & dG
	if dH == dG {
		a0 = cg
		cf = ch
		goto au
	}
	ci = cg
	a1 = ch
	aI = dH ^ -9187201950435737472
at:
	cj = 3
	ck = a1 + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(aI)))>>(uint(cj)%32)))*12
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ck + -12
	eq = *(*int32)(unsafe.Add(a, uint32(ck+-8)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+12)))
	if er == cj {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = base.I64_extend_i32_u(int32(4678))<<32 | base.I64_extend_i32_u(b+328)
	Fn8586(m, b+408, 16953385, b+368)
	a = m.M
	aw = Fn12722(m, 12)
	a = m.M
	if aw == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = es
	fT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(aw))) = fT
	ax = b + 40
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a2 == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if cl == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	fU = *(*int64)(unsafe.Add(a, uint32(a3)))
	cm = cl
	a4 = a3
	a5 = a3 + 8
	br = (fU ^ -1) & -9187201950435737472
ax:
	if br != 0 {
		a7 = a4
		cq = a5
		aJ = br
		goto ay
	}
	cn = a4
	a6 = a5
az:
	co = a6 + 8
	cp = cn + -96
	fV = *(*int64)(unsafe.Add(a, uint32(a6)))
	dI = -9187201950435737472
	dJ = fV & dI
	if dJ == dI {
		cn = cp
		a6 = co
		goto az
	}
	a7 = cp
	cq = co
	aJ = dJ ^ -9187201950435737472
ay:
	a8 = a7 + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(aJ)))>>3))*12
	cr = a8 + -12
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct + -1
	if ct != 1 {
		goto aA
	}
	et = *(*int32)(unsafe.Add(a, uint32(cr)))
	Fn8870(m, et)
	a = m.M
aA:
	cu = a8 + -8
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw + -1
	if cw != 1 {
		goto aB
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cu)))
	Fn8920(m, eu)
	a = m.M
aB:
	cx = a8 + -4
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz + -1
	if cz != 1 {
		goto aC
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cx)))
	Fn8871(m, ev)
	a = m.M
aC:
	cA = cm + -1
	if cA != 0 {
		cm = cA
		a4 = a7
		a5 = cq
		br = (aJ + -1) & aJ
		goto ax
	}
aw:
	cB = a2 * 12 & -8
	if cB+a2 == -25 {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn12724(m, ew-cB+-16)
	a = m.M
p:
	a9 = 1
	ba = 19579144
	bb = aw
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD + -1
	if cD != 1 {
		ae = a9
		af = ba
		ag = bb
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+236)))
	Fn8861(m, am+8)
	a = m.M
	if am == -1 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cE + -1
	if cE != 1 {
		goto q
	}
	Fn12724(m, am)
	a = m.M
q:
	ae = a9
	af = ba
	ag = bb
	goto e
aa:
	Fn9219(m, b+240, b+232, r, b+40)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ei != 1 {
		goto ar
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+268))
	el = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bT = el
	bU = ej
	bV = ek
	goto ad
aE:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = fZ
	eA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eA
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aj
	o = b + 288
	eB = m.G0
	j = eB - 64
	m.G0 = j
	if r == 0 {
		goto aF
	}
	eC = 0
	f1 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = f1
	eD = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 63
	if eD == 2 {
		cF = 20515828
		goto aG
	}
	eE = Fn8644(m, 20515824, j+4)
	a = m.M
	cF = eE
aG:
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	eG = *(*int32)(unsafe.Add(a, uint32(cF)))
	Fn9332(m, j+16, eF, eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if eH == 0 {
		goto aH
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = f5
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(eI)
b:
	m.G0 = j + 64
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if eP == 0 {
		goto aI
	}
	ak = b + 296
k:
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ay = b + 240
	bc = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bc == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if c0 == 0 {
		goto aJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ay)))
	gq = *(*int64)(unsafe.Add(a, uint32(bd)))
	c1 = c0
	be = bd
	bf = bd + 8
	bs = (gq ^ -1) & -9187201950435737472
aK:
	if bs != 0 {
		bh = be
		c5 = bf
		aK = bs
		goto aL
	}
	c2 = be
	bg = bf
aM:
	c3 = bg + 8
	c4 = c2 + -96
	gr = *(*int64)(unsafe.Add(a, uint32(bg)))
	dK = -9187201950435737472
	dL = gr & dK
	if dL == dK {
		c2 = c4
		bg = c3
		goto aM
	}
	bh = c4
	c5 = c3
	aK = dL ^ -9187201950435737472
aL:
	bi = bh + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(aK)))>>3))*12
	c6 = bi + -12
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8 + -1
	if c8 != 1 {
		goto aN
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c6)))
	Fn8870(m, fo)
	a = m.M
aN:
	c9 = bi + -8
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = db + -1
	if db != 1 {
		goto aO
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c9)))
	Fn8920(m, fp)
	a = m.M
aO:
	dc = bi + -4
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de + -1
	if de != 1 {
		goto aP
	}
	fq = *(*int32)(unsafe.Add(a, uint32(dc)))
	Fn8871(m, fq)
	a = m.M
aP:
	df = c1 + -1
	if df != 0 {
		c1 = df
		be = bh
		bf = c5
		bs = (aK + -1) & aK
		goto aK
	}
aJ:
	dg = bc * 12 & -8
	if dg+bc == -25 {
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ay)))
	Fn12724(m, fr-dg+-16)
	a = m.M
r:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = dh + -1
	if dh != 1 {
		ae = cZ
		af = cX
		ag = cY
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+236)))
	Fn8861(m, an+8)
	a = m.M
	if an == -1 {
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = di + -1
	if di != 1 {
		goto s
	}
	Fn12724(m, an)
	a = m.M
s:
	ae = cZ
	af = cX
	ag = cY
	goto e
o:
	if aj != 0 {
		goto aE
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = ez
	ba = ex
	bb = ey
	goto aD
av:
	cC = ce + -1
	if cC != 0 {
		aY = ci
		aZ = a1
		ce = cC
		bq = (aI + -1) & aI
		goto as
	}
	goto o
aF:
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(eO)
	goto b
aH:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ab == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	cG = Fn3113(m, ab, j+4)
	a = m.M
	if cG != 0 {
		goto aR
	}
	Fn8611(m, j+24)
	a = m.M
	f6 = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(j)+36))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(j)+44))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = f8
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(j)+24))
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eK
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI == 0 {
		goto t
	}
	goto b
aQ:
	eN = 0
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(eN)
	goto b
t:
	Fn2143(m, ab)
	a = m.M
	goto b
aR:
	eM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn8692(m, o, cG, eM)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto b
	}
	goto t
aS:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+409)))
	dj = e8<<8 | fs<<16 | eS
	bj = 0
	if r == bj {
		bk = bj
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	ft = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if ft == 0 {
		bk = bj
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dk {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dk + 1
aT:
	bk = az
u:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gt
	fu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+248))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint16)(unsafe.Add(a, uint32(b)+105)) = uint16(dj)
	fv = int32(uint32(dj) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+107))) = uint8(fv)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1024
	gx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	Fn8594(m, b+240, 20218840, l0)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fw != 0 {
		goto Q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	base.MemoryCopy(m, dl+8, b+40, int32(72))
	dz = dl
	goto H
aI:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	Fn9222(m, b+328, r)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	if eR != 0 {
		ak = b + 336
		goto k
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+329)))
	p = b + 368
	eT = m.G0
	k = eT - 64
	m.G0 = k
	if r == 0 {
		goto aU
	}
	eU = 0
	f9 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = f9
	eV = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 63
	if eV == 2 {
		cL = 20516084
		goto aV
	}
	eW = Fn8644(m, 20516080, k+4)
	a = m.M
	cL = eW
aV:
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	eY = *(*int32)(unsafe.Add(a, uint32(cL)))
	Fn9332(m, k+16, eX, eY)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if eZ == 0 {
		goto aW
	}
	ga = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = gd
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(e0)
c:
	m.G0 = k + 64
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+368)))
	if e7 == 0 {
		goto aX
	}
	ak = b + 376
	goto k
aU:
	e6 = 0
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(e6)
	goto c
aW:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ac == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	cM = Fn3113(m, ac, k+4)
	a = m.M
	if cM != 0 {
		goto aZ
	}
	Fn8611(m, k+24)
	a = m.M
	ge = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(k)+44))
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = gg
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e2
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cN {
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	if cO == 0 {
		goto v
	}
	goto c
aY:
	e5 = 0
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(e5)
	goto c
v:
	Fn2143(m, ac)
	a = m.M
	goto c
aZ:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn8693(m, p, cM, e4)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto c
	}
	goto v
aX:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+369)))
	q = b + 408
	e9 = m.G0
	l = e9 - 64
	m.G0 = l
	if r == 0 {
		goto a0
	}
	fa = 0
	gh = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gh
	fb = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 63
	if fb == 2 {
		cR = 20514708
		goto a1
	}
	fc = Fn8644(m, 20514704, l+4)
	a = m.M
	cR = fc
a1:
	fd = *(*int32)(unsafe.Add(a, uint32(r)))
	fe = *(*int32)(unsafe.Add(a, uint32(cR)))
	Fn9332(m, l+16, fd, fe)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ff == 0 {
		goto a2
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gl
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(fg)
d:
	m.G0 = l + 64
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	if fn != 1 {
		goto aS
	}
	ak = b + 416
	goto k
a0:
	fm = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(fm)
	goto d
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ad == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	cS = Fn3113(m, ad, l+4)
	a = m.M
	if cS != 0 {
		goto a4
	}
	Fn8611(m, l+24)
	a = m.M
	gm = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l)+36))
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l)+44))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = gp
	fh = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fi
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU == 0 {
		goto w
	}
	goto d
a3:
	fl = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(fl)
	goto d
w:
	Fn2143(m, ad)
	a = m.M
	goto d
a4:
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn8695(m, q, cS, fk)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto d
	}
	goto w
S:
	dq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dq {
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dr
	if dr != 0 {
		goto i
	}
	Fn2143(m, aC)
	a = m.M
	goto i
g:
	goto U
T:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto g
	}
	Fn2143(m, ao)
	a = m.M
	goto g
L:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	fI = *(*int32)(unsafe.Add(a, uint32(s+4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	Fn8562(m, t, fI, fJ)
	a = m.M
	goto f
F:
	fH = m.G0
	al = fH - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(al))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(al)
	Fn8589(m, 16780778, al+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dM, b, Y, dN, r, s, t, a7, dO, dP, dQ, a8, dR, dS, y, a9 int32
	var ba, dT, dU, dV, dW, Z, aT, bb, dX, bc, dY, dZ, z, bd, d0, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, d1, d2, d3, aU, o int32
	var bq, br, bs, bt, aV, bu, d4, bv, d5, f, u, d6, d7, bw, ah, d8 int32
	var d9, ea, eb, G, bx, by, ec, ed, ee, ef, ai, bz, eg, bA, h, eh int32
	var aW, bB, ei, ej, bC, ek, el, em, en, eo, bD, bE, bF, bG, aX, bH int32
	var ep, bI, eq, er, aY, es, aZ, aj, et, eu, ev, H, ak, bJ, bK, bL int32
	var ew, ex, bM, al, ey, ez, eA, eB, I, bN, bO, eC, eD, eE, eF, am int32
	var bP, eG, bQ, i, eH, J, an, bR, eI, eJ, eK, eL, bS, eM, eN, A int32
	var bT, bU, eO, eP, eQ, eR, bV, a0, eS, eT, eU, a1, ao, eV, eW, eX int32
	var K, ap, bW, aq, eY, L, ar, bX, eZ, e0, e1, e2, a2, as, e3, e4 int32
	var e5, N, at, bY, e6, bZ, b0, b1, b2, e7, au, e8, b3, b4, b5, b6 int32
	var aa, B, e9, fa, av, ab, fb, fc, ac, ad, a3, b7, p, fd, fe, ff int32
	var b8, fg, fh, C, b9, ca, fi, fj, fk, fl, cb, fm, fn, v, fo, fp int32
	var cc, aw, fq, fr, fs, ft, O, cd, ce, fu, fv, fw, fx, ax, cf, fy int32
	var cg, j, fz, P, ay, ch, az, fA, fB, fC, fD, fE, ci, fF, fG, D int32
	var cj, ck, fH, fI, fJ, fK, cl, fL, fM, k, fN, fO, cm, aA, fP, fQ int32
	var fR, fS, Q, cn, co, fT, fU, fV, fW, aB, cp, fX, cq, l, fY, fZ int32
	var f0, f1, cr, f2, f3, E, cs, ct, f4, f5, f6, f7, cu, f8, f9, ae int32
	var ga, gb, cv, aC, gc, gd, ge, gf, R, cw, cx, gg, gh, gi, gj, aD int32
	var cy, gk, cz, n, gl, S, aE, cA, aF, gm, gn, gp, gq, cB, gr, gs int32
	var F, cC, cD, gt, gu, gv, gw, cE, gx, gy, q, gz, a4, aG, gA, gB int32
	var gC, T, aH, cF, gD, gE, gF, cG, cH, gG, d, gH, gI, aI, gJ, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, U, gK, V, cQ, aJ, gL, gM, gN, aK int32
	var cR, gO, gP, w, aL, cS, gQ, c, cT, gR, gS, gT, gU, cU, a5, cV int32
	var af, cW, gV, e, gW, gX, aM, gY, cX, cY, cZ, c0, ag, gZ, g0, W int32
	var g1, aN, g2, g3, g4, aO, g5, c1, c2, c3, c4, c5, c6, X, aP, c7 int32
	var aQ, g6, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, g7, g8 int32
	var g9, ha, dk, dl, hb, hc, dm, aR, hd, dn, do, x, dp, dq, he, hf int32
	var hg, g, hh, aS, dr, ds, a6, dt, du int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, dv, dw, dx, dy, hs, ht int64
	var hu, hv, hw, hx, hy, hz, dz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, dA, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int64
	var dB, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, dC, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, jg, jh, ji, jj, jk, dD, dE, dF, dG, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, jv, jw, jx, jy, dH, jz, dI, dJ, dK, dL, jA, jB int64
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU int64
	_, _, _, _, _, _ = dO, eJ, fd, fC, fZ, gn
	dM = m.G0
	b = dM - 400
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if Y == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if dN != 0 {
		goto Y
	}
	Fn10350(m, b+272, l1, l2, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+280))
	s = *(*int32)(unsafe.Add(a, uint32(b)+284))
	t = *(*int32)(unsafe.Add(a, uint32(b)+276))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if a7 == -1 {
		goto Z
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = Y
a:
	m.G0 = b + 400
	return
o:
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= dp {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dp + 1
aa:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hg = m.G0
	g = hg - 112
	m.G0 = g
	if dq == 0 {
		goto i
	}
	Fn9184(m, g, x, dq, hf)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(g)))
	if hh == 0 {
		goto ab
	}
	jM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = jP
	Fn10410(m, g+72, g+40, he)
	a = m.M
	jQ = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jQ
	aS = g + 80
	jR = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jU
	dr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dr {
		goto l
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ds
	if ds != 0 {
		goto l
	}
	Fn2143(m, x)
	a = m.M
l:
	m.G0 = g + 112
	goto c
e:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dm = m.T0[hc].(func(*base.Module, int32) int32)(m, hb)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(dm)))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(dm))) = hd
	if aR == 0 {
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dn {
		goto c
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = do
	if do != 0 {
		goto c
	}
	Fn2143(m, aR)
	a = m.M
	goto c
f:
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[30]))
	if g9 < ha {
		goto ac
	}
	Fn8596(m, z)
	a = m.M
	goto e
p:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if g7 != 2 {
		goto ad
	}
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(g8)
ad:
	Fn10354(m, l0, l1, l2, 0, l3)
	a = m.M
	goto a
d:
	fd = 0
	is = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = is
	fe = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if fe == 2 {
		cb = 20513308
		goto ae
	}
	ff = 20513304
	b8 = b + 272
	fg = 0
	fh = m.G0
	C = fh - 32
	m.G0 = C
	b9 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fg
	ca = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = b9
	fi = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fi
	it = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = it
	fj = *(*int32)(unsafe.Add(a, _consts[48]))
	if fj != 2 {
		goto af
	}
	Fn4272(m, ca)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = b9
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fl == fk {
		goto q
	}
	Fn8558(m)
	a = m.M
q:
	m.G0 = C + 32
	cb = 20513308
ae:
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	fn = *(*int32)(unsafe.Add(a, uint32(cb)))
	v = Fn2166(m, fm, fn)
	a = m.M
	if v != 0 {
		goto ag
	}
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = fp + 88
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fo
	if aw == 0 {
		goto ah
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fr = *(*int32)(unsafe.Add(a, _consts[51]))
	if fr == 2 {
		goto ai
	}
	fs = 0
	ft = m.G0
	O = ft - 16
	m.G0 = O
	cd = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fs
	ce = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b + 399
	fu = *(*int32)(unsafe.Add(a, _consts[51]))
	if fu != 2 {
		goto aj
	}
	Fn4272(m, ce)
	a = m.M
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cd
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fw == fv {
		goto r
	}
	Fn8558(m)
	a = m.M
r:
	m.G0 = O + 16
ai:
	fx = *(*int32)(unsafe.Add(a, _consts[52]))
	if fq == fx {
		goto ak
	}
	ax = b + 64
	cf = 0
	fy = m.G0
	cg = 48
	j = fy - cg
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cf)
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(fz)
	Fn11410(m, j+36, j+47)
	a = m.M
	iu = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(ax))) = ix
	m.G0 = j + cg
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = b + 64
	iy = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iF
	fA = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fA
	goto a
am:
	Fn8565(m, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8565(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = Fn10352(m, l2, b6)
	a = m.M
	if b5 == 0 {
		goto ao
	}
	if aa != 0 {
		goto s
	}
	B = Fn10352(m, l2, b5)
	a = m.M
	if B == 0 {
		goto p
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if e9 != 2 {
		p = B
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(B)))
	av = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ab {
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ab + 1
	if ab == 1073741823 {
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ab
	if ab != 0 {
		p = B
		goto d
	}
	Fn2143(m, av)
	a = m.M
	p = B
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = 0
	o = Fn2623(m, 20214736, aU)
	a = m.M
	if o == aU {
		f = aU
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(o+20))) = o + 32
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+3836)))
	bs = br + 4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aV = o + -8
	*(*int32)(unsafe.Add(a, uint32(bt))) = aV
	bu = o + -4
	d4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt | d4&3
	bv = bq + 3824
	d5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = br
	*(*int32)(unsafe.Add(a, uint32(bs))) = aV
	f = o
aq:
	if d3 == d2 {
		goto ar
	}
	u = b + 320
	if f != 0 {
		goto as
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = d7 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = d6
	if ah == 0 {
		goto at
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d9 = *(*int32)(unsafe.Add(a, _consts[51]))
	if d9 == 2 {
		goto au
	}
	ea = 0
	eb = m.G0
	G = eb - 16
	m.G0 = G
	bx = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ea
	by = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 399
	ec = *(*int32)(unsafe.Add(a, _consts[51]))
	if ec != 2 {
		goto av
	}
	Fn4272(m, by)
	a = m.M
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bx
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ee == ed {
		goto t
	}
	Fn8558(m)
	a = m.M
t:
	m.G0 = G + 16
au:
	ef = *(*int32)(unsafe.Add(a, _consts[52]))
	if d8 == ef {
		goto an
	}
	ai = b + 320
	bz = 0
	eg = m.G0
	bA = 48
	h = eg - bA
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(bz)
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eh)
	Fn11410(m, h+36, h+47)
	a = m.M
	hw = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = hz
	m.G0 = h + bA
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hJ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hQ
	eI = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eI
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Fn10351(m, b+272, Y, b+12, b+16, b+20)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if hr != 1 {
		goto aw
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dy
	hs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = dx
	ht = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dw
	hu = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = dv
	hv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hv
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d0
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto u
	}
	Fn2143(m, s)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto v
	}
	Fn2143(m, r)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto c
	}
	Fn2143(m, t)
	a = m.M
	goto c
Y:
	dO = 0
	hl = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = hl
	dP = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if dP == 2 {
		Z = 20508132
		goto ax
	}
	dQ = 20508128
	a8 = b + 272
	dR = 0
	dS = m.G0
	y = dS - 32
	m.G0 = y
	a9 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = dR
	ba = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = a9
	dT = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dT
	hm = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = hm
	dU = *(*int32)(unsafe.Add(a, _consts[50]))
	if dU != 2 {
		goto ay
	}
	Fn4272(m, ba)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = a9
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dW == dV {
		goto w
	}
	Fn8558(m)
	a = m.M
w:
	m.G0 = y + 32
	Z = 20508132
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	bb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bb {
		bc = aT
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bb + 1
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	bc = dX
az:
	dY = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4894
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10260(m, b+272, dZ+8, l2, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bd == -1 {
		goto ap
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	goto e
ay:
	Fn8666(m, dQ, y+8)
	a = m.M
	goto w
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto x
	}
	Fn2143(m, s)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto y
	}
	Fn2143(m, r)
	a = m.M
y:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto z
	}
	Fn2143(m, t)
	a = m.M
z:
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	x = d1
	goto o
aA:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto A
	}
	Fn2143(m, f)
	a = m.M
A:
	e7 = 0
	au = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e7 < e8 {
		goto aB
	}
	Fn8596(m, au)
	a = m.M
aC:
	Fn10333(m, b+24)
	a = m.M
	x = a0
	goto o
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto f
	}
	Fn2143(m, f)
	a = m.M
	goto f
aD:
	e0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	e1 = Fn2179(m, a0, e0, z, 0)
	a = m.M
	if e1 != -1 {
		goto aA
	}
	e2 = m.G0
	a2 = e2 - 16
	m.G0 = a2
	as = Fn4124(m)
	a = m.M
	if as == 0 {
		dB = 0
		goto aE
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e4 = *(*int32)(unsafe.Add(a, _consts[51]))
	if e4 == 2 {
		goto aF
	}
	Fn8559(m, a2+15)
	a = m.M
aF:
	e5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if e3 == e5 {
		goto aG
	}
	Fn8560(m, b+280, as)
	a = m.M
	dB = 1
aE:
	*(*int64)(unsafe.Add(a, uint32(b+272))) = dB
	m.G0 = a2 + 16
	ie = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if ie != 1 {
		goto aH
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ij
aI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ik = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ir
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e6
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = id
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eZ
	goto B
aJ:
	L = b + 240
	ar = Fn12721(m, 8)
	a = m.M
	if ar != 0 {
		goto aK
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = b + 360
	hY = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h5
	eY = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eY
	goto f
aL:
	K = b + 360
	ap = Fn12721(m, 8)
	a = m.M
	if ap != 0 {
		goto aM
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	eJ = 0
	hR = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = hR
	eK = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if eK == 2 {
		bV = 20506564
		goto aN
	}
	eL = 20506560
	bS = b + 272
	eM = 0
	eN = m.G0
	A = eN - 32
	m.G0 = A
	bT = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = eM
	bU = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bU
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bT
	eO = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eO
	hS = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = hS
	eP = *(*int32)(unsafe.Add(a, _consts[54]))
	if eP != 2 {
		goto aO
	}
	Fn4272(m, bU)
	a = m.M
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bT
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if eR == eQ {
		goto F
	}
	Fn8558(m)
	a = m.M
F:
	m.G0 = A + 32
	bV = 20506564
aN:
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	eS = *(*int32)(unsafe.Add(a, uint32(bV)))
	eT = Fn2179(m, a0, eS, f, 0)
	a = m.M
	if eT != -1 {
		goto aD
	}
	eU = m.G0
	a1 = eU - 16
	m.G0 = a1
	ao = Fn4124(m)
	a = m.M
	if ao == 0 {
		dA = 0
		goto aP
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eW = *(*int32)(unsafe.Add(a, _consts[51]))
	if eW == 2 {
		goto aQ
	}
	Fn8559(m, a1+15)
	a = m.M
aQ:
	eX = *(*int32)(unsafe.Add(a, _consts[52]))
	if eV == eX {
		goto aR
	}
	Fn8560(m, b+280, ao)
	a = m.M
	dA = 1
aP:
	*(*int64)(unsafe.Add(a, uint32(b+272))) = dA
	m.G0 = a1 + 16
	hT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if hT != 1 {
		goto aJ
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hX
	goto C
at:
	J = b + 320
	an = Fn12721(m, 8)
	a = m.M
	if an != 0 {
		goto aS
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if f != 0 {
		goto E
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	bM = ex + 88
	al = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ew
	if al == 0 {
		goto aL
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ez = *(*int32)(unsafe.Add(a, _consts[51]))
	if ez == 2 {
		goto aT
	}
	eA = 0
	eB = m.G0
	I = eB - 16
	m.G0 = I
	bN = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = eA
	bO = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b + 399
	eC = *(*int32)(unsafe.Add(a, _consts[51]))
	if eC != 2 {
		goto aU
	}
	Fn4272(m, bO)
	a = m.M
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bN
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if eE == eD {
		goto G
	}
	Fn8558(m)
	a = m.M
G:
	m.G0 = I + 16
aT:
	eF = *(*int32)(unsafe.Add(a, _consts[52]))
	if ey == eF {
		goto am
	}
	am = b + 360
	bP = 0
	eG = m.G0
	bQ = 48
	i = eG - bQ
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bP)
	eH = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(eH)
	Fn11410(m, i+36, i+47)
	a = m.M
	hF = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(am))) = hI
	m.G0 = i + bQ
	goto D
as:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bB == 20214736 {
		goto aV
	}
	ei = Fn2626(m, bB, 20214736)
	a = m.M
	if ei == 0 {
		goto aW
	}
aV:
	ej = Fn2469(m, f, aW)
	a = m.M
	aY = ej
H:
	if -1 < aY {
		goto E
	}
	es = m.G0
	aZ = es - 16
	m.G0 = aZ
	aj = Fn4124(m)
	a = m.M
	if aj == 0 {
		dz = 0
		goto aX
	}
	et = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eu = *(*int32)(unsafe.Add(a, _consts[51]))
	if eu == 2 {
		goto aY
	}
	Fn8559(m, aZ+15)
	a = m.M
aY:
	ev = *(*int32)(unsafe.Add(a, _consts[52]))
	if et == ev {
		goto aZ
	}
	Fn8560(m, b+280, aj)
	a = m.M
	dz = 1
aX:
	*(*int64)(unsafe.Add(a, uint32(b+272))) = dz
	m.G0 = aZ + 16
	hA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if hA != 1 {
		goto a0
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(u))) = hE
a1:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto j
	}
	Fn2143(m, f)
	a = m.M
	goto j
av:
	Fn11405(m, G+4)
	a = m.M
	goto t
aW:
	bC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bC == 20215312 {
		goto a2
	}
	ek = Fn2626(m, bC, 20215312)
	a = m.M
	if ek == 0 {
		goto I
	}
a2:
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if el != 1 {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if em != 20215312 {
		goto m
	}
	en = Fn4224(m, f)
	a = m.M
	if en != 0 {
		goto m
	}
	eo = Fn4224(m, aW)
	a = m.M
	if eo == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+3836)))
	bF = bE + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aX = f + -8
	*(*int32)(unsafe.Add(a, uint32(bG))) = aX
	bH = f + -4
	ep = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG | ep&3
	bI = bD + 3824
	eq = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = eq + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = aX
m:
	er = Fn2469(m, f, aW)
	a = m.M
	aY = er
	goto H
I:
	Fn4146(m, 16961785, 3121)
	a = m.M
	aY = -1
	goto H
aZ:
	Fn8565(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	H = b + 320
	ak = Fn12721(m, 8)
	a = m.M
	if ak != 0 {
		goto a3
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19766508
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bJ)
	goto a4
aU:
	Fn11405(m, I+4)
	a = m.M
	goto G
aS:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(an))) = 19766508
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bR)
	goto j
aO:
	Fn8666(m, eL, A+8)
	a = m.M
	goto F
aR:
	Fn8565(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	goto D
aM:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19766508
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bW)
	goto a5
aK:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ar))) = 19766508
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+28)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bX)
	goto C
aG:
	Fn8565(m, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	N = b + 208
	at = Fn12721(m, 8)
	a = m.M
	if at != 0 {
		goto a6
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	goto aI
a6:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(at))) = 19766508
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+28)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bY)
	goto a7
aB:
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	if b4 != 0 {
		goto J
	}
	Fn2143(m, au)
	a = m.M
J:
	goto aC
s:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	switch fb {
	default:
		p = aa
		goto d
	case 1:
		goto K
	case 2:
		goto a8
	}
ao:
	if aa == 0 {
		goto p
	}
	goto s
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b7 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	goto a
a8:
	fc = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	if ad == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto n
	}
	Fn2143(m, ac)
	a = m.M
n:
	if ac != b6 {
		p = aa
		goto d
	}
	goto K
af:
	Fn8666(m, ff, C+8)
	a = m.M
	goto q
g:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto a
	}
	Fn2143(m, v)
	a = m.M
	goto a
k:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto g
	}
	Fn2143(m, k)
	a = m.M
	goto g
h:
	de = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < de {
		goto k
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		goto k
	}
	Fn2143(m, q)
	a = m.M
	goto k
L:
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		goto h
	}
	Fn2143(m, w)
	a = m.M
	goto h
b:
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < da {
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = db
	if db != 0 {
		goto a
	}
	Fn2143(m, v)
	a = m.M
	goto a
ba:
	Fn8565(m, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn8565(m, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8565(m, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if fB != 0 {
		goto bc
	}
	fC = 0
	iG = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = iG
	fD = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if fD == 2 {
		cl = 20513340
		goto bd
	}
	fE = 20513336
	ci = b + 272
	fF = 0
	fG = m.G0
	D = fG - 32
	m.G0 = D
	cj = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fF
	ck = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cj
	fH = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = fH
	iH = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = iH
	fI = *(*int32)(unsafe.Add(a, _consts[56]))
	if fI != 2 {
		goto be
	}
	Fn4272(m, ck)
	a = m.M
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cj
	fK = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fK == fJ {
		goto M
	}
	Fn8558(m)
	a = m.M
M:
	m.G0 = D + 32
	cl = 20513340
bd:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)))
	k = Fn2166(m, fL, fM)
	a = m.M
	if k != 0 {
		goto bf
	}
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[5]))
	cm = fO + 88
	aA = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fN
	if aA == 0 {
		goto bg
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if fQ == 2 {
		goto bh
	}
	fR = 0
	fS = m.G0
	Q = fS - 16
	m.G0 = Q
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fR
	co = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 399
	fT = *(*int32)(unsafe.Add(a, _consts[51]))
	if fT != 2 {
		goto bi
	}
	Fn4272(m, co)
	a = m.M
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cn
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fV == fU {
		goto N
	}
	Fn8558(m)
	a = m.M
N:
	m.G0 = Q + 16
bh:
	fW = *(*int32)(unsafe.Add(a, _consts[52]))
	if fP == fW {
		goto bb
	}
	aB = b + 104
	cp = 0
	fX = m.G0
	cq = 48
	l = fX - cq
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(cp)
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(fY)
	Fn11410(m, l+36, l+47)
	a = m.M
	iI = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(aB))) = iL
	m.G0 = l + cq
bj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aF = b + 104
	iS = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iZ
	gm = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gm
	goto g
ah:
	P = b + 64
	ay = Fn12721(m, 8)
	a = m.M
	if ay != 0 {
		goto bk
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11405(m, O+4)
	a = m.M
	goto r
bk:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ay))) = 19766508
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ch)
	goto al
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	Fn10354(m, l0, l1, b+24, b+12, l3)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c8 {
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c9
	if c9 != 0 {
		goto b
	}
	Fn2143(m, ae)
	a = m.M
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aQ = b + 144
	jE = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(aQ)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jL
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g6
	goto g
bm:
	X = b + 144
	aP = Fn12721(m, 8)
	a = m.M
	if aP != 0 {
		goto bn
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	gn = 0
	i0 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = i0
	gp = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if gp == 2 {
		cE = 20513324
		goto bo
	}
	gq = 20513320
	cB = b + 272
	gr = 0
	gs = m.G0
	F = gs - 32
	m.G0 = F
	cC = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = gr
	cD = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = cD
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cC
	gt = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = gt
	i1 = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = i1
	gu = *(*int32)(unsafe.Add(a, _consts[58]))
	if gu != 2 {
		goto bp
	}
	Fn4272(m, cD)
	a = m.M
	gv = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cC
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if gw == gv {
		goto P
	}
	Fn8558(m)
	a = m.M
P:
	m.G0 = F + 32
	cE = 20513324
bo:
	gx = *(*int32)(unsafe.Add(a, uint32(p)))
	gy = *(*int32)(unsafe.Add(a, uint32(cE)))
	q = Fn2166(m, gx, gy)
	a = m.M
	if q != 0 {
		goto bq
	}
	gz = m.G0
	a4 = gz - 16
	m.G0 = a4
	aG = Fn4124(m)
	a = m.M
	if aG == 0 {
		dC = 0
		goto br
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gB = *(*int32)(unsafe.Add(a, _consts[51]))
	if gB == 2 {
		goto bs
	}
	Fn8559(m, a4+15)
	a = m.M
bs:
	gC = *(*int32)(unsafe.Add(a, _consts[52]))
	if gA == gC {
		goto bt
	}
	Fn8560(m, b+280, aG)
	a = m.M
	dC = 1
br:
	*(*int64)(unsafe.Add(a, uint32(b+272))) = dC
	m.G0 = a4 + 16
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if i2 != 1 {
		goto bu
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i6
bv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = je
	gD = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gD
	goto k
bg:
	S = b + 104
	aE = Fn12721(m, 8)
	a = m.M
	if aE != 0 {
		goto bw
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	fZ = 0
	iM = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = iM
	f0 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 399
	if f0 == 2 {
		cu = 20508132
		goto bx
	}
	f1 = 20508128
	cr = b + 272
	f2 = 0
	f3 = m.G0
	E = f3 - 32
	m.G0 = E
	cs = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = f2
	ct = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = ct
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cs
	f4 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = f4
	iN = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = iN
	f5 = *(*int32)(unsafe.Add(a, _consts[50]))
	if f5 != 2 {
		goto by
	}
	Fn4272(m, ct)
	a = m.M
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cs
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if f7 == f6 {
		goto Q
	}
	Fn8558(m)
	a = m.M
Q:
	m.G0 = E + 32
	cu = 20508132
bx:
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	ae = Fn2166(m, f8, f9)
	a = m.M
	if ae != 0 {
		goto bl
	}
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[5]))
	cv = gb + 88
	aC = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ga
	if aC == 0 {
		goto bm
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gd = *(*int32)(unsafe.Add(a, _consts[51]))
	if gd == 2 {
		goto bz
	}
	ge = 0
	gf = m.G0
	R = gf - 16
	m.G0 = R
	cw = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ge
	cx = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b + 399
	gg = *(*int32)(unsafe.Add(a, _consts[51]))
	if gg != 2 {
		goto bA
	}
	Fn4272(m, cx)
	a = m.M
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cw
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if gi == gh {
		goto R
	}
	Fn8558(m)
	a = m.M
R:
	m.G0 = R + 16
bz:
	gj = *(*int32)(unsafe.Add(a, _consts[52]))
	if gc == gj {
		goto ba
	}
	aD = b + 144
	cy = 0
	gk = m.G0
	cz = 48
	n = gk - cz
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(cy)
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(gl)
	Fn11410(m, n+36, n+47)
	a = m.M
	iO = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aD))) = iR
	m.G0 = n + cz
	goto O
be:
	Fn8666(m, fE, D+8)
	a = m.M
	goto M
bi:
	Fn11405(m, Q+4)
	a = m.M
	goto N
by:
	Fn8666(m, f1, E+8)
	a = m.M
	goto Q
bA:
	Fn11405(m, R+4)
	a = m.M
	goto R
bw:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aE))) = 19766508
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+28)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cA)
	goto bj
bp:
	Fn8666(m, gq, F+8)
	a = m.M
	goto P
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 20199788 {
		goto bB
	}
	gE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+87)))
	if gF&32 != 0 {
		goto bC
	}
	cG = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < cG {
		goto bD
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = cG + 1
bD:
	cH = 20191392
	gG = m.G0
	d = gG - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 8
	gH = Fn9149(m, d+16, d+44)
	a = m.M
	if gH != 0 {
		goto bE
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gI
	jf = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jf
	aI = Fn12721(m, 12)
	a = m.M
	if aI == 0 {
		goto bF
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = gJ
	jg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(aI))) = jg
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aI
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cJ
	cK = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, _consts[36])) = cL
	if cL != 0 {
		goto S
	}
	Fn2143(m, cH)
	a = m.M
S:
	m.G0 = d + 64
	goto h
bt:
	Fn8565(m, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	T = b + 176
	aH = Fn12721(m, 8)
	a = m.M
	if aH != 0 {
		goto bG
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	goto bv
bG:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aH))) = 19766508
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+28)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cF)
	goto bH
bC:
	U = b + 272
	gK = m.G0
	V = gK - 48
	m.G0 = V
	cQ = Fn1842(m, k)
	a = m.M
	if cQ == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cQ
	cR = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(U))) = cR
	m.G0 = V + 48
	gO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if gO != 1 {
		goto bK
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dG
	jl = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = dF
	jm = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dE
	jn = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = dD
	jo = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jo
	gP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gP
	goto h
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn10354(m, l0, l1, b+20, b+12, l3)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto T
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto T
	}
	Fn2143(m, k)
	a = m.M
T:
	cO = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, _consts[59])) = cP
	if cP != 0 {
		goto b
	}
	Fn2143(m, 20199788)
	a = m.M
	goto b
bF:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8595(m, 20090972, 55, d+63, 19590532, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	aJ = Fn4124(m)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gM = *(*int32)(unsafe.Add(a, _consts[51]))
	if gM == 2 {
		goto bM
	}
	Fn8559(m, V+47)
	a = m.M
bM:
	gN = *(*int32)(unsafe.Add(a, _consts[52]))
	if gL == gN {
		goto bN
	}
	Fn8560(m, V+8, aJ)
	a = m.M
bO:
	aK = V + 8
	jh = *(*int64)(unsafe.Add(a, uint32(aK)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = jk
	cR = 1
	goto bJ
bN:
	Fn8565(m, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8561(m, V+8)
	a = m.M
	goto bO
bK:
	w = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aL = b + 24
	cS = b + 16
	gQ = m.G0
	c = gQ - 96
	m.G0 = c
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	gR = Fn8817(m, cT)
	a = m.M
	if gR != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 19608731
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19760646
	gS = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 95
	if gS != 2 {
		goto bQ
	}
	cU = 20540856
bR:
	a5 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cV {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cV + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(aL))) = cT
bT:
	m.G0 = c + 96
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cW == 0 {
		goto bU
	}
	gV = m.G0
	e = gV - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 8
	gW = Fn9149(m, e+16, e+44)
	a = m.M
	if gW != 0 {
		goto bV
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gX
	jt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = jt
	aM = Fn12721(m, 12)
	a = m.M
	if aM == 0 {
		goto bW
	}
	gY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = gY
	ju = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(aM))) = ju
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aM
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cY
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto U
	}
	Fn2143(m, af)
	a = m.M
U:
	m.G0 = e + 64
	goto L
bX:
	jp = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = js
	Fn8595(m, 20106412, 43, c, 19576948, 19608740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cS
	goto bT
bQ:
	Fn8818(m, c+48, 20540852, c)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if gT != 0 {
		goto bX
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cU = gU
	goto bR
bU:
	ag = b + 272
	gZ = *(*int32)(unsafe.Add(a, uint32(af)))
	g0 = m.G0
	W = g0 - 48
	m.G0 = W
	g1 = Fn1839(m, w, gZ)
	a = m.M
	if -1 < g1 {
		dH = 0
		goto bY
	}
	aN = Fn4124(m)
	a = m.M
	if aN == 0 {
		goto bZ
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	g3 = *(*int32)(unsafe.Add(a, _consts[51]))
	if g3 == 2 {
		goto b0
	}
	Fn8559(m, W+47)
	a = m.M
b0:
	g4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if g2 == g4 {
		goto b1
	}
	Fn8560(m, W+8, aN)
	a = m.M
b2:
	aO = W + 8
	jv = *(*int64)(unsafe.Add(a, uint32(aO)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = jy
	dH = 1
bY:
	*(*int64)(unsafe.Add(a, uint32(ag))) = dH
	m.G0 = W + 48
	jz = *(*int64)(unsafe.Add(a, uint32(b)+272))
	if jz != 1 {
		goto b3
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dL
	jA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = dK
	jB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dJ
	jC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = dI
	jD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jD
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g5
	goto L
bW:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn8595(m, 20090972, 55, e+63, 19590532, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn8565(m, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn8561(m, W+8)
	a = m.M
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	Fn10354(m, l0, l1, b+20, b+12, l3)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto V
	}
	Fn2143(m, w)
	a = m.M
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto W
	}
	Fn2143(m, q)
	a = m.M
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto b
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto b
	}
	Fn2143(m, k)
	a = m.M
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aP))) = 19766508
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+28)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c7)
	goto O
ac:
	dk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dl
	if dl != 0 {
		goto e
	}
	Fn2143(m, z)
	a = m.M
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto l
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = du
	if du != 0 {
		goto i
	}
	Fn2143(m, a6)
	a = m.M
	goto i
}
func Fn10492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dM, b, T, dN, r, s, t, aU, dO, dP, dQ, aV, dR, dS, y, aW int32
	var aX, dT, dU, dV, dW, U, aB, aY, dX, aZ, dY, dZ, z, a0, d0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, d1, u, aC, o, bd int32
	var be, bf, bg, aD, bh, d2, bi, d3, d, d4, d5, bj, aa, d6, d7, d8 int32
	var d9, E, bk, bl, ea, eb, ec, ed, ab, bm, ee, bn, g, ef, F, ac int32
	var bo, aE, bp, eg, eh, bq, ei, ej, ek, el, em, br, bs, bt, bu, aF int32
	var bv, en, bw, eo, ep, aG, eq, er, bx, ad, es, et, eu, ev, G, by int32
	var bz, ew, ex, ey, ez, ae, bA, eA, bB, h, eB, H, af, bC, bD, bE int32
	var eC, eD, eE, eF, bF, eG, eH, A, bG, bH, eI, eJ, eK, eL, bI, aH int32
	var eM, eN, eO, aI, ag, eP, eQ, eR, I, ah, bJ, eS, eT, eU, eV, aJ int32
	var ai, eW, eX, eY, J, aj, bK, eZ, bL, bM, e0, e1, bN, bO, e2, ak int32
	var e3, bP, bQ, bR, bS, e4, e5, bT, al, e6, bU, bV, e7, e8, e9, fa int32
	var fb, V, K, fc, bW, fd, L, W, bX, am, fe, ff, fg, an, bY, bZ int32
	var b0, fh, fi, b1, b2, fj, k, l, n, b3, fk, fl, fm, b4, fn, fo int32
	var B, b5, b6, fp, fq, fr, fs, X, aK, b7, ft, b8, aL, fu, j, b9 int32
	var fv, fw, fx, ca, cb, cc, cd, ce, cf, C, fy, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, fz, fA, fB, fC, fD, cs, ct, v, D int32
	var aM, p, cu, cv, cw, cx, aN, cy, fE, cz, fF, c, fG, fH, cA, ao int32
	var fI, fJ, fK, fL, N, cB, cC, fM, fN, fO, fP, ap, cD, fQ, cE, i int32
	var fR, O, aq, cF, aO, cG, fS, fT, cH, fU, fV, fW, fX, fY, cI, cJ int32
	var cK, cL, aP, cM, fZ, cN, f0, f1, aQ, f2, aR, ar, f3, f4, f5, P int32
	var as, cO, cP, cQ, f6, Y, f7, f8, Q, f9, ga, cR, gb, gc, R, gd int32
	var at, ge, gf, gg, au, gh, cS, cT, gi, gj, Z, gk, gl, S, gm, av int32
	var gn, gp, gq, aw, cU, cV, gr, cW, cX, cY, cZ, c0, c1, ax, c2, c3 int32
	var w, c4, gs, gt, e, gu, ay, c5, c6, aS, c7, c8, q, c9, da, az int32
	var db, dc, x, dd, de, gv, gw, f, gx, aA, df, dg, aT, dh, di int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, dj, dk, dl, dm, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, dn, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, do, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, dp, dq, dr, ds, hP, hQ, hR, hS, hT, dt, du int64
	var dv, dw, hU, hV, hW, hX, dx, dy, dz, dA, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, dB, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, dC, ip, dD, dE, dF, dG, iq, ir, is, it, iu int64
	var iv, iw, ix, dH, iy, dI, dJ, dK, dL, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	_, _, _, _ = dO, eD, fk, f7
	dM = m.G0
	b = dM - 256
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if T == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if dN != 0 {
		goto U
	}
	Fn10561(m, b+128, l1, l2, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+136))
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == -1 {
		goto V
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = T
a:
	m.G0 = b + 256
	return
r:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= dd {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dd + 1
W:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gw = m.G0
	f = gw - 112
	m.G0 = f
	if de == 0 {
		goto g
	}
	Fn9184(m, f, x, de, gv)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(f)))
	if gx == 0 {
		goto X
	}
	iM = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = iP
	Fn10563(m, f+72, f+40, l2)
	a = m.M
	iQ = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iQ
	aA = f + 80
	iR = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iU
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto l
	}
	Fn2143(m, x)
	a = m.M
l:
	m.G0 = f + 112
	goto b
s:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if fj != 0 {
		goto Y
	}
	Fn10561(m, b+128, l1, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b3 == -1 {
		goto Z
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3
	goto a
aa:
	Fn8565(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8565(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if e7 != 2 {
		goto ac
	}
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(e8)
ac:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if e9 == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = Fn10562(m, fa, fb)
	a = m.M
	if V == 0 {
		goto s
	}
	K = b + 128
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = 0
	fd = m.G0
	L = fd - 48
	m.G0 = L
	W = Fn2566(m, bW)
	a = m.M
	if W == bW {
		goto ad
	}
	bX = Fn860(m, fc, W, V)
	a = m.M
	if bX == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bX
	bY = 0
af:
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto t
	}
	Fn2143(m, W)
	a = m.M
t:
	m.G0 = L + 48
	fh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fh != 1 {
		goto ag
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hF
	Fn10563(m, l0, b+32, l2)
	a = m.M
ah:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto a
	}
	Fn2143(m, V)
	a = m.M
	goto a
e:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bT = m.T0[e5].(func(*base.Module, int32) int32)(m, e4)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bT))) = e6
	if al == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bV
	if bV != 0 {
		goto b
	}
	Fn2143(m, al)
	a = m.M
	goto b
ai:
	u = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	aC = 0
	o = Fn2623(m, 20214736, aC)
	a = m.M
	if o == aC {
		d = aC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(o+20))) = o + 32
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*int32)(unsafe.Add(a, uint32(bd+3836)))
	bf = be + 4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	aD = o + -8
	*(*int32)(unsafe.Add(a, uint32(bg))) = aD
	bh = o + -4
	d2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg | d2&3
	bi = bd + 3824
	d3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = be
	*(*int32)(unsafe.Add(a, uint32(bf))) = aD
	d = o
aj:
	if d != 0 {
		goto ak
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = d5 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d4
	if aa == 0 {
		goto al
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if d7 == 2 {
		goto am
	}
	d8 = 0
	d9 = m.G0
	E = d9 - 16
	m.G0 = E
	bk = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = d8
	bl = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b + 255
	ea = *(*int32)(unsafe.Add(a, _consts[51]))
	if ea != 2 {
		goto an
	}
	Fn4272(m, bl)
	a = m.M
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bk
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ec == eb {
		goto u
	}
	Fn8558(m)
	a = m.M
u:
	m.G0 = E + 16
am:
	ed = *(*int32)(unsafe.Add(a, _consts[52]))
	if d6 == ed {
		goto ab
	}
	ab = b + 176
	bm = 0
	ee = m.G0
	bn = 48
	g = ee - bn
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bm)
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(ef)
	Fn11410(m, g+36, g+47)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ab))) = gP
	m.G0 = g + bn
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gY = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g5
	eC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eC
m:
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e0 < e1 {
		goto ao
	}
	Fn8596(m, z)
	a = m.M
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	Fn10351(m, b+128, T, b+24, b+28, b+12)
	a = m.M
	gH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if gH != 1 {
		goto ap
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dm
	gI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dl
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dk
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dj
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gL
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto v
	}
	Fn2143(m, s)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2143(m, r)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	if a6 != 0 {
		goto b
	}
	Fn2143(m, t)
	a = m.M
	goto b
U:
	dO = 0
	gB = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gB
	dP = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if dP == 2 {
		U = 20508132
		goto aq
	}
	dQ = 20508128
	aV = b + 128
	dR = 0
	dS = m.G0
	y = dS - 32
	m.G0 = y
	aW = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = dR
	aX = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aW
	dT = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dT
	gC = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gC
	dU = *(*int32)(unsafe.Add(a, _consts[50]))
	if dU != 2 {
		goto ar
	}
	Fn4272(m, aX)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aW
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dW == dV {
		goto x
	}
	Fn8558(m)
	a = m.M
x:
	m.G0 = y + 32
	U = 20508132
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	aY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= aY {
		aZ = aB
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aY + 1
	dX = *(*int32)(unsafe.Add(a, uint32(U)))
	aZ = dX
as:
	dY = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4894
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10242(m, b+128, dZ+8, l2, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a0 == -1 {
		goto ai
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto e
ar:
	Fn8666(m, dQ, y+8)
	a = m.M
	goto x
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto y
	}
	Fn2143(m, s)
	a = m.M
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto z
	}
	Fn2143(m, r)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto A
	}
	Fn2143(m, t)
	a = m.M
A:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	x = d1
	goto r
ao:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto e
	}
	Fn2143(m, z)
	a = m.M
	goto e
at:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto B
	}
	Fn2143(m, d)
	a = m.M
B:
	e2 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e3 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e2 < e3 {
		goto au
	}
	Fn8596(m, ak)
	a = m.M
av:
	Fn10333(m, b+32)
	a = m.M
	x = aH
	goto r
aw:
	eD = 0
	g6 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = g6
	eE = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if eE == 2 {
		bI = 20506564
		goto ax
	}
	eF = 20506560
	bF = b + 128
	eG = 0
	eH = m.G0
	A = eH - 32
	m.G0 = A
	bG = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = eG
	bH = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bG
	eI = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eI
	g7 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = g7
	eJ = *(*int32)(unsafe.Add(a, _consts[54]))
	if eJ != 2 {
		goto ay
	}
	Fn4272(m, bH)
	a = m.M
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bG
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if eL == eK {
		goto C
	}
	Fn8558(m)
	a = m.M
C:
	m.G0 = A + 32
	bI = 20506564
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	eM = *(*int32)(unsafe.Add(a, uint32(bI)))
	eN = Fn2179(m, aH, eM, d, 0)
	a = m.M
	if eN != -1 {
		goto az
	}
	eO = m.G0
	aI = eO - 16
	m.G0 = aI
	ag = Fn4124(m)
	a = m.M
	if ag == 0 {
		dn = 0
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if eQ == 2 {
		goto aB
	}
	Fn8559(m, aI+15)
	a = m.M
aB:
	eR = *(*int32)(unsafe.Add(a, _consts[52]))
	if eP == eR {
		goto aC
	}
	Fn8560(m, b+136, ag)
	a = m.M
	dn = 1
aA:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = dn
	m.G0 = aI + 16
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if g8 != 1 {
		goto aD
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hc
aE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hk
	eS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eS
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto m
	}
	Fn2143(m, d)
	a = m.M
	goto m
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	bp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bp == 20214736 {
		goto aG
	}
	eg = Fn2626(m, bp, 20214736)
	a = m.M
	if eg == 0 {
		goto aH
	}
aG:
	eh = Fn2469(m, d, aE)
	a = m.M
	aG = eh
D:
	if -1 < aG {
		goto aw
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = er + 88
	ad = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = eq
	if ad == 0 {
		goto aI
	}
	es = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	et = *(*int32)(unsafe.Add(a, _consts[51]))
	if et == 2 {
		goto aJ
	}
	eu = 0
	ev = m.G0
	G = ev - 16
	m.G0 = G
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = eu
	bz = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 255
	ew = *(*int32)(unsafe.Add(a, _consts[51]))
	if ew != 2 {
		goto aK
	}
	Fn4272(m, bz)
	a = m.M
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = by
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ey == ex {
		goto E
	}
	Fn8558(m)
	a = m.M
E:
	m.G0 = G + 16
aJ:
	ez = *(*int32)(unsafe.Add(a, _consts[52]))
	if es == ez {
		goto aa
	}
	ae = b + 136
	bA = 0
	eA = m.G0
	bB = 48
	h = eA - bB
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(bA)
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eB)
	Fn11410(m, h+36, h+47)
	a = m.M
	gQ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(ae))) = gT
	m.G0 = h + bB
	gU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(u))) = gX
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto h
	}
	Fn2143(m, d)
	a = m.M
	goto h
al:
	F = b + 176
	ac = Fn12721(m, 8)
	a = m.M
	if ac != 0 {
		goto aM
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11405(m, E+4)
	a = m.M
	goto u
aM:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ac))) = 19766508
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bo)
	goto h
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bq == 20215312 {
		goto aN
	}
	ei = Fn2626(m, bq, 20215312)
	a = m.M
	if ei == 0 {
		goto F
	}
aN:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if ej != 1 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ek != 20215312 {
		goto n
	}
	el = Fn4224(m, d)
	a = m.M
	if el != 0 {
		goto n
	}
	em = Fn4224(m, aE)
	a = m.M
	if em == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+3836)))
	bt = bs + 4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aF = d + -8
	*(*int32)(unsafe.Add(a, uint32(bu))) = aF
	bv = d + -4
	en = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu | en&3
	bw = br + 3824
	eo = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = eo + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs
	*(*int32)(unsafe.Add(a, uint32(bt))) = aF
n:
	ep = Fn2469(m, d, aE)
	a = m.M
	aG = ep
	goto D
F:
	Fn4146(m, 16961785, 3121)
	a = m.M
	aG = -1
	goto D
aI:
	H = b + 176
	af = Fn12721(m, 8)
	a = m.M
	if af != 0 {
		goto aO
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn11405(m, G+4)
	a = m.M
	goto E
aO:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(af))) = 19766508
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bC)
	goto aL
ay:
	Fn8666(m, eF, A+8)
	a = m.M
	goto C
az:
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	eU = Fn2179(m, aH, eT, z, 0)
	a = m.M
	if eU != -1 {
		goto at
	}
	eV = m.G0
	aJ = eV - 16
	m.G0 = aJ
	ai = Fn4124(m)
	a = m.M
	if ai == 0 {
		do = 0
		goto aP
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eX = *(*int32)(unsafe.Add(a, _consts[51]))
	if eX == 2 {
		goto aQ
	}
	Fn8559(m, aJ+15)
	a = m.M
aQ:
	eY = *(*int32)(unsafe.Add(a, _consts[52]))
	if eW == eY {
		goto aR
	}
	Fn8560(m, b+136, ai)
	a = m.M
	do = 1
aP:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = do
	m.G0 = aJ + 16
	hl = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if hl != 1 {
		goto aS
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hp
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hx
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eZ
	goto aF
aC:
	Fn8565(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	I = b + 96
	ah = Fn12721(m, 8)
	a = m.M
	if ah != 0 {
		goto aU
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	goto aE
aU:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19766508
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bJ)
	goto aV
aR:
	Fn8565(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	J = b + 64
	aj = Fn12721(m, 8)
	a = m.M
	if aj != 0 {
		goto aW
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	goto aT
aW:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19766508
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bK)
	goto aX
au:
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bQ
	if bQ != 0 {
		goto G
	}
	Fn2143(m, ak)
	a = m.M
G:
	goto av
aY:
	Fn8565(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	am = Fn4124(m)
	a = m.M
	if am == 0 {
		goto aZ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ff = *(*int32)(unsafe.Add(a, _consts[51]))
	if ff == 2 {
		goto a0
	}
	Fn8559(m, L+47)
	a = m.M
a0:
	fg = *(*int32)(unsafe.Add(a, _consts[52]))
	if fe == fg {
		goto aY
	}
	Fn8560(m, L+8, am)
	a = m.M
a1:
	an = L + 8
	hy = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = hB
	bY = 1
	goto af
aZ:
	Fn8561(m, L+8)
	a = m.M
	goto a1
ag:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fi
	goto ah
f:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aL
	if az == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dc
	if dc != 0 {
		goto a
	}
	Fn2143(m, az)
	a = m.M
	goto a
c:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da != 0 {
		goto a
	}
	Fn2143(m, q)
	a = m.M
	goto a
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gt = m.G0
	e = gt - 112
	m.G0 = e
	if c4 == 0 {
		goto j
	}
	Fn9184(m, e, w, c4, gs)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(e)))
	if gu == 0 {
		goto a2
	}
	iD = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = iG
	Fn10563(m, e+72, e+40, l2)
	a = m.M
	iH = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iH
	ay = e + 80
	iI = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iL
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	if c6 != 0 {
		goto o
	}
	Fn2143(m, w)
	a = m.M
o:
	m.G0 = e + 112
	goto a
a3:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10363(m, b+128, fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fA != 1 {
		goto a4
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dA
	hY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dz
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dy
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dx
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fB
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[30]))
	if fC < fD {
		goto a5
	}
	Fn8596(m, j)
	a = m.M
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10363(m, b+128, fv)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fw != 1 {
		goto a6
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ds
	hP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dr
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dq
	hR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dp
	hS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hS
	fx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fx
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto H
	}
	Fn2143(m, l)
	a = m.M
H:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto I
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto I
	}
	Fn2143(m, k)
	a = m.M
I:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto a
	}
	Fn2143(m, n)
	a = m.M
	goto a
Y:
	fk = 0
	hJ = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = hJ
	fl = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if fl == 2 {
		X = 20508132
		goto a7
	}
	fm = 20508128
	b4 = b + 128
	fn = 0
	fo = m.G0
	B = fo - 32
	m.G0 = B
	b5 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fn
	b6 = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = b6
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = b5
	fp = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = fp
	hK = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hK
	fq = *(*int32)(unsafe.Add(a, _consts[50]))
	if fq != 2 {
		goto a8
	}
	Fn4272(m, b6)
	a = m.M
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = b5
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fs == fr {
		goto J
	}
	Fn8558(m)
	a = m.M
J:
	m.G0 = B + 32
	X = 20508132
a7:
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= b7 {
		b8 = aK
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b7 + 1
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	b8 = ft
a9:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4894
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10242(m, b+128, fu+8, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b9 == -1 {
		goto a3
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = b9
	goto f
a8:
	Fn8666(m, fm, B+8)
	a = m.M
	goto J
a6:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	Fn10351(m, b+128, b+8, b+24, b+28, b+12)
	a = m.M
	hT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if hT != 1 {
		goto ba
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dw
	hU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dv
	hV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = du
	hW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dt
	hX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hX
	fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fy
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto K
	}
	Fn2143(m, l)
	a = m.M
K:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto L
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto L
	}
	Fn2143(m, k)
	a = m.M
L:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		q = C
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		q = C
		goto c
	}
	Fn2143(m, n)
	a = m.M
	q = C
	goto c
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto M
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto M
	}
	Fn2143(m, l)
	a = m.M
M:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto N
	}
	Fn2143(m, k)
	a = m.M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		w = C
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		w = C
		goto i
	}
	Fn2143(m, n)
	a = m.M
	w = C
	goto i
a4:
	v = b + 216
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aM = 0
	p = Fn2623(m, 20214736, aM)
	a = m.M
	if p == aM {
		c = aM
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(p+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(p+20))) = p + 32
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(p+8))) = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+3836)))
	cw = cv + 4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aN = p + -8
	*(*int32)(unsafe.Add(a, uint32(cx))) = aN
	cy = p + -4
	fE = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx | fE&3
	cz = cu + 3824
	fF = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = fF + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw))) = aN
	c = p
bb:
	if c != 0 {
		goto bc
	}
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	cA = fH + 88
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fG
	if ao == 0 {
		goto bd
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if fJ == 2 {
		goto be
	}
	fK = 0
	fL = m.G0
	N = fL - 16
	m.G0 = N
	cB = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fK
	cC = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b + 255
	fM = *(*int32)(unsafe.Add(a, _consts[51]))
	if fM != 2 {
		goto bf
	}
	Fn4272(m, cC)
	a = m.M
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cB
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fO == fN {
		goto O
	}
	Fn8558(m)
	a = m.M
O:
	m.G0 = N + 16
be:
	fP = *(*int32)(unsafe.Add(a, _consts[52]))
	if fI == fP {
		goto bg
	}
	ap = b + 216
	cD = 0
	fQ = m.G0
	cE = 48
	i = fQ - cE
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cD)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(cD)
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(fR)
	Fn11410(m, i+36, i+47)
	a = m.M
	h2 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ap))) = h5
	m.G0 = i + cE
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ib = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ij
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f6
p:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[30]))
	if gi < gj {
		goto bh
	}
	Fn8596(m, j)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aL
	if ax == 0 {
		q = D
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c2 {
		q = D
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c3
	if c3 != 0 {
		q = D
		goto c
	}
	Fn2143(m, ax)
	a = m.M
	q = D
	goto c
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto f
	}
	Fn2143(m, j)
	a = m.M
	goto f
bg:
	Fn8565(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto d
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
	goto d
bi:
	Z = b + 128
	gk = *(*int32)(unsafe.Add(a, uint32(X)))
	gl = m.G0
	S = gl - 48
	m.G0 = S
	gm = Fn2180(m, D, gk, j)
	a = m.M
	if gm != -1 {
		dH = 0
		goto bj
	}
	av = Fn4124(m)
	a = m.M
	if av == 0 {
		goto bk
	}
	gn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gp = *(*int32)(unsafe.Add(a, _consts[51]))
	if gp == 2 {
		goto bl
	}
	Fn8559(m, S+47)
	a = m.M
bl:
	gq = *(*int32)(unsafe.Add(a, _consts[52]))
	if gn == gq {
		goto bm
	}
	Fn8560(m, S+8, av)
	a = m.M
bn:
	aw = S + 8
	iu = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = ix
	dH = 1
bj:
	*(*int64)(unsafe.Add(a, uint32(Z))) = dH
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto P
	}
	Fn2143(m, j)
	a = m.M
P:
	m.G0 = S + 48
	iy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if iy != 1 {
		goto bo
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dL
	iz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dK
	iA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dJ
	iB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dI
	iC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iC
	gr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gr
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
	goto d
bp:
	Y = b + 128
	f7 = 20506568
	f8 = m.G0
	Q = f8 - 16
	m.G0 = Q
	ik = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = ik
	f9 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(Q))) = Q + 15
	if f9 != 2 {
		goto bq
	}
	cR = 20506580
br:
	m.G0 = Q + 16
	gb = *(*int32)(unsafe.Add(a, uint32(cR)))
	gc = m.G0
	R = gc - 48
	m.G0 = R
	gd = Fn2180(m, D, gb, c)
	a = m.M
	if gd != -1 {
		dC = 0
		goto bs
	}
	at = Fn4124(m)
	a = m.M
	if at == 0 {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gf = *(*int32)(unsafe.Add(a, _consts[51]))
	if gf == 2 {
		goto bu
	}
	Fn8559(m, R+47)
	a = m.M
bu:
	gg = *(*int32)(unsafe.Add(a, _consts[52]))
	if ge == gg {
		goto bv
	}
	Fn8560(m, R+8, at)
	a = m.M
bw:
	au = R + 8
	il = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = il
	im = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = im
	in = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = io
	dC = 1
bs:
	*(*int64)(unsafe.Add(a, uint32(Y))) = dC
	m.G0 = R + 48
	ip = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if ip != 1 {
		goto bi
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dG
	iq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dF
	ir = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dE
	is = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dD
	it = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = it
	gh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gh
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		goto p
	}
	Fn2143(m, c)
	a = m.M
	goto p
bc:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cG == 20214736 {
		goto bx
	}
	fS = Fn2626(m, cG, 20214736)
	a = m.M
	if fS == 0 {
		goto by
	}
bx:
	fT = Fn2469(m, c, aO)
	a = m.M
	aQ = fT
Q:
	if -1 < aQ {
		goto bp
	}
	f2 = m.G0
	aR = f2 - 16
	m.G0 = aR
	ar = Fn4124(m)
	a = m.M
	if ar == 0 {
		dB = 0
		goto bz
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	f4 = *(*int32)(unsafe.Add(a, _consts[51]))
	if f4 == 2 {
		goto bA
	}
	Fn8559(m, aR+15)
	a = m.M
bA:
	f5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if f3 == f5 {
		goto bB
	}
	Fn8560(m, b+136, ar)
	a = m.M
	dB = 1
bz:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = dB
	m.G0 = aR + 16
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if h6 != 1 {
		goto bC
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(v))) = ia
bD:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto k
	}
	Fn2143(m, c)
	a = m.M
	goto k
bd:
	O = b + 216
	aq = Fn12721(m, 8)
	a = m.M
	if aq != 0 {
		goto bE
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn11405(m, N+4)
	a = m.M
	goto O
bE:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aq))) = 19766508
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+28)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cF)
	goto k
by:
	cH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cH == 20215312 {
		goto bF
	}
	fU = Fn2626(m, cH, 20215312)
	a = m.M
	if fU == 0 {
		goto R
	}
bF:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if fV != 1 {
		goto R
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if fW != 20215312 {
		goto q
	}
	fX = Fn4224(m, c)
	a = m.M
	if fX != 0 {
		goto q
	}
	fY = Fn4224(m, aO)
	a = m.M
	if fY == 0 {
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+3836)))
	cK = cJ + 4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aP = c + -8
	*(*int32)(unsafe.Add(a, uint32(cL))) = aP
	cM = c + -4
	fZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL | fZ&3
	cN = cI + 3824
	f0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = f0 + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cK))) = aP
q:
	f1 = Fn2469(m, c, aO)
	a = m.M
	aQ = f1
	goto Q
R:
	Fn4146(m, 16961785, 3121)
	a = m.M
	aQ = -1
	goto Q
bB:
	Fn8565(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	P = b + 216
	as = Fn12721(m, 8)
	a = m.M
	if as != 0 {
		goto bG
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	goto bD
bG:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(as))) = 19766508
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cO)
	goto bH
bq:
	ga = Fn8644(m, 20506576, Q)
	a = m.M
	cR = ga
	goto br
bv:
	Fn8565(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn8561(m, R+8)
	a = m.M
	goto bw
bm:
	Fn8565(m, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8561(m, S+8)
	a = m.M
	goto bn
bo:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto S
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto S
	}
	Fn2143(m, c)
	a = m.M
S:
	Fn10333(m, b+12)
	a = m.M
	w = D
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto o
a2:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c7 {
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c8
	if c8 != 0 {
		goto j
	}
	Fn2143(m, aS)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto l
X:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dh {
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = di
	if di != 0 {
		goto g
	}
	Fn2143(m, aT)
	a = m.M
	goto g
}
func Fn10830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dN, b, U, dO, r, s, t, aU, dP, dQ, dR, aV, dS, dT, y, aW int32
	var aX, dU, dV, dW, dX, V, aB, aY, dY, aZ, dZ, d0, z, a0, d1, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, d2, u, aC, o, bd int32
	var be, bf, bg, aD, bh, d3, bi, d4, d, d5, d6, bj, aa, d7, d8, d9 int32
	var ea, F, bk, bl, eb, ec, ed, ee, ab, bm, ef, bn, g, eg, G, ac int32
	var bo, aE, bp, eh, ei, bq, ej, ek, el, em, en, br, bs, bt, bu, aF int32
	var bv, eo, bw, ep, eq, aG, er, es, bx, ad, et, eu, ev, ew, H, by int32
	var bz, ex, ey, ez, eA, ae, bA, eB, bB, h, eC, I, af, bC, bD, bE int32
	var eD, eE, eF, eG, bF, eH, eI, A, bG, bH, eJ, eK, eL, eM, bI, aH int32
	var eN, eO, eP, aI, ag, eQ, eR, eS, J, ah, bJ, eT, eU, eV, eW, aJ int32
	var ai, eX, eY, eZ, K, aj, bK, e0, bL, bM, e1, e2, bN, bO, e3, ak int32
	var e4, bP, bQ, bR, bS, e5, e6, bT, al, e7, bU, bV, e8, e9, fa, fb int32
	var B, bW, L, fc, bX, fd, N, W, bY, am, fe, ff, fg, an, bZ, b0 int32
	var b1, fh, fi, b2, b3, fj, k, l, n, b4, fk, fl, fm, b5, fn, fo int32
	var C, b6, b7, fp, fq, fr, fs, X, aK, b8, ft, b9, aL, fu, j, ca int32
	var fv, fw, fx, cb, cc, cd, ce, cf, cg, D, fy, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, fz, fA, fB, fC, fD, ct, cu, v, E int32
	var aM, p, cv, cw, cx, cy, aN, cz, fE, cA, fF, c, fG, fH, cB, ao int32
	var fI, fJ, fK, fL, O, cC, cD, fM, fN, fO, fP, ap, cE, fQ, cF, i int32
	var fR, P, aq, cG, aO, cH, fS, fT, cI, fU, fV, fW, fX, fY, cJ, cK int32
	var cL, cM, aP, cN, fZ, cO, f0, f1, aQ, f2, aR, ar, f3, f4, f5, Q int32
	var as, cP, cQ, cR, f6, Y, f7, f8, R, f9, ga, cS, gb, gc, S, gd int32
	var at, ge, gf, gg, au, gh, cT, cU, gi, gj, Z, gk, gl, T, gm, av int32
	var gn, gp, gq, aw, cV, cW, gr, cX, cY, cZ, c0, c1, c2, ax, c3, c4 int32
	var w, c5, gs, gt, gu, e, gv, ay, c6, c7, aS, c8, c9, q, da, db int32
	var az, dc, dd, x, de, df, gw, gx, gy, f, gz, aA, dg, dh, aT, di int32
	var dj int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, dk, dl, dm, dn, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, do, ha, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, hm, dp, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, dq, dr, ds, dt, hR, hS, hT, hU, hV, du, dv int64
	var dw, dx, hW, hX, hY, hZ, dy, dz, dA, dB, h0, h1, h2, h3, h4, h5 int64
	var h6, h7, dC, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, in, io, ip, iq, dD, ir, dE, dF, dG, dH, is, it, iu, iv, iw int64
	var ix, iy, iz, dI, iA, dJ, dK, dL, dM, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	_, _, _, _ = dP, eE, fk, f7
	dN = m.G0
	b = dN - 256
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if U == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if dO != 0 {
		goto U
	}
	Fn10894(m, b+128, l1, l2, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+136))
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == -1 {
		goto V
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = U
a:
	m.G0 = b + 256
	return
r:
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= de {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = de + 1
W:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gy = m.G0
	f = gy - 112
	m.G0 = f
	if df == 0 {
		goto g
	}
	Fn9184(m, f, x, df, gx)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(f)))
	if gz == 0 {
		goto X
	}
	iO = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = iR
	Fn10410(m, f+72, f+40, gw)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iS
	aA = f + 80
	iT = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iW
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto l
	}
	Fn2143(m, x)
	a = m.M
l:
	m.G0 = f + 112
	goto b
s:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if fj != 0 {
		goto Y
	}
	Fn10894(m, b+128, l1, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 == -1 {
		goto Z
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = b4
	goto a
aa:
	Fn8565(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8565(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if e8 != 2 {
		goto ac
	}
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(e9)
ac:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if fa == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fb != 1 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bW + 1
ad:
	L = b + 128
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = 0
	fd = m.G0
	N = fd - 48
	m.G0 = N
	W = Fn2566(m, bX)
	a = m.M
	if W == bX {
		goto ae
	}
	bY = Fn860(m, fc, W, B)
	a = m.M
	if bY == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bY
	bZ = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto t
	}
	Fn2143(m, W)
	a = m.M
t:
	m.G0 = N + 48
	fh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fh != 1 {
		goto ah
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hH
	Fn10410(m, l0, b+32, B)
	a = m.M
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b3
	if b3 != 0 {
		goto a
	}
	Fn2143(m, B)
	a = m.M
	goto a
e:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bT = m.T0[e6].(func(*base.Module, int32) int32)(m, e5)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bT))) = e7
	if al == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bV
	if bV != 0 {
		goto b
	}
	Fn2143(m, al)
	a = m.M
	goto b
aj:
	u = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	aC = 0
	o = Fn2623(m, 20214736, aC)
	a = m.M
	if o == aC {
		d = aC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(o+20))) = o + 32
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(o+8))) = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*int32)(unsafe.Add(a, uint32(bd+3836)))
	bf = be + 4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	aD = o + -8
	*(*int32)(unsafe.Add(a, uint32(bg))) = aD
	bh = o + -4
	d3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg | d3&3
	bi = bd + 3824
	d4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = be
	*(*int32)(unsafe.Add(a, uint32(bf))) = aD
	d = o
ak:
	if d != 0 {
		goto al
	}
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = d6 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d5
	if aa == 0 {
		goto am
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if d8 == 2 {
		goto an
	}
	d9 = 0
	ea = m.G0
	F = ea - 16
	m.G0 = F
	bk = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = d9
	bl = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b + 255
	eb = *(*int32)(unsafe.Add(a, _consts[51]))
	if eb != 2 {
		goto ao
	}
	Fn4272(m, bl)
	a = m.M
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bk
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ed == ec {
		goto u
	}
	Fn8558(m)
	a = m.M
u:
	m.G0 = F + 16
an:
	ee = *(*int32)(unsafe.Add(a, _consts[52]))
	if d7 == ee {
		goto ab
	}
	ab = b + 176
	bm = 0
	ef = m.G0
	bn = 48
	g = ef - bn
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bm)
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(eg)
	Fn11410(m, g+36, g+47)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ab))) = gR
	m.G0 = g + bn
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g0 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g7
	eD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eD
m:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e1 < e2 {
		goto ap
	}
	Fn8596(m, z)
	a = m.M
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	Fn10351(m, b+128, U, b+24, b+28, b+12)
	a = m.M
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if gJ != 1 {
		goto aq
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dn
	gK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dm
	gL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dl
	gM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dk
	gN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gN
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d1
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto v
	}
	Fn2143(m, s)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2143(m, r)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	if a6 != 0 {
		goto b
	}
	Fn2143(m, t)
	a = m.M
	goto b
U:
	dP = 0
	gD = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = gD
	dQ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if dQ == 2 {
		V = 20508132
		goto ar
	}
	dR = 20508128
	aV = b + 128
	dS = 0
	dT = m.G0
	y = dT - 32
	m.G0 = y
	aW = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = dS
	aX = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aW
	dU = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dU
	gE = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gE
	dV = *(*int32)(unsafe.Add(a, _consts[50]))
	if dV != 2 {
		goto as
	}
	Fn4272(m, aX)
	a = m.M
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aW
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dX == dW {
		goto x
	}
	Fn8558(m)
	a = m.M
x:
	m.G0 = y + 32
	V = 20508132
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= aY {
		aZ = aB
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aY + 1
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = dY
at:
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4894
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10245(m, b+128, d0+8, l2, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a0 == -1 {
		goto aj
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto e
as:
	Fn8666(m, dR, y+8)
	a = m.M
	goto x
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto y
	}
	Fn2143(m, s)
	a = m.M
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto z
	}
	Fn2143(m, r)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto A
	}
	Fn2143(m, t)
	a = m.M
A:
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	x = d2
	goto r
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto e
	}
	Fn2143(m, z)
	a = m.M
	goto e
au:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto B
	}
	Fn2143(m, d)
	a = m.M
B:
	e3 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e4 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e3 < e4 {
		goto av
	}
	Fn8596(m, ak)
	a = m.M
aw:
	Fn10333(m, b+32)
	a = m.M
	x = aH
	goto r
ax:
	eE = 0
	g8 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = g8
	eF = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if eF == 2 {
		bI = 20506564
		goto ay
	}
	eG = 20506560
	bF = b + 128
	eH = 0
	eI = m.G0
	A = eI - 32
	m.G0 = A
	bG = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = eH
	bH = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bG
	eJ = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eJ
	g9 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = g9
	eK = *(*int32)(unsafe.Add(a, _consts[54]))
	if eK != 2 {
		goto az
	}
	Fn4272(m, bH)
	a = m.M
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = bG
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if eM == eL {
		goto C
	}
	Fn8558(m)
	a = m.M
C:
	m.G0 = A + 32
	bI = 20506564
ay:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	eN = *(*int32)(unsafe.Add(a, uint32(bI)))
	eO = Fn2179(m, aH, eN, d, 0)
	a = m.M
	if eO != -1 {
		goto aA
	}
	eP = m.G0
	aI = eP - 16
	m.G0 = aI
	ag = Fn4124(m)
	a = m.M
	if ag == 0 {
		do = 0
		goto aB
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eR = *(*int32)(unsafe.Add(a, _consts[51]))
	if eR == 2 {
		goto aC
	}
	Fn8559(m, aI+15)
	a = m.M
aC:
	eS = *(*int32)(unsafe.Add(a, _consts[52]))
	if eQ == eS {
		goto aD
	}
	Fn8560(m, b+136, ag)
	a = m.M
	do = 1
aB:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = do
	m.G0 = aI + 16
	ha = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if ha != 1 {
		goto aE
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = he
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hf = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hm
	eT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eT
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto m
	}
	Fn2143(m, d)
	a = m.M
	goto m
al:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	bp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bp == 20214736 {
		goto aH
	}
	eh = Fn2626(m, bp, 20214736)
	a = m.M
	if eh == 0 {
		goto aI
	}
aH:
	ei = Fn2469(m, d, aE)
	a = m.M
	aG = ei
D:
	if -1 < aG {
		goto ax
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = es + 88
	ad = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = er
	if ad == 0 {
		goto aJ
	}
	et = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eu = *(*int32)(unsafe.Add(a, _consts[51]))
	if eu == 2 {
		goto aK
	}
	ev = 0
	ew = m.G0
	H = ew - 16
	m.G0 = H
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ev
	bz = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b + 255
	ex = *(*int32)(unsafe.Add(a, _consts[51]))
	if ex != 2 {
		goto aL
	}
	Fn4272(m, bz)
	a = m.M
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = by
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ez == ey {
		goto E
	}
	Fn8558(m)
	a = m.M
E:
	m.G0 = H + 16
aK:
	eA = *(*int32)(unsafe.Add(a, _consts[52]))
	if et == eA {
		goto aa
	}
	ae = b + 136
	bA = 0
	eB = m.G0
	bB = 48
	h = eB - bB
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(bA)
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eC)
	Fn11410(m, h+36, h+47)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(ae))) = gV
	m.G0 = h + bB
	gW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(u))) = gZ
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto h
	}
	Fn2143(m, d)
	a = m.M
	goto h
am:
	G = b + 176
	ac = Fn12721(m, 8)
	a = m.M
	if ac != 0 {
		goto aN
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn11405(m, F+4)
	a = m.M
	goto u
aN:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ac))) = 19766508
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+28)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bo)
	goto h
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bq == 20215312 {
		goto aO
	}
	ej = Fn2626(m, bq, 20215312)
	a = m.M
	if ej == 0 {
		goto F
	}
aO:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if ek != 1 {
		goto F
	}
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if el != 20215312 {
		goto n
	}
	em = Fn4224(m, d)
	a = m.M
	if em != 0 {
		goto n
	}
	en = Fn4224(m, aE)
	a = m.M
	if en == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+3836)))
	bt = bs + 4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aF = d + -8
	*(*int32)(unsafe.Add(a, uint32(bu))) = aF
	bv = d + -4
	eo = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu | eo&3
	bw = br + 3824
	ep = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs
	*(*int32)(unsafe.Add(a, uint32(bt))) = aF
n:
	eq = Fn2469(m, d, aE)
	a = m.M
	aG = eq
	goto D
F:
	Fn4146(m, 16961785, 3121)
	a = m.M
	aG = -1
	goto D
aJ:
	I = b + 176
	af = Fn12721(m, 8)
	a = m.M
	if af != 0 {
		goto aP
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn11405(m, H+4)
	a = m.M
	goto E
aP:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(af))) = 19766508
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bC)
	goto aM
az:
	Fn8666(m, eG, A+8)
	a = m.M
	goto C
aA:
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	eV = Fn2179(m, aH, eU, z, 0)
	a = m.M
	if eV != -1 {
		goto au
	}
	eW = m.G0
	aJ = eW - 16
	m.G0 = aJ
	ai = Fn4124(m)
	a = m.M
	if ai == 0 {
		dp = 0
		goto aQ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eY = *(*int32)(unsafe.Add(a, _consts[51]))
	if eY == 2 {
		goto aR
	}
	Fn8559(m, aJ+15)
	a = m.M
aR:
	eZ = *(*int32)(unsafe.Add(a, _consts[52]))
	if eX == eZ {
		goto aS
	}
	Fn8560(m, b+136, ai)
	a = m.M
	dp = 1
aQ:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = dp
	m.G0 = aJ + 16
	hn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if hn != 1 {
		goto aT
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hr
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hs = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hz
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e0
	goto aG
aD:
	Fn8565(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	J = b + 96
	ah = Fn12721(m, 8)
	a = m.M
	if ah != 0 {
		goto aV
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	goto aF
aV:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19766508
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bJ)
	goto aW
aS:
	Fn8565(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	K = b + 64
	aj = Fn12721(m, 8)
	a = m.M
	if aj != 0 {
		goto aX
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	goto aU
aX:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19766508
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bK)
	goto aY
av:
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bQ
	if bQ != 0 {
		goto G
	}
	Fn2143(m, ak)
	a = m.M
G:
	goto aw
aZ:
	Fn8565(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	am = Fn4124(m)
	a = m.M
	if am == 0 {
		goto a0
	}
	fe = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ff = *(*int32)(unsafe.Add(a, _consts[51]))
	if ff == 2 {
		goto a1
	}
	Fn8559(m, N+47)
	a = m.M
a1:
	fg = *(*int32)(unsafe.Add(a, _consts[52]))
	if fe == fg {
		goto aZ
	}
	Fn8560(m, N+8, am)
	a = m.M
a2:
	an = N + 8
	hA = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = hD
	bZ = 1
	goto ag
a0:
	Fn8561(m, N+8)
	a = m.M
	goto a2
ah:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fi
	goto ai
f:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aL
	if az == 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto a
	}
	Fn2143(m, az)
	a = m.M
	goto a
c:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto a
	}
	Fn2143(m, q)
	a = m.M
	goto a
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gu = m.G0
	e = gu - 112
	m.G0 = e
	if c5 == 0 {
		goto j
	}
	Fn9184(m, e, w, c5, gt)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	if gv == 0 {
		goto a3
	}
	iF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = iI
	Fn10410(m, e+72, e+40, gs)
	a = m.M
	iJ = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iJ
	ay = e + 80
	iK = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iN
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto o
	}
	Fn2143(m, w)
	a = m.M
o:
	m.G0 = e + 112
	goto a
a4:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10363(m, b+128, fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fA != 1 {
		goto a5
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dB
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dA
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dz
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dy
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h3
	fB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fB
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[30]))
	if fC < fD {
		goto a6
	}
	Fn8596(m, j)
	a = m.M
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10363(m, b+128, fv)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fw != 1 {
		goto a7
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dt
	hR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ds
	hS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dr
	hT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dq
	hU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hU
	fx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fx
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto H
	}
	Fn2143(m, l)
	a = m.M
H:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto I
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto I
	}
	Fn2143(m, k)
	a = m.M
I:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto a
	}
	Fn2143(m, n)
	a = m.M
	goto a
Y:
	fk = 0
	hL = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = hL
	fl = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 255
	if fl == 2 {
		X = 20508132
		goto a8
	}
	fm = 20508128
	b5 = b + 128
	fn = 0
	fo = m.G0
	C = fo - 32
	m.G0 = C
	b6 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fn
	b7 = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = b7
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = b6
	fp = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fp
	hM = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hM
	fq = *(*int32)(unsafe.Add(a, _consts[50]))
	if fq != 2 {
		goto a9
	}
	Fn4272(m, b7)
	a = m.M
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = b6
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fs == fr {
		goto J
	}
	Fn8558(m)
	a = m.M
J:
	m.G0 = C + 32
	X = 20508132
a8:
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= b8 {
		b9 = aK
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b8 + 1
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	b9 = ft
ba:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4894
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10245(m, b+128, fu+8, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ca == -1 {
		goto a4
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca
	goto f
a9:
	Fn8666(m, fm, C+8)
	a = m.M
	goto J
a7:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10351(m, b+128, b+8, b+24, b+28, b+12)
	a = m.M
	hV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if hV != 1 {
		goto bb
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dx
	hW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dw
	hX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dv
	hY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = du
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hZ
	fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fy
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto K
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto K
	}
	Fn2143(m, l)
	a = m.M
K:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto L
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto L
	}
	Fn2143(m, k)
	a = m.M
L:
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		q = D
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		q = D
		goto c
	}
	Fn2143(m, n)
	a = m.M
	q = D
	goto c
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto M
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto M
	}
	Fn2143(m, l)
	a = m.M
M:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto N
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto N
	}
	Fn2143(m, k)
	a = m.M
N:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		w = D
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		w = D
		goto i
	}
	Fn2143(m, n)
	a = m.M
	w = D
	goto i
a5:
	v = b + 216
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aM = 0
	p = Fn2623(m, 20214736, aM)
	a = m.M
	if p == aM {
		c = aM
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(p+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(p+20))) = p + 32
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(p+8))) = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+3836)))
	cx = cw + 4
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aN = p + -8
	*(*int32)(unsafe.Add(a, uint32(cy))) = aN
	cz = p + -4
	fE = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy | fE&3
	cA = cv + 3824
	fF = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fF + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx))) = aN
	c = p
bc:
	if c != 0 {
		goto bd
	}
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = fH + 88
	ao = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = fG
	if ao == 0 {
		goto be
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if fJ == 2 {
		goto bf
	}
	fK = 0
	fL = m.G0
	O = fL - 16
	m.G0 = O
	cC = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = fK
	cD = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b + 255
	fM = *(*int32)(unsafe.Add(a, _consts[51]))
	if fM != 2 {
		goto bg
	}
	Fn4272(m, cD)
	a = m.M
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = cC
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fO == fN {
		goto O
	}
	Fn8558(m)
	a = m.M
O:
	m.G0 = O + 16
bf:
	fP = *(*int32)(unsafe.Add(a, _consts[52]))
	if fI == fP {
		goto bh
	}
	ap = b + 216
	cE = 0
	fQ = m.G0
	cF = 48
	i = fQ - cF
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(cE)
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(fR)
	Fn11410(m, i+36, i+47)
	a = m.M
	h4 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ap))) = h7
	m.G0 = i + cF
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	id = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = il
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f6
p:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[30]))
	if gi < gj {
		goto bi
	}
	Fn8596(m, j)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aL
	if ax == 0 {
		q = E
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c3 {
		q = E
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c4
	if c4 != 0 {
		q = E
		goto c
	}
	Fn2143(m, ax)
	a = m.M
	q = E
	goto c
a6:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto f
	}
	Fn2143(m, j)
	a = m.M
	goto f
bh:
	Fn8565(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
	goto d
bj:
	Z = b + 128
	gk = *(*int32)(unsafe.Add(a, uint32(X)))
	gl = m.G0
	T = gl - 48
	m.G0 = T
	gm = Fn2180(m, E, gk, j)
	a = m.M
	if gm != -1 {
		dI = 0
		goto bk
	}
	av = Fn4124(m)
	a = m.M
	if av == 0 {
		goto bl
	}
	gn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gp = *(*int32)(unsafe.Add(a, _consts[51]))
	if gp == 2 {
		goto bm
	}
	Fn8559(m, T+47)
	a = m.M
bm:
	gq = *(*int32)(unsafe.Add(a, _consts[52]))
	if gn == gq {
		goto bn
	}
	Fn8560(m, T+8, av)
	a = m.M
bo:
	aw = T + 8
	iw = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = iz
	dI = 1
bk:
	*(*int64)(unsafe.Add(a, uint32(Z))) = dI
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto P
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto P
	}
	Fn2143(m, j)
	a = m.M
P:
	m.G0 = T + 48
	iA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if iA != 1 {
		goto bp
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dM
	iB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dL
	iC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dK
	iD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dJ
	iE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iE
	gr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gr
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
	goto d
bq:
	Y = b + 128
	f7 = 20506568
	f8 = m.G0
	R = f8 - 16
	m.G0 = R
	im = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = im
	f9 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(R))) = R + 15
	if f9 != 2 {
		goto br
	}
	cS = 20506580
bs:
	m.G0 = R + 16
	gb = *(*int32)(unsafe.Add(a, uint32(cS)))
	gc = m.G0
	S = gc - 48
	m.G0 = S
	gd = Fn2180(m, E, gb, c)
	a = m.M
	if gd != -1 {
		dD = 0
		goto bt
	}
	at = Fn4124(m)
	a = m.M
	if at == 0 {
		goto bu
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gf = *(*int32)(unsafe.Add(a, _consts[51]))
	if gf == 2 {
		goto bv
	}
	Fn8559(m, S+47)
	a = m.M
bv:
	gg = *(*int32)(unsafe.Add(a, _consts[52]))
	if ge == gg {
		goto bw
	}
	Fn8560(m, S+8, at)
	a = m.M
bx:
	au = S + 8
	in = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = in
	io = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = iq
	dD = 1
bt:
	*(*int64)(unsafe.Add(a, uint32(Y))) = dD
	m.G0 = S + 48
	ir = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if ir != 1 {
		goto bj
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dH
	is = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = dG
	it = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dF
	iu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dE
	iv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iv
	gh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gh
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	if cU != 0 {
		goto p
	}
	Fn2143(m, c)
	a = m.M
	goto p
bd:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	cH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cH == 20214736 {
		goto by
	}
	fS = Fn2626(m, cH, 20214736)
	a = m.M
	if fS == 0 {
		goto bz
	}
by:
	fT = Fn2469(m, c, aO)
	a = m.M
	aQ = fT
Q:
	if -1 < aQ {
		goto bq
	}
	f2 = m.G0
	aR = f2 - 16
	m.G0 = aR
	ar = Fn4124(m)
	a = m.M
	if ar == 0 {
		dC = 0
		goto bA
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	f4 = *(*int32)(unsafe.Add(a, _consts[51]))
	if f4 == 2 {
		goto bB
	}
	Fn8559(m, aR+15)
	a = m.M
bB:
	f5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if f3 == f5 {
		goto bC
	}
	Fn8560(m, b+136, ar)
	a = m.M
	dC = 1
bA:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = dC
	m.G0 = aR + 16
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if h8 != 1 {
		goto bD
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(v))) = ic
bE:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto k
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto k
	}
	Fn2143(m, c)
	a = m.M
	goto k
be:
	P = b + 216
	aq = Fn12721(m, 8)
	a = m.M
	if aq != 0 {
		goto bF
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn11405(m, O+4)
	a = m.M
	goto O
bF:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aq))) = 19766508
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cG)
	goto k
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cI == 20215312 {
		goto bG
	}
	fU = Fn2626(m, cI, 20215312)
	a = m.M
	if fU == 0 {
		goto R
	}
bG:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if fV != 1 {
		goto R
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if fW != 20215312 {
		goto q
	}
	fX = Fn4224(m, c)
	a = m.M
	if fX != 0 {
		goto q
	}
	fY = Fn4224(m, aO)
	a = m.M
	if fY == 0 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+3836)))
	cL = cK + 4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aP = c + -8
	*(*int32)(unsafe.Add(a, uint32(cM))) = aP
	cN = c + -4
	fZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM | fZ&3
	cO = cJ + 3824
	f0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = f0 + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cK
	*(*int32)(unsafe.Add(a, uint32(cL))) = aP
q:
	f1 = Fn2469(m, c, aO)
	a = m.M
	aQ = f1
	goto Q
R:
	Fn4146(m, 16961785, 3121)
	a = m.M
	aQ = -1
	goto Q
bC:
	Fn8565(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Q = b + 216
	as = Fn12721(m, 8)
	a = m.M
	if as != 0 {
		goto bH
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	goto bE
bH:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(as))) = 19766508
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+28)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cP)
	goto bI
br:
	ga = Fn8644(m, 20506576, R)
	a = m.M
	cS = ga
	goto bs
bw:
	Fn8565(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8561(m, S+8)
	a = m.M
	goto bx
bn:
	Fn8565(m, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn8561(m, T+8)
	a = m.M
	goto bo
bp:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto S
	}
	Fn2143(m, c)
	a = m.M
S:
	Fn10333(m, b+12)
	a = m.M
	w = E
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto o
a3:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c8 {
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c9
	if c9 != 0 {
		goto j
	}
	Fn2143(m, aS)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto l
X:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	di = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < di {
		goto g
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dj
	if dj != 0 {
		goto g
	}
	Fn2143(m, aT)
	a = m.M
	goto g
}
func Fn10849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eY, b, d, cc, eZ, cd, ce, bt, u, cf, cg, e0, bu, v, ch, ci int32
	var e1, cj, ck, cl, aH, e2, e3, e4, e5, cm, cn, e6, co, e7, cp, e8 int32
	var aI, aJ, e9, fa, cq, G, cr, cs, ct, cu, cv, bv, cw, fb, cx, fc int32
	var w, bw, bx, cy, am, cz, by, cA, bz, H, o, j, k, l, fd, g int32
	var I, bA, ab, c, fe, ff, fg, fh, fi, fj, cB, cC, aK, fk, cD, cE int32
	var aL, bB, cF, aM, x, an, fl, ao, fm, fn, fo, bC, aN, fp, L, bD int32
	var cG, fq, cH, bE, fr, fs, ft, fu, fv, bF, ap, cI, cJ, bG, bH, fw int32
	var N, bI, cK, fx, cL, bJ, fy, fz, fA, fB, fC, bK, aO, cM, cN, fD int32
	var aP, fE, O, bL, cO, fF, cP, bM, fG, fH, fI, fJ, fK, aQ, cQ, aq int32
	var cR, fL, fM, fN, fO, fP, fQ, bN, bO, bP, bQ, bR, aR, cS, bS, fR int32
	var P, cT, cU, fS, fT, aS, fU, fV, cV, cW, cX, fW, fX, h, i, f int32
	var bT, e, cY, cZ, c0, c1, fY, fZ, c2, c3, aT, c4, c5, aU, c6, c7 int32
	var c8, c9, Q, J, ar, f0, ac, f1, aV, f2, f3, f4, aW, da, db, dc int32
	var dd, f5, f6, f7, f8, f9, de, ga, gb, df, dg, gc, aX, gd, ge, C int32
	var dh, di, dj, aY, dk, dl, aZ, dm, dn, R, bU, do, gf, as, gg, a0 int32
	var gh, S, bV, dp, bW, dq, gi, dr, bX, bY, gj, gk, gl, gm, gn, gp int32
	var bZ, b0, ds, b1, b2, dt, du, dv, dw, b3, gq, T, b4, dx, gr, dy int32
	var b5, gs, gt, gu, gv, gw, dz, a1, dA, a2, dB, dC, b6, dD, dE, a3 int32
	var dF, dG, dH, U, dI, gx, gy, a4, gz, gA, dJ, dK, dL, gB, gC, at int32
	var au, av, aw, gD, gE, dM, dN, V, W, X, Y, gF, gG, dO, dP, y int32
	var z, A, B, a5, dQ, dR, a6, dS, dT, p, q, r, s, t, a7, dU int32
	var dV, a8, dW, dX, a9, ba, bb, bc, E, K, F, b7, dY, dZ, ad, d0 int32
	var bd, be, gH, d1, d2, bf, bg, gI, d3, d4, gJ, d5, b8, gK, gL, d6 int32
	var bh, gM, gN, gO, gP, ae, d7, d8, gQ, gR, gS, gT, bi, d9, gU, ea int32
	var n, gV, bj, gW, gX, D, eb, ec, ed, af, bk, ee, gY, gZ, g0, g1 int32
	var b9, ef, eg, eh, Z, ei, g2, g3, bl, g4, g5, ej, ek, el, g6, bm int32
	var bn, em, en, ag, ah, ai, aj, ak, ca, eo, ep, al, eq, bo, bp, g7 int32
	var er, es, bq, br, g8, et, eu, ax, ay, az, aA, aB, cb, ev, ew, ex int32
	var aa, ey, g9, ha, bs, hb, hc, ez, eA, eB, hd, eC, eD, eE, eF, eG int32
	var eH, eI, aC, aD, aE, aF, aG, he, eJ, eK int32
	var hf, eL, eM, eN, eO, eP, hg, eQ, eR, eS, eT, eU, eV, eW, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, eX, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, h7 int64
	_, _, _, _, _ = e0, e1, fm, gd, gW
	eY = m.G0
	b = eY - 528
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if cd == 2 {
		goto Z
	}
	ce = cd
aa:
	if ce&1 != 0 {
		goto ab
	}
	if cc != 1 {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bt {
		aH = bt
		goto y
	}
	ck = bt
ad:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	aH = cl
y:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if e2 != 2 {
		goto ae
	}
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(e3)
ae:
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
af:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e8 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7])))
	if aJ == e8 {
		goto ag
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7]))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[8]))) = fa + -1
	Fn2196(m, aJ)
	a = m.M
	G = aJ
ah:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+3836)))
	cu = ct + 4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	bv = G + -8
	*(*int32)(unsafe.Add(a, uint32(cv))) = bv
	cw = G + -4
	fb = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv | fb&3
	*(*int32)(unsafe.Add(a, uint32(G+28))) = cr
	*(*int32)(unsafe.Add(a, uint32(G+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(G+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(G+8))) = cr
	cx = cs + 3824
	fc = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = fc + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ct
	*(*int32)(unsafe.Add(a, uint32(cu))) = bv
	w = G
ai:
	if w == 0 {
		goto aj
	}
	bw = b + 500
	bx = 8
	cy = e4 + bx
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = d
	Fn10900(m, b+40, b+408)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	eV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eW
	hh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eW
	hi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hm
	by = b + 264 | 4
	cA = b + 324
	bz = b + 124
	H = b + 464
	o = cm
	j = bx
	k = am
	l = am
a:
	Fn10900(m, b+408, b+144)
	a = m.M
	hn = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(bz)))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hp
	fd = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	hq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hq
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hr = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fd
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hs = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hs
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ht = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ht
	if bA == -2 {
		E = o
		K = j
		F = k
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fe
	hu = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hv
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ff)
	fg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fg + 1
	if bA == -1 {
		goto ak
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh
	hw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hx
	ag = bA
	ah = I
	ai = g
	aj = c
	ak = ab
h:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eo = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eo {
		goto z
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ep
	if ep != 0 {
		goto z
	}
	Fn2143(m, ca)
	a = m.M
z:
	al = b + 104
	eq = *(*int32)(unsafe.Add(a, uint32(al)))
	if eq == -2 {
		goto d
	}
	if eq != -1 {
		goto al
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	g7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if g7 != 0 {
		goto am
	}
	if 1073741823 < bp {
		goto i
	}
	er = bp + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = er
	if er == 0 {
		goto A
	}
i:
	bq = *(*int32)(unsafe.Add(a, uint32(al)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	g8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if g8 != 0 {
		goto an
	}
	if 1073741823 < br {
		goto d
	}
	et = br + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = et
	if et == 0 {
		goto B
	}
d:
	ax = ag
	ay = ah
	az = ai
	aA = aj
	aB = ak
C:
	cb = b + 28
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if ew == 0 {
		goto ao
	}
	ex = ew
	aa = ev
ap:
	Fn9350(m, aa+16)
	a = m.M
	ey = aa + 56
	g9 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if g9 == -1 {
		goto aq
	}
	Fn9351(m, ey)
	a = m.M
aq:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ha != -1 {
		goto ar
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[30]))
	if hb < hc {
		goto as
	}
	Fn8596(m, bs)
	a = m.M
j:
	eB = ex + -1
	if eB != 0 {
		ex = eB
		aa = aa + 72
		goto ap
	}
ao:
	hd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if hd == 0 {
		goto at
	}
	Fn12724(m, ev)
	a = m.M
at:
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eC {
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eD
	if eD != 0 {
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto k
	}
	eE = ax
	eF = ay
	eG = az
	eH = aA
	eI = aB
au:
	Fn2143(m, w)
	a = m.M
	aC = eE
	aD = eF
	aE = eG
	aF = eH
	aG = eI
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h7
	he = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = he
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto v
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto v
	}
	Fn2143(m, d)
	a = m.M
v:
	m.G0 = b + 528
	return
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto v
av:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if cc != 1 {
		goto ax
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu < 1073741824 {
		ck = bu
		goto ad
	}
	aH = bu
	goto y
Z:
	ce = eZ
	goto aa
ac:
	u = Fn12722(m, 72)
	a = m.M
	if u == 0 {
		goto aw
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	cg = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	hf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hf
	e0 = 0
	eL = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = eO
	eP = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eL
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = cg
	cj = u
	goto D
ax:
	v = Fn12722(m, 72)
	a = m.M
	if v == 0 {
		goto av
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
az:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	ci = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ci
	hg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = hg
	e1 = 0
	eQ = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = eS
	eT = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eQ
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = ci
	cj = v
	goto D
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dY {
		goto E
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = dZ
	if dZ != 0 {
		goto E
	}
	Fn2143(m, b7)
	a = m.M
E:
	ad = b + 104
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if d0 == -2 {
		goto e
	}
	if d0 != -1 {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	gH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if gH != 0 {
		goto aB
	}
	if 1073741823 < be {
		goto l
	}
	d1 = be + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = d1
	if d1 == 0 {
		goto F
	}
l:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	gI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if gI != 0 {
		goto aC
	}
	if 1073741823 < bg {
		goto e
	}
	d3 = bg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d3
	if d3 == 0 {
		goto G
	}
e:
	if F == 0 {
		goto aD
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bm = 0
	bn = gJ
aE:
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if em <= 1073741823 {
		goto aF
	}
	aC = bm
	aD = bn
	aE = E
	aF = K
	aG = F
	goto k
aj:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cq = Fn4219(m, 20191392)
	a = m.M
	if cq != 0 {
		G = cq
		goto ah
	}
	Fn1776(m, 20194596)
	a = m.M
	w = 0
	goto ai
ak:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn10245(m, b+208, e5+bx, b+192, l3)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	switch cB + 1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	case 3:
		goto aI
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hL
	fM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	p = cB
	q = fQ
	r = fN
	s = fP
	t = fO
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab != 0 {
		goto aJ
	}
	if 1073741823 < a7 {
		goto m
	}
	dU = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU == 0 {
		goto H
	}
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto aK
	}
	if 1073741823 < a8 {
		ag = p
		ah = q
		ai = r
		aj = s
		ak = t
		goto h
	}
	dW = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		ag = p
		ah = q
		ai = r
		aj = s
		ak = t
		goto h
	}
aL:
	Fn2143(m, c)
	a = m.M
	ag = p
	ah = q
	ai = r
	aj = s
	ak = t
	goto h
n:
	Fn2143(m, c)
	a = m.M
	o = a9
	j = ba
	k = bb
	l = bc
	goto a
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab != 0 {
		goto aM
	}
	if 1073741823 < a5 {
		goto o
	}
	dQ = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ == 0 {
		goto I
	}
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto aN
	}
	if 1073741823 < a6 {
		o = y
		j = z
		k = A
		l = B
		goto a
	}
	dS = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		o = y
		j = z
		k = A
		l = B
		goto a
	}
	a9 = y
	ba = z
	bb = A
	bc = B
	goto n
J:
	cY = 0
	cZ = base.B2i32(fi != cY) & base.B2i32(fj == -2)
	if cZ != 0 {
		goto aO
	}
	c0 = cY
aP:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(c0)
	if cm&1 != 0 {
		goto aQ
	}
	Fn10245(m, b+264, cy, b+200, l3)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if c1 == -1 {
		Q = bT
		goto K
	}
	R = c1
	bU = bT
aR:
	switch R {
	case 0:
		goto aS
	default:
	case 2:
		goto aT
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hY
	gC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gC
	at = *(*int32)(unsafe.Add(a, uint32(b)+280))
	au = *(*int32)(unsafe.Add(a, uint32(b)+276))
	av = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if e == 0 {
		p = R
		q = aw
		r = at
		s = av
		t = au
		goto b
	}
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[30]))
	if gD < gE {
		goto aU
	}
	Fn8596(m, e)
	a = m.M
	p = R
	q = aw
	r = at
	s = av
	t = au
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bR
	aR = b + 248
	cS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fR = base.I32_div_u_s(cS-bS, int32(72))
	if cS == bS {
		goto aV
	}
	P = bS
	cT = fR
aW:
	Fn9350(m, P+16)
	a = m.M
	cU = P + 56
	fS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if fS == -1 {
		goto aX
	}
	Fn9351(m, cU)
	a = m.M
aX:
	fT = *(*int32)(unsafe.Add(a, uint32(P)))
	if fT != -1 {
		goto aY
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[30]))
	if fU < fV {
		goto aZ
	}
	Fn8596(m, aS)
	a = m.M
p:
	cX = cT + -1
	if cX != 0 {
		P = P + 72
		cT = cX
		goto aW
	}
aV:
	fW = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if fW == 0 {
		goto a0
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn12724(m, fX)
	a = m.M
a0:
	h = bN
	i = bO
	f = bP
	bT = bQ
	e = 0
	goto J
a1:
	bN = an
	bO = bB
	bP = cF
	bQ = aM
	bR = x + 72
	goto w
a2:
	Fn8566(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn8566(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8566(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn9630(m, b+208)
	a = m.M
	y = o
	z = j
	A = k
	B = l
	goto f
aG:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h = o
	i = j
	f = k
	bT = l
	e = fL
	goto J
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aK
	cD = cC * 72
	cE = aK + cD
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cE
	if cC == 0 {
		bN = o
		bO = j
		bP = k
		bQ = l
		bR = aK
		goto w
	}
	aL = 0
	bB = j
	cF = k
	aM = l
a5:
	x = aK + aL
	an = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if an == -2 {
		goto a1
	}
	hy = *(*int64)(unsafe.Add(a, uint32(x+60)))
	*(*int64)(unsafe.Add(a, uint32(cA))) = hy
	fl = *(*int32)(unsafe.Add(a, uint32(x+68)))
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = an
	hz = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hF
	ao = Fn12722(m, 5)
	a = m.M
	if ao == 0 {
		goto a4
	}
	fm = 0
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(ao)+4)) = uint8(fn)
	fo = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(ao))) = fo
	if an == -1 {
		goto a6
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bC != an {
		goto L
	}
	aN = b + 320
	fp = m.G0
	L = fp - 16
	m.G0 = L
	bD = 4
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	fq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cH = cG << 1
	if uint32(bD) < uint32(cH) {
		goto a7
	}
	bE = bD
a8:
	Fn8631(m, L+bD, cG, fq, bE, 8, 16)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if fr != 1 {
		goto a9
	}
	fs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8629(m, fs, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	bN = cN
	bO = aQ
	bP = aq
	bQ = aq
	bR = cE
	goto w
M:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cI
	base.MemoryCopy(m, b+408, b+264, int32(72))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
bb:
	Fn10891(m, b+336, I, c)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if bG == -1 {
		goto bc
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bH != bG {
		goto N
	}
	fw = m.G0
	N = fw - 16
	m.G0 = N
	bI = 4
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	fx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cL = cK << 1
	if uint32(bI) < uint32(cL) {
		goto bd
	}
	bJ = bI
be:
	Fn8631(m, N+bI, cK, fx, bJ, 8, 16)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if fy != 1 {
		goto bf
	}
	fz = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8629(m, fz, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ap = Fn12722(m, 48)
	a = m.M
	if ap == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(ap))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 3
	cI = 1
	goto M
L:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bF = fv + bC<<4
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(bF))) = 21474836480
	cI = bC + 1
	goto M
a7:
	bE = cH
	goto a8
a9:
	fu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bE
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = fu
	m.G0 = L + 16
	goto L
O:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cM
	base.MemoryCopy(m, b+336, b+408, int32(72))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM != fD {
		aQ = bB
		goto P
	}
	aP = b + 28
	fE = m.G0
	O = fE - 16
	m.G0 = O
	bL = 4
	cO = *(*int32)(unsafe.Add(a, uint32(aP)))
	fF = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cP = cO << 1
	if uint32(bL) < uint32(cP) {
		goto bg
	}
	bM = bL
bh:
	Fn8631(m, O+bL, cO, fF, bM, 8, 72)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fG != 1 {
		goto bi
	}
	fH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8629(m, fH, fI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aO = Fn12722(m, 48)
	a = m.M
	if aO == 0 {
		goto a2
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(aO))) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	cM = 1
	cN = bG
	goto O
N:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+468))
	bK = fC + bH<<4
	hG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(bK))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = hH
	cM = bH + 1
	cN = bK
	goto O
bd:
	bJ = cL
	goto be
bf:
	fB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = fB
	m.G0 = N + 16
	goto N
P:
	cQ = 72
	base.MemoryCopy(m, aQ+l*72+aL, b+336, cQ)
	aq = aM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	cR = aL + cQ
	if cD != cR {
		aL = cR
		bB = aQ
		cF = aq
		aM = aq
		goto a5
	}
	goto ba
bj:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aQ = fK
	goto P
bg:
	bM = cP
	goto bh
bi:
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = fJ
	m.G0 = O + 16
	goto bj
aY:
	Fn9638(m, P)
	a = m.M
	goto p
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cW
	if cW != 0 {
		goto p
	}
	Fn2143(m, aS)
	a = m.M
	goto p
aO:
	c0 = cz
	goto aP
K:
	J = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if e == 0 {
		goto bk
	}
	ar = b + 408
	f0 = m.G0
	ac = f0 - 48
	m.G0 = ac
	f1 = Fn1806(m, w, e, J)
	a = m.M
	if -1 < f1 {
		eX = 0
		goto bl
	}
	aV = Fn4124(m)
	a = m.M
	if aV == 0 {
		goto bm
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	f3 = *(*int32)(unsafe.Add(a, _consts[51]))
	if f3 == 2 {
		goto bn
	}
	Fn8559(m, ac+47)
	a = m.M
bn:
	f4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if f2 == f4 {
		goto bo
	}
	Fn8560(m, ac+8, aV)
	a = m.M
bp:
	aW = ac + 8
	hM = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hP
	eX = 1
bl:
	*(*int64)(unsafe.Add(a, uint32(ar))) = eX
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto Q
	}
	Fn2143(m, J)
	a = m.M
Q:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto R
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto R
	}
	Fn2143(m, e)
	a = m.M
R:
	m.G0 = ac + 48
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if f5 == 0 {
		goto bq
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hR
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	de = 1
	p = de
	q = de
	r = f7
	s = f9
	t = f8
	goto b
aQ:
	if f == 0 {
		goto br
	}
	if e == 0 {
		goto q
	}
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[30]))
	if fY < fZ {
		goto bs
	}
	Fn8596(m, e)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab != 0 {
		goto bt
	}
	if 1073741823 < aT {
		goto r
	}
	c4 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 == 0 {
		goto S
	}
r:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto bu
	}
	if 1073741823 < aU {
		E = h
		K = i
		F = f
		goto c
	}
	c6 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		E = h
		K = i
		F = f
		goto c
	}
bv:
	Fn2143(m, c)
	a = m.M
	E = h
	K = i
	F = f
	goto c
br:
	Fn10245(m, b+264, cy, b+200, l3)
	a = m.M
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if c9 != -1 {
		R = c9
		bU = c8
		goto aR
	}
	Q = c8
	goto K
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto q
	}
	Fn2143(m, e)
	a = m.M
	goto q
S:
	Fn2143(m, g)
	a = m.M
	goto r
bt:
	if 1073741823 < aT {
		goto r
	}
	c5 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto r
	}
	goto S
bu:
	if 1073741823 < aU {
		E = h
		K = i
		F = f
		goto c
	}
	c7 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		E = h
		K = i
		F = f
		goto c
	}
	goto bv
g:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab != 0 {
		goto bw
	}
	if 1073741823 < aY {
		goto s
	}
	dk = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk == 0 {
		goto T
	}
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto bx
	}
	if 1073741823 < aZ {
		o = h
		j = i
		k = f
		l = Q
		goto a
	}
	dm = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		o = h
		j = i
		k = f
		l = Q
		goto a
	}
	a9 = h
	ba = i
	bb = f
	bc = Q
	goto n
bq:
	if e6 == 0 {
		goto g
	}
	gc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(gc) <= uint32(cn) {
		goto g
	}
	aX = Fn12722(m, 10)
	a = m.M
	if aX == 0 {
		goto by
	}
	gd = 0
	ge = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(aX)+8)) = uint16(ge)
	hS = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(aX))) = hS
	C = Fn12722(m, 72)
	a = m.M
	if C == 0 {
		goto bz
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
bA:
	di = -1
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = di
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = cn
	*(*int64)(unsafe.Add(a, uint32(C)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C))) = di
	dj = 1
	p = 0
	q = dj
	r = h
	s = C
	t = dj
	goto b
bk:
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[30]))
	if ga < gb {
		goto bB
	}
	Fn8596(m, J)
	a = m.M
	goto g
bo:
	Fn8565(m, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8561(m, ac+8)
	a = m.M
	goto bp
bB:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dg
	if dg != 0 {
		goto g
	}
	Fn2143(m, J)
	a = m.M
	goto g
bz:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8566(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2143(m, g)
	a = m.M
	goto s
bw:
	if 1073741823 < aY {
		goto s
	}
	dl = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto s
	}
	goto T
bx:
	if 1073741823 < aZ {
		o = h
		j = i
		k = f
		l = Q
		goto a
	}
	dn = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		o = h
		j = i
		k = f
		l = Q
		goto a
	}
	a9 = h
	ba = i
	bb = f
	bc = Q
	goto n
x:
	if e == 0 {
		y = V
		z = W
		A = X
		B = Y
		goto f
	}
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[30]))
	if gF < gG {
		goto bC
	}
	Fn8596(m, e)
	a = m.M
	y = V
	z = W
	A = X
	B = Y
	goto f
aT:
	Fn9630(m, b+264)
	a = m.M
	V = h
	W = i
	X = f
	Y = bU
	goto x
bD:
	Fn8566(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if cZ != 0 {
		goto bE
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+272))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+268))
	as = *(*int32)(unsafe.Add(a, uint32(b)+276))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(as) <= uint32(gg-f) {
		goto bF
	}
	a0 = b + 28
	gh = m.G0
	S = gh - 16
	m.G0 = S
	bV = as + f
	if uint32(as) <= uint32(bV) {
		goto bG
	}
	dp = 0
	Fn8629(m, dp, dp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	dF = *(*int32)(unsafe.Add(a, uint32(by)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if dG == 0 {
		goto bH
	}
	dH = dG
	U = dF
bI:
	Fn9350(m, U+16)
	a = m.M
	dI = U + 56
	gx = *(*int32)(unsafe.Add(a, uint32(dI)))
	if gx == -1 {
		goto bJ
	}
	Fn9351(m, dI)
	a = m.M
bJ:
	gy = *(*int32)(unsafe.Add(a, uint32(U)))
	if gy != -1 {
		goto bK
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[30]))
	if gz < gA {
		goto bL
	}
	Fn8596(m, a4)
	a = m.M
t:
	dL = dH + -1
	if dL != 0 {
		dH = dL
		U = U + 72
		goto bI
	}
bH:
	gB = *(*int32)(unsafe.Add(a, uint32(by)))
	if gB == 0 {
		goto bM
	}
	Fn12724(m, dF)
	a = m.M
bM:
	V = h
	W = i
	X = f
	Y = bU
	goto x
U:
	if gf != 0 {
		Fn12725(m, do)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	V = dD
	W = dE
	X = a3
	Y = a3
	goto x
V:
	ds = 72
	b1 = do
	b2 = bZ + b0*ds
	dt = as * ds
	du = b0
bN:
	base.MemoryCopy(m, b+408, b1, int32(72))
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
bO:
	Fn10891(m, b+336, I, c)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if dw == -1 {
		goto bP
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if b3 != dw {
		goto W
	}
	gq = m.G0
	T = gq - 16
	m.G0 = T
	b4 = 4
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	gr = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dy = dx << 1
	if uint32(b4) < uint32(dy) {
		goto bQ
	}
	b5 = b4
bR:
	Fn8631(m, T+b4, dx, gr, b5, 8, 16)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if gs != 1 {
		goto bS
	}
	gt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8629(m, gt, gu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	if as == 0 {
		dD = h
		dE = i
		a3 = f
		goto U
	}
	bZ = i
	b0 = f
	goto V
bT:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bZ = gn
	b0 = gp
	goto V
bG:
	bW = 4
	dq = *(*int32)(unsafe.Add(a, uint32(a0)))
	gi = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dr = dq << 1
	if uint32(bV) < uint32(dr) {
		goto bU
	}
	bX = bV
bV:
	if uint32(bX) < uint32(bW) {
		goto bW
	}
	bY = bX
bX:
	Fn8631(m, S+bW, dq, gi, bY, 8, 72)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if gj != 1 {
		goto bY
	}
	gk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8629(m, gk, gl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	bX = dr
	goto bV
bW:
	bY = bW
	goto bX
bY:
	gm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bY
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = gm
	m.G0 = S + 16
	goto bT
bZ:
	dD = b6
	dE = bZ
	a3 = dC
	goto U
X:
	a2 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dA
	dB = b + 336
	base.MemoryCopy(m, dB, b+408, a2)
	base.MemoryCopy(m, b2, dB, a2)
	dC = du + 1
	b6 = dt + -72
	if b6 != 0 {
		b1 = b1 + a2
		b2 = b2 + a2
		dt = b6
		du = dC
		goto bN
	}
	goto bZ
bP:
	a1 = Fn12722(m, 48)
	a = m.M
	if a1 == 0 {
		goto bD
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(a1))) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	dA = 1
	goto X
W:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+468))
	dz = gw + b3<<4
	hT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(dz))) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = hU
	dA = b3 + 1
	goto X
bQ:
	b5 = dy
	goto bR
bS:
	gv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = gv
	m.G0 = T + 16
	goto W
bK:
	Fn9638(m, U)
	a = m.M
	goto t
bL:
	dJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dJ {
		goto t
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dK
	if dK != 0 {
		goto t
	}
	Fn2143(m, a4)
	a = m.M
	goto t
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dM {
		p = R
		q = aw
		r = at
		s = av
		t = au
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	if dN != 0 {
		p = R
		q = aw
		r = at
		s = av
		t = au
		goto b
	}
	Fn2143(m, e)
	a = m.M
	p = R
	q = aw
	r = at
	s = av
	t = au
	goto b
bC:
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dO {
		y = V
		z = W
		A = X
		B = Y
		goto f
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	if dP != 0 {
		y = V
		z = W
		A = X
		B = Y
		goto f
	}
	Fn2143(m, e)
	a = m.M
	y = V
	z = W
	A = X
	B = Y
	goto f
I:
	Fn2143(m, g)
	a = m.M
	goto o
aM:
	if 1073741823 < a5 {
		goto o
	}
	dR = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dR
	if dR != 0 {
		goto o
	}
	goto I
aN:
	if 1073741823 < a6 {
		o = y
		j = z
		k = A
		l = B
		goto a
	}
	dT = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		o = y
		j = z
		k = A
		l = B
		goto a
	}
	a9 = y
	ba = z
	bb = A
	bc = B
	goto n
H:
	Fn2143(m, g)
	a = m.M
	goto m
aJ:
	if 1073741823 < a7 {
		goto m
	}
	dV = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		goto m
	}
	goto H
aK:
	if 1073741823 < a8 {
		ag = p
		ah = q
		ai = r
		aj = s
		ak = t
		goto h
	}
	dX = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		ag = p
		ah = q
		ai = r
		aj = s
		ak = t
		goto h
	}
	goto aL
aA:
	Fn9630(m, ad)
	a = m.M
	goto e
F:
	Fn2143(m, bd)
	a = m.M
	goto l
aB:
	if 1073741823 < be {
		goto l
	}
	d2 = be + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = d2
	if d2 != 0 {
		goto l
	}
	goto F
G:
	Fn2143(m, bf)
	a = m.M
	goto e
aC:
	if 1073741823 < bg {
		goto e
	}
	d4 = bg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4
	if d4 != 0 {
		goto e
	}
	goto G
aD:
	if e7 == 0 {
		goto b0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(d5) < uint32(co) {
		goto b1
	}
b0:
	b8 = Fn1912(m, w)
	a = m.M
	if b8 != 0 {
		goto b2
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[5]))
	d6 = gL + 88
	bh = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = gK
	if bh == 0 {
		goto b3
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gN = *(*int32)(unsafe.Add(a, _consts[51]))
	if gN == 2 {
		goto b4
	}
	gO = 0
	gP = m.G0
	ae = gP - 16
	m.G0 = ae
	d7 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = gO
	d8 = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = b + 527
	gQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if gQ != 2 {
		goto b5
	}
	Fn4272(m, d8)
	a = m.M
	gR = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = d7
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if gS == gR {
		goto Y
	}
	Fn8558(m)
	a = m.M
Y:
	m.G0 = ae + 16
b4:
	gT = *(*int32)(unsafe.Add(a, _consts[52]))
	if gM == gT {
		goto b6
	}
	bi = b + 488
	d9 = 0
	gU = m.G0
	ea = 48
	n = gU - ea
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(d9)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(d9)
	gV = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(gV)
	Fn11410(m, n+36, n+47)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(bi))) = h2
	m.G0 = n + ea
b7:
	h4 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h5
	gY = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+496))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	ax = 1
	ay = b8
	az = gZ
	aA = g1
	aB = g0
	goto C
b2:
	b9 = b + 28
	ef = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if eg == 0 {
		goto b8
	}
	eh = eg
	Z = ef
b9:
	Fn9350(m, Z+16)
	a = m.M
	ei = Z + 56
	g2 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if g2 == -1 {
		goto ca
	}
	Fn9351(m, ei)
	a = m.M
ca:
	g3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g3 != -1 {
		goto cb
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[30]))
	if g4 < g5 {
		goto cc
	}
	Fn8596(m, bl)
	a = m.M
u:
	el = eh + -1
	if el != 0 {
		eh = el
		Z = Z + 72
		goto b9
	}
b8:
	g6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if g6 == 0 {
		goto cd
	}
	Fn12724(m, ef)
	a = m.M
cd:
	bm = -1
	bn = b8
	goto aE
ce:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn8566(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn8565(m, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	af = b + 488
	bk = Fn12721(m, 8)
	a = m.M
	if bk != 0 {
		goto cg
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	bj = Fn12722(m, 10)
	a = m.M
	if bj == 0 {
		goto cf
	}
	gW = 0
	gX = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(bj)+8)) = uint16(gX)
	h3 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(bj))) = h3
	D = Fn12722(m, 72)
	a = m.M
	if D == 0 {
		goto ce
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eb + 1
ch:
	ec = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = ec
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = d5
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = co
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	ed = 1
	ax = 0
	ay = ed
	az = E
	aA = D
	aB = ed
	goto C
b5:
	Fn11405(m, ae+4)
	a = m.M
	goto Y
cg:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bk))) = 19766508
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+28)) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ee)
	goto b7
cb:
	Fn9638(m, Z)
	a = m.M
	goto u
cc:
	ej = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ek
	if ek != 0 {
		goto u
	}
	Fn2143(m, bl)
	a = m.M
	goto u
aF:
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	if en != 0 {
		aC = bm
		aD = bn
		aE = E
		aF = K
		aG = F
		goto k
	}
	eE = bm
	eF = bn
	eG = E
	eH = K
	eI = F
	goto au
al:
	Fn9630(m, al)
	a = m.M
	goto d
A:
	Fn2143(m, bo)
	a = m.M
	goto i
am:
	if 1073741823 < bp {
		goto i
	}
	es = bp + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = es
	if es != 0 {
		goto i
	}
	goto A
B:
	Fn2143(m, bq)
	a = m.M
	goto d
an:
	if 1073741823 < br {
		goto d
	}
	eu = br + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eu
	if eu != 0 {
		goto d
	}
	goto B
ar:
	Fn9638(m, aa)
	a = m.M
	goto j
as:
	ez = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ez {
		goto j
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eA
	if eA != 0 {
		goto j
	}
	Fn2143(m, bs)
	a = m.M
	goto j
}
func Fn11009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bS, u, C, aG, aH, aI, aJ, aK, y, aL, aM, aN, D, b, E, aO int32
	var aP, aQ, t, c, z, bT, aR, d, Z, v, aS, aT, aU, bU, aV, aW int32
	var aa, F, ab, G, aX, bV, bW, aY, aZ, ac, H, ad, I, a0, bX, bY int32
	var a1, f, J, a2, ae, K, A, af, bZ, b0, a3, a4, b1, a5, b2, ag int32
	var b3, h, b4, i, b5, j, b6, k, b7, l, b8, n, ah, L, ai, a6 int32
	var a7, b9, a8, ca, w, a9, ba, bb, aj, bc, bd, N, be, ak, al, bf int32
	var B, am, O, cb, an, bg, e, g, P, x, bh, bi, ao, cc, cd, bj int32
	var ap, aq, bk, Q, bl, o, R, ar, as, at, S, T, bm, au, av, ce int32
	var bn, aw, U, bo, bp, bq, ax, br, V, bs, W, bt, ay, az, cf, bu int32
	var bv, aA, aB, cg, p, ch, q, ci, r, cj, s, aC, aD, X, bw, bx int32
	var aE, by, bz, bA, aF, Y, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	_ = cd
	bS = m.G0
	u = bS - 336
	m.G0 = u
	bD = 4611686018427387904
	bE = base.I64_extend_i32_u(l1)
	bF = base.I64_div_u_s(bD, bE)
	if uint32(l1) < 4097 {
		goto k
	}
	C = 1
	aG = base.I32_clz(l1|C) ^ 31
	aH = aG - int32(uint32(aG)>>(uint(C)%32))
	y = int32(uint32(int32(int64(C<<(uint(aH)%32))+int64(int32(uint32(l1)>>(uint(aH)%32))))) >> (uint(C) % 32))
l:
	bG = bF + base.I64_extend_i32_u(base.B2i32(bF*bE != bD))
	aL = l0 + -4
	aM = l0 + 8
	aN = 0
	D = 1
	b = aN
	E = aN
m:
	aO = 0
	aP = base.B2i32(uint32(b) < uint32(l1))
	if aP == aO {
		ak = aO
		al = 1
		goto n
	}
	aQ = b << 2
	t = l0 + aQ
	c = l1 - b
	if uint32(c) < uint32(y) {
		goto c
	}
	if 2 <= uint32(c) {
		goto o
	}
	w = c
a:
	a9 = 1
	N = w<<(uint(a9)%32) | a9
d:
	be = 1
	bN = base.I64_extend_i32_u(b)
	ak = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(N)>>(uint(be)%32))+b)+bN)*bG ^ (base.I64_extend_i32_u(b-int32(uint32(D)>>(uint(be)%32)))+bN)*bG))
	al = N
n:
	if uint32(E) < 2 {
		bz = D
		bA = E
		goto e
	}
	bf = b << 2
	B = D
	am = E
p:
	O = am + -1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(u+270+O))))
	if uint32(cb) < uint32(ak) {
		bz = B
		bA = am
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(u+4+O<<2)))
	bg = 1
	e = int32(uint32(an) >> (uint(bg) % 32))
	g = int32(uint32(B) >> (uint(bg) % 32))
	P = e + g
	if uint32(l3) < uint32(P) {
		goto q
	}
	if (an|B)&1 == 0 {
		goto r
	}
q:
	x = l0 + (b-P)<<2
	if an&1 == 0 {
		goto s
	}
t:
	if B&1 != 0 {
		goto u
	}
	bi = 1
	Fn11010(m, x+e<<2, g, l2, l3, base.I32_clz(g|bi)<<(uint(bi)%32)^62, 0, l5)
	a = m.M
u:
	if g == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if uint32(e) < uint32(g) {
		goto v
	}
	ao = g
w:
	if uint32(l3) < uint32(ao) {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l5)))
	cd = base.B2i32(uint32(g) < uint32(e))
	bj = 2
	ap = x + e<<(uint(bj)%32)
	aq = ao << (uint(bj) % 32)
	if aq == 0 {
		goto x
	}
	if uint32(g) < uint32(e) {
		goto y
	}
	bk = x
z:
	base.MemoryCopy(m, l2, bk, aq)
x:
	Q = l2 + aq
	bl = *(*int32)(unsafe.Add(a, uint32(cc)))
	o = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if uint32(g) < uint32(e) {
		goto A
	}
	ar = ap
	as = x
	at = l2
B:
	S = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(o) <= uint32(S) {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(o) <= uint32(T) {
		goto D
	}
	bm = 12
	au = *(*int32)(unsafe.Add(a, uint32(R+T*bm)+8))
	av = *(*int32)(unsafe.Add(a, uint32(R+S*bm)+8))
	ce = base.B2i32(uint32(au) < uint32(av))
	if uint32(au) < uint32(av) {
		goto E
	}
	bn = T
F:
	*(*int32)(unsafe.Add(a, uint32(as))) = bn
	aw = as + 4
	U = at + base.B2i32(uint32(av) <= uint32(au))<<2
	if U == Q {
		aC = aw
		aD = Q
		X = U
		goto f
	}
	bo = ar + ce<<2
	if bo != l0+bf {
		ar = bo
		as = aw
		at = U
		goto B
	}
	aC = aw
	aD = Q
	X = U
f:
	bw = aD - X
	if bw == 0 {
		goto b
	}
	base.MemoryCopy(m, aC, X, bw)
b:
	bx = 1
	aE = P<<(uint(bx)%32) | bx
G:
	by = 1
	if uint32(by) < uint32(O) {
		B = aE
		am = O
		goto p
	}
	aF = aE
	Y = by
H:
	*(*uint8)(unsafe.Add(a, uint32(u+270+Y))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(u+4+Y<<2))) = aF
	if aP == 0 {
		goto g
	}
	bB = 1
	D = al
	b = int32(uint32(al)>>(uint(bB)%32)) + b
	E = Y + bB
	goto m
k:
	aI = l1 - int32(uint32(l1)>>1)
	aJ = 64
	if uint32(aI) < uint32(aJ) {
		goto I
	}
	aK = aJ
J:
	y = aK
	goto l
I:
	aK = aI
	goto J
g:
	if aF&1 != 0 {
		goto K
	}
	bC = 1
	Fn11010(m, l0, l1, l2, l3, base.I32_clz(l1|bC)<<(uint(bC)%32)^62, 0, l5)
	a = m.M
K:
	m.G0 = u + 336
	return
c:
	if l4 != 0 {
		goto L
	}
	if uint32(y) < uint32(c) {
		goto M
	}
	ba = c
N:
	N = ba << 1
	goto d
o:
	z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l5)))
	aR = *(*int32)(unsafe.Add(a, uint32(bT)))
	d = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(d) <= uint32(z) {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(d) <= uint32(Z) {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = 12
	aT = *(*int32)(unsafe.Add(a, uint32(v+Z*aS)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(v+z*aS)+8))
	bU = base.B2i32(uint32(aT) < uint32(aU))
	if uint32(aT) < uint32(aU) {
		goto Q
	}
	aV = 2
	if c == aV {
		w = aV
		goto a
	}
	aW = 2
	aa = aW
	F = z
	ab = aM + b<<(uint(aW)%32)
R:
	G = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d) <= uint32(G) {
		goto S
	}
	if uint32(d) <= uint32(F) {
		goto T
	}
	aX = 12
	bV = *(*int32)(unsafe.Add(a, uint32(v+F*aX)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(v+G*aX)+8))
	if uint32(bV) < uint32(bW) {
		f = aa
		goto h
	}
	aY = aa + 1
	if c != aY {
		aa = aY
		F = G
		ab = ab + 4
		goto R
	}
U:
	f = c
h:
	if uint32(f) < uint32(y) {
		goto c
	}
	if bU == 0 {
		w = f
		goto a
	}
	J = int32(uint32(f) >> 1)
	if J == 0 {
		w = f
		goto a
	}
	a2 = f << 2
	ae = t + a2
	if J == 1 {
		ah = f
		L = 0
		ai = ae
		goto i
	}
	K = aL + (a2 + aQ)
	A = t
	af = 0
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	a3 = 2
	a4 = ae + (af^1073741822)<<(uint(a3)%32)
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = A + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b2
	*(*int32)(unsafe.Add(a, uint32(a5))) = b1
	ag = af + a3
	if J&2147483646 != ag {
		K = K + -8
		A = A + 8
		af = ag
		goto V
	}
	if J&1 == 0 {
		w = f
		goto a
	}
	ah = f
	L = ag
	ai = ae
i:
	a6 = 2
	a7 = t + L<<(uint(a6)%32)
	b9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = ai + (L^-1)<<(uint(a6)%32)
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ca
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9
	w = ah
	goto a
W:
	ah = 2
	L = 0
	ai = t + 8
	goto i
X:
	b8 = m.G0
	n = b8 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	bM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bM | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bM | base.I64_extend_i32_u(n+12)
	Fn8589(m, 16778292, n+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	b7 = m.G0
	l = b7 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	bL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bL | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bL | base.I64_extend_i32_u(l+12)
	Fn8589(m, 16778292, l+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b6 = m.G0
	k = b6 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	bK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bK | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bK | base.I64_extend_i32_u(k+12)
	Fn8589(m, 16778292, k+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	b5 = m.G0
	j = b5 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	bJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bJ | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bJ | base.I64_extend_i32_u(j+12)
	Fn8589(m, 16778292, j+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b4 = m.G0
	i = b4 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	bI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bI | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI | base.I64_extend_i32_u(i+12)
	Fn8589(m, 16778292, i+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b3 = m.G0
	h = b3 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	bH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bH | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bH | base.I64_extend_i32_u(h+12)
	Fn8589(m, 16778292, h+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if c == 2 {
		goto W
	}
	aZ = 2
	ac = aZ
	H = z
	ad = aM + b<<(uint(aZ)%32)
Z:
	I = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(d) <= uint32(I) {
		goto Y
	}
	if uint32(d) <= uint32(H) {
		goto X
	}
	a0 = 12
	bX = *(*int32)(unsafe.Add(a, uint32(v+H*a0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(v+I*a0)+8))
	if uint32(bY) <= uint32(bX) {
		f = ac
		goto h
	}
	a1 = ac + 1
	if c != a1 {
		ac = a1
		H = I
		ad = ad + 4
		goto Z
	}
	goto U
L:
	bb = 32
	if uint32(c) < uint32(bb) {
		goto aa
	}
	aj = bb
ab:
	bc = 0
	Fn11010(m, t, aj, l2, l3, bc, bc, l5)
	a = m.M
	bd = 1
	N = aj<<(uint(bd)%32) | bd
	goto d
M:
	ba = y
	goto N
aa:
	aj = c
	goto ab
e:
	aF = bz
	Y = bA
	goto H
s:
	bh = 1
	Fn11010(m, x, e, l2, l3, base.I32_clz(e|bh)<<(uint(bh)%32)^62, 0, l5)
	a = m.M
	goto t
r:
	aE = P << 1
	goto G
v:
	ao = e
	goto w
y:
	bk = ap
	goto z
j:
	aC = aB
	aD = aA
	X = l2
	goto f
D:
	cj = m.G0
	s = cj - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = T
	bR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bR | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bR | base.I64_extend_i32_u(s+12)
	Fn8589(m, 16778292, s+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ci = m.G0
	r = ci - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	bQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bQ | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bQ | base.I64_extend_i32_u(r+12)
	Fn8589(m, 16778292, r+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bp = ap
	bq = Q
	ax = aL + bf
ac:
	br = bq + -4
	V = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(o) <= uint32(V) {
		goto ad
	}
	bs = bp + -4
	W = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(o) <= uint32(W) {
		goto ae
	}
	bt = 12
	ay = *(*int32)(unsafe.Add(a, uint32(R+W*bt)+8))
	az = *(*int32)(unsafe.Add(a, uint32(R+V*bt)+8))
	cf = base.B2i32(uint32(ay) < uint32(az))
	if uint32(ay) < uint32(az) {
		goto af
	}
	bu = V
ag:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu
	bv = 2
	aA = br + cf<<(uint(bv)%32)
	aB = bs + base.B2i32(uint32(az) <= uint32(ay))<<(uint(bv)%32)
	if aB == x {
		goto j
	}
	if aA != l2 {
		bp = aB
		bq = aA
		ax = ax + -4
		goto ac
	}
	goto j
E:
	bn = S
	goto F
ae:
	ch = m.G0
	q = ch - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = W
	bP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bP | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bP | base.I64_extend_i32_u(q+12)
	Fn8589(m, 16778292, q+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cg = m.G0
	p = cg - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	bO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bO | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bO | base.I64_extend_i32_u(p+12)
	Fn8589(m, 16778292, p+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bu = W
	goto ag
	goto g
}
func Fn11010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ge, as, at, d, b, au, bn, av, Q, R, ab, bo, bp, gf, gg, gh int32
	var bq, br, bs, bt, gi, cN, S, bu, bv, bw, bx, cO, cP, cQ, cR, cS int32
	var cT, gj, by, cU, cV, T, bz, bA, bB, bC, cW, cX, cY, cZ, c0, c1 int32
	var ac, aw, bD, k, c2, bE, c3, ax, c4, c5, gk, gl, bF, ay, ad, bG int32
	var ae, bH, c6, c7, c8, c9, i, af, bI, U, ag, az, o, da, gm, db int32
	var aA, dc, gn, dd, de, aB, df, gp, dg, dh, aC, bJ, di, gq, dj, dk int32
	var dl, bK, bL, ah, bM, dm, dn, ai, do, bN, bO, dp, aD, bP, dq, dr int32
	var gr, ds, dt, bQ, f, bR, du, dv, gs, dw, dx, gt, p, gu, q, gv int32
	var r, gw, s, dy, dz, gx, t, aj, bS, dA, V, ak, bT, gy, dB, bU int32
	var gz, gA, gB, bV, dC, dD, bW, bX, dE, gC, dF, dG, bY, aE, aF, bZ int32
	var b0, al, dH, dI, dJ, b1, dK, l, am, u, W, an, b2, aG, dL, gD int32
	var dM, aH, dN, gE, dO, dP, aI, dQ, gF, dR, dS, aJ, b3, dT, gG, dU int32
	var dV, dW, b4, aK, b5, b6, dX, b7, dY, aL, dZ, d0, b8, d1, b9, aM int32
	var ca, d2, gH, d3, d4, cb, cc, d5, g, gI, aN, ao, d6, cd, X, ap int32
	var ce, gJ, d7, cf, gK, gL, gM, cg, d8, d9, ch, ci, ea, gN, eb, aO int32
	var gO, c, gP, v, gQ, w, gR, x, gS, y, gT, z, gU, A, gV, B int32
	var gW, C, gX, gY, D, gZ, E, g0, F, g1, G, g2, H, g3, I, g4 int32
	var J, h, j, e, Y, ec, ed, ee, g5, g6, g7, g8, n, g9, ef, eg int32
	var ha, eh, cj, ck, cl, cm, cn, ei, co, aP, ej, aQ, aR, ek, el, cp int32
	var cq, hb, em, aS, en, aT, aU, eo, ep, eq, er, es, aV, aW, hc, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, hd, eD, he, eE, cr, cs, ct int32
	var cu, cv, eF, cw, aX, eG, aY, aZ, eH, eI, cx, cy, hf, eJ, a0, eK int32
	var a1, a2, eL, eM, eN, eO, eP, a3, a4, hg, eQ, eR, eS, eT, eU, eV int32
	var eW, K, eX, Z, cz, cA, cB, eY, eZ, aq, a5, e0, hh, e1, e2, a6 int32
	var e3, a7, e4, hi, e5, e6, e7, e8, e9, a8, fa, aa, cC, cD, cE, fb int32
	var fc, ar, a9, fd, hj, fe, ff, ba, fg, bb, fh, hk, fi, fj, fk, fl int32
	var fm, fn, fo, cF, cG, cH, cI, cJ, fp, cK, bc, fq, bd, be, fr, fs int32
	var cL, cM, hl, ft, bf, fu, bg, bh, fv, fw, P, bi, fx, fy, bj, bk int32
	var hm, fz, fA, fB, fC, fD, fE, fF, bl, hn, fG, ho, fH, fI, fJ, fK int32
	var fL, hp, L, fM, fN, hq, N, fO, fP, hr, O int32
	var fQ, fR, fS, fT, fU, bm, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	_, _, _ = hc, hg, hm
	ge = m.G0
	as = ge - 16
	m.G0 = as
	if 33 <= uint32(l1) {
		goto p
	}
	h = l0
	j = l1
b:
	if uint32(j) < 2 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l6)))
	Y = int32(uint32(j) >> 1)
	if 15 < uint32(j) {
		goto q
	}
	ec = Y << 2
	ed = l2 + ec
	ee = h + ec
	if uint32(j) <= 7 {
		goto r
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11012(m, h, l2, g5)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11012(m, ee, ed, g6)
	a = m.M
	K = 4
c:
	if uint32(Y) <= uint32(K) {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	cA = K << 2
	cB = K
t:
	eY = cB << 2
	eZ = l2 + eY
	aq = *(*int32)(unsafe.Add(a, uint32(h+eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = aq
	if uint32(Z) <= uint32(aq) {
		fK = Z
		fL = aq
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(eZ+-4)))
	if uint32(Z) <= uint32(a5) {
		fM = a5
		fN = Z
		goto e
	}
	e0 = 12
	hh = *(*int32)(unsafe.Add(a, uint32(cz+a5*e0)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cz+aq*e0)+8))
	if uint32(e1) <= uint32(hh) {
		goto u
	}
	e2 = a5
	a6 = cA
v:
	e3 = l2 + a6
	*(*int32)(unsafe.Add(a, uint32(e3))) = e2
	if a6 != 4 {
		goto w
	}
	e5 = l2
x:
	*(*int32)(unsafe.Add(a, uint32(e5))) = aq
u:
	e6 = cB + 1
	if e6 != Y {
		cA = cA + 4
		cB = e6
		goto t
	}
s:
	e7 = j - Y
	if uint32(e7) <= uint32(K) {
		goto y
	}
	e8 = 2
	e9 = Y << (uint(e8) % 32)
	a8 = l2 + e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	cD = K
	cE = K << (uint(e8) % 32)
z:
	fb = cD << 2
	fc = a8 + fb
	ar = *(*int32)(unsafe.Add(a, uint32(h+e9+fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = ar
	if uint32(aa) <= uint32(ar) {
		fK = aa
		fL = ar
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(fc+-4)))
	if uint32(aa) <= uint32(a9) {
		fM = a9
		fN = aa
		goto e
	}
	fd = 12
	hj = *(*int32)(unsafe.Add(a, uint32(cC+a9*fd)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(cC+ar*fd)+8))
	if uint32(fe) <= uint32(hj) {
		goto A
	}
	ff = a9
	ba = cE
B:
	fg = a8 + ba
	*(*int32)(unsafe.Add(a, uint32(fg))) = ff
	if ba != 4 {
		goto C
	}
	fi = a8
D:
	*(*int32)(unsafe.Add(a, uint32(fi))) = ar
A:
	fj = cD + 1
	if fj != e7 {
		cD = fj
		cE = cE + 4
		goto z
	}
y:
	fk = 2
	fl = -4
	fm = j<<(uint(fk)%32) + fl
	fn = int32(uint32(j) >> 1)
	fo = l2 + fn<<(uint(fk)%32)
	cF = l2
	cG = h
	cH = fo
	cI = h + fm
	cJ = l2 + fm
	fp = fn
	cK = fo + fl
E:
	bc = *(*int32)(unsafe.Add(a, uint32(cH)))
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	if uint32(bd) <= uint32(bc) {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(bd) <= uint32(be) {
		goto G
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fs = 12
	cL = *(*int32)(unsafe.Add(a, uint32(fr+be*fs)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(fr+bc*fs)+8))
	hl = base.B2i32(uint32(cL) < uint32(cM))
	if uint32(cL) < uint32(cM) {
		goto H
	}
	ft = be
I:
	*(*int32)(unsafe.Add(a, uint32(cG))) = ft
	bf = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if uint32(bg) <= uint32(bf) {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(bg) <= uint32(bh) {
		goto K
	}
	fv = cG + 4
	fw = 2
	P = cF + base.B2i32(uint32(cM) <= uint32(cL))<<(uint(fw)%32)
	bi = cH + hl<<(uint(fw)%32)
	fx = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fy = 12
	bj = *(*int32)(unsafe.Add(a, uint32(fx+bh*fy)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(fx+bf*fy)+8))
	hm = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto L
	}
	fz = bf
M:
	*(*int32)(unsafe.Add(a, uint32(cI))) = fz
	fA = -4
	if uint32(bj) < uint32(bk) {
		goto N
	}
	fB = 0
O:
	fC = cK + fB
	if uint32(bk) <= uint32(bj) {
		goto P
	}
	fD = 0
Q:
	fE = cJ + fD
	fF = fp + -1
	if fF != 0 {
		cF = P
		cG = fv
		cH = bi
		cI = cI + fA
		cJ = fE
		fp = fF
		cK = fC
		goto E
	}
	bl = fC + 4
	if j&1 == 0 {
		fI = P
		fJ = bi
		goto R
	}
	hn = base.B2i32(uint32(P) < uint32(bl))
	if uint32(P) < uint32(bl) {
		goto S
	}
	fG = bi
T:
	ho = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = ho
	fH = 2
	fI = P + hn<<(uint(fH)%32)
	fJ = bi + base.B2i32(uint32(bl) <= uint32(P))<<(uint(fH)%32)
R:
	if fI != bl {
		goto f
	}
	if fJ != fE+4 {
		goto f
	}
a:
	m.G0 = as + 16
	return
p:
	at = l2 + -4
	d = l0
	b = l1
	au = l4
	bn = l5
g:
	if au != 0 {
		goto U
	}
	Fn11009(m, d, b, l2, l3, 1, l6)
	a = m.M
	goto a
V:
	g4 = m.G0
	J = g4 - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aM
	ga = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ga | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ga | base.I64_extend_i32_u(J+12)
	Fn8589(m, 16778292, J+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	g3 = m.G0
	I = g3 - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b7
	f9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = f9 | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = f9 | base.I64_extend_i32_u(I+12)
	Fn8589(m, 16778292, I+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	g2 = m.G0
	H = g2 - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aJ
	f8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = f8 | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = f8 | base.I64_extend_i32_u(H+12)
	Fn8589(m, 16778292, H+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	g1 = m.G0
	G = g1 - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aI
	f7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = f7 | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = f7 | base.I64_extend_i32_u(G+12)
	Fn8589(m, 16778292, G+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	g0 = m.G0
	F = g0 - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aH
	f6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = f6 | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = f6 | base.I64_extend_i32_u(F+12)
	Fn8589(m, 16778292, F+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gZ = m.G0
	E = gZ - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aG
	f5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = f5 | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = f5 | base.I64_extend_i32_u(E+12)
	Fn8589(m, 16778292, E+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gY = m.G0
	D = gY - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b1
	f4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = f4 | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = f4 | base.I64_extend_i32_u(D+12)
	Fn8589(m, 16778292, D+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gW = m.G0
	C = gW - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 19779940
	gX = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+28)) = uint16(gX)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19779860
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = C + 12
	Fn11141(m, C+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gV = m.G0
	B = gV - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	f3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = f3 | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = f3 | base.I64_extend_i32_u(B+12)
	Fn8589(m, 16778292, B+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	gU = m.G0
	A = gU - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	f2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = f2 | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = f2 | base.I64_extend_i32_u(A+12)
	Fn8589(m, 16778292, A+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	gT = m.G0
	z = gT - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	f1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = f1 | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = f1 | base.I64_extend_i32_u(z+12)
	Fn8589(m, 16778292, z+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gS = m.G0
	y = gS - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bE
	f0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = f0 | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = f0 | base.I64_extend_i32_u(y+12)
	Fn8589(m, 16778292, y+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gR = m.G0
	x = gR - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bA
	fZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fZ | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fZ | base.I64_extend_i32_u(x+12)
	Fn8589(m, 16778292, x+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gQ = m.G0
	w = gQ - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	fY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fY | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fY | base.I64_extend_i32_u(w+12)
	Fn8589(m, 16778292, w+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gP = m.G0
	v = gP - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = by
	fX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fX | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fX | base.I64_extend_i32_u(v+12)
	Fn8589(m, 16778292, v+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aO = 19779876
	gO = m.G0
	c = gO - 32
	m.G0 = c
	if uint32(b) < uint32(g) {
		goto al
	}
	if uint32(b) < uint32(b) {
		goto am
	}
	bm = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g) <= uint32(b) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	av = int32(uint32(b) >> 3)
	Q = d + av*28
	R = d + av<<4
	if uint32(b) < 64 {
		goto ao
	}
	if uint32(av) < 8 {
		bq = d
		br = R
		bs = Q
		goto ap
	}
	ab = int32(uint32(av) >> 3)
	bo = ab << 4
	bp = ab * 28
	gf = Fn11011(m, d, d+bo, d+bp, ab, l6)
	a = m.M
	gg = Fn11011(m, R, R+bo, R+bp, ab, l6)
	a = m.M
	gh = Fn11011(m, Q, Q+bo, Q+bp, ab, l6)
	a = m.M
	bq = gf
	br = gg
	bs = gh
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(bq)))
	gi = *(*int32)(unsafe.Add(a, uint32(l6)))
	cN = *(*int32)(unsafe.Add(a, uint32(gi)))
	S = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if uint32(S) <= uint32(bt) {
		goto aq
	}
	bu = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(S) <= uint32(bu) {
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(S) <= uint32(bv) {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	bx = 12
	cO = *(*int32)(unsafe.Add(a, uint32(bw+bu*bx)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bw+bt*bx)+8))
	cQ = base.B2i32(uint32(cO) < uint32(cP))
	cR = *(*int32)(unsafe.Add(a, uint32(bw+bv*bx)+8))
	if cQ^base.B2i32(uint32(cR) < uint32(cO)) != 0 {
		goto at
	}
	cS = br
au:
	if cQ^base.B2i32(uint32(cR) < uint32(cP)) != 0 {
		goto av
	}
	cT = cS
aw:
	gj = *(*int32)(unsafe.Add(a, uint32(l6)))
	ac = cT
	aw = gj
ax:
	bD = au + -1
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = k
	c2 = int32(uint32(ac-d) >> 2)
	if bn == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bn)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if uint32(ax) <= uint32(bE) {
		goto ag
	}
	if uint32(ax) <= uint32(k) {
		goto af
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	c5 = 12
	gk = *(*int32)(unsafe.Add(a, uint32(c4+k*c5)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(c4+bE*c5)+8))
	if uint32(gl) <= uint32(gk) {
		goto i
	}
ay:
	if uint32(l3) < uint32(b) {
		goto h
	}
	bF = b << 2
	ay = l2 + bF
	ad = c2
	bG = 0
	ae = d
	bH = ay
az:
	c6 = ad + -3
	if uint32(ad) < uint32(c6) {
		goto aA
	}
	c7 = c6
aB:
	c8 = d + c7<<2
	if uint32(c8) <= uint32(ae) {
		bL = bG
		ah = ae
		bM = bH
		goto aC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if uint32(i) <= uint32(k) {
		goto aD
	}
	af = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	bI = bG
	U = ae
	ag = bH
aE:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(i) <= uint32(az) {
		dx = az
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(af+k*12)+8))
	da = *(*int32)(unsafe.Add(a, uint32(af+az*12)+8))
	gm = base.B2i32(uint32(o) < uint32(da))
	if uint32(o) < uint32(da) {
		goto aF
	}
	db = ag + -4
aG:
	*(*int32)(unsafe.Add(a, uint32(db+bI<<2))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(i) <= uint32(aA) {
		goto aH
	}
	dc = *(*int32)(unsafe.Add(a, uint32(af+aA*12)+8))
	gn = base.B2i32(uint32(o) < uint32(dc))
	if uint32(o) < uint32(dc) {
		goto aI
	}
	dd = ag + -8
aJ:
	de = bI + gm
	*(*int32)(unsafe.Add(a, uint32(dd+de<<2))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if uint32(i) <= uint32(aB) {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, uint32(af+aB*12)+8))
	gp = base.B2i32(uint32(o) < uint32(df))
	if uint32(o) < uint32(df) {
		goto aL
	}
	dg = ag + -12
aM:
	dh = de + gn
	*(*int32)(unsafe.Add(a, uint32(dg+dh<<2))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if uint32(i) <= uint32(aC) {
		goto aN
	}
	bJ = ag + -16
	di = *(*int32)(unsafe.Add(a, uint32(af+aC*12)+8))
	gq = base.B2i32(uint32(o) < uint32(di))
	if uint32(o) < uint32(di) {
		goto aO
	}
	dj = bJ
aP:
	dk = dh + gp
	*(*int32)(unsafe.Add(a, uint32(dj+dk<<2))) = aC
	dl = dk + gq
	bK = U + 16
	if uint32(bK) < uint32(c8) {
		bI = dl
		U = bK
		ag = bJ
		goto aE
	}
	bL = dl
	ah = bK
	bM = bJ
aC:
	dm = d + ad<<2
	if uint32(dm) <= uint32(ah) {
		f = bL
		bR = ah
		du = bM
		goto aQ
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	ai = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if uint32(ai) <= uint32(k) {
		goto aR
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bN = bL
	bO = ah
	dp = bM
aS:
	aD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(ai) <= uint32(aD) {
		dz = aD
		goto k
	}
	bP = dp + -4
	dq = *(*int32)(unsafe.Add(a, uint32(do+k*12)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(do+aD*12)+8))
	gr = base.B2i32(uint32(dq) < uint32(dr))
	if uint32(dq) < uint32(dr) {
		goto aT
	}
	ds = bP
aU:
	*(*int32)(unsafe.Add(a, uint32(ds+bN<<2))) = aD
	dt = bN + gr
	bQ = bO + 4
	if uint32(bQ) < uint32(dm) {
		bN = dt
		bO = bQ
		dp = bP
		goto aS
	}
	f = dt
	bR = bQ
	du = bP
aQ:
	if ad == b {
		goto aV
	}
	dv = du + -4
	gs = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(dv+f<<2))) = gs
	ad = b
	bG = f
	ae = bR + 4
	bH = dv
	goto az
ao:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = *(*int32)(unsafe.Add(a, uint32(l6)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	T = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if uint32(T) <= uint32(by) {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(T) <= uint32(bz) {
		goto ai
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(T) <= uint32(bA) {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	bC = 12
	cW = *(*int32)(unsafe.Add(a, uint32(bB+bz*bC)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bB+by*bC)+8))
	cY = base.B2i32(uint32(cW) < uint32(cX))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB+bA*bC)+8))
	if cY^base.B2i32(uint32(cZ) < uint32(cW)) != 0 {
		goto aW
	}
	c0 = R
aX:
	if cY^base.B2i32(uint32(cZ) < uint32(cX)) != 0 {
		goto aY
	}
	c1 = c0
aZ:
	ac = c1
	aw = cU
	goto ax
as:
	Fn8606(m, bv, S, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8606(m, bu, S, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8606(m, bt, S, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cS = bs
	goto au
av:
	cT = bq
	goto aw
aW:
	c0 = Q
	goto aX
aY:
	c1 = d
	goto aZ
i:
	if uint32(l3) < uint32(b) {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l6)))
	bY = b << 2
	aE = l2 + bY
	aF = d
	bZ = aE
	b0 = 0
	al = c2
a0:
	dH = al + -3
	if uint32(al) < uint32(dH) {
		goto a1
	}
	dI = dH
a2:
	dJ = d + dI<<2
	if uint32(dJ) <= uint32(aF) {
		aK = aF
		b5 = bZ
		b6 = b0
		goto a3
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dK = *(*int32)(unsafe.Add(a, uint32(dG)))
	l = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if uint32(l) <= uint32(b1) {
		goto ab
	}
	am = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	u = *(*int32)(unsafe.Add(a, uint32(am+b1*12)+8))
	W = aF
	an = bZ
	b2 = b0
a4:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(l) <= uint32(aG) {
		goto aa
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am+aG*12)+8))
	gD = base.B2i32(uint32(u) <= uint32(dL))
	if uint32(u) <= uint32(dL) {
		goto a5
	}
	dM = an + -4
a6:
	*(*int32)(unsafe.Add(a, uint32(dM+b2<<2))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if uint32(l) <= uint32(aH) {
		goto Z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(am+aH*12)+8))
	gE = base.B2i32(uint32(u) <= uint32(dN))
	if uint32(u) <= uint32(dN) {
		goto a7
	}
	dO = an + -8
a8:
	dP = b2 + gD
	*(*int32)(unsafe.Add(a, uint32(dO+dP<<2))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if uint32(l) <= uint32(aI) {
		goto Y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(am+aI*12)+8))
	gF = base.B2i32(uint32(u) <= uint32(dQ))
	if uint32(u) <= uint32(dQ) {
		goto a9
	}
	dR = an + -12
ba:
	dS = dP + gE
	*(*int32)(unsafe.Add(a, uint32(dR+dS<<2))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if uint32(l) <= uint32(aJ) {
		goto X
	}
	b3 = an + -16
	dT = *(*int32)(unsafe.Add(a, uint32(am+aJ*12)+8))
	gG = base.B2i32(uint32(u) <= uint32(dT))
	if uint32(u) <= uint32(dT) {
		goto bb
	}
	dU = b3
bc:
	dV = dS + gF
	*(*int32)(unsafe.Add(a, uint32(dU+dV<<2))) = aJ
	dW = dV + gG
	b4 = W + 16
	if uint32(b4) < uint32(dJ) {
		W = b4
		an = b3
		b2 = dW
		goto a4
	}
	aK = b4
	b5 = b3
	b6 = dW
a3:
	dX = d + al<<2
	if uint32(dX) <= uint32(aK) {
		cc = aK
		d5 = b5
		g = b6
		goto bd
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(dG)))
	aL = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	if uint32(aL) <= uint32(b7) {
		goto W
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+b7*12)+8))
	b8 = aK
	d1 = b5
	b9 = b6
be:
	aM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(aL) <= uint32(aM) {
		goto V
	}
	ca = d1 + -4
	d2 = *(*int32)(unsafe.Add(a, uint32(dZ+aM*12)+8))
	gH = base.B2i32(uint32(d0) <= uint32(d2))
	if uint32(d0) <= uint32(d2) {
		goto bf
	}
	d3 = ca
bg:
	*(*int32)(unsafe.Add(a, uint32(d3+b9<<2))) = aM
	d4 = b9 + gH
	cb = b8 + 4
	if uint32(cb) < uint32(dX) {
		b8 = cb
		d1 = ca
		b9 = d4
		goto be
	}
	cc = cb
	d5 = ca
	g = d4
bd:
	if al == b {
		goto bh
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(l2+g<<2))) = gI
	aF = cc + 4
	bZ = d5 + -4
	b0 = g + 1
	al = b
	goto a0
aV:
	aj = f << 2
	if aj == 0 {
		goto bi
	}
	base.MemoryCopy(m, d, l2, aj)
bi:
	bS = b - f
	if b == f {
		goto l
	}
	dA = bS & 3
	if 4294967292 < uint32(f-b) {
		dC = 0
		goto bj
	}
	V = d + aj
	ak = 0
	bT = at + bF
bk:
	gy = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	dB = 4
	bU = 2
	gz = *(*int32)(unsafe.Add(a, uint32(ay+(ak^1073741822)<<(uint(bU)%32))))
	*(*int32)(unsafe.Add(a, uint32(V+dB))) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ay+(ak^1073741821)<<(uint(bU)%32))))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ay+(ak^1073741820)<<(uint(bU)%32))))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = gB
	bV = ak + dB
	if bS&-4 != bV {
		V = V + 16
		ak = bV
		bT = bT + -16
		goto bk
	}
	if dA == 0 {
		goto l
	}
	dC = bV
bj:
	dD = dC << 2
	bW = at + (bF - dD)
	bX = d + dD + aj
	dE = dA
bl:
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = gC
	dF = dE + -1
	if dF != 0 {
		bW = bW + -4
		bX = bX + 4
		dE = dF
		goto bl
	}
l:
	if f == 0 {
		goto i
	}
	if uint32(b) < uint32(f) {
		goto ac
	}
	Fn11010(m, d+aj, bS, l2, l3, bD, as+12, l6)
	a = m.M
	if 33 <= uint32(f) {
		b = f
		au = bD
		goto g
	}
	h = d
	j = f
	goto b
k:
	gx = m.G0
	t = gx - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dz
	fU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = fU | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = fU | base.I64_extend_i32_u(t+12)
	Fn8589(m, 16778292, t+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dy) < uint32(ai) {
		goto ad
	}
	dz = dy
	goto k
aN:
	gw = m.G0
	s = gw - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aC
	fT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = fT | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = fT | base.I64_extend_i32_u(s+12)
	Fn8589(m, 16778292, s+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	gv = m.G0
	r = gv - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aB
	fS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fS | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fS | base.I64_extend_i32_u(r+12)
	Fn8589(m, 16778292, r+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gu = m.G0
	q = gu - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aA
	fR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fR | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fR | base.I64_extend_i32_u(q+12)
	Fn8589(m, 16778292, q+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G0
	p = gt - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dx
	fQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fQ | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fQ | base.I64_extend_i32_u(p+12)
	Fn8589(m, 16778292, p+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(dw) < uint32(i) {
		goto ae
	}
	dx = dw
	goto j
aA:
	c7 = 0
	goto aB
aF:
	db = l2
	goto aG
aI:
	dd = l2
	goto aJ
aL:
	dg = l2
	goto aM
aO:
	dj = l2
	goto aP
aT:
	ds = l2
	goto aU
bh:
	aN = g << 2
	if aN == 0 {
		goto bm
	}
	base.MemoryCopy(m, d, l2, aN)
bm:
	if b == g {
		goto a
	}
	ao = b - g
	d6 = ao & 3
	cd = d + aN
	if 4294967292 < uint32(g-b) {
		d8 = 0
		goto bn
	}
	X = cd
	ap = 0
	ce = at + bY
bo:
	gJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = gJ
	d7 = 4
	cf = 2
	gK = *(*int32)(unsafe.Add(a, uint32(aE+(ap^1073741822)<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(X+d7))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(aE+(ap^1073741821)<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(aE+(ap^1073741820)<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = gM
	cg = ap + d7
	if ao&-4 != cg {
		X = X + 16
		ap = cg
		ce = ce + -16
		goto bo
	}
	if d6 == 0 {
		goto bp
	}
	d8 = cg
bn:
	d9 = d8 << 2
	ch = at - d9 + bY
	ci = d + d9 + aN
	ea = d6
bq:
	gN = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = gN
	eb = ea + -1
	if eb != 0 {
		ch = ch + -4
		ci = ci + 4
		ea = eb
		goto bq
	}
bp:
	if uint32(b) < uint32(g) {
		goto ak
	}
	if uint32(ao) < 33 {
		h = cd
		j = ao
		goto b
	}
	d = cd
	b = ao
	au = bD
	bn = 0
	goto g
a1:
	dI = 0
	goto a2
a5:
	dM = l2
	goto a6
a7:
	dO = l2
	goto a8
a9:
	dR = l2
	goto ba
bb:
	dU = l2
	goto bc
bf:
	d3 = l2
	goto bg
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	fW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fW | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fW | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	fV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fV | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fV | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	n = l2 + j<<2
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11012(m, h, n, g9)
	a = m.M
	ef = 16
	eg = n + ef
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11012(m, h+ef, eg, ha)
	a = m.M
	eh = 28
	cj = n
	ck = l2
	cl = eg
	cm = l2 + eh
	cn = n + eh
	ei = 4
	co = n + 12
br:
	aP = *(*int32)(unsafe.Add(a, uint32(cl)))
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if uint32(aQ) <= uint32(aP) {
		goto bs
	}
	aR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uint32(aQ) <= uint32(aR) {
		goto bt
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	el = 12
	cp = *(*int32)(unsafe.Add(a, uint32(ek+aR*el)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(ek+aP*el)+8))
	hb = base.B2i32(uint32(cp) < uint32(cq))
	if uint32(cp) < uint32(cq) {
		goto bu
	}
	em = aR
bv:
	*(*int32)(unsafe.Add(a, uint32(ck))) = em
	aS = *(*int32)(unsafe.Add(a, uint32(cn)))
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if uint32(aT) <= uint32(aS) {
		goto bw
	}
	aU = *(*int32)(unsafe.Add(a, uint32(co)))
	if uint32(aT) <= uint32(aU) {
		goto bx
	}
	eo = 2
	ep = cj + base.B2i32(uint32(cq) <= uint32(cp))<<(uint(eo)%32)
	eq = cl + hb<<(uint(eo)%32)
	er = *(*int32)(unsafe.Add(a, uint32(en)+4))
	es = 12
	aV = *(*int32)(unsafe.Add(a, uint32(er+aU*es)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(er+aS*es)+8))
	hc = base.B2i32(uint32(aV) < uint32(aW))
	if uint32(aV) < uint32(aW) {
		goto by
	}
	et = aS
bz:
	*(*int32)(unsafe.Add(a, uint32(cm))) = et
	eu = -4
	if uint32(aV) < uint32(aW) {
		goto bA
	}
	ev = 0
bB:
	ew = co + ev
	if uint32(aW) <= uint32(aV) {
		goto bC
	}
	ex = 0
bD:
	ey = cn + ex
	ez = ei + -1
	if ez != 0 {
		cj = ep
		ck = ck + 4
		cl = eq
		cm = cm + eu
		cn = ey
		ei = ez
		co = ew
		goto br
	}
	if ep != ew+4 {
		goto m
	}
	if eq != ey+4 {
		goto m
	}
	eA = Y << 2
	eB = h + eA
	eC = n + 32
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11012(m, eB, eC, hd)
	a = m.M
	eD = n + 48
	he = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11012(m, eB+16, eD, he)
	a = m.M
	eE = l2 + eA
	cr = eC
	cs = eE
	ct = eD
	cu = eE + 28
	cv = n + 60
	eF = 4
	cw = n + 44
bE:
	aX = *(*int32)(unsafe.Add(a, uint32(ct)))
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if uint32(aY) <= uint32(aX) {
		goto bF
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(aY) <= uint32(aZ) {
		goto bG
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eI = 12
	cx = *(*int32)(unsafe.Add(a, uint32(eH+aZ*eI)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(eH+aX*eI)+8))
	hf = base.B2i32(uint32(cx) < uint32(cy))
	if uint32(cx) < uint32(cy) {
		goto bH
	}
	eJ = aZ
bI:
	*(*int32)(unsafe.Add(a, uint32(cs))) = eJ
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if uint32(a1) <= uint32(a0) {
		goto bJ
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if uint32(a1) <= uint32(a2) {
		goto bK
	}
	eL = 2
	eM = cr + base.B2i32(uint32(cy) <= uint32(cx))<<(uint(eL)%32)
	eN = ct + hf<<(uint(eL)%32)
	eO = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eP = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(eO+a2*eP)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(eO+a0*eP)+8))
	hg = base.B2i32(uint32(a3) < uint32(a4))
	if uint32(a3) < uint32(a4) {
		goto bL
	}
	eQ = a0
bM:
	*(*int32)(unsafe.Add(a, uint32(cu))) = eQ
	eR = -4
	if uint32(a3) < uint32(a4) {
		goto bN
	}
	eS = 0
bO:
	eT = cw + eS
	if uint32(a4) <= uint32(a3) {
		goto bP
	}
	eU = 0
bQ:
	eV = cv + eU
	eW = eF + -1
	if eW != 0 {
		cr = eM
		cs = cs + 4
		ct = eN
		cu = cu + eR
		cv = eV
		eF = eW
		cw = eT
		goto bE
	}
	if eM != eT+4 {
		goto n
	}
	if eN != eV+4 {
		goto n
	}
	K = 8
	goto c
r:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = g8
	K = 1
	goto c
m:
	Fn11014(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8606(m, aU, aT, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn8606(m, aS, aT, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn8606(m, aR, aQ, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn8606(m, aP, aQ, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	em = aP
	goto bv
by:
	et = aU
	goto bz
bA:
	ev = eu
	goto bB
bC:
	ex = -4
	goto bD
n:
	Fn11014(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn8606(m, a2, a1, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn8606(m, a0, a1, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn8606(m, aZ, aY, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn8606(m, aX, aY, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	eJ = aX
	goto bI
bL:
	eQ = a2
	goto bM
bN:
	eS = eR
	goto bO
bP:
	eU = -4
	goto bQ
o:
	hr = m.G0
	O = hr - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = fP
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fO
	gd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = gd | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = gd | base.I64_extend_i32_u(O+12)
	Fn8589(m, 16778292, O+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hq = m.G0
	N = hq - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = fM
	gc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = gc | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gc | base.I64_extend_i32_u(N+12)
	Fn8589(m, 16778292, N+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hp = m.G0
	L = hp - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = fK
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = fL
	gb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gb | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gb | base.I64_extend_i32_u(L+12)
	Fn8589(m, 16778292, L+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	e5 = l2 + e4
	goto x
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(e3+-8)))
	if uint32(Z) <= uint32(a7) {
		fO = a7
		fP = Z
		goto o
	}
	e4 = a6 + -4
	hi = *(*int32)(unsafe.Add(a, uint32(cz+a7*12)+8))
	if uint32(hi) < uint32(e1) {
		e2 = a7
		a6 = e4
		goto v
	}
	goto bR
bS:
	fi = a8 + fh
	goto D
C:
	bb = *(*int32)(unsafe.Add(a, uint32(fg+-8)))
	if uint32(aa) <= uint32(bb) {
		fO = bb
		fP = aa
		goto o
	}
	fh = ba + -4
	hk = *(*int32)(unsafe.Add(a, uint32(cC+bb*12)+8))
	if uint32(hk) < uint32(fe) {
		ff = bb
		ba = fh
		goto B
	}
	goto bS
f:
	Fn11014(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8606(m, bh, bg, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8606(m, bf, bg, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8606(m, be, bd, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8606(m, bc, bd, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ft = bc
	goto I
L:
	fz = bh
	goto M
N:
	fB = fA
	goto O
P:
	fD = -4
	goto Q
S:
	fG = P
	goto T
}
func Fn12053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bA, h, q, at, au, av, aw, ax, k, ay, az, r, d, s, aA, aB int32
	var l, g, b, H, bB, t, aC, I, aD, J, aE, aF, u, aG, aH, aI int32
	var K, aJ, aK, L, aL, aM, v, aN, aO, aP, N, aQ, aR, e, w, aS int32
	var aT, O, P, Q, R, aU, bC, S, bD, aV, aW, bE, aX, bF, T, U int32
	var x, V, aY, aZ, bG, a0, bH, i, a1, a2, a3, W, a4, a5, y, a6 int32
	var X, Y, a7, n, Z, z, bI, aa, a8, c, f, A, a9, j, ba, ab int32
	var ac, bJ, bb, ad, ae, bc, B, o, p, af, bd, bK, bL, be, bf, C int32
	var bg, bM, ag, bh, D, bi, ah, ai, aj, bj, ak, al, bk, bN, bO, bl int32
	var bm, E, bn, bP, am, an, ao, F, ap, aq, bo, bp, ar, bq, br, bs int32
	var as, G, bt, bu int32
	var bv, bw, bx, by, bz int64
	_ = bJ
	bA = m.G0
	h = bA - 336
	m.G0 = h
	bv = 4611686018427387904
	bw = base.I64_extend_i32_u(l1)
	bx = base.I64_div_u_s(bv, bw)
	if uint32(l1) < 4097 {
		goto j
	}
	q = 1
	at = base.I32_clz(l1|q) ^ 31
	au = at - int32(uint32(at)>>(uint(q)%32))
	k = int32(uint32(int32(int64(q<<(uint(au)%32))+int64(int32(uint32(l1)>>(uint(au)%32))))) >> (uint(q) % 32))
k:
	by = bx + base.I64_extend_i32_u(base.B2i32(bx*bw != bv))
	ay = l0 + 5
	az = 0
	r = 1
	d = az
	s = az
l:
	aA = 0
	aB = base.B2i32(uint32(d) < uint32(l1))
	if aB == aA {
		X = aA
		Y = 1
		goto m
	}
	l = d << 1
	g = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	a1 = 1
	y = i<<(uint(a1)%32) | a1
d:
	a6 = 1
	bz = base.I64_extend_i32_u(d)
	X = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(y)>>(uint(a6)%32))+d)+bz)*by ^ (base.I64_extend_i32_u(d-int32(uint32(r)>>(uint(a6)%32)))+bz)*by))
	Y = y
m:
	if uint32(s) < 2 {
		br = r
		bs = s
		goto e
	}
	a7 = d << 1
	n = r
	Z = s
o:
	z = Z + -1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+z))))
	if uint32(bI) < uint32(X) {
		br = n
		bs = Z
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h+4+z<<2)))
	a8 = 1
	c = int32(uint32(aa) >> (uint(a8) % 32))
	f = int32(uint32(n) >> (uint(a8) % 32))
	A = c + f
	if uint32(l3) < uint32(A) {
		goto p
	}
	if (aa|n)&1 == 0 {
		goto q
	}
p:
	a9 = 1
	j = l0 + (d-A)<<(uint(a9)%32)
	if aa&a9 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	ab = 1
	Fn12054(m, j+c<<(uint(ab)%32), f, l2, l3, base.I32_clz(f|ab)<<(uint(ab)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	ac = f
v:
	if uint32(l3) < uint32(ac) {
		goto b
	}
	bJ = base.B2i32(uint32(f) < uint32(c))
	bb = 1
	ad = j + c<<(uint(bb)%32)
	ae = ac << (uint(bb) % 32)
	if ae == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	bc = j
y:
	base.MemoryCopy(m, l2, bc, ae)
w:
	B = l2 + ae
	if uint32(f) < uint32(c) {
		goto z
	}
	o = ad
	p = l2
	af = j
A:
	bd = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o+bd))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(p+bd))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if be == bf {
		goto B
	}
	C = base.B2i32(uint32(be) < uint32(bf))
C:
	if C != 0 {
		goto D
	}
	bg = p
E:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bM)
	ag = af + 2
	bh = 1
	D = p + (C^bh)<<(uint(bh)%32)
	if D == B {
		F = D
		ap = ag
		aq = B
		goto f
	}
	bi = o + C<<1
	if bi != l0+a7 {
		o = bi
		p = D
		af = ag
		goto A
	}
	F = D
	ap = ag
	aq = B
f:
	bo = aq - F
	if bo == 0 {
		goto b
	}
	base.MemoryCopy(m, ap, F, bo)
b:
	bp = 1
	ar = A<<(uint(bp)%32) | bp
F:
	bq = 1
	if uint32(bq) < uint32(z) {
		n = ar
		Z = z
		goto o
	}
	as = ar
	G = bq
G:
	*(*uint8)(unsafe.Add(a, uint32(h+270+G))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(h+4+G<<2))) = as
	if aB == 0 {
		goto g
	}
	bt = 1
	r = Y
	d = int32(uint32(Y)>>(uint(bt)%32)) + d
	s = G + bt
	goto l
j:
	av = l1 - int32(uint32(l1)>>1)
	aw = 64
	if uint32(av) < uint32(aw) {
		goto H
	}
	ax = aw
I:
	k = ax
	goto k
H:
	ax = av
	goto I
g:
	if as&1 != 0 {
		goto J
	}
	bu = 1
	Fn12054(m, l0, l1, l2, l3, base.I32_clz(l1|bu)<<(uint(bu)%32)^62, 0)
	a = m.M
J:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto K
	}
	if uint32(k) < uint32(b) {
		goto L
	}
	a2 = b
M:
	y = a2 << 1
	goto d
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == aC {
		goto N
	}
	I = base.B2i32(uint32(t) < uint32(aC))
O:
	if I != 0 {
		goto P
	}
	aD = 2
	if b == aD {
		i = aD
		goto a
	}
	J = 2
	aE = H
	aF = t
	u = ay + l
Q:
	aG = 255
	aH = aF & aG
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u+-1))))
	if K == aH {
		goto R
	}
	aJ = base.B2i32(uint32(K) < uint32(aH))
S:
	if aJ != 0 {
		e = J
		goto h
	}
	aK = J + 1
	if b != aK {
		J = aK
		aE = aI
		aF = K
		u = u + 2
		goto Q
	}
T:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if I == 0 {
		i = e
		goto a
	}
	w = int32(uint32(e) >> 1)
	if w == 0 {
		i = e
		goto a
	}
	aS = 1
	aT = e << (uint(aS) % 32)
	O = g + aT
	if w == aS {
		U = e
		x = 0
		V = O
		goto i
	}
	P = l0 + aT
	Q = l0
	R = 0
U:
	aU = P + l + -2
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	S = Q + l
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(bD)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bC)
	aV = 2
	aW = S + aV
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	aX = O + (R^2147483646)<<1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(bE)
	T = R + aV
	if w&2147483646 != T {
		P = P + -4
		Q = Q + 4
		R = T
		goto U
	}
	if w&1 == 0 {
		i = e
		goto a
	}
	U = e
	x = T
	V = O
i:
	aY = 1
	aZ = g + x<<(uint(aY)%32)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	a0 = V + (x^-1)<<(uint(aY)%32)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(bH)
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(bG)
	i = U
	goto a
V:
	U = 2
	x = 0
	V = g + 4
	goto i
P:
	if b == 2 {
		goto V
	}
	L = 2
	aL = H
	aM = t
	v = ay + l
W:
	aN = 255
	aO = aM & aN
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v+-1))))
	if N == aO {
		goto X
	}
	aQ = base.B2i32(uint32(N) < uint32(aO))
Y:
	if aQ != 1 {
		e = L
		goto h
	}
	aR = L + 1
	if b != aR {
		L = aR
		aL = aP
		aM = N
		v = v + 2
		goto W
	}
	goto T
N:
	I = base.B2i32(uint32(H) < uint32(bB))
	goto O
R:
	aJ = base.B2i32(uint32(aI) < uint32(aE&aG))
	goto S
X:
	aQ = base.B2i32(uint32(aP) < uint32(aL&aN))
	goto Y
K:
	a3 = 32
	if uint32(b) < uint32(a3) {
		goto Z
	}
	W = a3
aa:
	a4 = 0
	Fn12054(m, g, W, l2, l3, a4, a4)
	a = m.M
	a5 = 1
	y = W<<(uint(a5)%32) | a5
	goto d
L:
	a2 = k
	goto M
Z:
	W = b
	goto aa
e:
	as = br
	G = bs
	goto G
r:
	ba = 1
	Fn12054(m, j, c, l2, l3, base.I32_clz(c|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
	goto s
q:
	ar = A << 1
	goto F
u:
	ac = c
	goto v
x:
	bc = ad
	goto y
z:
	ah = ad
	ai = l0 + -2 + a7
	aj = B
ab:
	bj = -2
	ak = ah + bj
	al = aj + bj
	bk = -1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aj+bk))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bk))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bl == bm {
		goto ac
	}
	E = base.B2i32(uint32(bl) < uint32(bm))
ad:
	if E != 0 {
		goto ae
	}
	bn = al
af:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bP)
	am = 1
	an = al + E<<(uint(am)%32)
	ao = ak + (E^am)<<(uint(am)%32)
	if ao == j {
		goto ag
	}
	if an != l2 {
		ah = ao
		ai = ai + -2
		aj = an
		goto ab
	}
ag:
	F = l2
	ap = ao
	aq = an
	goto f
B:
	C = base.B2i32(uint32(bK) < uint32(bL))
	goto C
D:
	bg = o
	goto E
ac:
	E = base.B2i32(uint32(bN) < uint32(bO))
	goto ad
ae:
	bn = ak
	goto af
	goto g
}
func Fn12054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eT, x, W, d, b, X, Y, s, Z, t, aR, aa, aS, eU, eV, eW int32
	var ab, ac, ad, b1, b2, b3, ae, af, aT, b4, ag, b5, b6, b7, b8, b9 int32
	var ca, cb, ah, ai, aU, cc, aj, cd, ce, cf, l, aV, ak, al, cg, eX int32
	var ch, ci, cj, ck, aW, am, aX, an, aY, y, cl, cm, cn, aZ, i, z int32
	var eY, co, ao, cp, n, a0, cq, eZ, e0, cr, cs, a1, ct, cu, e1, e2 int32
	var cv, cw, a2, cx, cy, e3, a3, e4, cz, cA, a4, cB, cC, e5, cD, a5 int32
	var a6, ap, a7, cE, a8, A, cF, a9, e6, cG, cH, cI, ba, cJ, e7, cK int32
	var bb, f, bc, cL, cM, e8, B, bd, cN, v, C, be, e9, bf, fa, cO int32
	var fb, fc, bg, cP, cQ, bh, cR, bi, fd, cS, bj, aq, ar, bk, bl, D int32
	var cT, cU, cV, fe, cW, as, ff, o, j, E, bm, fg, cX, bn, cY, fh int32
	var fi, cZ, c0, bo, c1, c2, fj, fk, c3, c4, bp, c5, c6, fl, bq, fm int32
	var c7, c8, br, c9, da, fn, db, bs, at, bt, bu, dc, fo, dd, fp, de int32
	var F, df, bv, bw, fq, dg, bx, dh, fr, di, by, bz, dj, g, dk, fs int32
	var au, G, dl, bA, w, H, bB, ft, bC, fu, dm, fv, fw, bD, dn, do int32
	var bE, dp, bF, fx, dq, av, fy, c, fz, p, fA, e, k, q, dr, fB int32
	var fC, ds, dt, bG, du, aw, fD, fE, dv, dw, bH, dx, I, dy, J, bI int32
	var fF, ax, fG, dz, dA, ay, dB, dC, fH, fI, dD, dE, az, K, fJ, dF int32
	var L, fK, dG, dH, dI, fL, dJ, fM, bJ, dK, fN, dL, fO, dM, h, fP int32
	var fQ, dN, dO, bK, dP, aA, fR, fS, dQ, dR, bL, dS, N, dT, O, bM int32
	var fT, aB, fU, dU, dV, aC, dW, dX, fV, fW, dY, dZ, aD, P, fX, d0 int32
	var Q, fY, d1, d2, aE, d3, fZ, d4, f0, bN, d5, f1, d6, f2, f3, d7 int32
	var d8, f4, d9, ea, eb, r, ec, bO, bP, ed, bQ, aF, f5, ee, ef, aG int32
	var eg, aH, aI, f6, eh, f7, ei, ej, ek, el, em, R, bR, bS, bT, bU int32
	var en, bV, aJ, f8, eo, ep, aK, eq, bW, bX, aL, f9, er, ga, es, et int32
	var eu, ev, ew, ex, S, bY, T, bZ, U, V, ey, ez, gb, gc, eA, eB int32
	var aM, eC, gd, eD, ge, gf, eE, eF, b0, eG, gg, aN, eH, eI, aO, eJ int32
	var eK, u, eL, eM, aP, gh, eN, gi, eO, eP, eQ int32
	var aQ, eR, eS int64
	eT = m.G0
	x = eT - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto i
	}
	e = l0
	k = l1
b:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if 15 < uint32(k) {
		goto j
	}
	if uint32(k) <= 7 {
		goto k
	}
	dr = 4
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ds == dt {
		goto l
	}
	bG = base.B2i32(uint32(ds) < uint32(dt))
m:
	if bG != 0 {
		goto n
	}
	du = 6
o:
	aw = e + du
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dv == dw {
		goto p
	}
	bH = base.B2i32(uint32(dv) < uint32(dw))
q:
	dx = 1
	I = e + (bH^dx)<<(uint(dx)%32)
	if bG != 0 {
		goto r
	}
	dy = 4
s:
	J = e + dy
	bI = 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(J+bI))))
	ax = e + bH<<(uint(bI)%32)
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(ax+bI))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dz == dA {
		goto t
	}
	ay = base.B2i32(uint32(dz) < uint32(dA))
u:
	if ay != 0 {
		goto v
	}
	dB = J
w:
	dC = 1
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(aw+dC))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(I+dC))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dD == dE {
		goto x
	}
	az = base.B2i32(uint32(dD) < uint32(dE))
y:
	if az != 0 {
		goto z
	}
	K = dB
A:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if az != 0 {
		goto B
	}
	dF = I
C:
	if ay != 0 {
		goto D
	}
	L = dF
E:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ay != 0 {
		goto F
	}
	dI = ax
G:
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(dI))))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(fL)
	if az != 0 {
		goto H
	}
	dJ = aw
I:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(fM)
	if dG == dH {
		goto J
	}
	bJ = base.B2i32(uint32(dG) < uint32(dH))
K:
	if bJ != 0 {
		goto L
	}
	dK = L
M:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(fN)
	if bJ != 0 {
		goto N
	}
	dL = K
O:
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(fO)
	dM = q << 1
	h = e + dM
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dN == dO {
		goto P
	}
	bK = base.B2i32(uint32(dN) < uint32(dO))
Q:
	if bK != 0 {
		goto R
	}
	dP = 6
S:
	aA = h + dP
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dQ == dR {
		goto T
	}
	bL = base.B2i32(uint32(dQ) < uint32(dR))
U:
	dS = 1
	N = h + (bL^dS)<<(uint(dS)%32)
	if bK != 0 {
		goto V
	}
	dT = 4
W:
	O = h + dT
	bM = 1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(O+bM))))
	aB = h + bL<<(uint(bM)%32)
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aB+bM))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dU == dV {
		goto X
	}
	aC = base.B2i32(uint32(dU) < uint32(dV))
Y:
	if aC != 0 {
		goto Z
	}
	dW = O
aa:
	dX = 1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aA+dX))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(N+dX))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dY == dZ {
		goto ab
	}
	aD = base.B2i32(uint32(dY) < uint32(dZ))
ac:
	if aD != 0 {
		goto ad
	}
	P = dW
ae:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	if aD != 0 {
		goto af
	}
	d0 = N
ag:
	if aC != 0 {
		goto ah
	}
	Q = d0
ai:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aE = l2 + dM
	if aC != 0 {
		goto aj
	}
	d3 = aB
ak:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(fZ)
	if aD != 0 {
		goto al
	}
	d4 = aA
am:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	*(*uint16)(unsafe.Add(a, uint32(aE)+6)) = uint16(f0)
	if d1 == d2 {
		goto an
	}
	bN = base.B2i32(uint32(d1) < uint32(d2))
ao:
	if bN != 0 {
		goto ap
	}
	d5 = Q
aq:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	*(*uint16)(unsafe.Add(a, uint32(aE)+2)) = uint16(f1)
	if bN != 0 {
		goto ar
	}
	d6 = P
as:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	*(*uint16)(unsafe.Add(a, uint32(aE)+4)) = uint16(f2)
	r = dr
c:
	ec = k - q
	if uint32(q) <= uint32(r) {
		goto at
	}
	bO = r
	bP = r << 1
au:
	ed = bO << 1
	bQ = l2 + ed
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(e+ed))))
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(aF)
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+-1))))
	ee = int32(uint32(aF) >> 8)
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+-2))))
	aG = aF & 255
	if ef == aG {
		goto av
	}
	eg = base.B2i32(uint32(aG) < uint32(ef))
aw:
	if eg != 1 {
		goto ax
	}
	aH = bP
ay:
	aI = l2 + aH
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(aI+-2))))
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(f6)
	if aH != 2 {
		goto az
	}
	ek = l2
aA:
	*(*uint16)(unsafe.Add(a, uint32(ek))) = uint16(aF)
ax:
	el = bO + 1
	if el != q {
		bO = el
		bP = bP + 2
		goto au
	}
at:
	em = q << 1
	R = l2 + em
	if uint32(ec) <= uint32(r) {
		goto aB
	}
	bR = r << 1
	bS = R
	bT = 2
	bU = r
aC:
	en = bU << 1
	bV = R + en
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+em+en))))
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(aJ)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bV+-1))))
	eo = int32(uint32(aJ) >> 8)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bV+-2))))
	aK = aJ & 255
	if ep == aK {
		goto aD
	}
	eq = base.B2i32(uint32(aK) < uint32(ep))
aE:
	if eq != 1 {
		goto aF
	}
	bW = bT
	bX = bS
aG:
	aL = bX + bR
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(aL+-2))))
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(f9)
	if bR != bW {
		goto aH
	}
	eu = R
aI:
	*(*uint16)(unsafe.Add(a, uint32(eu))) = uint16(aJ)
aF:
	ev = bU + 1
	if ev != ec {
		bS = bS + 2
		bT = bT + -2
		bU = ev
		goto aC
	}
aB:
	ew = -2
	ex = k<<1 + ew
	S = l2
	bY = e
	T = R + ew
	bZ = e + ex
	U = l2 + ex
	V = R
	ey = q
aJ:
	ez = 1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(V+ez))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(S+ez))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if eA == eB {
		goto aK
	}
	aM = base.B2i32(uint32(eA) < uint32(eB))
aL:
	if aM != 0 {
		goto aM
	}
	eC = S
aN:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(gd)
	eD = 1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(U+eD))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(T+eD))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eE == eF {
		goto aO
	}
	b0 = base.B2i32(uint32(eE) < uint32(eF))
aP:
	if b0 != 0 {
		goto aQ
	}
	eG = U
aR:
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(gg)
	aN = 1
	eH = b0 << (uint(aN) % 32)
	eI = T - eH
	aO = V + aM<<(uint(aN)%32)
	eJ = eH + U
	eK = -2
	u = S + (aM^aN)<<(uint(aN)%32)
	eL = bY + 2
	eM = ey + -1
	if eM != 0 {
		S = u
		bY = eL
		T = eI
		bZ = bZ + eK
		U = eJ + eK
		V = aO
		ey = eM
		goto aJ
	}
	aP = eI + 2
	if k&1 == 0 {
		eP = u
		eQ = aO
		goto aS
	}
	gh = base.B2i32(uint32(u) < uint32(aP))
	if uint32(u) < uint32(aP) {
		goto aT
	}
	eN = aO
aU:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(eN))))
	*(*uint16)(unsafe.Add(a, uint32(eL))) = uint16(gi)
	eO = 1
	eP = u + gh<<(uint(eO)%32)
	eQ = aO + base.B2i32(uint32(aP) <= uint32(u))<<(uint(eO)%32)
aS:
	if eP != aP {
		goto aV
	}
	if eQ == eJ+0 {
		goto a
	}
aV:
	Fn8589(m, 19640776, 153, 19640852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
i:
	W = l2 + -2
	d = l0
	b = l1
	X = l4
	Y = l5
d:
	if X != 0 {
		goto aW
	}
	Fn12053(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	fz = m.G0
	p = fz - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19779940
	fA = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19779860
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11141(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	av = 19779876
	fy = m.G0
	c = fy - 32
	m.G0 = c
	if uint32(b) < uint32(g) {
		goto aZ
	}
	if uint32(b) < uint32(b) {
		goto a0
	}
	aQ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g) <= uint32(b) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	s = d + b&1073741816
	Z = int32(uint32(b) >> 3)
	t = d + Z*14
	if uint32(b) < 64 {
		goto a2
	}
	if uint32(Z) < 8 {
		ab = d
		ac = s
		ad = t
		goto a3
	}
	aR = Z & -8
	aa = int32(uint32(Z) >> 3)
	aS = aa * 14
	eU = Fn12055(m, d, d+aR, d+aS, aa)
	a = m.M
	eV = Fn12055(m, s, s+aR, s+aS, aa)
	a = m.M
	eW = Fn12055(m, t, t+aR, t+aS, aa)
	a = m.M
	ab = eU
	ac = eV
	ad = eW
a3:
	b1 = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+b1))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+b1))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ae == af {
		goto a4
	}
	aT = base.B2i32(uint32(ae) < uint32(af))
a5:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == ag {
		goto a6
	}
	b5 = base.B2i32(uint32(ae) < uint32(ag))
a7:
	if aT != b5 {
		b8 = ab
		goto a8
	}
	if af == ag {
		goto a9
	}
	b6 = base.B2i32(uint32(af) < uint32(ag))
ba:
	if aT^b6 != 0 {
		goto bb
	}
	b7 = ac
bc:
	b8 = b7
a8:
	l = b8
f:
	aV = X + -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(al)
	cg = int32(uint32(l-d) >> 1)
	if Y == 0 {
		goto bd
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	ch = 255
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cj = al & ch
	if ci == cj {
		goto be
	}
	ck = base.B2i32(uint32(ci) < uint32(cj))
bf:
	if ck != 1 {
		goto g
	}
bd:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 1
	am = l2 + aW
	aX = 0
	an = d
	aY = am
	y = cg
bg:
	cl = y + -3
	if uint32(y) < uint32(cl) {
		goto bh
	}
	cm = cl
bi:
	cn = d + cm<<1
	if uint32(cn) <= uint32(an) {
		a6 = aX
		ap = an
		a7 = aY
		goto bj
	}
	aZ = aX
	i = an
	z = aY
bk:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	co = 255
	ao = ak & co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = al & co
	if cp == n {
		goto bl
	}
	a0 = base.B2i32(uint32(cp) < uint32(n))
bm:
	if a0 != 0 {
		goto bn
	}
	cq = z + -2
bo:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(cq+aZ<<1))) = uint16(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cr = i + 2
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs == n {
		goto bp
	}
	a1 = base.B2i32(uint32(cs) < uint32(n))
bq:
	if a1 != 0 {
		goto br
	}
	ct = z + -4
bs:
	cu = aZ + a0
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	*(*uint16)(unsafe.Add(a, uint32(ct+cu<<1))) = uint16(e1)
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cv = i + 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if cw == n {
		goto bt
	}
	a2 = base.B2i32(uint32(cw) < uint32(n))
bu:
	if a2 != 0 {
		goto bv
	}
	cx = z + -6
bw:
	cy = cu + a1
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	*(*uint16)(unsafe.Add(a, uint32(cx+cy<<1))) = uint16(e3)
	a3 = z + -8
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	cz = i + 6
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if cA == n {
		goto bx
	}
	a4 = base.B2i32(uint32(cA) < uint32(n))
by:
	if a4 != 0 {
		goto bz
	}
	cB = a3
bA:
	cC = cy + a2
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	*(*uint16)(unsafe.Add(a, uint32(cB+cC<<1))) = uint16(e5)
	cD = cC + a4
	a5 = i + 8
	if uint32(a5) < uint32(cn) {
		aZ = cD
		i = a5
		z = a3
		goto bk
	}
	a6 = cD
	ap = a5
	a7 = a3
bj:
	cE = d + y<<1
	if uint32(cE) <= uint32(ap) {
		f = a6
		bc = ap
		cL = a7
		goto bB
	}
	a8 = a6
	A = ap
	cF = a7
bC:
	a9 = cF + -2
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	cG = 255
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cI = al & cG
	if cH == cI {
		goto bD
	}
	ba = base.B2i32(uint32(cH) < uint32(cI))
bE:
	if ba != 0 {
		goto bF
	}
	cJ = a9
bG:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(cJ+a8<<1))) = uint16(e7)
	cK = a8 + ba
	bb = A + 2
	if uint32(bb) < uint32(cE) {
		a8 = cK
		A = bb
		cF = a9
		goto bC
	}
	f = cK
	bc = bb
	cL = a9
bB:
	if y == b {
		goto bH
	}
	cM = cL + -2
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*uint16)(unsafe.Add(a, uint32(cM+f<<1))) = uint16(e8)
	aX = f
	an = bc + 2
	aY = cM
	y = b
	goto bg
a2:
	b9 = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d+b9))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(s+b9))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah == ai {
		goto bI
	}
	aU = base.B2i32(uint32(ah) < uint32(ai))
bJ:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah == aj {
		goto bK
	}
	cd = base.B2i32(uint32(ah) < uint32(aj))
bL:
	if aU != cd {
		l = d
		goto f
	}
	if ai == aj {
		goto bM
	}
	ce = base.B2i32(uint32(ai) < uint32(aj))
bN:
	if aU^ce != 0 {
		goto bO
	}
	cf = s
bP:
	l = cf
	goto f
a4:
	aT = base.B2i32(uint32(b2) < uint32(b3))
	goto a5
a6:
	b5 = base.B2i32(uint32(b2) < uint32(b4))
	goto a7
a9:
	b6 = base.B2i32(uint32(b3) < uint32(b4))
	goto ba
bb:
	b7 = ad
	goto bc
bI:
	aU = base.B2i32(uint32(ca) < uint32(cb))
	goto bJ
bK:
	cd = base.B2i32(uint32(ca) < uint32(cc))
	goto bL
bM:
	ce = base.B2i32(uint32(cb) < uint32(cc))
	goto bN
bO:
	cf = t
	goto bP
g:
	if uint32(l3) < uint32(b) {
		goto e
	}
	bj = b << 1
	aq = l2 + bj
	ar = d
	bk = aq
	bl = 0
	D = cg
bQ:
	cT = D + -3
	if uint32(D) < uint32(cT) {
		goto bR
	}
	cU = cT
bS:
	cV = d + cU<<1
	if uint32(cV) <= uint32(ar) {
		at = ar
		bt = bk
		bu = bl
		goto bT
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cW = 255
	as = fe & cW
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = ff & cW
	j = ar
	E = bk
	bm = bl
bU:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o == cX {
		goto bV
	}
	bn = base.B2i32(uint32(cX) <= uint32(o))
bW:
	if bn != 0 {
		goto bX
	}
	cY = E + -2
bY:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(cY+bm<<1))) = uint16(fh)
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	cZ = j + 2
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if o == c0 {
		goto bZ
	}
	bo = base.B2i32(uint32(c0) <= uint32(o))
b0:
	if bo != 0 {
		goto b1
	}
	c1 = E + -4
b2:
	c2 = bm + bn
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	*(*uint16)(unsafe.Add(a, uint32(c1+c2<<1))) = uint16(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	c3 = j + 4
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if o == c4 {
		goto b3
	}
	bp = base.B2i32(uint32(c4) <= uint32(o))
b4:
	if bp != 0 {
		goto b5
	}
	c5 = E + -6
b6:
	c6 = c2 + bo
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	*(*uint16)(unsafe.Add(a, uint32(c5+c6<<1))) = uint16(fl)
	bq = E + -8
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	c7 = j + 6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if o == c8 {
		goto b7
	}
	br = base.B2i32(uint32(c8) <= uint32(o))
b8:
	if br != 0 {
		goto b9
	}
	c9 = bq
ca:
	da = c6 + bp
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	*(*uint16)(unsafe.Add(a, uint32(c9+da<<1))) = uint16(fn)
	db = da + br
	bs = j + 8
	if uint32(bs) < uint32(cV) {
		j = bs
		E = bq
		bm = db
		goto bU
	}
	at = bs
	bt = bq
	bu = db
bT:
	dc = d + D<<1
	if uint32(dc) <= uint32(at) {
		bz = at
		dj = bt
		g = bu
		goto cb
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dd = 255
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	de = fp & dd
	F = at
	df = bt
	bv = bu
cc:
	bw = df + -2
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if de == dg {
		goto cd
	}
	bx = base.B2i32(uint32(dg) <= uint32(de))
ce:
	if bx != 0 {
		goto cf
	}
	dh = bw
cg:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(dh+bv<<1))) = uint16(fr)
	di = bv + bx
	by = F + 2
	if uint32(by) < uint32(dc) {
		F = by
		df = bw
		bv = di
		goto cc
	}
	bz = by
	dj = bw
	g = di
cb:
	if D == b {
		goto ch
	}
	dk = 1
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	*(*uint16)(unsafe.Add(a, uint32(l2+g<<(uint(dk)%32)))) = uint16(fs)
	ar = bz + 2
	bk = dj + -2
	bl = g + dk
	D = b
	goto bQ
be:
	ck = base.B2i32(uint32(eX) < uint32(ak&ch))
	goto bf
bH:
	B = f << 1
	if B == 0 {
		goto ci
	}
	base.MemoryCopy(m, d, l2, B)
ci:
	bd = b - f
	if b == f {
		goto h
	}
	cN = bd & 3
	if 4294967292 < uint32(f-b) {
		cP = 0
		goto cj
	}
	v = d + B
	C = 0
	be = W + aW
ck:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(e9)
	bf = 1
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(am+(C^2147483646)<<(uint(bf)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+2))) = uint16(fa)
	cO = 4
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(am+(C^2147483645)<<(uint(bf)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+cO))) = uint16(fb)
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(am+(C^2147483644)<<(uint(bf)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+6))) = uint16(fc)
	bg = C + cO
	if bd&-4 != bg {
		v = v + 8
		C = bg
		be = be + -8
		goto ck
	}
	if cN == 0 {
		goto h
	}
	cP = bg
cj:
	cQ = cP << 1
	bh = W + (aW - cQ)
	cR = cN
	bi = d + cQ + B
cl:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(fd)
	cS = cR + -1
	if cS != 0 {
		bh = bh + -2
		cR = cS
		bi = bi + 2
		goto cl
	}
h:
	if f == 0 {
		goto g
	}
	if uint32(b) < uint32(f) {
		goto aX
	}
	Fn12054(m, d+B, bd, l2, l3, aV, x+14)
	a = m.M
	if 33 <= uint32(f) {
		b = f
		X = aV
		goto d
	}
	e = d
	k = f
	goto b
bh:
	cm = 0
	goto bi
bl:
	a0 = base.B2i32(uint32(eY) < uint32(ao))
	goto bm
bn:
	cq = l2
	goto bo
bp:
	a1 = base.B2i32(uint32(e0) < uint32(ao))
	goto bq
br:
	ct = l2
	goto bs
bt:
	a2 = base.B2i32(uint32(e2) < uint32(ao))
	goto bu
bv:
	cx = l2
	goto bw
bx:
	a4 = base.B2i32(uint32(e4) < uint32(ao))
	goto by
bz:
	cB = l2
	goto bA
bD:
	ba = base.B2i32(uint32(e6) < uint32(ak&cG))
	goto bE
bF:
	cJ = l2
	goto bG
ch:
	au = g << 1
	if au == 0 {
		goto cm
	}
	base.MemoryCopy(m, d, l2, au)
cm:
	if b == g {
		goto a
	}
	G = b - g
	dl = G & 3
	bA = d + au
	if 4294967292 < uint32(g-b) {
		dn = 0
		goto cn
	}
	w = bA
	H = 0
	bB = W + bj
co:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ft)
	bC = 1
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(aq+(H^2147483646)<<(uint(bC)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+2))) = uint16(fu)
	dm = 4
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(aq+(H^2147483645)<<(uint(bC)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+dm))) = uint16(fv)
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(aq+(H^2147483644)<<(uint(bC)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+6))) = uint16(fw)
	bD = H + dm
	if G&-4 != bD {
		w = w + 8
		H = bD
		bB = bB + -8
		goto co
	}
	if dl == 0 {
		goto cp
	}
	dn = bD
cn:
	do = dn << 1
	bE = W - do + bj
	dp = dl
	bF = d + do + au
cq:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(fx)
	dq = dp + -1
	if dq != 0 {
		bE = bE + -2
		dp = dq
		bF = bF + 2
		goto cq
	}
cp:
	if uint32(b) < uint32(g) {
		goto aY
	}
	if uint32(G) < 33 {
		e = bA
		k = G
		goto b
	}
	d = bA
	b = G
	X = aV
	Y = 0
	goto d
bR:
	cU = 0
	goto bS
bV:
	bn = base.B2i32(uint32(fg) <= uint32(as))
	goto bW
bX:
	cY = l2
	goto bY
bZ:
	bo = base.B2i32(uint32(fi) <= uint32(as))
	goto b0
b1:
	c1 = l2
	goto b2
b3:
	bp = base.B2i32(uint32(fk) <= uint32(as))
	goto b4
b5:
	c5 = l2
	goto b6
b7:
	br = base.B2i32(uint32(fm) <= uint32(as))
	goto b8
b9:
	c9 = l2
	goto ca
cd:
	bx = base.B2i32(uint32(fq) <= uint32(fo&dd))
	goto ce
cf:
	dh = l2
	goto cg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eS | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eR | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eR | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d9 = 1
	ea = l2 + k<<(uint(d9)%32)
	Fn12056(m, e, l2, ea)
	a = m.M
	eb = q << (uint(d9) % 32)
	Fn12056(m, e+eb, l2+eb, ea+16)
	a = m.M
	r = 8
	goto c
k:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(f3)
	d7 = 1
	d8 = q << (uint(d7) % 32)
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+d8))))
	*(*uint16)(unsafe.Add(a, uint32(l2+d8))) = uint16(f4)
	r = d7
	goto c
l:
	bG = base.B2i32(uint32(fB) < uint32(fC))
	goto m
n:
	du = dr
	goto o
p:
	bH = base.B2i32(uint32(fD) < uint32(fE))
	goto q
r:
	dy = 6
	goto s
t:
	ay = base.B2i32(uint32(fF) < uint32(fG))
	goto u
v:
	dB = I
	goto w
x:
	az = base.B2i32(uint32(fH) < uint32(fI))
	goto y
z:
	K = aw
	goto A
B:
	dF = J
	goto C
D:
	L = ax
	goto E
F:
	dI = J
	goto G
H:
	dJ = I
	goto I
J:
	bJ = base.B2i32(uint32(fJ) < uint32(fK))
	goto K
L:
	dK = K
	goto M
N:
	dL = L
	goto O
P:
	bK = base.B2i32(uint32(fP) < uint32(fQ))
	goto Q
R:
	dP = 4
	goto S
T:
	bL = base.B2i32(uint32(fR) < uint32(fS))
	goto U
V:
	dT = 6
	goto W
X:
	aC = base.B2i32(uint32(fT) < uint32(fU))
	goto Y
Z:
	dW = N
	goto aa
ab:
	aD = base.B2i32(uint32(fV) < uint32(fW))
	goto ac
ad:
	P = aA
	goto ae
af:
	d0 = O
	goto ag
ah:
	Q = aB
	goto ai
aj:
	d3 = O
	goto ak
al:
	d4 = N
	goto am
an:
	bN = base.B2i32(uint32(fX) < uint32(fY))
	goto ao
ap:
	d5 = P
	goto aq
ar:
	d6 = Q
	goto as
av:
	eg = base.B2i32(uint32(ee) < uint32(f5))
	goto aw
cr:
	ek = l2 + eh
	goto aA
az:
	eh = aH + -2
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-3))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-4))))
	if ei == aG {
		goto cs
	}
	ej = base.B2i32(uint32(aG) < uint32(ei))
ct:
	if ej != 0 {
		aH = eh
		goto ay
	}
	goto cr
cs:
	ej = base.B2i32(uint32(ee) < uint32(f7))
	goto ct
aD:
	eq = base.B2i32(uint32(eo) < uint32(f8))
	goto aE
cu:
	eu = er + bR
	goto aI
aH:
	er = bX + -2
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-3))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aL+-4))))
	if es == aK {
		goto cv
	}
	et = base.B2i32(uint32(aK) < uint32(es))
cw:
	if et != 0 {
		bW = bW + 2
		bX = er
		goto aG
	}
	goto cu
cv:
	et = base.B2i32(uint32(eo) < uint32(ga))
	goto cw
aK:
	aM = base.B2i32(uint32(gb) < uint32(gc))
	goto aL
aM:
	eC = V
	goto aN
aO:
	b0 = base.B2i32(uint32(ge) < uint32(gf))
	goto aP
aQ:
	eG = T
	goto aR
aT:
	eN = u
	goto aU
}
func Fn12058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bs, h, q, at, au, av, aw, ax, k, ay, az, r, d, s, aA, aB int32
	var l, g, b, H, bt, t, aC, I, aD, J, aE, K, u, aF, L, aG int32
	var aH, N, aI, O, v, aJ, P, aK, aL, e, w, aM, Q, R, S, T int32
	var aN, U, aO, aP, V, W, X, x, aQ, aR, aS, i, aT, aU, aV, Y int32
	var aW, aX, y, aY, Z, aa, aZ, n, ab, z, bu, ac, a0, c, f, A int32
	var j, a1, a2, ad, bv, a3, ae, af, a4, B, o, p, ag, a5, bw, bx int32
	var a6, a7, C, a8, ah, D, a9, ai, aj, ak, ba, al, am, bb, by, bz int32
	var bc, bd, E, be, bf, an, ao, F, ap, aq, bg, bh, ar, bi, bj, bk int32
	var as, G, bl, bm int32
	var bn, bo, bp, bq, bA, bB, bC, bD, bE, bF, br, bG, bH int64
	_ = bv
	bs = m.G0
	h = bs - 336
	m.G0 = h
	bn = 4611686018427387904
	bo = base.I64_extend_i32_u(l1)
	bp = base.I64_div_u_s(bn, bo)
	if uint32(l1) < 4097 {
		goto j
	}
	q = 1
	at = base.I32_clz(l1|q) ^ 31
	au = at - int32(uint32(at)>>(uint(q)%32))
	k = int32(uint32(int32(int64(q<<(uint(au)%32))+int64(int32(uint32(l1)>>(uint(au)%32))))) >> (uint(q) % 32))
k:
	bq = bp + base.I64_extend_i32_u(base.B2i32(bp*bo != bn))
	ay = l0 + 20
	az = 0
	r = 1
	d = az
	s = az
l:
	aA = 0
	aB = base.B2i32(uint32(d) < uint32(l1))
	if aB == aA {
		Z = aA
		aa = 1
		goto m
	}
	l = d << 3
	g = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aT = 1
	y = i<<(uint(aT)%32) | aT
d:
	aY = 1
	br = base.I64_extend_i32_u(d)
	Z = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(y)>>(uint(aY)%32))+d)+br)*bq ^ (base.I64_extend_i32_u(d-int32(uint32(r)>>(uint(aY)%32)))+br)*bq))
	aa = y
m:
	if uint32(s) < 2 {
		bj = r
		bk = s
		goto e
	}
	aZ = d << 3
	n = r
	ab = s
o:
	z = ab + -1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+z))))
	if uint32(bu) < uint32(Z) {
		bj = n
		bk = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+4+z<<2)))
	a0 = 1
	c = int32(uint32(ac) >> (uint(a0) % 32))
	f = int32(uint32(n) >> (uint(a0) % 32))
	A = c + f
	if uint32(l3) < uint32(A) {
		goto p
	}
	if (ac|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-A)<<3
	if ac&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	a2 = 1
	Fn12059(m, j+c<<3, f, l2, l3, base.I32_clz(f|a2)<<(uint(a2)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	ad = f
v:
	if uint32(l3) < uint32(ad) {
		goto b
	}
	bv = base.B2i32(uint32(f) < uint32(c))
	a3 = 3
	ae = j + c<<(uint(a3)%32)
	af = ad << (uint(a3) % 32)
	if af == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	a4 = j
y:
	base.MemoryCopy(m, l2, a4, af)
w:
	B = l2 + af
	if uint32(f) < uint32(c) {
		goto z
	}
	o = ae
	p = l2
	ag = j
A:
	a5 = 4
	bw = *(*int32)(unsafe.Add(a, uint32(o+a5)))
	bx = *(*int32)(unsafe.Add(a, uint32(p+a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == a7 {
		goto B
	}
	C = base.B2i32(uint32(a6) < uint32(a7))
C:
	if C != 0 {
		goto D
	}
	a8 = p
E:
	bG = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = bG
	ah = ag + 8
	D = p + (C^1)<<3
	if D == B {
		F = D
		ap = ah
		aq = B
		goto f
	}
	a9 = o + C<<3
	if a9 != l0+aZ {
		o = a9
		p = D
		ag = ah
		goto A
	}
	F = D
	ap = ah
	aq = B
f:
	bg = aq - F
	if bg == 0 {
		goto b
	}
	base.MemoryCopy(m, ap, F, bg)
b:
	bh = 1
	ar = A<<(uint(bh)%32) | bh
F:
	bi = 1
	if uint32(bi) < uint32(z) {
		n = ar
		ab = z
		goto o
	}
	as = ar
	G = bi
G:
	*(*uint8)(unsafe.Add(a, uint32(h+270+G))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(h+4+G<<2))) = as
	if aB == 0 {
		goto g
	}
	bl = 1
	r = aa
	d = int32(uint32(aa)>>(uint(bl)%32)) + d
	s = G + bl
	goto l
j:
	av = l1 - int32(uint32(l1)>>1)
	aw = 64
	if uint32(av) < uint32(aw) {
		goto H
	}
	ax = aw
I:
	k = ax
	goto k
H:
	ax = av
	goto I
g:
	if as&1 != 0 {
		goto J
	}
	bm = 1
	Fn12059(m, l0, l1, l2, l3, base.I32_clz(l1|bm)<<(uint(bm)%32)^62, 0)
	a = m.M
J:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto K
	}
	if uint32(k) < uint32(b) {
		goto L
	}
	aU = b
M:
	y = aU << 1
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == aC {
		goto N
	}
	I = base.B2i32(uint32(t) < uint32(aC))
O:
	if I != 0 {
		goto P
	}
	aD = 2
	if b == aD {
		i = aD
		goto a
	}
	J = 2
	aE = H
	K = t
	u = ay + l
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	L = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	if L == K {
		goto R
	}
	aG = base.B2i32(uint32(L) < uint32(K))
S:
	if aG != 0 {
		e = J
		goto h
	}
	aH = J + 1
	if b != aH {
		J = aH
		aE = aF
		K = L
		u = u + 8
		goto Q
	}
T:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if I == 0 {
		i = e
		goto a
	}
	w = int32(uint32(e) >> 1)
	if w == 0 {
		i = e
		goto a
	}
	aM = e << 3
	Q = g + aM
	if w == 1 {
		W = Q
		X = e
		x = 0
		goto i
	}
	R = l0 + aM
	S = l0
	T = 0
U:
	aN = R + l + -8
	bA = *(*int64)(unsafe.Add(a, uint32(aN)))
	U = S + l
	bB = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = bB
	*(*int64)(unsafe.Add(a, uint32(U))) = bA
	aO = U + 8
	bC = *(*int64)(unsafe.Add(a, uint32(aO)))
	aP = Q + (T^536870910)<<3
	bD = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = bD
	*(*int64)(unsafe.Add(a, uint32(aP))) = bC
	V = T + 2
	if w&2147483646 != V {
		R = R + -16
		S = S + 16
		T = V
		goto U
	}
	if w&1 == 0 {
		i = e
		goto a
	}
	W = Q
	X = e
	x = V
i:
	aQ = 3
	aR = g + x<<(uint(aQ)%32)
	bE = *(*int64)(unsafe.Add(a, uint32(aR)))
	aS = W + (x^-1)<<(uint(aQ)%32)
	bF = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = bF
	*(*int64)(unsafe.Add(a, uint32(aS))) = bE
	i = X
	goto a
V:
	W = g + 16
	X = 2
	x = 0
	goto i
P:
	if b == 2 {
		goto V
	}
	N = 2
	aI = H
	O = t
	v = ay + l
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(v+-4)))
	if P == O {
		goto X
	}
	aK = base.B2i32(uint32(P) < uint32(O))
Y:
	if aK != 1 {
		e = N
		goto h
	}
	aL = N + 1
	if b != aL {
		N = aL
		aI = aJ
		O = P
		v = v + 8
		goto W
	}
	goto T
N:
	I = base.B2i32(uint32(H) < uint32(bt))
	goto O
R:
	aG = base.B2i32(uint32(aF) < uint32(aE))
	goto S
X:
	aK = base.B2i32(uint32(aJ) < uint32(aI))
	goto Y
K:
	aV = 32
	if uint32(b) < uint32(aV) {
		goto Z
	}
	Y = aV
aa:
	aW = 0
	Fn12059(m, g, Y, l2, l3, aW, aW)
	a = m.M
	aX = 1
	y = Y<<(uint(aX)%32) | aX
	goto d
L:
	aU = k
	goto M
Z:
	Y = b
	goto aa
e:
	as = bj
	G = bk
	goto G
r:
	a1 = 1
	Fn12059(m, j, c, l2, l3, base.I32_clz(c|a1)<<(uint(a1)%32)^62, 0)
	a = m.M
	goto s
q:
	ar = A << 1
	goto F
u:
	ad = c
	goto v
x:
	a4 = ae
	goto y
z:
	ai = ae
	aj = l0 + -8 + aZ
	ak = B
ab:
	ba = -8
	al = ai + ba
	am = ak + ba
	bb = -4
	by = *(*int32)(unsafe.Add(a, uint32(ak+bb)))
	bz = *(*int32)(unsafe.Add(a, uint32(ai+bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if bc == bd {
		goto ac
	}
	E = base.B2i32(uint32(bc) < uint32(bd))
ad:
	if E != 0 {
		goto ae
	}
	be = am
af:
	bH = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bH
	bf = 3
	an = am + E<<(uint(bf)%32)
	ao = al + (E^1)<<(uint(bf)%32)
	if ao == j {
		goto ag
	}
	if an != l2 {
		ai = ao
		aj = aj + -8
		ak = an
		goto ab
	}
ag:
	F = l2
	ap = ao
	aq = an
	goto f
B:
	C = base.B2i32(uint32(bw) < uint32(bx))
	goto C
D:
	a8 = o
	goto E
ac:
	E = base.B2i32(uint32(by) < uint32(bz))
	goto ad
ae:
	be = al
	goto af
	goto g
}
func Fn12059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eD, y, Y, d, b, Z, aa, ab, s, t, z, aO, aP, eE, eF, eG int32
	var ac, ad, ae, bX, bY, bZ, af, ag, aQ, b0, ah, b1, b2, b3, b4, b5 int32
	var b6, b7, ai, aj, aR, b8, ak, b9, ca, cb, n, aS, u, f, cc, eH int32
	var cd, ce, aT, al, aU, aV, am, A, cf, cg, ch, aW, B, j, eI, ci int32
	var aX, cj, eJ, ck, cl, aY, cm, cn, eK, co, cp, aZ, cq, cr, a0, eL int32
	var cs, ct, a1, cu, cv, cw, a2, a3, a4, an, cx, a5, cy, C, a6, eM int32
	var cz, a7, cA, cB, a8, g, cC, a9, cD, D, ba, cE, w, E, bb, bc int32
	var bd, cF, cG, cH, be, bf, cI, bg, ao, bh, ap, bi, F, cJ, cK, cL int32
	var aq, o, G, k, bj, eN, cM, bk, cN, eO, cO, cP, bl, cQ, cR, eP int32
	var cS, cT, bm, cU, cV, bn, eQ, cW, cX, bo, cY, cZ, c0, bp, bq, ar int32
	var br, c1, eR, c2, c3, H, bs, bt, eS, c4, bu, c5, c6, bv, c7, bw int32
	var h, as, I, c8, bx, x, J, by, bz, bA, c9, da, db, bB, bC, dc int32
	var at, eT, c, eU, p, eV, e, l, q, eW, eX, dd, de, bD, df, au int32
	var eY, eZ, dg, dh, bE, K, di, L, dj, e0, av, e1, dk, dl, aw, dm int32
	var dn, e2, e3, do, dp, ax, N, e4, dq, O, e5, dr, ds, dt, du, bF int32
	var dv, dw, dx, i, e6, e7, dy, dz, bG, dA, ay, e8, e9, dB, dC, bH int32
	var P, dD, Q, dE, fa, az, fb, dF, dG, aA, dH, dI, fc, fd, dJ, dK int32
	var aB, R, fe, dL, S, ff, dM, dN, aC, dO, dP, bI, dQ, dR, dS, dT int32
	var dU, dV, r, dW, bJ, bK, dX, bL, fg, dY, dZ, aD, d0, aE, aF, d1 int32
	var fh, d2, d3, d4, d5, d6, T, bM, bN, bO, bP, d7, bQ, fi, d8, d9 int32
	var aG, ea, bR, bS, aH, eb, fj, ec, ed, ee, ef, eg, eh, U, bT, bU int32
	var V, W, X, ei, ej, fk, fl, ek, el, aI, em, en, fm, fn, eo, ep int32
	var bV, eq, bW, er, es, aJ, et, eu, v, ev, ew, aK, fo, ex, ey, ez int32
	var eA int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, aL, eB, eC, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, aM, fV, aN, fW, fX, fY, fZ int64
	eD = m.G0
	y = eD - 16
	m.G0 = y
	if 33 <= uint32(l1) {
		goto i
	}
	e = l0
	l = l1
b:
	if uint32(l) < 2 {
		goto a
	}
	q = int32(uint32(l) >> 1)
	if 15 < uint32(l) {
		goto j
	}
	if uint32(l) <= 7 {
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eX = *(*int32)(unsafe.Add(a, uint32(e+20)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	de = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dd == de {
		goto l
	}
	bD = base.B2i32(uint32(dd) < uint32(de))
m:
	if bD != 0 {
		goto n
	}
	df = 24
o:
	au = e + df
	eY = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if dg == dh {
		goto p
	}
	bE = base.B2i32(uint32(dg) < uint32(dh))
q:
	K = e + (bE^1)<<3
	if bD != 0 {
		goto r
	}
	di = 16
s:
	L = e + di
	dj = 4
	e0 = *(*int32)(unsafe.Add(a, uint32(L+dj)))
	av = e + bE<<3
	e1 = *(*int32)(unsafe.Add(a, uint32(av+dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(L)))
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if dk == dl {
		goto t
	}
	aw = base.B2i32(uint32(dk) < uint32(dl))
u:
	if aw != 0 {
		goto v
	}
	dm = L
w:
	dn = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(au+dn)))
	e3 = *(*int32)(unsafe.Add(a, uint32(K+dn)))
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if do == dp {
		goto x
	}
	ax = base.B2i32(uint32(do) < uint32(dp))
y:
	if ax != 0 {
		goto z
	}
	N = dm
A:
	e4 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if ax != 0 {
		goto B
	}
	dq = K
C:
	if aw != 0 {
		goto D
	}
	O = dq
E:
	e5 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	ds = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw != 0 {
		goto F
	}
	dt = av
G:
	fL = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fL
	if ax != 0 {
		goto H
	}
	du = au
I:
	fM = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fM
	if dr == ds {
		goto J
	}
	bF = base.B2i32(uint32(dr) < uint32(ds))
K:
	if bF != 0 {
		goto L
	}
	dv = O
M:
	fN = *(*int64)(unsafe.Add(a, uint32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fN
	if bF != 0 {
		goto N
	}
	dw = N
O:
	fO = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fO
	dx = q << 3
	i = e + dx
	e6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	dy = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dy == dz {
		goto P
	}
	bG = base.B2i32(uint32(dy) < uint32(dz))
Q:
	if bG != 0 {
		goto R
	}
	dA = 24
S:
	ay = i + dA
	e8 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	e9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if dB == dC {
		goto T
	}
	bH = base.B2i32(uint32(dB) < uint32(dC))
U:
	P = i + (bH^1)<<3
	if bG != 0 {
		goto V
	}
	dD = 16
W:
	Q = i + dD
	dE = 4
	fa = *(*int32)(unsafe.Add(a, uint32(Q+dE)))
	az = i + bH<<3
	fb = *(*int32)(unsafe.Add(a, uint32(az+dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(Q)))
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if dF == dG {
		goto X
	}
	aA = base.B2i32(uint32(dF) < uint32(dG))
Y:
	if aA != 0 {
		goto Z
	}
	dH = Q
aa:
	dI = 4
	fc = *(*int32)(unsafe.Add(a, uint32(ay+dI)))
	fd = *(*int32)(unsafe.Add(a, uint32(P+dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if dJ == dK {
		goto ab
	}
	aB = base.B2i32(uint32(dJ) < uint32(dK))
ac:
	if aB != 0 {
		goto ad
	}
	R = dH
ae:
	fe = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aB != 0 {
		goto af
	}
	dL = P
ag:
	if aA != 0 {
		goto ah
	}
	S = dL
ai:
	ff = *(*int32)(unsafe.Add(a, uint32(S+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	aC = l2 + dx
	if aA != 0 {
		goto aj
	}
	dO = az
ak:
	fP = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = fP
	if aB != 0 {
		goto al
	}
	dP = ay
am:
	fQ = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = fQ
	if dM == dN {
		goto an
	}
	bI = base.B2i32(uint32(dM) < uint32(dN))
ao:
	if bI != 0 {
		goto ap
	}
	dQ = S
aq:
	fR = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = fR
	if bI != 0 {
		goto ar
	}
	dR = R
as:
	fS = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = fS
	r = 4
c:
	dW = l - q
	if uint32(q) <= uint32(r) {
		goto at
	}
	bJ = r
	bK = r << 3
au:
	dX = bJ << 3
	bL = l2 + dX
	aM = *(*int64)(unsafe.Add(a, uint32(e+dX)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = aM
	fg = *(*int32)(unsafe.Add(a, uint32(bL+-4)))
	dY = base.I32_wrap_i64(int64(uint64(aM) >> 32))
	dZ = *(*int32)(unsafe.Add(a, uint32(bL+-8)))
	aD = base.I32_wrap_i64(aM)
	if dZ == aD {
		goto av
	}
	d0 = base.B2i32(uint32(aD) < uint32(dZ))
aw:
	if d0 != 1 {
		goto ax
	}
	aE = bK
ay:
	aF = l2 + aE
	fV = *(*int64)(unsafe.Add(a, uint32(aF+-8)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = fV
	if aE != 8 {
		goto az
	}
	d4 = l2
aA:
	*(*int64)(unsafe.Add(a, uint32(d4))) = aM
ax:
	d5 = bJ + 1
	if d5 != q {
		bJ = d5
		bK = bK + 8
		goto au
	}
at:
	d6 = q << 3
	T = l2 + d6
	if uint32(dW) <= uint32(r) {
		goto aB
	}
	bM = r << 3
	bN = r
	bO = 8
	bP = T
aC:
	d7 = bN << 3
	bQ = T + d7
	aN = *(*int64)(unsafe.Add(a, uint32(e+d6+d7)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = aN
	fi = *(*int32)(unsafe.Add(a, uint32(bQ+-4)))
	d8 = base.I32_wrap_i64(int64(uint64(aN) >> 32))
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ+-8)))
	aG = base.I32_wrap_i64(aN)
	if d9 == aG {
		goto aD
	}
	ea = base.B2i32(uint32(aG) < uint32(d9))
aE:
	if ea != 1 {
		goto aF
	}
	bR = bO
	bS = bP
aG:
	aH = bS + bM
	fW = *(*int64)(unsafe.Add(a, uint32(aH+-8)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = fW
	if bM != bR {
		goto aH
	}
	ee = T
aI:
	*(*int64)(unsafe.Add(a, uint32(ee))) = aN
aF:
	ef = bN + 1
	if ef != dW {
		bN = ef
		bO = bO + -8
		bP = bP + 8
		goto aC
	}
aB:
	eg = -8
	eh = l<<3 + eg
	U = l2
	bT = e
	bU = e + eh
	V = T + eg
	W = l2 + eh
	X = T
	ei = q
aJ:
	ej = 4
	fk = *(*int32)(unsafe.Add(a, uint32(X+ej)))
	fl = *(*int32)(unsafe.Add(a, uint32(U+ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	el = *(*int32)(unsafe.Add(a, uint32(U)))
	if ek == el {
		goto aK
	}
	aI = base.B2i32(uint32(ek) < uint32(el))
aL:
	if aI != 0 {
		goto aM
	}
	em = U
aN:
	fX = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = fX
	en = 4
	fm = *(*int32)(unsafe.Add(a, uint32(W+en)))
	fn = *(*int32)(unsafe.Add(a, uint32(V+en)))
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if eo == ep {
		goto aO
	}
	bV = base.B2i32(uint32(eo) < uint32(ep))
aP:
	if bV != 0 {
		goto aQ
	}
	eq = W
aR:
	fY = *(*int64)(unsafe.Add(a, uint32(eq)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = fY
	bW = 3
	er = bV << (uint(bW) % 32)
	es = V - er
	aJ = X + aI<<(uint(bW)%32)
	et = er + W
	eu = -8
	v = U + (aI^1)<<(uint(bW)%32)
	ev = bT + 8
	ew = ei + -1
	if ew != 0 {
		U = v
		bT = ev
		bU = bU + eu
		V = es
		W = et + eu
		X = aJ
		ei = ew
		goto aJ
	}
	aK = es + 8
	if l&1 == 0 {
		ez = v
		eA = aJ
		goto aS
	}
	fo = base.B2i32(uint32(v) < uint32(aK))
	if uint32(v) < uint32(aK) {
		goto aT
	}
	ex = aJ
aU:
	fZ = *(*int64)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(ev))) = fZ
	ey = 3
	ez = v + fo<<(uint(ey)%32)
	eA = aJ + base.B2i32(uint32(aK) <= uint32(v))<<(uint(ey)%32)
aS:
	if ez != aK {
		goto aV
	}
	if eA == et+0 {
		goto a
	}
aV:
	Fn8589(m, 19640776, 153, 19640852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = y + 16
	return
i:
	Y = l2 + -8
	d = l0
	b = l1
	Z = l4
	aa = l5
d:
	if Z != 0 {
		goto aW
	}
	Fn12058(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	eU = m.G0
	p = eU - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19779940
	eV = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19779860
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11141(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	at = 19779876
	eT = m.G0
	c = eT - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aZ
	}
	if uint32(b) < uint32(b) {
		goto a0
	}
	aL = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(b) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ab = int32(uint32(b) >> 3)
	s = d + ab*56
	t = d + ab<<5
	if uint32(b) < 64 {
		goto a2
	}
	if uint32(ab) < 8 {
		ac = d
		ad = t
		ae = s
		goto a3
	}
	z = int32(uint32(ab) >> 3)
	aO = z << 5
	aP = z * 56
	eE = Fn12060(m, d, d+aO, d+aP, z)
	a = m.M
	eF = Fn12060(m, t, t+aO, t+aP, z)
	a = m.M
	eG = Fn12060(m, s, s+aO, s+aP, z)
	a = m.M
	ac = eE
	ad = eF
	ae = eG
a3:
	bX = 4
	bY = *(*int32)(unsafe.Add(a, uint32(ac+bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ad+bX)))
	af = *(*int32)(unsafe.Add(a, uint32(ac)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	if af == ag {
		goto a4
	}
	aQ = base.B2i32(uint32(af) < uint32(ag))
a5:
	b0 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == ah {
		goto a6
	}
	b1 = base.B2i32(uint32(af) < uint32(ah))
a7:
	if aQ != b1 {
		b4 = ac
		goto a8
	}
	if ag == ah {
		goto a9
	}
	b2 = base.B2i32(uint32(ag) < uint32(ah))
ba:
	if aQ^b2 != 0 {
		goto bb
	}
	b3 = ad
bc:
	b4 = b3
a8:
	n = b4
f:
	aS = Z + -1
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	cc = int32(uint32(n-d) >> 3)
	if aa == 0 {
		goto bd
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cd == f {
		goto be
	}
	ce = base.B2i32(uint32(cd) < uint32(f))
bf:
	if ce != 1 {
		goto g
	}
bd:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aT = b << 3
	al = l2 + aT
	aU = 0
	aV = al
	am = d
	A = cc
bg:
	cf = A + -3
	if uint32(A) < uint32(cf) {
		goto bh
	}
	cg = cf
bi:
	ch = d + cg<<3
	if uint32(ch) <= uint32(am) {
		a3 = aU
		a4 = aV
		an = am
		goto bj
	}
	aW = aU
	B = aV
	j = am
bk:
	eI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if ci == f {
		goto bl
	}
	aX = base.B2i32(uint32(ci) < uint32(f))
bm:
	if aX != 0 {
		goto bn
	}
	cj = B + -8
bo:
	fp = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(cj+aW<<3))) = fp
	eJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ck = j + 8
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl == f {
		goto bp
	}
	aY = base.B2i32(uint32(cl) < uint32(f))
bq:
	if aY != 0 {
		goto br
	}
	cm = B + -16
bs:
	cn = aW + aX
	fq = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(cm+cn<<3))) = fq
	eK = *(*int32)(unsafe.Add(a, uint32(j+20)))
	co = j + 16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp == f {
		goto bt
	}
	aZ = base.B2i32(uint32(cp) < uint32(f))
bu:
	if aZ != 0 {
		goto bv
	}
	cq = B + -24
bw:
	cr = cn + aY
	fr = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(cq+cr<<3))) = fr
	a0 = B + -32
	eL = *(*int32)(unsafe.Add(a, uint32(j+28)))
	cs = j + 24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == f {
		goto bx
	}
	a1 = base.B2i32(uint32(ct) < uint32(f))
by:
	if a1 != 0 {
		goto bz
	}
	cu = a0
bA:
	cv = cr + aZ
	fs = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = fs
	cw = cv + a1
	a2 = j + 32
	if uint32(a2) < uint32(ch) {
		aW = cw
		B = a0
		j = a2
		goto bk
	}
	a3 = cw
	a4 = a0
	an = a2
bj:
	cx = d + A<<3
	if uint32(cx) <= uint32(an) {
		g = a3
		cC = a4
		a9 = an
		goto bB
	}
	a5 = a3
	cy = a4
	C = an
bC:
	a6 = cy + -8
	eM = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if cz == f {
		goto bD
	}
	a7 = base.B2i32(uint32(cz) < uint32(f))
bE:
	if a7 != 0 {
		goto bF
	}
	cA = a6
bG:
	ft = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(cA+a5<<3))) = ft
	cB = a5 + a7
	a8 = C + 8
	if uint32(a8) < uint32(cx) {
		a5 = cB
		cy = a6
		C = a8
		goto bC
	}
	g = cB
	cC = a6
	a9 = a8
bB:
	if A == b {
		goto bH
	}
	cD = cC + -8
	fu = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(cD+g<<3))) = fu
	aU = g
	aV = cD
	am = a9 + 8
	A = b
	goto bg
a2:
	b5 = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(d+b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(t+b5)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if ai == aj {
		goto bI
	}
	aR = base.B2i32(uint32(ai) < uint32(aj))
bJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai == ak {
		goto bK
	}
	b9 = base.B2i32(uint32(ai) < uint32(ak))
bL:
	if aR != b9 {
		n = d
		goto f
	}
	if aj == ak {
		goto bM
	}
	ca = base.B2i32(uint32(aj) < uint32(ak))
bN:
	if aR^ca != 0 {
		goto bO
	}
	cb = t
bP:
	n = cb
	goto f
a4:
	aQ = base.B2i32(uint32(bY) < uint32(bZ))
	goto a5
a6:
	b1 = base.B2i32(uint32(bY) < uint32(b0))
	goto a7
a9:
	b2 = base.B2i32(uint32(bZ) < uint32(b0))
	goto ba
bb:
	b3 = ae
	goto bc
bI:
	aR = base.B2i32(uint32(b6) < uint32(b7))
	goto bJ
bK:
	b9 = base.B2i32(uint32(b6) < uint32(b8))
	goto bL
bM:
	ca = base.B2i32(uint32(b7) < uint32(b8))
	goto bN
bO:
	cb = s
	goto bP
g:
	if uint32(l3) < uint32(b) {
		goto e
	}
	bg = b << 3
	ao = l2 + bg
	bh = ao
	ap = d
	bi = 0
	F = cc
bQ:
	cJ = F + -3
	if uint32(F) < uint32(cJ) {
		goto bR
	}
	cK = cJ
bS:
	cL = d + cK<<3
	if uint32(cL) <= uint32(ap) {
		bq = bh
		ar = ap
		br = bi
		goto bT
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	G = bh
	k = ap
	bj = bi
bU:
	eN = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == cM {
		goto bV
	}
	bk = base.B2i32(uint32(cM) <= uint32(o))
bW:
	if bk != 0 {
		goto bX
	}
	cN = G + -8
bY:
	fA = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(cN+bj<<3))) = fA
	eO = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cO = k + 8
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if o == cP {
		goto bZ
	}
	bl = base.B2i32(uint32(cP) <= uint32(o))
b0:
	if bl != 0 {
		goto b1
	}
	cQ = G + -16
b2:
	cR = bj + bk
	fB = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(cQ+cR<<3))) = fB
	eP = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cS = k + 16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if o == cT {
		goto b3
	}
	bm = base.B2i32(uint32(cT) <= uint32(o))
b4:
	if bm != 0 {
		goto b5
	}
	cU = G + -24
b6:
	cV = cR + bl
	fC = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(cU+cV<<3))) = fC
	bn = G + -32
	eQ = *(*int32)(unsafe.Add(a, uint32(k+28)))
	cW = k + 24
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if o == cX {
		goto b7
	}
	bo = base.B2i32(uint32(cX) <= uint32(o))
b8:
	if bo != 0 {
		goto b9
	}
	cY = bn
ca:
	cZ = cV + bm
	fD = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(cY+cZ<<3))) = fD
	c0 = cZ + bo
	bp = k + 32
	if uint32(bp) < uint32(cL) {
		G = bn
		k = bp
		bj = c0
		goto bU
	}
	bq = bn
	ar = bp
	br = c0
bT:
	c1 = d + F<<3
	if uint32(c1) <= uint32(ar) {
		c7 = bq
		bw = ar
		h = br
		goto cb
	}
	eR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	c3 = bq
	H = ar
	bs = br
cc:
	bt = c3 + -8
	eS = *(*int32)(unsafe.Add(a, uint32(H+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if c2 == c4 {
		goto cd
	}
	bu = base.B2i32(uint32(c4) <= uint32(c2))
ce:
	if bu != 0 {
		goto cf
	}
	c5 = bt
cg:
	fE = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c5+bs<<3))) = fE
	c6 = bs + bu
	bv = H + 8
	if uint32(bv) < uint32(c1) {
		c3 = bt
		H = bv
		bs = c6
		goto cc
	}
	c7 = bt
	bw = bv
	h = c6
cb:
	if F == b {
		goto ch
	}
	fF = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fF
	bh = c7 + -8
	ap = bw + 8
	bi = h + 1
	F = b
	goto bQ
be:
	ce = base.B2i32(uint32(eH) < uint32(u))
	goto bf
bH:
	D = g << 3
	if D == 0 {
		goto ci
	}
	base.MemoryCopy(m, d, l2, D)
ci:
	ba = b - g
	if b == g {
		goto h
	}
	cE = ba & 3
	if 4294967292 < uint32(g-b) {
		cF = 0
		goto cj
	}
	w = d + D
	E = 0
	bb = Y + aT
ck:
	fv = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(w))) = fv
	bc = 3
	fw = *(*int64)(unsafe.Add(a, uint32(al+(E^536870910)<<(uint(bc)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(al+(E^536870909)<<(uint(bc)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(al+(E^536870908)<<(uint(bc)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = fy
	bd = E + 4
	if ba&-4 != bd {
		w = w + 32
		E = bd
		bb = bb + -32
		goto ck
	}
	if cE == 0 {
		goto h
	}
	cF = bd
cj:
	cG = cF << 3
	cH = cE
	be = Y + (aT - cG)
	bf = d + cG + D
cl:
	fz = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = fz
	cI = cH + -1
	if cI != 0 {
		cH = cI
		be = be + -8
		bf = bf + 8
		goto cl
	}
h:
	if g == 0 {
		goto g
	}
	if uint32(b) < uint32(g) {
		goto aX
	}
	Fn12059(m, d+D, ba, l2, l3, aS, y+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		Z = aS
		goto d
	}
	e = d
	l = g
	goto b
bh:
	cg = 0
	goto bi
bl:
	aX = base.B2i32(uint32(eI) < uint32(u))
	goto bm
bn:
	cj = l2
	goto bo
bp:
	aY = base.B2i32(uint32(eJ) < uint32(u))
	goto bq
br:
	cm = l2
	goto bs
bt:
	aZ = base.B2i32(uint32(eK) < uint32(u))
	goto bu
bv:
	cq = l2
	goto bw
bx:
	a1 = base.B2i32(uint32(eL) < uint32(u))
	goto by
bz:
	cu = l2
	goto bA
bD:
	a7 = base.B2i32(uint32(eM) < uint32(u))
	goto bE
bF:
	cA = l2
	goto bG
ch:
	as = h << 3
	if as == 0 {
		goto cm
	}
	base.MemoryCopy(m, d, l2, as)
cm:
	if b == h {
		goto a
	}
	I = b - h
	c8 = I & 3
	bx = d + as
	if 4294967292 < uint32(h-b) {
		c9 = 0
		goto cn
	}
	x = bx
	J = 0
	by = Y + bg
co:
	fG = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fG
	bz = 3
	fH = *(*int64)(unsafe.Add(a, uint32(ao+(J^536870910)<<(uint(bz)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(ao+(J^536870909)<<(uint(bz)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(ao+(J^536870908)<<(uint(bz)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fJ
	bA = J + 4
	if I&-4 != bA {
		x = x + 32
		J = bA
		by = by + -32
		goto co
	}
	if c8 == 0 {
		goto cp
	}
	c9 = bA
cn:
	da = c9 << 3
	db = c8
	bB = Y - da + bg
	bC = d + da + as
cq:
	fK = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = fK
	dc = db + -1
	if dc != 0 {
		db = dc
		bB = bB + -8
		bC = bC + 8
		goto cq
	}
cp:
	if uint32(b) < uint32(h) {
		goto aY
	}
	if uint32(I) < 33 {
		e = bx
		l = I
		goto b
	}
	d = bx
	b = I
	Z = aS
	aa = 0
	goto d
bR:
	cK = 0
	goto bS
bV:
	bk = base.B2i32(uint32(eN) <= uint32(aq))
	goto bW
bX:
	cN = l2
	goto bY
bZ:
	bl = base.B2i32(uint32(eO) <= uint32(aq))
	goto b0
b1:
	cQ = l2
	goto b2
b3:
	bm = base.B2i32(uint32(eP) <= uint32(aq))
	goto b4
b5:
	cU = l2
	goto b6
b7:
	bo = base.B2i32(uint32(eQ) <= uint32(aq))
	goto b8
b9:
	cY = l2
	goto ca
cd:
	bu = base.B2i32(uint32(eS) <= uint32(eR))
	goto ce
cf:
	c5 = l2
	goto cg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eC | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eC | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eB | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dT = 3
	dU = l2 + l<<(uint(dT)%32)
	Fn12061(m, e, l2, dU)
	a = m.M
	dV = q << (uint(dT) % 32)
	Fn12061(m, e+dV, l2+dV, dU+64)
	a = m.M
	r = 8
	goto c
k:
	fT = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fT
	dS = q << 3
	fU = *(*int64)(unsafe.Add(a, uint32(e+dS)))
	*(*int64)(unsafe.Add(a, uint32(l2+dS))) = fU
	r = 1
	goto c
l:
	bD = base.B2i32(uint32(eW) < uint32(eX))
	goto m
n:
	df = 16
	goto o
p:
	bE = base.B2i32(uint32(eY) < uint32(eZ))
	goto q
r:
	di = 24
	goto s
t:
	aw = base.B2i32(uint32(e0) < uint32(e1))
	goto u
v:
	dm = K
	goto w
x:
	ax = base.B2i32(uint32(e2) < uint32(e3))
	goto y
z:
	N = au
	goto A
B:
	dq = L
	goto C
D:
	O = av
	goto E
F:
	dt = L
	goto G
H:
	du = K
	goto I
J:
	bF = base.B2i32(uint32(e4) < uint32(e5))
	goto K
L:
	dv = N
	goto M
N:
	dw = O
	goto O
P:
	bG = base.B2i32(uint32(e6) < uint32(e7))
	goto Q
R:
	dA = 16
	goto S
T:
	bH = base.B2i32(uint32(e8) < uint32(e9))
	goto U
V:
	dD = 24
	goto W
X:
	aA = base.B2i32(uint32(fa) < uint32(fb))
	goto Y
Z:
	dH = P
	goto aa
ab:
	aB = base.B2i32(uint32(fc) < uint32(fd))
	goto ac
ad:
	R = ay
	goto ae
af:
	dL = Q
	goto ag
ah:
	S = az
	goto ai
aj:
	dO = Q
	goto ak
al:
	dP = P
	goto am
an:
	bI = base.B2i32(uint32(fe) < uint32(ff))
	goto ao
ap:
	dQ = R
	goto aq
ar:
	dR = S
	goto as
av:
	d0 = base.B2i32(uint32(dY) < uint32(fg))
	goto aw
cr:
	d4 = l2 + d1
	goto aA
az:
	d1 = aE + -8
	fh = *(*int32)(unsafe.Add(a, uint32(aF+-12)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aF+-16)))
	if d2 == aD {
		goto cs
	}
	d3 = base.B2i32(uint32(aD) < uint32(d2))
ct:
	if d3 != 0 {
		aE = d1
		goto ay
	}
	goto cr
cs:
	d3 = base.B2i32(uint32(dY) < uint32(fh))
	goto ct
aD:
	ea = base.B2i32(uint32(d8) < uint32(fi))
	goto aE
cu:
	ee = eb + bM
	goto aI
aH:
	eb = bS + -8
	fj = *(*int32)(unsafe.Add(a, uint32(aH+-12)))
	ec = *(*int32)(unsafe.Add(a, uint32(aH+-16)))
	if ec == aG {
		goto cv
	}
	ed = base.B2i32(uint32(aG) < uint32(ec))
cw:
	if ed != 0 {
		bR = bR + 8
		bS = eb
		goto aG
	}
	goto cu
cv:
	ed = base.B2i32(uint32(d8) < uint32(fj))
	goto cw
aK:
	aI = base.B2i32(uint32(fk) < uint32(fl))
	goto aL
aM:
	em = X
	goto aN
aO:
	bV = base.B2i32(uint32(fm) < uint32(fn))
	goto aP
aQ:
	eq = V
	goto aR
aT:
	ex = v
	goto aU
}
func Fn12472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
